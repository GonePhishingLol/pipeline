package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"gonephishing/config"
	"gonephishing/database"
	"gonephishing/models"

	polymarketdataclient "github.com/Matthew17-21/go-polymarket-real-time-data-client"
)

// Trade data structure based on Polymarket API
type Trade struct {
	Asset           string  `json:"asset"`
	Bio             string  `json:"bio"`
	ConditionID     string  `json:"conditionId"`
	EventSlug       string  `json:"eventSlug"`
	Icon            string  `json:"icon"`
	Name            string  `json:"name"`
	Outcome         string  `json:"outcome"`
	OutcomeIndex    int     `json:"outcomeIndex"`
	Price           float64 `json:"price"`
	ProfileImage    string  `json:"profileImage"`
	ProxyWallet     string  `json:"proxyWallet"`
	Pseudonym       string  `json:"pseudonym"`
	Side            string  `json:"side"`
	Size            int     `json:"size"`
	Slug            string  `json:"slug"`
	Timestamp       int     `json:"timestamp"`
	Title           string  `json:"title"`
	TransactionHash string  `json:"transactionHash"`
}

type TradeWatcher struct {
	client    polymarketdataclient.Client
	threshold float64
	logFile   *os.File
	db        *database.SupabaseClient
}

func NewTradeWatcher(threshold float64, db *database.SupabaseClient) *TradeWatcher {
	return &TradeWatcher{
		threshold: threshold,
		db:        db,
	}
}

func (tw *TradeWatcher) Start(ctx context.Context) error {
	// Create log file
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("logs/trades_%s.txt", timestamp)

	// Create logs directory if it doesn't exist
	if err := os.MkdirAll("logs", 0755); err != nil {
		return fmt.Errorf("failed to create logs directory: %w", err)
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create log file: %w", err)
	}
	tw.logFile = file

	// Write header
	_, err = tw.logFile.WriteString(fmt.Sprintf("Polymarket Trade Watcher - Started at %s\n", time.Now().Format("2006-01-02 15:04:05")))
	if err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}
	_, err = tw.logFile.WriteString(fmt.Sprintf("Threshold: $%.2f\n", tw.threshold))
	if err != nil {
		return fmt.Errorf("failed to write threshold: %w", err)
	}
	_, err = tw.logFile.WriteString("=" + fmt.Sprintf("%80s", "=") + "\n\n")
	if err != nil {
		return fmt.Errorf("failed to write separator: %w", err)
	}

	log.Println(strings.Repeat("=", 80))
	log.Printf("Starting Polymarket Trade Watcher")
	log.Printf("Threshold: $%.2f", tw.threshold)
	log.Printf("Logging to: %s", filename)
	log.Println(strings.Repeat("=", 80))

	// Create client with callbacks
	tw.client = polymarketdataclient.New(
		polymarketdataclient.WithLogger(polymarketdataclient.NewLogger()),
		polymarketdataclient.WithOnConnect(func() {
			log.Println("✅ Connected to Polymarket WebSocket!")
		}),
		polymarketdataclient.WithOnNewMessage(func(message []byte) {
			tw.handleMessage(message)
		}),
	)

	// Connect to the server
	if err := tw.client.Connect(); err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	// Subscribe to trades only
	subscriptions := []polymarketdataclient.Subscription{
		{
			Topic: polymarketdataclient.TopicActivity,
			Type:  polymarketdataclient.MessageTypeTrades,
		},
	}

	if err := tw.client.Subscribe(subscriptions); err != nil {
		return fmt.Errorf("failed to subscribe: %w", err)
	}

	log.Println("✅ Subscribed to trades")

	// Keep the connection alive
	select {
	case <-ctx.Done():
		log.Println("🛑 Trade watcher stopped")
		return nil
	}
}

func (tw *TradeWatcher) handleMessage(message []byte) {
	// Parse the message to extract trade data
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("❌ Failed to parse message: %v", err)
		return
	}

	// Check if this is a trade message
	topic, ok := msg["topic"].(string)
	if !ok || topic != "activity" {
		return
	}

	msgType, ok := msg["type"].(string)
	if !ok || msgType != "trades" {
		return
	}

	// Extract payload
	payload, ok := msg["payload"].(map[string]interface{})
	if !ok {
		log.Printf("❌ Invalid payload format")
		return
	}

	// Convert to Trade struct
	trade := Trade{
		Asset:           getString(payload, "asset"),
		Bio:             getString(payload, "bio"),
		ConditionID:     getString(payload, "conditionId"),
		EventSlug:       getString(payload, "eventSlug"),
		Icon:            getString(payload, "icon"),
		Name:            getString(payload, "name"),
		Outcome:         getString(payload, "outcome"),
		OutcomeIndex:    getInt(payload, "outcomeIndex"),
		Price:           getFloat64(payload, "price"),
		ProfileImage:    getString(payload, "profileImage"),
		ProxyWallet:     getString(payload, "proxyWallet"),
		Pseudonym:       getString(payload, "pseudonym"),
		Side:            getString(payload, "side"),
		Size:            getInt(payload, "size"),
		Slug:            getString(payload, "slug"),
		Timestamp:       getInt(payload, "timestamp"),
		Title:           getString(payload, "title"),
		TransactionHash: getString(payload, "transactionHash"),
	}

	// Calculate trade value (size * price)
	tradeValue := float64(trade.Size) * trade.Price

	// Only log and alert on trades above threshold
	if tradeValue >= tw.threshold {
		tw.logLargeTrade(trade, tradeValue)

		// Post to Supabase if database is available
		if tw.db != nil {
			tw.postToSupabase(trade, tradeValue)
		}
	}
}

func (tw *TradeWatcher) postToSupabase(trade Trade, tradeValue float64) {
	// Convert to LiveTrade model
	liveTrade := models.LiveTrade{
		TransactionHash: trade.TransactionHash,
		ConditionID:     trade.ConditionID,
		ProxyWallet:     trade.ProxyWallet,
		Side:            trade.Side,
		Price:           trade.Price,
		Size:            float64(trade.Size),
		Timestamp:       time.Unix(int64(trade.Timestamp), 0),

		// Market context
		EventSlug:    trade.EventSlug,
		MarketSlug:   trade.Slug,
		Title:        trade.Title,
		Outcome:      trade.Outcome,
		OutcomeIndex: trade.OutcomeIndex,

		// User info
		UserName:      trade.Name,
		UserPseudonym: trade.Pseudonym,
		ProfileImage:  trade.ProfileImage,

		// Calculated fields
		TradeValue:       tradeValue,
		CaptureThreshold: tw.threshold,

		// Metadata
		CreatedAt: time.Now(),
		Source:    "websocket",
	}

	// Store in Supabase
	ctx := context.Background()
	err := tw.db.UpsertLiveTrade(ctx, &liveTrade)
	if err != nil {
		log.Printf("❌ Error posting to Supabase: %v", err)
	} else {
		log.Printf("✅ Posted to Supabase: %s %s $%.2f", trade.ProxyWallet, trade.Side, tradeValue)
	}
}

func (tw *TradeWatcher) logLargeTrade(trade Trade, tradeValue float64) {
	// Create beautiful console output
	timestamp := time.Unix(int64(trade.Timestamp), 0).Format("2006-01-02 15:04:05")

	// Beautiful console output with borders
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Printf(" Whale Alert - $%.2f \n", tradeValue)
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("Market:     %s\n", trade.Title)
	fmt.Printf("Side:       %s\n", trade.Side)
	fmt.Printf("Value:      $%.2f\n", tradeValue)
	fmt.Printf("Size:       %d\n", trade.Size)
	fmt.Printf("Price:      %.6f\n", trade.Price)
	fmt.Printf("Wallet:     %s\n", trade.ProxyWallet)
	fmt.Printf("Transaction: %s\n", trade.TransactionHash)
	fmt.Printf("Time:       %s\n", timestamp)
	if trade.Pseudonym != "" {
		fmt.Printf("Pseudonym:  %s\n", trade.Pseudonym)
	}
	fmt.Println(strings.Repeat("=", 80) + "\n")

	// Create structured data for JSON logging
	tradeData := map[string]interface{}{
		"timestamp":       time.Now().Format("2006-01-02T15:04:05Z07:00"),
		"trade_timestamp": timestamp,
		"value":           tradeValue,
		"market": map[string]interface{}{
			"title":        trade.Title,
			"slug":         trade.Slug,
			"event_slug":   trade.EventSlug,
			"condition_id": trade.ConditionID,
		},
		"trade": map[string]interface{}{
			"side":          trade.Side,
			"size":          trade.Size,
			"price":         trade.Price,
			"outcome":       trade.Outcome,
			"outcome_index": trade.OutcomeIndex,
		},
		"trader": map[string]interface{}{
			"wallet":    trade.ProxyWallet,
			"pseudonym": trade.Pseudonym,
			"name":      trade.Name,
			"bio":       trade.Bio,
		},
		"transaction": map[string]interface{}{
			"hash": trade.TransactionHash,
		},
		"asset": map[string]interface{}{
			"id":   trade.Asset,
			"icon": trade.Icon,
		},
	}

	// Pretty print JSON to file
	jsonData, err := json.MarshalIndent(tradeData, "", "  ")
	if err != nil {
		log.Printf("❌ Error marshaling trade data: %v", err)
		return
	}

	// Write to file
	_, err = tw.logFile.WriteString(string(jsonData) + "\n,\n")
	if err != nil {
		log.Printf("❌ Error writing to file: %v", err)
	}

	// Flush the file
	tw.logFile.Sync()
}

func (tw *TradeWatcher) Close() {
	if tw.client != nil {
		tw.client.Disconnect()
	}
	if tw.logFile != nil {
		tw.logFile.Close()
	}
}

// Helper functions for type conversion
func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key].(string); ok {
		return val
	}
	return ""
}

func getFloat64(data map[string]interface{}, key string) float64 {
	if val, ok := data[key].(float64); ok {
		return val
	}
	return 0
}

func getInt(data map[string]interface{}, key string) int {
	if val, ok := data[key].(float64); ok {
		return int(val)
	}
	return 0
}

func main() {
	// Configuration - $1500 threshold for Supabase posting
	threshold := 150.0

	fmt.Println(strings.Repeat("=", 80))
	log.Printf("Starting Polymarket Trade Watcher (Official Go Client)")
	log.Printf("Threshold: $%.2f", threshold)
	fmt.Println(strings.Repeat("=", 80))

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

	// Set up signal handling for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("🛑 Received shutdown signal, stopping...")
		cancel()
	}()

	// Create trade watcher with database
	watcher := NewTradeWatcher(threshold, db)
	defer watcher.Close()

	// Start watching
	if err := watcher.Start(ctx); err != nil {
		log.Fatalf("❌ Trade watcher failed: %v", err)
	}
}
