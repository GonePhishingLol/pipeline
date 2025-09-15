package main

import (
	"context"
	"fmt"
	"log"

	"gonephishing/config"
	"gonephishing/database"
	"gonephishing/services"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database connection
	db, err := database.NewSupabaseClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize data collector
	collector := services.NewDataCollector(cfg, db)

	ctx := context.Background()

	fmt.Println("=== Polymarket Data Collection Demo ===")

	// 1. Collect events
	fmt.Println("\n1. Collecting events...")
	if err := collector.CollectEvents(ctx); err != nil {
		log.Printf("Error collecting events: %v", err)
	} else {
		fmt.Println("✓ Events collected successfully")
	}

	// 2. Collect markets
	fmt.Println("\n2. Collecting markets...")
	if err := collector.CollectMarkets(ctx); err != nil {
		log.Printf("Error collecting markets: %v", err)
	} else {
		fmt.Println("✓ Markets collected successfully")
	}

	// 3. Collect trades for closed markets
	fmt.Println("\n3. Collecting trades for closed markets...")
	if err := collector.CollectTradesForClosedMarkets(ctx); err != nil {
		log.Printf("Error collecting trades: %v", err)
	} else {
		fmt.Println("✓ Trades collected successfully")
	}

	// 4. Update market resolutions
	fmt.Println("\n4. Updating market resolutions...")
	if err := collector.UpdateMarketResolutions(ctx); err != nil {
		log.Printf("Error updating resolutions: %v", err)
	} else {
		fmt.Println("✓ Market resolutions updated")
	}

	// 5. Update trader statistics
	fmt.Println("\n5. Updating trader statistics...")
	if err := collector.UpdateTraderStats(ctx); err != nil {
		log.Printf("Error updating trader stats: %v", err)
	} else {
		fmt.Println("✓ Trader statistics updated")
	}

	// 6. Display top traders
	fmt.Println("\n6. Top 10 traders by ELO:")
	topTraders, err := collector.GetTopTraders(ctx, 10)
	if err != nil {
		log.Printf("Error getting top traders: %v", err)
	} else {
		for i, trader := range topTraders {
			fmt.Printf("%d. Wallet: %s\n", i+1, trader.ProxyWallet)
			fmt.Printf("   ELO: %.2f | Win Rate: %.2f%% | Trades: %d\n",
				trader.StakeElo, trader.WinRate*100, trader.TotalTrades)
		}
	}

	// 7. Display traders by win rate
	fmt.Println("\n7. Top 5 traders by win rate:")
	winRateTraders, err := collector.GetTraderRanking(ctx, "winrate", 5)
	if err != nil {
		log.Printf("Error getting traders by win rate: %v", err)
	} else {
		for i, trader := range winRateTraders {
			fmt.Printf("%d. Wallet: %s\n", i+1, trader.ProxyWallet)
			fmt.Printf("   Win Rate: %.2f%% | ELO: %.2f | Trades: %d\n",
				trader.WinRate*100, trader.StakeElo, trader.TotalTrades)
		}
	}

	fmt.Println("\n=== Demo completed ===")
}
