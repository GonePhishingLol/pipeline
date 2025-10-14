package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"gonephishing/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SupabaseClient struct {
	pool *pgxpool.Pool
}

func NewSupabaseClient(config *models.Config) (*SupabaseClient, error) {
	// Try DATABASE_URL first, then fall back to individual components
	var connStr string

	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		connStr = databaseURL
		fmt.Printf("Using DATABASE_URL from environment\n")
	} else {
		// Build connection string from individual components
		connStr = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=require",
			config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)
		fmt.Printf("Using individual config components\n")
	}

	// Debug: print connection string (mask password)
	debugConnStr := connStr
	if idx := strings.Index(debugConnStr, "://"); idx != -1 {
		if atIdx := strings.Index(debugConnStr[idx+3:], "@"); atIdx != -1 {
			userPass := debugConnStr[idx+3 : idx+3+atIdx]
			if colonIdx := strings.Index(userPass, ":"); colonIdx != -1 {
				debugConnStr = debugConnStr[:idx+3+colonIdx+1] + "***" + debugConnStr[idx+3+atIdx:]
			}
		}
	}
	fmt.Printf("Database connection string: %s\n", debugConnStr)

	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	return &SupabaseClient{pool: pool}, nil
}

func (s *SupabaseClient) Close() {
	s.pool.Close()
}

func (s *SupabaseClient) GetPool() *pgxpool.Pool {
	return s.pool
}

// Event operations
func (s *SupabaseClient) UpsertEvent(ctx context.Context, event *models.Event) error {
	query := `
		INSERT INTO events (event_id, slug, title, neg_risk, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (event_id) DO UPDATE SET
			slug = EXCLUDED.slug,
			title = EXCLUDED.title,
			neg_risk = EXCLUDED.neg_risk
	`
	_, err := s.pool.Exec(ctx, query, event.EventID, event.Slug, event.Title, event.NegRisk, event.CreatedAt)
	return err
}

func (s *SupabaseClient) GetEvents(ctx context.Context) ([]models.Event, error) {
	query := `SELECT event_id, slug, title, neg_risk, created_at FROM events ORDER BY created_at DESC`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var event models.Event
		err := rows.Scan(&event.EventID, &event.Slug, &event.Title, &event.NegRisk, &event.CreatedAt)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

// Market operations
func (s *SupabaseClient) UpsertMarket(ctx context.Context, market *models.Market) error {
	query := `
		INSERT INTO markets (condition_id, event_id, slug, title, closed, resolved, resolved_outcome, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (condition_id) DO UPDATE SET
			event_id = EXCLUDED.event_id,
			slug = EXCLUDED.slug,
			title = EXCLUDED.title,
			closed = EXCLUDED.closed,
			resolved = EXCLUDED.resolved,
			resolved_outcome = EXCLUDED.resolved_outcome
	`
	_, err := s.pool.Exec(ctx, query, market.ConditionID, market.EventID, market.Slug, market.Title,
		market.Closed, market.Resolved, market.ResolvedOutcome, market.CreatedAt)
	return err
}

func (s *SupabaseClient) GetMarkets(ctx context.Context) ([]models.Market, error) {
	query := `SELECT condition_id, event_id, slug, title, closed, resolved, resolved_outcome, created_at FROM markets ORDER BY created_at DESC`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var markets []models.Market
	for rows.Next() {
		var market models.Market
		err := rows.Scan(&market.ConditionID, &market.EventID, &market.Slug, &market.Title,
			&market.Closed, &market.Resolved, &market.ResolvedOutcome, &market.CreatedAt)
		if err != nil {
			return nil, err
		}
		markets = append(markets, market)
	}
	return markets, nil
}

func (s *SupabaseClient) GetClosedMarkets(ctx context.Context) ([]models.Market, error) {
	query := `SELECT condition_id, event_id, slug, title, closed, resolved, resolved_outcome, created_at FROM markets WHERE closed = true ORDER BY created_at DESC`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var markets []models.Market
	for rows.Next() {
		var market models.Market
		err := rows.Scan(&market.ConditionID, &market.EventID, &market.Slug, &market.Title,
			&market.Closed, &market.Resolved, &market.ResolvedOutcome, &market.CreatedAt)
		if err != nil {
			return nil, err
		}
		markets = append(markets, market)
	}
	return markets, nil
}

// Trade operations
func (s *SupabaseClient) UpsertTrade(ctx context.Context, trade *models.Trade) error {
	query := `
		INSERT INTO trades (transaction_hash, condition_id, proxy_wallet, side, price, size, ts)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (transaction_hash, condition_id, proxy_wallet, ts) DO NOTHING
	`
	_, err := s.pool.Exec(ctx, query, trade.TransactionHash, trade.ConditionID, trade.ProxyWallet,
		trade.Side, trade.Price, trade.Size, trade.Timestamp)
	return err
}

func (s *SupabaseClient) UpsertTradesBatch(ctx context.Context, trades []models.Trade) error {
	if len(trades) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	query := `
		INSERT INTO trades (transaction_hash, condition_id, proxy_wallet, side, price, size, ts)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (transaction_hash, condition_id, proxy_wallet, ts) DO NOTHING
	`

	for _, trade := range trades {
		batch.Queue(query, trade.TransactionHash, trade.ConditionID, trade.ProxyWallet,
			trade.Side, trade.Price, trade.Size, trade.Timestamp)
	}

	results := s.pool.SendBatch(ctx, batch)
	defer results.Close()

	successCount := 0
	for i := 0; i < len(trades); i++ {
		_, err := results.Exec()
		if err != nil {
			log.Printf("Error inserting trade %d: %v", i, err)
		} else {
			successCount++
		}
	}

	log.Printf("Successfully inserted %d out of %d trades", successCount, len(trades))
	return results.Close()
}

func (s *SupabaseClient) GetTradesByCondition(ctx context.Context, conditionID string) ([]models.Trade, error) {
	query := `SELECT id, transaction_hash, condition_id, proxy_wallet, side, price, size, ts FROM trades WHERE condition_id = $1 ORDER BY ts DESC`
	rows, err := s.pool.Query(ctx, query, conditionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trades []models.Trade
	for rows.Next() {
		var trade models.Trade
		err := rows.Scan(&trade.ID, &trade.TransactionHash, &trade.ConditionID, &trade.ProxyWallet,
			&trade.Side, &trade.Price, &trade.Size, &trade.Timestamp)
		if err != nil {
			return nil, err
		}
		trades = append(trades, trade)
	}
	return trades, nil
}

// LiveTrade operations
func (s *SupabaseClient) UpsertLiveTrade(ctx context.Context, liveTrade *models.LiveTrade) error {
	query := `
		INSERT INTO live_trades (
			transaction_hash, condition_id, proxy_wallet, side, price, size, timestamp,
			event_slug, market_slug, title, outcome, outcome_index,
			user_name, user_pseudonym, profile_image,
			trade_value, capture_threshold, created_at, source
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
		ON CONFLICT (transaction_hash) DO UPDATE SET
			condition_id = EXCLUDED.condition_id,
			proxy_wallet = EXCLUDED.proxy_wallet,
			side = EXCLUDED.side,
			price = EXCLUDED.price,
			size = EXCLUDED.size,
			timestamp = EXCLUDED.timestamp,
			event_slug = EXCLUDED.event_slug,
			market_slug = EXCLUDED.market_slug,
			title = EXCLUDED.title,
			outcome = EXCLUDED.outcome,
			outcome_index = EXCLUDED.outcome_index,
			user_name = EXCLUDED.user_name,
			user_pseudonym = EXCLUDED.user_pseudonym,
			profile_image = EXCLUDED.profile_image,
			trade_value = EXCLUDED.trade_value,
			capture_threshold = EXCLUDED.capture_threshold,
			source = EXCLUDED.source
		RETURNING id`

	err := s.pool.QueryRow(ctx, query,
		liveTrade.TransactionHash, liveTrade.ConditionID, liveTrade.ProxyWallet,
		liveTrade.Side, liveTrade.Price, liveTrade.Size, liveTrade.Timestamp,
		liveTrade.EventSlug, liveTrade.MarketSlug, liveTrade.Title,
		liveTrade.Outcome, liveTrade.OutcomeIndex,
		liveTrade.UserName, liveTrade.UserPseudonym, liveTrade.ProfileImage,
		liveTrade.TradeValue, liveTrade.CaptureThreshold, liveTrade.CreatedAt, liveTrade.Source,
	).Scan(&liveTrade.ID)

	return err
}

func (s *SupabaseClient) GetLiveTrades(ctx context.Context, limit int) ([]models.LiveTrade, error) {
	query := `
		SELECT id, transaction_hash, condition_id, proxy_wallet, side, price, size, timestamp,
		       event_slug, market_slug, title, outcome, outcome_index,
		       user_name, user_pseudonym, profile_image,
		       trade_value, capture_threshold, created_at, source
		FROM live_trades 
		ORDER BY timestamp DESC 
		LIMIT $1`

	rows, err := s.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var liveTrades []models.LiveTrade
	for rows.Next() {
		var liveTrade models.LiveTrade
		err := rows.Scan(
			&liveTrade.ID, &liveTrade.TransactionHash, &liveTrade.ConditionID,
			&liveTrade.ProxyWallet, &liveTrade.Side, &liveTrade.Price, &liveTrade.Size,
			&liveTrade.Timestamp, &liveTrade.EventSlug, &liveTrade.MarketSlug,
			&liveTrade.Title, &liveTrade.Outcome, &liveTrade.OutcomeIndex,
			&liveTrade.UserName, &liveTrade.UserPseudonym, &liveTrade.ProfileImage,
			&liveTrade.TradeValue, &liveTrade.CaptureThreshold, &liveTrade.CreatedAt, &liveTrade.Source,
		)
		if err != nil {
			return nil, err
		}
		liveTrades = append(liveTrades, liveTrade)
	}

	return liveTrades, rows.Err()
}

// Trader stats operations
func (s *SupabaseClient) UpsertTraderStats(ctx context.Context, stats *models.TraderStats) error {
	query := `
		INSERT INTO trader_stats (proxy_wallet, total_trades, win_trades, win_rate, stake_elo, last_updated)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (proxy_wallet) DO UPDATE SET
			total_trades = EXCLUDED.total_trades,
			win_trades = EXCLUDED.win_trades,
			win_rate = EXCLUDED.win_rate,
			stake_elo = EXCLUDED.stake_elo,
			last_updated = EXCLUDED.last_updated
	`
	_, err := s.pool.Exec(ctx, query, stats.ProxyWallet, stats.TotalTrades, stats.WinTrades,
		stats.WinRate, stats.StakeElo, stats.LastUpdated)
	return err
}

func (s *SupabaseClient) GetTraderStats(ctx context.Context) ([]models.TraderStats, error) {
	query := `SELECT proxy_wallet, total_trades, win_trades, win_rate, stake_elo, last_updated FROM trader_stats ORDER BY stake_elo DESC`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.TraderStats
	for rows.Next() {
		var stat models.TraderStats
		err := rows.Scan(&stat.ProxyWallet, &stat.TotalTrades, &stat.WinTrades,
			&stat.WinRate, &stat.StakeElo, &stat.LastUpdated)
		if err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}
	return stats, nil
}

// Update market resolution
func (s *SupabaseClient) UpdateMarketResolution(ctx context.Context, conditionID, outcome string) error {
	query := `UPDATE markets SET resolved = true, resolved_outcome = $1 WHERE condition_id = $2`
	_, err := s.pool.Exec(ctx, query, outcome, conditionID)
	return err
}
