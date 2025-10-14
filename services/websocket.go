package services

import (
	"context"
	"log"
	"net/url"
	"time"

	"gonephishing/api"
	"gonephishing/database"
	"gonephishing/models"

	"github.com/gorilla/websocket"
)

type WebSocketClient struct {
	conn             *websocket.Conn
	db               *database.SupabaseClient
	polymarketClient *api.PolymarketClient
	reconnectDelay   time.Duration
}

type WebSocketMessage struct {
	Type    string      `json:"type"`
	Channel string      `json:"channel"`
	Data    interface{} `json:"data"`
}

type TradeUpdate struct {
	TransactionHash string  `json:"transactionHash"`
	ConditionID     string  `json:"conditionId"`
	ProxyWallet     string  `json:"proxyWallet"`
	Side            string  `json:"side"`
	Price           float64 `json:"price"`
	Size            float64 `json:"size"`
	Timestamp       int64   `json:"timestamp"`

	// Enhanced fields from websocket
	AssetID       string `json:"asset"`
	EventSlug     string `json:"eventSlug"`
	MarketSlug    string `json:"slug"`
	Title         string `json:"title"`
	Outcome       string `json:"outcome"`
	OutcomeIndex  int    `json:"outcomeIndex"`
	Icon          string `json:"icon"`
	UserName      string `json:"name"`
	UserBio       string `json:"bio"`
	UserPseudonym string `json:"pseudonym"`
	ProfileImage  string `json:"profileImage"`
}

func NewWebSocketClient(db *database.SupabaseClient, polymarketClient *api.PolymarketClient) *WebSocketClient {
	return &WebSocketClient{
		db:               db,
		polymarketClient: polymarketClient,
		reconnectDelay:   5 * time.Second,
	}
}

func (w *WebSocketClient) Connect(wsURL string) error {
	u, err := url.Parse(wsURL)
	if err != nil {
		return err
	}

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return err
	}

	w.conn = conn
	log.Println("WebSocket connected to", wsURL)
	return nil
}

func (w *WebSocketClient) Close() error {
	if w.conn != nil {
		return w.conn.Close()
	}
	return nil
}

func (w *WebSocketClient) SubscribeToChannel(channel string) error {
	subscribeMsg := WebSocketMessage{
		Type:    "subscribe",
		Channel: channel,
	}

	return w.conn.WriteJSON(subscribeMsg)
}

func (w *WebSocketClient) StartListening(ctx context.Context) {
	defer w.Close()

	for {
		select {
		case <-ctx.Done():
			log.Println("WebSocket listener stopped")
			return
		default:
			var msg WebSocketMessage
			err := w.conn.ReadJSON(&msg)
			if err != nil {
				log.Printf("WebSocket read error: %v", err)
				w.handleReconnect(ctx)
				continue
			}

			w.handleMessage(ctx, &msg)
		}
	}
}

func (w *WebSocketClient) handleMessage(ctx context.Context, msg *WebSocketMessage) {
	switch msg.Type {
	case "trade":
		w.handleTradeUpdate(ctx, msg)
	case "market":
		w.handleMarketUpdate(ctx, msg)
	case "pong":
		// Handle pong response
		log.Println("Received pong from server")
	default:
		log.Printf("Unknown message type: %s", msg.Type)
	}
}

func (w *WebSocketClient) handleTradeUpdate(ctx context.Context, msg *WebSocketMessage) {
	// Parse trade data
	tradeData, ok := msg.Data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid trade data format")
		return
	}

	// Convert to TradeUpdate struct with enhanced fields
	tradeUpdate := TradeUpdate{
		TransactionHash: getString(tradeData, "transactionHash"),
		ConditionID:     getString(tradeData, "conditionId"),
		ProxyWallet:     getString(tradeData, "proxyWallet"),
		Side:            getString(tradeData, "side"),
		Price:           getFloat64(tradeData, "price"),
		Size:            getFloat64(tradeData, "size"),
		Timestamp:       getInt64(tradeData, "timestamp"),

		// Enhanced fields
		EventSlug:     getString(tradeData, "eventSlug"),
		MarketSlug:    getString(tradeData, "slug"),
		Title:         getString(tradeData, "title"),
		Outcome:       getString(tradeData, "outcome"),
		OutcomeIndex:  getInt(tradeData, "outcomeIndex"),
		UserName:      getString(tradeData, "name"),
		UserPseudonym: getString(tradeData, "pseudonym"),
		ProfileImage:  getString(tradeData, "profileImage"),
	}

	// Calculate trade value
	tradeValue := tradeUpdate.Price * tradeUpdate.Size
	captureThreshold := 1500.0 // $1,500 threshold

	// Only capture trades above $1,500 threshold
	if tradeValue >= captureThreshold {
		// Convert to LiveTrade model
		liveTrade := models.LiveTrade{
			TransactionHash: tradeUpdate.TransactionHash,
			ConditionID:     tradeUpdate.ConditionID,
			ProxyWallet:     tradeUpdate.ProxyWallet,
			Side:            tradeUpdate.Side,
			Price:           tradeUpdate.Price,
			Size:            tradeUpdate.Size,
			Timestamp:       time.Unix(tradeUpdate.Timestamp, 0),

			// Market context
			EventSlug:    tradeUpdate.EventSlug,
			MarketSlug:   tradeUpdate.MarketSlug,
			Title:        tradeUpdate.Title,
			Outcome:      tradeUpdate.Outcome,
			OutcomeIndex: tradeUpdate.OutcomeIndex,

			// User info
			UserName:      tradeUpdate.UserName,
			UserPseudonym: tradeUpdate.UserPseudonym,
			ProfileImage:  tradeUpdate.ProfileImage,

			// Calculated fields
			TradeValue:       tradeValue,
			CaptureThreshold: captureThreshold,

			// Metadata
			CreatedAt: time.Now(),
			Source:    "websocket",
		}

		// Store live trade in database
		err := w.db.UpsertLiveTrade(ctx, &liveTrade)
		if err != nil {
			log.Printf("❌ Error storing live trade: %v", err)
			return
		}

		// Enhanced logging for captured trades
		log.Printf("🎯 CAPTURED TRADE: %s %s %.2f @ %.4f ($%.2f) - %s | %s (Threshold: $%.0f)",
			liveTrade.ProxyWallet, liveTrade.Side, liveTrade.Size, liveTrade.Price, tradeValue,
			liveTrade.Title, liveTrade.Outcome, captureThreshold)
	} else {
		// Log smaller trades but don't store them
		log.Printf("📊 Small trade: %s %s %.2f @ %.4f ($%.2f) - %s | %s (Below $%.0f threshold)",
			tradeUpdate.ProxyWallet, tradeUpdate.Side, tradeUpdate.Size, tradeUpdate.Price, tradeValue,
			tradeUpdate.Title, tradeUpdate.Outcome, captureThreshold)
	}
}

func (w *WebSocketClient) handleMarketUpdate(_ context.Context, msg *WebSocketMessage) {
	// Handle market updates (price changes, volume, etc.)
	log.Printf("Received market update: %+v", msg.Data)
}

func (w *WebSocketClient) handleReconnect(_ context.Context) {
	log.Println("Attempting to reconnect...")

	// Close existing connection
	w.Close()

	// Wait before reconnecting
	time.Sleep(w.reconnectDelay)

	// Try to reconnect (this would need the WebSocket URL)
	// For now, just log the attempt
	log.Println("Reconnection attempt (implement WebSocket URL)")
}

func (w *WebSocketClient) SendPing() error {
	pingMsg := WebSocketMessage{
		Type: "ping",
	}
	return w.conn.WriteJSON(pingMsg)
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

func getInt64(data map[string]interface{}, key string) int64 {
	if val, ok := data[key].(float64); ok {
		return int64(val)
	}
	return 0
}

func getInt(data map[string]interface{}, key string) int {
	if val, ok := data[key].(float64); ok {
		return int(val)
	}
	return 0
}

// Real-time data collector that combines polling and WebSocket
type RealtimeCollector struct {
	collector *DataCollector
	wsClient  *WebSocketClient
	config    *models.Config
}

func NewRealtimeCollector(config *models.Config, db *database.SupabaseClient) *RealtimeCollector {
	collector := NewDataCollector(config, db)
	polymarketClient := api.NewPolymarketClient(config)
	wsClient := NewWebSocketClient(db, polymarketClient)

	return &RealtimeCollector{
		collector: collector,
		wsClient:  wsClient,
		config:    config,
	}
}

func (r *RealtimeCollector) Start(ctx context.Context) error {
	// Start polling for comprehensive data collection
	go r.collector.StartPolling(ctx)

	// Note: WebSocket connection would require the actual WebSocket URL from Polymarket
	// This is a placeholder for the real-time streaming functionality
	log.Println("Real-time collector started (polling mode)")
	log.Println("WebSocket integration requires Polymarket WebSocket endpoint")

	return nil
}

func (r *RealtimeCollector) Stop() {
	r.wsClient.Close()
}
