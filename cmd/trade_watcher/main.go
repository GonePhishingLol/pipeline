package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocket message structures based on official Polymarket TypeScript client
type WebSocketMessage struct {
	Topic   string      `json:"topic"`
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type SubscriptionMessage struct {
	Action        string         `json:"action"`
	Subscriptions []Subscription `json:"subscriptions"`
}

type Subscription struct {
	Topic   string `json:"topic"`
	Type    string `json:"type"`
	Filters string `json:"filters,omitempty"`
}

// Trade data structure from Polymarket's activity/trades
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

type RealtimeWatcher struct {
	conn           *websocket.Conn
	threshold      float64
	logFile        *os.File
	reconnectDelay time.Duration
	wsURL          string
}

func NewRealtimeWatcher(threshold float64) *RealtimeWatcher {
	return &RealtimeWatcher{
		threshold:      threshold,
		reconnectDelay: 5 * time.Second,
		wsURL:          "wss://ws-live-data.polymarket.com", // Official Polymarket real-time data WebSocket
	}
}

func (rw *RealtimeWatcher) Connect() error {
	u, err := url.Parse(rw.wsURL)
	if err != nil {
		return fmt.Errorf("failed to parse WebSocket URL: %w", err)
	}

	log.Printf("🔌 Connecting to %s", u.String())

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("failed to connect to WebSocket: %w", err)
	}

	rw.conn = conn
	log.Println("✅ Connected to Polymarket Real-time Data WebSocket")

	// Subscribe to trades from activity topic
	subscription := SubscriptionMessage{
		Action: "subscribe",
		Subscriptions: []Subscription{
			{
				Topic: "activity",
				Type:  "trades",
				// No filters = all trades
			},
		},
	}

	err = rw.conn.WriteJSON(subscription)
	if err != nil {
		return fmt.Errorf("failed to subscribe to trades: %w", err)
	}

	log.Println("✅ Subscribed to real-time trades")
	return nil
}

func (rw *RealtimeWatcher) Start(ctx context.Context) error {
	// Create log file
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("logs/polymarket_realtime_%s.txt", timestamp)

	// Create logs directory if it doesn't exist
	if err := os.MkdirAll("logs", 0755); err != nil {
		return fmt.Errorf("failed to create logs directory: %w", err)
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create log file: %w", err)
	}
	rw.logFile = file

	// Write header
	_, err = rw.logFile.WriteString(fmt.Sprintf("Polymarket Real-time Trade Watcher - Started at %s\n", time.Now().Format("2006-01-02 15:04:05")))
	if err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}
	_, err = rw.logFile.WriteString(fmt.Sprintf("Threshold: $%.2f\n", rw.threshold))
	if err != nil {
		return fmt.Errorf("failed to write threshold: %w", err)
	}
	_, err = rw.logFile.WriteString("=" + fmt.Sprintf("%80s", "=") + "\n\n")
	if err != nil {
		return fmt.Errorf("failed to write separator: %w", err)
	}

	log.Printf("🚀 Starting real-time trade watcher with threshold $%.2f", rw.threshold)
	log.Printf("📝 Logging to: %s", filename)

	// Start listening for messages
	go rw.listenForMessages(ctx)

	// Keep alive with ping/pong
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("🛑 Real-time watcher stopped")
			return nil
		case <-ticker.C:
			// Send ping to keep connection alive
			err := rw.conn.WriteMessage(websocket.PingMessage, nil)
			if err != nil {
				log.Printf("❌ Ping failed: %v", err)
				rw.handleReconnect(ctx)
			}
		}
	}
}

func (rw *RealtimeWatcher) listenForMessages(ctx context.Context) {
	defer rw.Close()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			var msg WebSocketMessage
			err := rw.conn.ReadJSON(&msg)
			if err != nil {
				log.Printf("❌ WebSocket read error: %v", err)
				rw.handleReconnect(ctx)
				return
			}

			rw.handleMessage(ctx, &msg)
		}
	}
}

func (rw *RealtimeWatcher) handleMessage(ctx context.Context, msg *WebSocketMessage) {
	switch msg.Topic {
	case "activity":
		if msg.Type == "trades" {
			rw.handleTradeUpdate(ctx, msg)
		}
	case "comments":
		log.Printf("💬 Comment activity: %s", msg.Type)
	case "rfq":
		log.Printf("📋 RFQ activity: %s", msg.Type)
	case "crypto_prices":
		log.Printf("💰 Crypto price update: %s", msg.Type)
	case "clob_market":
		log.Printf("📊 CLOB market update: %s", msg.Type)
	case "clob_user":
		log.Printf("👤 CLOB user update: %s", msg.Type)
	default:
		log.Printf("❓ Unknown topic: %s, type: %s", msg.Topic, msg.Type)
	}
}

func (rw *RealtimeWatcher) handleTradeUpdate(ctx context.Context, msg *WebSocketMessage) {
	// Parse trade data from payload
	tradeData, ok := msg.Payload.(map[string]interface{})
	if !ok {
		log.Printf("❌ Invalid trade payload format")
		return
	}

	// Convert to Trade struct
	trade := Trade{
		Asset:           getString(tradeData, "asset"),
		Bio:             getString(tradeData, "bio"),
		ConditionID:     getString(tradeData, "conditionId"),
		EventSlug:       getString(tradeData, "eventSlug"),
		Icon:            getString(tradeData, "icon"),
		Name:            getString(tradeData, "name"),
		Outcome:         getString(tradeData, "outcome"),
		OutcomeIndex:    getInt(tradeData, "outcomeIndex"),
		Price:           getFloat64(tradeData, "price"),
		ProfileImage:    getString(tradeData, "profileImage"),
		ProxyWallet:     getString(tradeData, "proxyWallet"),
		Pseudonym:       getString(tradeData, "pseudonym"),
		Side:            getString(tradeData, "side"),
		Size:            getInt(tradeData, "size"),
		Slug:            getString(tradeData, "slug"),
		Timestamp:       getInt(tradeData, "timestamp"),
		Title:           getString(tradeData, "title"),
		TransactionHash: getString(tradeData, "transactionHash"),
	}

	// Calculate trade value (size * price)
	tradeValue := float64(trade.Size) * trade.Price

	// Log all trades (for debugging)
	log.Printf("📈 Trade: $%.2f | %s | %s | %s",
		tradeValue, trade.Side, trade.Title, trade.ProxyWallet)

	// Check if it's a large trade
	if tradeValue >= rw.threshold {
		log.Printf("🚨 LARGE TRADE: $%.2f | %s | %s | %s",
			tradeValue, trade.Side, trade.Title, trade.ProxyWallet)

		rw.logLargeTrade(trade, tradeValue)
	}
}

func (rw *RealtimeWatcher) logLargeTrade(trade Trade, tradeValue float64) {
	// Console output
	log.Printf("🚨🚨🚨 LARGE TRADE ALERT 🚨🚨🚨")
	log.Printf("💰 Value: $%.2f", tradeValue)
	log.Printf("📊 Market: %s", trade.Title)
	log.Printf("📈 Side: %s", trade.Side)
	log.Printf("👤 Wallet: %s", trade.ProxyWallet)
	log.Printf("🔗 Transaction: %s", trade.TransactionHash)
	log.Printf("⏰ Time: %s", time.Unix(int64(trade.Timestamp), 0).Format("2006-01-02 15:04:05"))

	// File output
	_, err := rw.logFile.WriteString(fmt.Sprintf("🚨 LARGE TRADE ALERT - %s\n", time.Now().Format("2006-01-02 15:04:05")))
	if err != nil {
		log.Printf("Error writing to file: %v", err)
	}

	_, err = rw.logFile.WriteString(fmt.Sprintf("💰 Value: $%.2f\n", tradeValue))
	if err != nil {
		log.Printf("Error writing value: %v", err)
	}

	_, err = rw.logFile.WriteString(fmt.Sprintf("📊 Market: %s\n", trade.Title))
	if err != nil {
		log.Printf("Error writing market: %v", err)
	}

	_, err = rw.logFile.WriteString(fmt.Sprintf("📈 Side: %s\n", trade.Side))
	if err != nil {
		log.Printf("Error writing side: %v", err)
	}

	_, err = rw.logFile.WriteString(fmt.Sprintf("📏 Size: %d\n", trade.Size))
	if err != nil {
		log.Printf("Error writing size: %v", err)
	}

	_, err = rw.logFile.WriteString(fmt.Sprintf("💵 Price: %.6f\n", trade.Price))
	if err != nil {
		log.Printf("Error writing price: %v", err)
	}

	_, err = rw.logFile.WriteString(fmt.Sprintf("👤 Wallet: %s\n", trade.ProxyWallet))
	if err != nil {
		log.Printf("Error writing wallet: %v", err)
	}

	_, err = rw.logFile.WriteString(fmt.Sprintf("🔗 Transaction: %s\n", trade.TransactionHash))
	if err != nil {
		log.Printf("Error writing transaction: %v", err)
	}

	_, err = rw.logFile.WriteString(fmt.Sprintf("⏰ Time: %s\n", time.Unix(int64(trade.Timestamp), 0).Format("2006-01-02 15:04:05")))
	if err != nil {
		log.Printf("Error writing time: %v", err)
	}

	_, err = rw.logFile.WriteString(fmt.Sprintf("🆔 Asset: %s\n", trade.Asset))
	if err != nil {
		log.Printf("Error writing asset: %v", err)
	}

	_, err = rw.logFile.WriteString(fmt.Sprintf("📝 Outcome: %s\n", trade.Outcome))
	if err != nil {
		log.Printf("Error writing outcome: %v", err)
	}

	_, err = rw.logFile.WriteString("\n")
	if err != nil {
		log.Printf("Error writing newline: %v", err)
	}

	// Flush the file
	rw.logFile.Sync()
}

func (rw *RealtimeWatcher) handleReconnect(ctx context.Context) {
	log.Println("🔄 Attempting to reconnect...")

	// Close existing connection
	rw.Close()

	// Wait before reconnecting
	time.Sleep(rw.reconnectDelay)

	// Try to reconnect
	err := rw.Connect()
	if err != nil {
		log.Printf("❌ Reconnection failed: %v", err)
		return
	}

	log.Println("✅ Reconnected successfully")

	// Restart listening
	go rw.listenForMessages(ctx)
}

func (rw *RealtimeWatcher) Close() {
	if rw.conn != nil {
		rw.conn.Close()
	}
	if rw.logFile != nil {
		rw.logFile.Close()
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
	// Configuration
	threshold := 5000.0 // $5,000 threshold

	log.Printf("🚀 Starting Polymarket Real-time Trade Watcher")
	log.Printf("💰 Threshold: $%.2f", threshold)
	log.Printf("🌐 Using official Polymarket real-time data client")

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

	// Create real-time watcher
	watcher := NewRealtimeWatcher(threshold)
	defer watcher.Close()

	// Connect to WebSocket
	err := watcher.Connect()
	if err != nil {
		log.Fatalf("❌ Failed to connect: %v", err)
	}

	// Start watching
	if err := watcher.Start(ctx); err != nil {
		log.Fatalf("❌ Real-time watcher failed: %v", err)
	}
}
