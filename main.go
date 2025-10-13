package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gonephishing/config"
	"gonephishing/database"
	"gonephishing/services"
)

// new repo
func main() {
	var (
		mode = flag.String("mode", "poll", "Mode: 'once' for single collection, 'poll' for continuous polling")
		help = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		flag.Usage()
		return
	}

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

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Received shutdown signal, stopping...")
		cancel()
	}()

	log.Printf("Starting Polymarket data collector in %s mode", *mode)

	switch *mode {
	case "once":
		err = collector.RunFullCollection(ctx)
		if err != nil {
			log.Fatalf("Collection failed: %v", err)
		}
		log.Println("Collection completed successfully")

	case "poll":
		// Run initial collection
		log.Println("Running initial collection...")
		if err := collector.RunFullCollection(ctx); err != nil {
			log.Printf("Initial collection failed: %v", err)
		}

		// Start polling
		collector.StartPolling(ctx)

	default:
		log.Fatalf("Invalid mode: %s. Use 'once' or 'poll'", *mode)
	}

	log.Println("Application stopped")
}

// Example usage functions for demonstration
func demonstrateAPIUsage(collector *services.DataCollector) {
	ctx := context.Background()

	// Get top traders by ELO
	topTraders, err := collector.GetTopTraders(ctx, 10)
	if err != nil {
		log.Printf("Error getting top traders: %v", err)
		return
	}

	log.Println("Top 10 traders by ELO:")
	for i, trader := range topTraders {
		log.Printf("%d. Wallet: %s, ELO: %.2f, Win Rate: %.2f%%, Trades: %d",
			i+1, trader.ProxyWallet, trader.StakeElo, trader.WinRate*100, trader.TotalTrades)
	}

	// Get traders ranked by win rate
	winRateTraders, err := collector.GetTraderRanking(ctx, "winrate", 5)
	if err != nil {
		log.Printf("Error getting traders by win rate: %v", err)
		return
	}

	log.Println("\nTop 5 traders by win rate:")
	for i, trader := range winRateTraders {
		log.Printf("%d. Wallet: %s, Win Rate: %.2f%%, ELO: %.2f, Trades: %d",
			i+1, trader.ProxyWallet, trader.WinRate*100, trader.StakeElo, trader.TotalTrades)
	}
}
