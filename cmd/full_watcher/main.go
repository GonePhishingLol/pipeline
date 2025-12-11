package main

import (
	"context"
	"encoding/json"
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
	Topic        string      `json:"topic"`
	Type         string      `json:"type"`
	Timestamp    int64       `json:"timestamp"`
	ConnectionID string      `json:"connection_id"`
	Payload      interface{} `json:"payload"`
}

type SubscriptionMessage struct {
	Action        string         `json:"action"`
	Subscriptions []Subscription `json:"subscriptions"`
}

type Subscription struct {
	Topic   string    `json:"topic"`
	Type    string    `json:"type"`
	Filters string    `json:"filters,omitempty"`
	Auth    *ClobAuth `json:"clob_auth,omitempty"`
}

type ClobAuth struct {
	Key        string `json:"key"`
	Secret     string `json:"secret"`
	Passphrase string `json:"passphrase"`
}

// Price change message structure (new CLOB format)
type PriceChangeMessage struct {
	Market       string        `json:"market"`
	PriceChanges []PriceChange `json:"price_changes"`
	Timestamp    string        `json:"timestamp"`
	EventType    string        `json:"event_type"`
}

type PriceChange struct {
	AssetID string `json:"asset_id"`
	Price   string `json:"price"`
	Size    string `json:"size"`
	Side    string `json:"side"`
	Hash    string `json:"hash"`
	BestBid string `json:"best_bid"`
	BestAsk string `json:"best_ask"`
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

type FullWatcher struct {
	conn           *websocket.Conn
	threshold      float64
	logFile        *os.File
	reconnectDelay time.Duration
	wsURL          string
}

func NewFullWatcher(threshold float64) *FullWatcher {
	return &FullWatcher{
		threshold:      threshold,
		reconnectDelay: 5 * time.Second,
		wsURL:          "wss://ws-live-data.polymarket.com", // Official Polymarket real-time data WebSocket
	}
}

func (fw *FullWatcher) Connect() error {
	u, err := url.Parse(fw.wsURL)
	if err != nil {
		return fmt.Errorf("failed to parse WebSocket URL: %w", err)
	}

	log.Printf("🔌 Connecting to %s", u.String())

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("failed to connect to WebSocket: %w", err)
	}

	fw.conn = conn
	log.Println(" Connected to Polymarket Real-time Data WebSocket")

	// Subscribe to all topics as shown in the official example
	subscription := SubscriptionMessage{
		Action: "subscribe",
		Subscriptions: []Subscription{
			// Comments
			{
				Topic: "comments",
				Type:  "*", // All comment types
			},
			// Activity (trades, orders_matched)
			{
				Topic: "activity",
				Type:  "*", // All activity types
			},
			// RFQ (Request for Quote)
			{
				Topic: "rfq",
				Type:  "*", // All RFQ types
			},
			// Crypto prices
			{
				Topic:   "crypto_prices",
				Type:    "*",
				Filters: "", // All crypto prices
			},
			// Crypto prices from Chainlink
			{
				Topic:   "crypto_prices_chainlink",
				Type:    "*",
				Filters: "", // All Chainlink prices
			},
			// CLOB Market data
			{
				Topic: "clob_market",
				Type:  "*", // All CLOB market types
			},
			// Note: clob_user requires authentication, so we'll skip it for now
		},
	}

	err = fw.conn.WriteJSON(subscription)
	if err != nil {
		return fmt.Errorf("failed to subscribe to topics: %w", err)
	}

	log.Println(" Subscribed to all available topics:")
	log.Println("   📝 Comments")
	log.Println("   📈 Activity (trades, orders)")
	log.Println("   📋 RFQ (Request for Quote)")
	log.Println("   💰 Crypto prices")
	log.Println("   🔗 Chainlink prices")
	log.Println("    CLOB market data")

	// Give the server a moment to process the subscription
	time.Sleep(500 * time.Millisecond)

	return nil
}

func (fw *FullWatcher) Start(ctx context.Context) error {
	// Create log file
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("logs/polymarket_full_%s.txt", timestamp)

	// Create logs directory if it doesn't exist
	if err := os.MkdirAll("logs", 0755); err != nil {
		return fmt.Errorf("failed to create logs directory: %w", err)
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create log file: %w", err)
	}
	fw.logFile = file

	// Write header
	_, err = fw.logFile.WriteString(fmt.Sprintf("Polymarket Full Real-time Watcher - Started at %s\n", time.Now().Format("2006-01-02 15:04:05")))
	if err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}
	_, err = fw.logFile.WriteString(fmt.Sprintf("Threshold: $%.2f\n", fw.threshold))
	if err != nil {
		return fmt.Errorf("failed to write threshold: %w", err)
	}
	_, err = fw.logFile.WriteString("=" + fmt.Sprintf("%80s", "=") + "\n\n")
	if err != nil {
		return fmt.Errorf("failed to write separator: %w", err)
	}

	log.Printf(" Starting full real-time watcher with threshold $%.2f", fw.threshold)
	log.Printf("📝 Logging to: %s", filename)

	// Start listening for messages
	go fw.listenForMessages(ctx)

	// Keep alive with ping/pong
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println(" Full watcher stopped")
			return nil
		case <-ticker.C:
			// Send ping to keep connection alive
			err := fw.conn.WriteMessage(websocket.PingMessage, nil)
			if err != nil {
				log.Printf(" Ping failed: %v", err)
				fw.handleReconnect(ctx)
			}
		}
	}
}

func (fw *FullWatcher) listenForMessages(ctx context.Context) {
	defer fw.Close()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			// Read raw message first to handle errors better
			messageType, message, err := fw.conn.ReadMessage()
			if err != nil {
				log.Printf("❌ WebSocket read error: %v", err)
				// Log the raw message if we got something
				if len(message) > 0 {
					msgPreview := string(message)
					if len(msgPreview) > 200 {
						msgPreview = msgPreview[:200] + "..."
					}
					log.Printf("   Received (first 200 chars): %s", msgPreview)
				}
				fw.handleReconnect(ctx)
				return
			}

			// Check if it's a text message (JSON)
			if messageType != websocket.TextMessage {
				log.Printf("⚠️  Received non-text message type: %d", messageType)
				continue
			}

			// Try to parse as new price change format first
			var priceChangeMsg PriceChangeMessage
			if err := json.Unmarshal(message, &priceChangeMsg); err == nil {
				// Check if it's actually a price change message
				if priceChangeMsg.EventType == "price_change" || priceChangeMsg.Market != "" {
					fw.handlePriceChangeMessage(ctx, &priceChangeMsg)
					continue
				}
			}

			// Try to parse as old WebSocketMessage format
			var msg WebSocketMessage
			if err := json.Unmarshal(message, &msg); err != nil {
				// Log the raw message for debugging
				msgPreview := string(message)
				if len(msgPreview) > 200 {
					msgPreview = msgPreview[:200] + "..."
				}
				log.Printf("❌ Failed to parse JSON: %v", err)
				log.Printf("   Raw message (first 200 chars): %s", msgPreview)
				// Don't reconnect on parse errors, just skip this message
				continue
			}

			fw.handleMessage(ctx, &msg)
		}
	}
}

func (fw *FullWatcher) handlePriceChangeMessage(ctx context.Context, msg *PriceChangeMessage) {
	log.Printf("💰 Price Change | Market: %s | Event: %s | Timestamp: %s",
		msg.Market, msg.EventType, msg.Timestamp)

	for i, change := range msg.PriceChanges {
		assetDisplay := change.AssetID
		if len(assetDisplay) > 20 {
			assetDisplay = assetDisplay[:20] + "..."
		}
		log.Printf("   Change %d: Asset=%s Side=%s Price=%s Size=%s",
			i+1, assetDisplay, change.Side, change.Price, change.Size)
		log.Printf("      Best Bid: %s | Best Ask: %s | Hash: %s",
			change.BestBid, change.BestAsk, change.Hash)
	}
}

func (fw *FullWatcher) handleMessage(ctx context.Context, msg *WebSocketMessage) {
	// Log all messages with topic and type
	log.Printf("📨 %s/%s | ID: %s | Time: %d", msg.Topic, msg.Type, msg.ConnectionID, msg.Timestamp)

	// Handle different topics
	switch msg.Topic {
	case "activity":
		fw.handleActivityMessage(ctx, msg)
	case "comments":
		fw.handleCommentMessage(ctx, msg)
	case "rfq":
		fw.handleRFQMessage(ctx, msg)
	case "crypto_prices":
		fw.handleCryptoPriceMessage(ctx, msg)
	case "crypto_prices_chainlink":
		fw.handleChainlinkPriceMessage(ctx, msg)
	case "clob_market":
		fw.handleCLOBMarketMessage(ctx, msg)
	default:
		log.Printf("❓ Unknown topic: %s, type: %s", msg.Topic, msg.Type)
	}
}

func (fw *FullWatcher) handleActivityMessage(ctx context.Context, msg *WebSocketMessage) {
	switch msg.Type {
	case "trades":
		fw.handleTradeUpdate(ctx, msg)
	case "orders_matched":
		log.Printf(" Order matched: %s", msg.Type)
	default:
		log.Printf("📈 Activity: %s", msg.Type)
	}
}

func (fw *FullWatcher) handleTradeUpdate(ctx context.Context, msg *WebSocketMessage) {
	// Parse trade data from payload
	tradeData, ok := msg.Payload.(map[string]interface{})
	if !ok {
		log.Printf(" Invalid trade payload format")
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

	// Log all trades
	log.Printf("📈 Trade: $%.2f | %s | %s | %s",
		tradeValue, trade.Side, trade.Title, trade.ProxyWallet)

	// Check if it's a large trade
	if tradeValue >= fw.threshold {
		log.Printf("🚨 LARGE TRADE: $%.2f | %s | %s | %s",
			tradeValue, trade.Side, trade.Title, trade.ProxyWallet)

		fw.logLargeTrade(trade, tradeValue)
	}
}

func (fw *FullWatcher) handleCommentMessage(ctx context.Context, msg *WebSocketMessage) {
	log.Printf("💬 Comment %s", msg.Type)
}

func (fw *FullWatcher) handleRFQMessage(ctx context.Context, msg *WebSocketMessage) {
	log.Printf("📋 RFQ %s", msg.Type)
}

func (fw *FullWatcher) handleCryptoPriceMessage(ctx context.Context, msg *WebSocketMessage) {
	log.Printf("💰 Crypto price %s", msg.Type)
}

func (fw *FullWatcher) handleChainlinkPriceMessage(ctx context.Context, msg *WebSocketMessage) {
	log.Printf("🔗 Chainlink price %s", msg.Type)
}

func (fw *FullWatcher) handleCLOBMarketMessage(ctx context.Context, msg *WebSocketMessage) {
	log.Printf(" CLOB market %s", msg.Type)
}

func (fw *FullWatcher) logLargeTrade(trade Trade, tradeValue float64) {
	// Console output
	log.Printf("🚨🚨🚨 LARGE TRADE ALERT 🚨🚨🚨")
	log.Printf("💰 Value: $%.2f", tradeValue)
	log.Printf(" Market: %s", trade.Title)
	log.Printf("📈 Side: %s", trade.Side)
	log.Printf("👤 Wallet: %s", trade.ProxyWallet)
	log.Printf("🔗 Transaction: %s", trade.TransactionHash)
	log.Printf("⏰ Time: %s", time.Unix(int64(trade.Timestamp), 0).Format("2006-01-02 15:04:05"))

	// File output
	_, err := fw.logFile.WriteString(fmt.Sprintf("🚨 LARGE TRADE ALERT - %s\n", time.Now().Format("2006-01-02 15:04:05")))
	if err != nil {
		log.Printf("Error writing to file: %v", err)
	}

	_, err = fw.logFile.WriteString(fmt.Sprintf("💰 Value: $%.2f\n", tradeValue))
	if err != nil {
		log.Printf("Error writing value: %v", err)
	}

	_, err = fw.logFile.WriteString(fmt.Sprintf(" Market: %s\n", trade.Title))
	if err != nil {
		log.Printf("Error writing market: %v", err)
	}

	_, err = fw.logFile.WriteString(fmt.Sprintf("📈 Side: %s\n", trade.Side))
	if err != nil {
		log.Printf("Error writing side: %v", err)
	}

	_, err = fw.logFile.WriteString(fmt.Sprintf("📏 Size: %d\n", trade.Size))
	if err != nil {
		log.Printf("Error writing size: %v", err)
	}

	_, err = fw.logFile.WriteString(fmt.Sprintf("💵 Price: %.6f\n", trade.Price))
	if err != nil {
		log.Printf("Error writing price: %v", err)
	}

	_, err = fw.logFile.WriteString(fmt.Sprintf("👤 Wallet: %s\n", trade.ProxyWallet))
	if err != nil {
		log.Printf("Error writing wallet: %v", err)
	}

	_, err = fw.logFile.WriteString(fmt.Sprintf("🔗 Transaction: %s\n", trade.TransactionHash))
	if err != nil {
		log.Printf("Error writing transaction: %v", err)
	}

	_, err = fw.logFile.WriteString(fmt.Sprintf("⏰ Time: %s\n", time.Unix(int64(trade.Timestamp), 0).Format("2006-01-02 15:04:05")))
	if err != nil {
		log.Printf("Error writing time: %v", err)
	}

	_, err = fw.logFile.WriteString(fmt.Sprintf("🆔 Asset: %s\n", trade.Asset))
	if err != nil {
		log.Printf("Error writing asset: %v", err)
	}

	_, err = fw.logFile.WriteString(fmt.Sprintf("📝 Outcome: %s\n", trade.Outcome))
	if err != nil {
		log.Printf("Error writing outcome: %v", err)
	}

	_, err = fw.logFile.WriteString("\n")
	if err != nil {
		log.Printf("Error writing newline: %v", err)
	}

	// Flush the file
	fw.logFile.Sync()
}

func (fw *FullWatcher) handleReconnect(ctx context.Context) {
	log.Println("🔄 Attempting to reconnect...")

	// Close existing connection
	fw.Close()

	// Wait before reconnecting
	time.Sleep(fw.reconnectDelay)

	// Try to reconnect
	err := fw.Connect()
	if err != nil {
		log.Printf(" Reconnection failed: %v", err)
		return
	}

	log.Println(" Reconnected successfully")

	// Restart listening
	go fw.listenForMessages(ctx)
}

func (fw *FullWatcher) Close() {
	if fw.conn != nil {
		fw.conn.Close()
	}
	if fw.logFile != nil {
		fw.logFile.Close()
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

	log.Printf(" Starting Polymarket Full Real-time Watcher")
	log.Printf("💰 Threshold: $%.2f", threshold)
	log.Printf("🌐 Using official Polymarket real-time data client")
	log.Printf("📡 Monitoring ALL available topics")

	// Set up signal handling for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println(" Received shutdown signal, stopping...")
		cancel()
	}()

	// Create full watcher
	watcher := NewFullWatcher(threshold)
	defer watcher.Close()

	// Connect to WebSocket
	err := watcher.Connect()
	if err != nil {
		log.Fatalf(" Failed to connect: %v", err)
	}

	// Start watching
	if err := watcher.Start(ctx); err != nil {
		log.Fatalf(" Full watcher failed: %v", err)
	}
}
