package services

import (
	"context"
	"log"
	"math"
	"time"

	"gonephishing/database"
	"gonephishing/models"
)

type RankingService struct {
	db *database.SupabaseClient
}

func NewRankingService(db *database.SupabaseClient) *RankingService {
	return &RankingService{db: db}
}

// CalculateWinRate calculates win rate for a trader based on their trades
func (r *RankingService) CalculateWinRate(ctx context.Context, wallet string) (float64, int, int, error) {
	// Get all trades for this wallet
	query := `
		SELECT t.condition_id, t.side, t.price, t.size, m.resolved, m.resolved_outcome
		FROM trades t
		JOIN markets m ON t.condition_id = m.condition_id
		WHERE t.proxy_wallet = $1 AND m.resolved = true
	`

	rows, err := r.db.GetPool().Query(ctx, query, wallet)
	if err != nil {
		return 0, 0, 0, err
	}
	defer rows.Close()

	var trades []struct {
		ConditionID     string
		Side            string
		Price           float64
		Size            float64
		Resolved        bool
		ResolvedOutcome string
	}

	for rows.Next() {
		var trade struct {
			ConditionID     string
			Side            string
			Price           float64
			Size            float64
			Resolved        bool
			ResolvedOutcome string
		}
		err := rows.Scan(&trade.ConditionID, &trade.Side, &trade.Price, &trade.Size, &trade.Resolved, &trade.ResolvedOutcome)
		if err != nil {
			return 0, 0, 0, err
		}
		trades = append(trades, trade)
	}

	totalTrades := len(trades)
	winTrades := 0

	for _, trade := range trades {
		if r.isWinningTrade(trade) {
			winTrades++
		}
	}

	winRate := 0.0
	if totalTrades > 0 {
		winRate = float64(winTrades) / float64(totalTrades)
	}

	return winRate, totalTrades, winTrades, nil
}

// isWinningTrade determines if a trade was winning
func (r *RankingService) isWinningTrade(trade struct {
	ConditionID     string
	Side            string
	Price           float64
	Size            float64
	Resolved        bool
	ResolvedOutcome string
}) bool {
	if !trade.Resolved {
		return false
	}

	// For binary markets (YES/NO)
	if trade.ResolvedOutcome == "YES" || trade.ResolvedOutcome == "NO" {
		if trade.Side == "BUY" {
			return trade.ResolvedOutcome == "YES"
		} else if trade.Side == "SELL" {
			return trade.ResolvedOutcome == "NO"
		}
	}

	// For multi-option markets, you'd need to implement logic based on the specific outcome
	// This is a simplified version
	return false
}

// CalculateStakeElo calculates an ELO-like score based on stake-weighted performance
func (r *RankingService) CalculateStakeElo(ctx context.Context, wallet string) (float64, error) {
	// Get trader's performance data
	winRate, totalTrades, _, err := r.CalculateWinRate(ctx, wallet)
	if err != nil {
		return 1000, err // Default ELO
	}

	if totalTrades == 0 {
		return 1000, nil // Default ELO for new traders
	}

	// Get total stake amount for this trader
	query := `
		SELECT COALESCE(SUM(price * size), 0) as total_stake
		FROM trades
		WHERE proxy_wallet = $1
	`

	var totalStake float64
	err = r.db.GetPool().QueryRow(ctx, query, wallet).Scan(&totalStake)
	if err != nil {
		return 1000, err
	}

	// Calculate ELO based on win rate and stake
	// This is a simplified ELO calculation
	baseElo := 1000.0
	winRateBonus := (winRate - 0.5) * 1000      // -500 to +500 based on win rate
	stakeBonus := math.Log10(totalStake+1) * 50 // Logarithmic stake bonus

	elo := baseElo + winRateBonus + stakeBonus

	// Ensure ELO is within reasonable bounds
	if elo < 100 {
		elo = 100
	}
	if elo > 2000 {
		elo = 2000
	}

	return elo, nil
}

// UpdateTraderStats updates trader statistics in the database
func (r *RankingService) UpdateTraderStats(ctx context.Context, wallet string) error {
	winRate, totalTrades, winTrades, err := r.CalculateWinRate(ctx, wallet)
	if err != nil {
		return err
	}

	elo, err := r.CalculateStakeElo(ctx, wallet)
	if err != nil {
		return err
	}

	stats := &models.TraderStats{
		ProxyWallet: wallet,
		TotalTrades: totalTrades,
		WinTrades:   winTrades,
		WinRate:     winRate,
		StakeElo:    elo,
		LastUpdated: time.Now(),
	}

	return r.db.UpsertTraderStats(ctx, stats)
}

// UpdateAllTraderStats updates statistics for all traders
func (r *RankingService) UpdateAllTraderStats(ctx context.Context) error {
	// Get all unique trader wallets
	query := `SELECT DISTINCT proxy_wallet FROM trades`
	rows, err := r.db.GetPool().Query(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()

	var wallets []string
	for rows.Next() {
		var wallet string
		err := rows.Scan(&wallet)
		if err != nil {
			return err
		}
		wallets = append(wallets, wallet)
	}

	// Update stats for each trader
	for _, wallet := range wallets {
		err := r.UpdateTraderStats(ctx, wallet)
		if err != nil {
			log.Printf("Error updating stats for wallet %s: %v", wallet, err)
			continue
		}
	}

	return nil
}

// GetTopTraders returns the top traders by ELO score
func (r *RankingService) GetTopTraders(ctx context.Context, limit int) ([]models.TraderStats, error) {
	query := `
		SELECT proxy_wallet, total_trades, win_trades, win_rate, stake_elo, last_updated
		FROM trader_stats
		WHERE total_trades >= 5  -- Minimum trades for ranking
		ORDER BY stake_elo DESC
		LIMIT $1
	`

	rows, err := r.db.GetPool().Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var traders []models.TraderStats
	for rows.Next() {
		var trader models.TraderStats
		err := rows.Scan(&trader.ProxyWallet, &trader.TotalTrades, &trader.WinTrades,
			&trader.WinRate, &trader.StakeElo, &trader.LastUpdated)
		if err != nil {
			return nil, err
		}
		traders = append(traders, trader)
	}

	return traders, nil
}

// ApplyWhaleThreshold reduces the impact of large bets in ELO calculation
func (r *RankingService) ApplyWhaleThreshold(ctx context.Context, wallet string, maxBetSize float64) (float64, error) {
	// Get trader's trades with size information
	query := `
		SELECT t.condition_id, t.side, t.price, t.size, m.resolved, m.resolved_outcome
		FROM trades t
		JOIN markets m ON t.condition_id = m.condition_id
		WHERE t.proxy_wallet = $1 AND m.resolved = true
	`

	rows, err := r.db.GetPool().Query(ctx, query, wallet)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	var weightedWins, weightedTotal float64

	for rows.Next() {
		var trade struct {
			ConditionID     string
			Side            string
			Price           float64
			Size            float64
			Resolved        bool
			ResolvedOutcome string
		}
		err := rows.Scan(&trade.ConditionID, &trade.Side, &trade.Price, &trade.Size, &trade.Resolved, &trade.ResolvedOutcome)
		if err != nil {
			return 0, err
		}

		// Apply whale threshold - cap the bet size
		effectiveSize := trade.Size
		if effectiveSize > maxBetSize {
			effectiveSize = maxBetSize
		}

		weightedTotal += effectiveSize

		if r.isWinningTrade(trade) {
			weightedWins += effectiveSize
		}
	}

	if weightedTotal == 0 {
		return 0.5, nil // Default win rate
	}

	return weightedWins / weightedTotal, nil
}

// GetTraderRanking returns traders ranked by various criteria
func (r *RankingService) GetTraderRanking(ctx context.Context, sortBy string, limit int) ([]models.TraderStats, error) {
	var query string
	switch sortBy {
	case "elo":
		query = `SELECT proxy_wallet, total_trades, win_trades, win_rate, stake_elo, last_updated FROM trader_stats ORDER BY stake_elo DESC LIMIT $1`
	case "winrate":
		query = `SELECT proxy_wallet, total_trades, win_trades, win_rate, stake_elo, last_updated FROM trader_stats WHERE total_trades >= 5 ORDER BY win_rate DESC LIMIT $1`
	case "volume":
		query = `
			SELECT ts.proxy_wallet, ts.total_trades, ts.win_trades, ts.win_rate, ts.stake_elo, ts.last_updated
			FROM trader_stats ts
			JOIN (
				SELECT proxy_wallet, SUM(price * size) as total_volume
				FROM trades
				GROUP BY proxy_wallet
			) v ON ts.proxy_wallet = v.proxy_wallet
			ORDER BY v.total_volume DESC
			LIMIT $1
		`
	default:
		query = `SELECT proxy_wallet, total_trades, win_trades, win_rate, stake_elo, last_updated FROM trader_stats ORDER BY stake_elo DESC LIMIT $1`
	}

	rows, err := r.db.GetPool().Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var traders []models.TraderStats
	for rows.Next() {
		var trader models.TraderStats
		err := rows.Scan(&trader.ProxyWallet, &trader.TotalTrades, &trader.WinTrades,
			&trader.WinRate, &trader.StakeElo, &trader.LastUpdated)
		if err != nil {
			return nil, err
		}
		traders = append(traders, trader)
	}

	return traders, nil
}
