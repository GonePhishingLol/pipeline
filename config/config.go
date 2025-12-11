package config

import (
	"fmt"
	"os"
	"strconv"

	"gonephishing/models"

	"github.com/joho/godotenv"
)

func LoadConfig() (*models.Config, error) {
	// Load .env file - try multiple locations
	// Try current directory first
	if err := godotenv.Load(); err != nil {
		// Try parent directory (if running from cmd/ subdirectory)
		if err := godotenv.Load("../.env"); err != nil {
			// Try two levels up (if running from cmd/polymarket_trade_watcher/)
			if err := godotenv.Load("../../.env"); err != nil {
				// Try three levels up (if running from deep subdirectory)
				_ = godotenv.Load("../../../.env")
			}
		}
	}

	config := &models.Config{
		SupabaseURL:           getEnv("SUPABASE_URL", ""),
		SupabaseAnonKey:       getEnv("SUPABASE_ANON_KEY", ""),
		SupabaseServiceKey:    getEnv("SUPABASE_SERVICE_ROLE_KEY", ""),
		DBHost:                getEnv("DB_HOST", ""),
		DBPort:                getEnv("DB_PORT", "5432"),
		DBUser:                getEnv("DB_USER", ""),
		DBPassword:            getEnv("DB_PASSWORD", ""),
		DBName:                getEnv("DB_NAME", ""),
		PolymarketDataAPIURL:  getEnv("POLYMARKET_DATA_API_URL", "https://data-api.polymarket.com"),
		PolymarketGammaAPIURL: getEnv("POLYMARKET_GAMMA_API_URL", "https://gamma-api.polymarket.com"),
		PolymarketSubgraphURL: getEnv("POLYMARKET_SUBGRAPH_URL", "https://api.thegraph.com/subgraphs/name/polymarket/polymarket"),
		PollInterval:          getEnv("POLL_INTERVAL", "30s"),
		BatchSize:             getEnvAsInt("BATCH_SIZE", 100),
	}

	// Validate required configuration
	if config.SupabaseURL == "" {
		// Check if it's in environment at all
		if os.Getenv("SUPABASE_URL") == "" {
			return nil, fmt.Errorf("SUPABASE_URL is required - please set it in your .env file or environment variables")
		}
		// If it's in env but not loaded, there might be a .env file issue
		return nil, fmt.Errorf("SUPABASE_URL is required - found in environment but not loaded correctly")
	}

	if config.SupabaseURL != "" {
		if config.DBHost == "" {
			config.DBHost = "db.fpozssupljanntxgvvog.supabase.co"
		}
		if config.DBPort == "" {
			config.DBPort = "5432"
		}
		if config.DBUser == "" {
			config.DBUser = "postgres"
		}
		if config.DBName == "" {
			config.DBName = "postgres"
		}
		if config.DBPassword == "" && os.Getenv("DATABASE_URL") == "" {
			return nil, fmt.Errorf("DB_PASSWORD is required for Supabase connection (or use DATABASE_URL)")
		}

		fmt.Printf("Database config: Host=%s, Port=%s, User=%s, DB=%s, Password=%s\n",
			config.DBHost, config.DBPort, config.DBUser, config.DBName,
			func() string {
				if config.DBPassword != "" {
					return "***"
				} else {
					return "EMPTY"
				}
			}())
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
