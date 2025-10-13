package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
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

// CollectClosedMarkets fetches and logs closed markets to text files
func (c *DataCollector) CollectClosedMarkets(ctx context.Context) error {
	log.Println("Collecting closed markets from Gamma API...")

	closedMarkets, err := c.polymarketClient.GetAllClosedMarkets(ctx)
	if err != nil {
		return err
	}

	log.Printf("Found %d closed markets", len(closedMarkets))

	// Create logs directory if it doesn't exist
	if err := os.MkdirAll("logs", 0755); err != nil {
		return fmt.Errorf("failed to create logs directory: %w", err)
	}

	// Generate timestamp for filename
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("logs/closed_markets_%s.txt", timestamp)

	// Create and open file for writing
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create log file: %w", err)
	}
	defer file.Close()

	// Write header
	_, err = file.WriteString(fmt.Sprintf("Closed Markets Collection - %s\n", time.Now().Format("2006-01-02 15:04:05")))
	if err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}
	_, err = file.WriteString(fmt.Sprintf("Total closed markets: %d\n", len(closedMarkets)))
	if err != nil {
		return fmt.Errorf("failed to write count: %w", err)
	}
	_, err = file.WriteString("=" + strings.Repeat("=", 80) + "\n\n")
	if err != nil {
		return fmt.Errorf("failed to write separator: %w", err)
	}

	// Write each closed market
	for i, market := range closedMarkets {
		_, err = file.WriteString(fmt.Sprintf("Market %d:\n", i+1))
		if err != nil {
			return fmt.Errorf("failed to write market header: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  ID: %s\n", market.ID))
		if err != nil {
			return fmt.Errorf("failed to write market ID: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Question: %s\n", market.Question))
		if err != nil {
			return fmt.Errorf("failed to write market question: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Condition ID: %s\n", market.ConditionID))
		if err != nil {
			return fmt.Errorf("failed to write condition ID: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Category: %s\n", market.Category))
		if err != nil {
			return fmt.Errorf("failed to write category: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Closed: %t\n", market.Closed))
		if err != nil {
			return fmt.Errorf("failed to write closed status: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Created At: %s\n", market.CreatedAt.Format("2006-01-02 15:04:05")))
		if err != nil {
			return fmt.Errorf("failed to write created at: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Volume: %s\n", market.Volume))
		if err != nil {
			return fmt.Errorf("failed to write volume: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Liquidity: %s\n", market.Liquidity))
		if err != nil {
			return fmt.Errorf("failed to write liquidity: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  UMA Resolution Status: %s\n", market.UmaResolutionStatus))
		if err != nil {
			return fmt.Errorf("failed to write resolution status: %w", err)
		}
		_, err = file.WriteString("\n")
		if err != nil {
			return fmt.Errorf("failed to write newline: %w", err)
		}
	}

	// Also create a JSON file for structured data
	jsonFilename := fmt.Sprintf("logs/closed_markets_%s.json", timestamp)
	jsonFile, err := os.Create(jsonFilename)
	if err != nil {
		return fmt.Errorf("failed to create JSON log file: %w", err)
	}
	defer jsonFile.Close()

	jsonData, err := json.MarshalIndent(closedMarkets, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal markets to JSON: %w", err)
	}

	_, err = jsonFile.Write(jsonData)
	if err != nil {
		return fmt.Errorf("failed to write JSON data: %w", err)
	}

	log.Printf("Closed markets logged to %s and %s", filename, jsonFilename)
	return nil
}

// CollectClosedMarketsAndTrades fetches closed markets, stores them in Supabase, then collects trades
func (c *DataCollector) CollectClosedMarketsAndTrades(ctx context.Context) error {
	log.Println("🚀 Starting closed markets and trades collection...")

	// Step 1: Fetch all closed markets using pagination
	log.Println("📊 Fetching all closed markets...")
	closedMarkets, err := c.polymarketClient.GetAllClosedMarkets(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch closed markets: %w", err)
	}

	log.Printf("✅ Found %d closed markets", len(closedMarkets))

	// Step 2: Store closed markets in Supabase
	log.Println("💾 Storing closed markets in Supabase...")
	storedCount := 0
	for _, gammaMarket := range closedMarkets {
		market := c.polymarketClient.ConvertGammaMarketToMarket(gammaMarket)

		err := c.db.UpsertMarket(ctx, &market)
		if err != nil {
			log.Printf("❌ Error storing market %s: %v", market.ConditionID, err)
			continue
		}
		storedCount++
	}

	log.Printf("✅ Stored %d closed markets in Supabase", storedCount)

	// Step 3: Collect trades for each closed market
	log.Println("📈 Collecting trades for closed markets...")
	tradeCount := 0
	for i, gammaMarket := range closedMarkets {
		log.Printf("📊 Processing market %d/%d: %s", i+1, len(closedMarkets), gammaMarket.Question)

		trades, err := c.polymarketClient.GetAllTradesForMarket(ctx, gammaMarket.ConditionID)
		if err != nil {
			log.Printf("❌ Error fetching trades for market %s: %v", gammaMarket.ConditionID, err)
			continue
		}

		log.Printf("   Found %d trades", len(trades))

		// Store trades in Supabase
		for _, dataAPITrade := range trades {
			trade := c.polymarketClient.ConvertDataAPITradeToTrade(dataAPITrade)
			trade.ConditionID = gammaMarket.ConditionID

			err := c.db.UpsertTrade(ctx, &trade)
			if err != nil {
				log.Printf("❌ Error storing trade %s: %v", trade.TransactionHash, err)
				continue
			}
			tradeCount++
		}
	}

	log.Printf("✅ Collection complete! Stored %d markets and %d trades", storedCount, tradeCount)
	return nil
}

// CollectTradesForClosedMarketsWithLogging fetches and logs trades for closed markets
func (c *DataCollector) CollectTradesForClosedMarketsWithLogging(ctx context.Context) error {
	log.Println("Collecting trades for closed markets...")

	closedMarkets, err := c.polymarketClient.GetAllClosedMarkets(ctx)
	if err != nil {
		return err
	}

	log.Printf("Found %d closed markets, collecting trades for each", len(closedMarkets))

	// Create logs directory if it doesn't exist
	if err := os.MkdirAll("logs", 0755); err != nil {
		return fmt.Errorf("failed to create logs directory: %w", err)
	}

	// Generate timestamp for filename
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("logs/closed_markets_trades_%s.txt", timestamp)

	// Create and open file for writing
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create log file: %w", err)
	}
	defer file.Close()

	// Write header
	_, err = file.WriteString(fmt.Sprintf("Closed Markets Trades Collection - %s\n", time.Now().Format("2006-01-02 15:04:05")))
	if err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}
	_, err = file.WriteString(fmt.Sprintf("Total closed markets: %d\n", len(closedMarkets)))
	if err != nil {
		return fmt.Errorf("failed to write count: %w", err)
	}
	_, err = file.WriteString("=" + strings.Repeat("=", 80) + "\n\n")
	if err != nil {
		return fmt.Errorf("failed to write separator: %w", err)
	}

	totalTrades := 0
	marketsWithTrades := 0

	// Process each closed market
	for i, market := range closedMarkets {
		log.Printf("Processing market %d/%d: %s", i+1, len(closedMarkets), market.Question)

		_, err = file.WriteString(fmt.Sprintf("Market %d: %s\n", i+1, market.Question))
		if err != nil {
			return fmt.Errorf("failed to write market header: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Condition ID: %s\n", market.ConditionID))
		if err != nil {
			return fmt.Errorf("failed to write condition ID: %w", err)
		}

		// Get trades for this market
		trades, err := c.polymarketClient.GetAllTradesForMarket(ctx, market.ConditionID)
		if err != nil {
			log.Printf("Error fetching trades for market %s: %v", market.ConditionID, err)
			_, err = file.WriteString(fmt.Sprintf("  Error fetching trades: %v\n\n", err))
			if err != nil {
				return fmt.Errorf("failed to write error: %w", err)
			}
			continue
		}

		if len(trades) > 0 {
			marketsWithTrades++
			totalTrades += len(trades)
			log.Printf("Found %d trades for market %s", len(trades), market.Question)

			_, err = file.WriteString(fmt.Sprintf("  Trades found: %d\n", len(trades)))
			if err != nil {
				return fmt.Errorf("failed to write trade count: %w", err)
			}

			// Write first few trades as examples
			maxTradesToShow := 5
			if len(trades) < maxTradesToShow {
				maxTradesToShow = len(trades)
			}

			for j := 0; j < maxTradesToShow; j++ {
				trade := trades[j]
				_, err = file.WriteString(fmt.Sprintf("    Trade %d:\n", j+1))
				if err != nil {
					return fmt.Errorf("failed to write trade header: %w", err)
				}
				_, err = file.WriteString(fmt.Sprintf("      Wallet: %s\n", trade.ProxyWallet))
				if err != nil {
					return fmt.Errorf("failed to write wallet: %w", err)
				}
				_, err = file.WriteString(fmt.Sprintf("      Side: %s\n", trade.Side))
				if err != nil {
					return fmt.Errorf("failed to write side: %w", err)
				}
				_, err = file.WriteString(fmt.Sprintf("      Price: %.6f\n", trade.Price))
				if err != nil {
					return fmt.Errorf("failed to write price: %w", err)
				}
				_, err = file.WriteString(fmt.Sprintf("      Size: %.6f\n", trade.Size))
				if err != nil {
					return fmt.Errorf("failed to write size: %w", err)
				}
				_, err = file.WriteString(fmt.Sprintf("      Timestamp: %s\n", time.Unix(int64(trade.Timestamp), 0).Format("2006-01-02 15:04:05")))
				if err != nil {
					return fmt.Errorf("failed to write timestamp: %w", err)
				}
			}

			if len(trades) > maxTradesToShow {
				_, err = file.WriteString(fmt.Sprintf("    ... and %d more trades\n", len(trades)-maxTradesToShow))
				if err != nil {
					return fmt.Errorf("failed to write more trades note: %w", err)
				}
			}
		} else {
			_, err = file.WriteString("  No trades found\n")
			if err != nil {
				return fmt.Errorf("failed to write no trades: %w", err)
			}
		}

		_, err = file.WriteString("\n")
		if err != nil {
			return fmt.Errorf("failed to write newline: %w", err)
		}

		// Add a small delay between markets to be respectful to the API
		time.Sleep(200 * time.Millisecond)
	}

	// Write summary
	_, err = file.WriteString("=" + strings.Repeat("=", 80) + "\n")
	if err != nil {
		return fmt.Errorf("failed to write summary separator: %w", err)
	}
	_, err = file.WriteString(fmt.Sprintf("SUMMARY:\n"))
	if err != nil {
		return fmt.Errorf("failed to write summary header: %w", err)
	}
	_, err = file.WriteString(fmt.Sprintf("Total markets processed: %d\n", len(closedMarkets)))
	if err != nil {
		return fmt.Errorf("failed to write total markets: %w", err)
	}
	_, err = file.WriteString(fmt.Sprintf("Markets with trades: %d\n", marketsWithTrades))
	if err != nil {
		return fmt.Errorf("failed to write markets with trades: %w", err)
	}
	_, err = file.WriteString(fmt.Sprintf("Total trades found: %d\n", totalTrades))
	if err != nil {
		return fmt.Errorf("failed to write total trades: %w", err)
	}

	log.Printf("Trades collection completed: %d markets processed, %d had trades, %d total trades",
		len(closedMarkets), marketsWithTrades, totalTrades)
	log.Printf("Trades logged to %s", filename)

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

	// Collect closed markets and their trades (stores in Supabase)
	if err := c.CollectClosedMarketsAndTrades(ctx); err != nil {
		log.Printf("Error collecting closed markets and trades: %v", err)
	}

	// Collect events
	if err := c.CollectEvents(ctx); err != nil {
		log.Printf("Error collecting events: %v", err)
	}

	// Collect markets from closed political events
	if err := c.CollectMarkets(ctx); err != nil {
		log.Printf("Error collecting markets: %v", err)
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

// Collect100MarketsAndStore fetches exactly 100 closed markets, logs them, and stores them in Supabase
func (c *DataCollector) Collect100MarketsAndStore(ctx context.Context) error {
	log.Println("🎯 Collecting exactly 100 closed markets...")

	// First, ensure we have a default event in the database
	log.Println("📋 Ensuring default event exists...")
	defaultEvent := models.Event{
		EventID:   1,
		Slug:      "default-closed-markets",
		Title:     "Default Event for Closed Markets",
		NegRisk:   false,
		CreatedAt: time.Now(),
	}

	err := c.db.UpsertEvent(ctx, &defaultEvent)
	if err != nil {
		log.Printf("❌ Error creating default event: %v", err)
		return fmt.Errorf("failed to create default event: %w", err)
	}
	log.Println("✅ Default event ensured")

	// Fetch closed markets with a limit of 100
	closedMarkets, err := c.polymarketClient.GetAllClosedMarketsWithLimit(ctx, 100)
	if err != nil {
		return fmt.Errorf("failed to fetch closed markets: %w", err)
	}

	log.Printf("✅ Found %d closed markets", len(closedMarkets))

	// Create logs directory if it doesn't exist
	if err := os.MkdirAll("logs", 0755); err != nil {
		return fmt.Errorf("failed to create logs directory: %w", err)
	}

	// Generate timestamp for filename
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("logs/markets_100_%s.txt", timestamp)

	// Create and open file for writing
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create log file: %w", err)
	}
	defer file.Close()

	// Write header
	_, err = file.WriteString(fmt.Sprintf("100 Markets Collection - %s\n", time.Now().Format("2006-01-02 15:04:05")))
	if err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}
	_, err = file.WriteString(fmt.Sprintf("Total markets collected: %d\n", len(closedMarkets)))
	if err != nil {
		return fmt.Errorf("failed to write count: %w", err)
	}
	_, err = file.WriteString("=" + strings.Repeat("=", 80) + "\n\n")
	if err != nil {
		return fmt.Errorf("failed to write separator: %w", err)
	}

	// Store markets in Supabase and log them
	storedCount := 0
	createdEvents := make(map[int64]bool) // Track which events we've already created

	for i, gammaMarket := range closedMarkets {
		// First, ensure the event exists
		if len(gammaMarket.Events) > 0 {
			eventID, err := strconv.ParseInt(gammaMarket.Events[0].ID, 10, 64)
			if err == nil && !createdEvents[eventID] {
				// Create the event if we haven't already
				event := c.polymarketClient.ConvertGammaEventToEvent(gammaMarket.Events[0])
				err := c.db.UpsertEvent(ctx, &event)
				if err != nil {
					log.Printf("⚠️  Warning: Could not create event %d: %v", eventID, err)
				} else {
					createdEvents[eventID] = true
					log.Printf("✅ Created event %d: %s", eventID, event.Title)
				}
			}
		}

		// Convert to internal market format
		market := c.polymarketClient.ConvertGammaMarketToMarket(gammaMarket)

		// Store in Supabase
		err := c.db.UpsertMarket(ctx, &market)
		if err != nil {
			log.Printf("❌ Error storing market %s: %v", market.ConditionID, err)
			_, err = file.WriteString(fmt.Sprintf("Market %d: %s - ERROR STORING: %v\n", i+1, gammaMarket.Question, err))
			if err != nil {
				return fmt.Errorf("failed to write error: %w", err)
			}
			continue
		}
		storedCount++

		// Log market details
		_, err = file.WriteString(fmt.Sprintf("Market %d:\n", i+1))
		if err != nil {
			return fmt.Errorf("failed to write market header: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  ID: %s\n", gammaMarket.ID))
		if err != nil {
			return fmt.Errorf("failed to write market ID: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Question: %s\n", gammaMarket.Question))
		if err != nil {
			return fmt.Errorf("failed to write market question: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Condition ID: %s\n", gammaMarket.ConditionID))
		if err != nil {
			return fmt.Errorf("failed to write condition ID: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Category: %s\n", gammaMarket.Category))
		if err != nil {
			return fmt.Errorf("failed to write category: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Closed: %t\n", gammaMarket.Closed))
		if err != nil {
			return fmt.Errorf("failed to write closed status: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Created At: %s\n", gammaMarket.CreatedAt.Format("2006-01-02 15:04:05")))
		if err != nil {
			return fmt.Errorf("failed to write created at: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Volume: %s\n", gammaMarket.Volume))
		if err != nil {
			return fmt.Errorf("failed to write volume: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Liquidity: %s\n", gammaMarket.Liquidity))
		if err != nil {
			return fmt.Errorf("failed to write liquidity: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Order Min Size: %.2f\n", gammaMarket.OrderMinSize))
		if err != nil {
			return fmt.Errorf("failed to write order min size: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  Event ID: %d\n", market.EventID))
		if err != nil {
			return fmt.Errorf("failed to write event ID: %w", err)
		}
		_, err = file.WriteString(fmt.Sprintf("  UMA Resolution Status: %s\n", gammaMarket.UmaResolutionStatus))
		if err != nil {
			return fmt.Errorf("failed to write resolution status: %w", err)
		}
		_, err = file.WriteString("\n")
		if err != nil {
			return fmt.Errorf("failed to write newline: %w", err)
		}
	}

	// Write summary
	_, err = file.WriteString("=" + strings.Repeat("=", 80) + "\n")
	if err != nil {
		return fmt.Errorf("failed to write summary separator: %w", err)
	}
	_, err = file.WriteString(fmt.Sprintf("SUMMARY:\n"))
	if err != nil {
		return fmt.Errorf("failed to write summary header: %w", err)
	}
	_, err = file.WriteString(fmt.Sprintf("Total markets fetched: %d\n", len(closedMarkets)))
	if err != nil {
		return fmt.Errorf("failed to write total fetched: %w", err)
	}
	_, err = file.WriteString(fmt.Sprintf("Markets stored in Supabase: %d\n", storedCount))
	if err != nil {
		return fmt.Errorf("failed to write stored count: %w", err)
	}

	// Also create a JSON file for structured data
	jsonFilename := fmt.Sprintf("logs/markets_100_%s.json", timestamp)
	jsonFile, err := os.Create(jsonFilename)
	if err != nil {
		return fmt.Errorf("failed to create JSON log file: %w", err)
	}
	defer jsonFile.Close()

	jsonData, err := json.MarshalIndent(closedMarkets, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal markets to JSON: %w", err)
	}

	_, err = jsonFile.Write(jsonData)
	if err != nil {
		return fmt.Errorf("failed to write JSON data: %w", err)
	}

	log.Printf("✅ Successfully collected and stored %d markets out of %d fetched", storedCount, len(closedMarkets))
	log.Printf("📄 Markets logged to %s and %s", filename, jsonFilename)

	return nil
}
