package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gonephishing/models"
)

type PolymarketClient struct {
	dataAPIURL  string
	gammaAPIURL string
	subgraphURL string
	httpClient  *http.Client
}

func NewPolymarketClient(config *models.Config) *PolymarketClient {
	return &PolymarketClient{
		dataAPIURL:  config.PolymarketDataAPIURL,
		gammaAPIURL: config.PolymarketGammaAPIURL,
		subgraphURL: config.PolymarketSubgraphURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Gamma API methods
func (p *PolymarketClient) GetEvents(ctx context.Context) ([]models.GammaEvent, error) {
	url := fmt.Sprintf("%s/events", p.gammaAPIURL)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch events: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var events []models.GammaEvent
	if err := json.Unmarshal(body, &events); err != nil {
		return nil, fmt.Errorf("failed to unmarshal events: %w", err)
	}

	return events, nil
}

func (p *PolymarketClient) GetMarkets(ctx context.Context) ([]models.GammaMarket, error) {
	url := fmt.Sprintf("%s/markets", p.gammaAPIURL)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch markets: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var markets []models.GammaMarket
	if err := json.Unmarshal(body, &markets); err != nil {
		return nil, fmt.Errorf("failed to unmarshal markets: %w", err)
	}

	return markets, nil
}

// Data API methods
func (p *PolymarketClient) GetTrades(ctx context.Context, page, limit int) (*models.DataAPIResponse, error) {
	url := fmt.Sprintf("%s/trades?page=%d&limit=%d", p.dataAPIURL, page, limit)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch trades: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Try to unmarshal as DataAPIResponse first
	var response models.DataAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		// If that fails, try to unmarshal as direct array
		var trades []models.DataAPITrade
		if err := json.Unmarshal(body, &trades); err != nil {
			return nil, fmt.Errorf("failed to unmarshal trades (tried both object and array formats): %w", err)
		}
		// Create response object from array
		response = models.DataAPIResponse{
			Data:  trades,
			Total: len(trades),
			Page:  page,
			Limit: limit,
		}
	}

	return &response, nil
}

func (p *PolymarketClient) GetTradesByCondition(ctx context.Context, conditionID string, page, limit int) (*models.DataAPIResponse, error) {
	url := fmt.Sprintf("%s/trades?limit=%d&takerOnly=true&market=%s&page=%d", p.dataAPIURL, limit, conditionID, page)

	// Add debugging
	fmt.Printf("DEBUG: Making API request to: %s\n", url)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add common headers that APIs often expect
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "gonephishing/1.0")
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch trades: %w", err)
	}
	defer resp.Body.Close()

	fmt.Printf("DEBUG: API response status: %d\n", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d, body: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	fmt.Printf("DEBUG: API response body length: %d\n", len(body))
	if len(body) < 200 {
		fmt.Printf("DEBUG: API response body: %s\n", string(body))
	}

	// The API returns a direct array of trades, not wrapped in an object
	var trades []models.DataAPITrade
	if err := json.Unmarshal(body, &trades); err != nil {
		return nil, fmt.Errorf("failed to unmarshal trades: %w", err)
	}

	fmt.Printf("DEBUG: Parsed %d trades from API response\n", len(trades))

	// Create response object from array
	response := models.DataAPIResponse{
		Data:  trades,
		Total: len(trades),
		Page:  page,
		Limit: limit,
	}

	return &response, nil
}

func (p *PolymarketClient) GetAllTrades(ctx context.Context, batchSize int) ([]models.DataAPITrade, error) {
	var allTrades []models.DataAPITrade
	page := 1

	for {
		response, err := p.GetTrades(ctx, page, batchSize)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch trades page %d: %w", page, err)
		}

		allTrades = append(allTrades, response.Data...)

		// Check if we've fetched all available trades
		if len(response.Data) < batchSize {
			break
		}

		page++
	}

	return allTrades, nil
}

// Subgraph methods (GraphQL)
func (p *PolymarketClient) GetResolutions(ctx context.Context, conditionIDs []string) ([]models.SubgraphResolution, error) {
	// Build GraphQL query
	query := `
		query GetResolutions($conditionIds: [String!]!) {
			conditions(where: { conditionId_in: $conditionIds }) {
				conditionId
				resolved
				outcome
			}
		}
	`

	variables := map[string]interface{}{
		"conditionIds": conditionIDs,
	}

	requestBody := map[string]interface{}{
		"query":     query,
		"variables": variables,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.subgraphURL,
		io.NopCloser(strings.NewReader(string(jsonBody))))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch resolutions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var response struct {
		Data struct {
			Conditions []models.SubgraphResolution `json:"conditions"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal resolutions: %w", err)
	}

	return response.Data.Conditions, nil
}

// Helper methods for data conversion
func (p *PolymarketClient) ConvertGammaEventToEvent(gammaEvent models.GammaEvent) models.Event {
	eventID, _ := strconv.ParseInt(gammaEvent.ID, 10, 64)
	return models.Event{
		EventID:   eventID,
		Slug:      gammaEvent.Slug,
		Title:     gammaEvent.Title,
		NegRisk:   gammaEvent.NegRisk,
		CreatedAt: gammaEvent.CreatedAt,
	}
}

func (p *PolymarketClient) ConvertGammaMarketToMarket(gammaMarket models.GammaMarket) models.Market {
	// Extract event ID from the market's parent event or use a default
	eventID := int64(0) // You might need to get this from the parent event

	return models.Market{
		ConditionID:     gammaMarket.ConditionID,
		EventID:         eventID,
		Slug:            gammaMarket.Slug,
		Title:           gammaMarket.Question, // Use Question as the title
		Closed:          gammaMarket.Closed,
		Resolved:        gammaMarket.UmaResolutionStatus == "Resolved",
		ResolvedOutcome: gammaMarket.UmaResolutionStatus,
		CreatedAt:       gammaMarket.CreatedAt,
	}
}

func (p *PolymarketClient) ConvertDataAPITradeToTrade(apiTrade models.DataAPITrade) models.Trade {
	return models.Trade{
		TransactionHash: apiTrade.TransactionHash,
		ConditionID:     apiTrade.ConditionID,
		ProxyWallet:     apiTrade.ProxyWallet,
		Side:            apiTrade.Side,
		Price:           apiTrade.Price,
		Size:            apiTrade.Size,
		Timestamp:       time.Unix(int64(apiTrade.Timestamp), 0),
	}
}
