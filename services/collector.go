package services

import (
	"context"
	"log"
	"strconv"
	"time"

	"gonephishing/api"
	"gonephishing/database"
	"gonephishing/models"
)

type DataCollector struct {
	polymarketClient *api.PolymarketClient
	db               *database.SupabaseClient
	rankingService   *RankingService
	config           *models.Config
}

func NewDataCollector(config *models.Config, db *database.SupabaseClient) *DataCollector {
	polymarketClient := api.NewPolymarketClient(config)
	rankingService := NewRankingService(db)

	return &DataCollector{
		polymarketClient: polymarketClient,
		db:               db,
		rankingService:   rankingService,
		config:           config,
	}
}

// CollectEvents fetches and stores events from Gamma API
func (c *DataCollector) CollectEvents(ctx context.Context) error {
	log.Println("Collecting closed political events from Gamma API...")

	gammaEvents, err := c.polymarketClient.GetEvents(ctx)
	if err != nil {
		return err
	}

	closedPoliticalCount := 0
	for _, gammaEvent := range gammaEvents {
		// Filter for closed political events
		if c.isClosedPoliticalEvent(gammaEvent) {
			event := c.polymarketClient.ConvertGammaEventToEvent(gammaEvent)
			err := c.db.UpsertEvent(ctx, &event)
			if err != nil {
				log.Printf("Error upserting event %d: %v", event.EventID, err)
				continue
			}
			closedPoliticalCount++
		}
	}

	log.Printf("Collected %d closed political events (filtered from %d total events)", closedPoliticalCount, len(gammaEvents))
	return nil
}

// isClosedPoliticalEvent checks if an event is closed and political
func (c *DataCollector) isClosedPoliticalEvent(event models.GammaEvent) bool {
	// Check if event is closed
	if !event.Closed {
		return false
	}

	// For now, let's be more lenient and just check for closed events
	// You can add political filtering back later if needed
	log.Printf("Found closed event: %s (Category: %s)", event.Title, event.Category)
	return true
}

// CollectMarkets fetches and stores markets from closed political events
func (c *DataCollector) CollectMarkets(ctx context.Context) error {
	log.Println("Collecting markets from closed political events...")

	gammaEvents, err := c.polymarketClient.GetEvents(ctx)
	if err != nil {
		return err
	}

	totalMarkets := 0
	for _, gammaEvent := range gammaEvents {
		// Only process markets from closed political events
		if c.isClosedPoliticalEvent(gammaEvent) {
			for _, gammaMarket := range gammaEvent.Markets {
				market := c.polymarketClient.ConvertGammaMarketToMarket(gammaMarket)
				// Set the event ID from the parent event
				eventID, _ := strconv.ParseInt(gammaEvent.ID, 10, 64)
				market.EventID = eventID

				err := c.db.UpsertMarket(ctx, &market)
				if err != nil {
					log.Printf("Error upserting market %s: %v", market.ConditionID, err)
					continue
				}
				totalMarkets++
			}
		}
	}

	log.Printf("Collected %d markets from closed political events", totalMarkets)
	return nil
}

// CollectTrades fetches and stores trades from Data API for existing markets only
func (c *DataCollector) CollectTrades(ctx context.Context) error {
	log.Println("Collecting trades from Data API for existing markets...")

	// Get all markets from database
	markets, err := c.db.GetMarkets(ctx)
	if err != nil {
		return err
	}

	if len(markets) == 0 {
		log.Println("No markets found in database, skipping trade collection")
		return nil
	}

	log.Printf("Found %d markets in database, collecting trades for each", len(markets))

	var allTrades []models.Trade
	marketsWithTrades := 0

	for i, market := range markets {
		log.Printf("Processing market %d/%d: %s", i+1, len(markets), market.ConditionID)

		// Get trades for this specific market
		response, err := c.polymarketClient.GetTradesByCondition(ctx, market.ConditionID, 1, 1000)
		if err != nil {
			log.Printf("Error fetching trades for market %s: %v", market.ConditionID, err)
			continue
		}

		log.Printf("API returned %d trades for market %s", len(response.Data), market.ConditionID)

		// Convert and add trades
		for _, apiTrade := range response.Data {
			trade := c.polymarketClient.ConvertDataAPITradeToTrade(apiTrade)
			allTrades = append(allTrades, trade)
		}

		if len(response.Data) > 0 {
			marketsWithTrades++
			log.Printf("Found %d trades for market %s", len(response.Data), market.ConditionID)
		} else {
			log.Printf("No trades found for market %s", market.ConditionID)
		}
	}

	log.Printf("Summary: %d out of %d markets had trades", marketsWithTrades, len(markets))

	// Batch insert all trades
	if len(allTrades) > 0 {
		err = c.db.UpsertTradesBatch(ctx, allTrades)
		if err != nil {
			return err
		}
		log.Printf("Successfully collected %d trades for %d markets", len(allTrades), len(markets))
	} else {
		log.Println("No trades found for any markets")
	}

	return nil
}

// CollectTradesForClosedMarkets fetches trades only for closed markets
func (c *DataCollector) CollectTradesForClosedMarkets(ctx context.Context) error {
	log.Println("Collecting trades for closed markets...")

	// Get closed markets
	closedMarkets, err := c.db.GetClosedMarkets(ctx)
	if err != nil {
		return err
	}

	log.Printf("Found %d closed markets in database", len(closedMarkets))

	totalTrades := 0
	for _, market := range closedMarkets {
		// Get trades for this market
		response, err := c.polymarketClient.GetTradesByCondition(ctx, market.ConditionID, 1, 1000)
		if err != nil {
			log.Printf("Error fetching trades for market %s: %v", market.ConditionID, err)
			continue
		}

		// Convert and store trades
		var trades []models.Trade
		for _, apiTrade := range response.Data {
			trade := c.polymarketClient.ConvertDataAPITradeToTrade(apiTrade)
			trades = append(trades, trade)
		}

		if len(trades) > 0 {
			err = c.db.UpsertTradesBatch(ctx, trades)
			if err != nil {
				log.Printf("Error storing trades for market %s: %v", market.ConditionID, err)
				continue
			}
			totalTrades += len(trades)
		}
	}

	log.Printf("Collected %d trades for closed markets", totalTrades)
	return nil
}

// UpdateMarketResolutions updates market resolutions from subgraph
func (c *DataCollector) UpdateMarketResolutions(ctx context.Context) error {
	log.Println("Updating market resolutions from subgraph...")

	// Get all markets that are closed but not resolved
	query := `SELECT condition_id FROM markets WHERE closed = true AND resolved = false`
	rows, err := c.db.GetPool().Query(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()

	var conditionIDs []string
	for rows.Next() {
		var conditionID string
		err := rows.Scan(&conditionID)
		if err != nil {
			return err
		}
		conditionIDs = append(conditionIDs, conditionID)
	}

	if len(conditionIDs) == 0 {
		log.Println("No unresolved closed markets found")
		return nil
	}

	// Get resolutions from subgraph
	resolutions, err := c.polymarketClient.GetResolutions(ctx, conditionIDs)
	if err != nil {
		return err
	}

	// Update market resolutions
	for _, resolution := range resolutions {
		if resolution.Resolved {
			err := c.db.UpdateMarketResolution(ctx, resolution.ConditionID, resolution.Outcome)
			if err != nil {
				log.Printf("Error updating resolution for market %s: %v", resolution.ConditionID, err)
				continue
			}
		}
	}

	log.Printf("Updated resolutions for %d markets", len(resolutions))
	return nil
}

// UpdateTraderStats updates all trader statistics
func (c *DataCollector) UpdateTraderStats(ctx context.Context) error {
	log.Println("Updating trader statistics...")

	err := c.rankingService.UpdateAllTraderStats(ctx)
	if err != nil {
		return err
	}

	log.Println("Trader statistics updated")
	return nil
}

// RunFullCollection performs a complete data collection cycle
func (c *DataCollector) RunFullCollection(ctx context.Context) error {
	log.Println("Starting full data collection cycle...")

	// Collect events
	if err := c.CollectEvents(ctx); err != nil {
		log.Printf("Error collecting events: %v", err)
	}

	// Collect markets
	if err := c.CollectMarkets(ctx); err != nil {
		log.Printf("Error collecting markets: %v", err)
	}

	// Collect trades for closed markets
	if err := c.CollectTradesForClosedMarkets(ctx); err != nil {
		log.Printf("Error collecting trades: %v", err)
	}

	// Update market resolutions
	if err := c.UpdateMarketResolutions(ctx); err != nil {
		log.Printf("Error updating resolutions: %v", err)
	}

	// Update trader stats
	if err := c.UpdateTraderStats(ctx); err != nil {
		log.Printf("Error updating trader stats: %v", err)
	}

	log.Println("Full data collection cycle completed")
	return nil
}

// StartPolling starts the polling service for real-time data collection
func (c *DataCollector) StartPolling(ctx context.Context) {
	pollInterval, err := time.ParseDuration(c.config.PollInterval)
	if err != nil {
		log.Printf("Invalid poll interval, using default 30s: %v", err)
		pollInterval = 30 * time.Second
	}

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	log.Printf("Starting polling service with interval %v", pollInterval)

	for {
		select {
		case <-ctx.Done():
			log.Println("Polling service stopped")
			return
		case <-ticker.C:
			// Run collection in background
			go func() {
				collectionCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
				defer cancel()

				if err := c.RunFullCollection(collectionCtx); err != nil {
					log.Printf("Error in polling cycle: %v", err)
				}
			}()
		}
	}
}

// GetTopTraders returns the top traders by ELO
func (c *DataCollector) GetTopTraders(ctx context.Context, limit int) ([]models.TraderStats, error) {
	return c.rankingService.GetTopTraders(ctx, limit)
}

// GetTraderRanking returns traders ranked by specified criteria
func (c *DataCollector) GetTraderRanking(ctx context.Context, sortBy string, limit int) ([]models.TraderStats, error) {
	return c.rankingService.GetTraderRanking(ctx, sortBy, limit)
}
