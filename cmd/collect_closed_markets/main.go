package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gonephishing/config"
	"gonephishing/database"
	"gonephishing/services"
)

func main() {
	log.Println("🚀 Starting Closed Markets and Trades Collection")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("❌ Failed to load configuration: %v", err)
	}

	// Initialize database connection
	db, err := database.NewSupabaseClient(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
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
		log.Println("🛑 Received shutdown signal, stopping...")
		cancel()
	}()

	// Run the closed markets and trades collection
	log.Println("📊 Starting collection of closed markets and their trades...")
	if err := collector.CollectClosedMarketsAndTrades(ctx); err != nil {
		log.Fatalf("❌ Collection failed: %v", err)
	}

	log.Println("✅ Collection completed successfully!")
}
