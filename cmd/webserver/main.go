package main

import (
	"flag"
	"log"

	"gonephishing/api"
	"gonephishing/config"
	"gonephishing/database"
	"gonephishing/services"
)

func main() {
	var (
		port = flag.String("port", "8080", "Port to run the web server on")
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

	// Initialize web API
	webAPI := api.NewWebAPI(collector)

	log.Printf("Starting web server on port %s", *port)
	log.Printf("API endpoints:")
	log.Printf("  GET /api/traders/top?limit=10")
	log.Printf("  GET /api/traders/ranking?sort=elo&limit=10")
	log.Printf("  GET /api/health")

	if err := webAPI.Start(*port); err != nil {
		log.Fatalf("Web server failed: %v", err)
	}
}
