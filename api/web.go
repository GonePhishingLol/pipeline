package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"gonephishing/models"
)

type WebAPI struct {
	collector interface {
		GetTopTraders(ctx context.Context, limit int) ([]models.TraderStats, error)
		GetTraderRanking(ctx context.Context, sortBy string, limit int) ([]models.TraderStats, error)
	}
}

func NewWebAPI(collector interface {
	GetTopTraders(ctx context.Context, limit int) ([]models.TraderStats, error)
	GetTraderRanking(ctx context.Context, sortBy string, limit int) ([]models.TraderStats, error)
}) *WebAPI {
	return &WebAPI{collector: collector}
}

func (w *WebAPI) SetupRoutes() {
	http.HandleFunc("/api/traders/top", w.handleTopTraders)
	http.HandleFunc("/api/traders/ranking", w.handleTraderRanking)
	http.HandleFunc("/api/health", w.handleHealth)
}

func (w *WebAPI) handleTopTraders(resp http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	traders, err := w.collector.GetTopTraders(r.Context(), limit)
	if err != nil {
		http.Error(resp, err.Error(), http.StatusInternalServerError)
		return
	}

	resp.Header().Set("Content-Type", "application/json")
	json.NewEncoder(resp).Encode(traders)
}

func (w *WebAPI) handleTraderRanking(resp http.ResponseWriter, r *http.Request) {
	sortBy := r.URL.Query().Get("sort")
	if sortBy == "" {
		sortBy = "elo"
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	traders, err := w.collector.GetTraderRanking(r.Context(), sortBy, limit)
	if err != nil {
		http.Error(resp, err.Error(), http.StatusInternalServerError)
		return
	}

	resp.Header().Set("Content-Type", "application/json")
	json.NewEncoder(resp).Encode(traders)
}

func (w *WebAPI) handleHealth(resp http.ResponseWriter, r *http.Request) {
	resp.Header().Set("Content-Type", "application/json")
	json.NewEncoder(resp).Encode(map[string]string{
		"status":  "healthy",
		"service": "polymarket-collector",
	})
}

func (w *WebAPI) Start(port string) error {
	w.SetupRoutes()
	return http.ListenAndServe(":"+port, nil)
}
