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
	log.Println("🎯 Starting Live Trade Watcher")
	log.Println("📊 Threshold: $1,500")
	log.Println("🔗 WebSocket: wss://ws-live-data.polymarket.com")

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

	// Initialize real-time collector
	realtimeCollector := services.NewRealtimeCollector(cfg, db)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("🛑 Shutting down live trade watcher...")
		cancel()
	}()

	// Start the real-time collector
	log.Println("🚀 Starting real-time trade monitoring...")
	err = realtimeCollector.Start(ctx)
	if err != nil {
		log.Fatalf("❌ Failed to start real-time collector: %v", err)
	}

	log.Println("✅ Live trade watcher stopped")
}
