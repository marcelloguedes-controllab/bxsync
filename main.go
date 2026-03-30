package main

import (
	"log"
	"net/http"
	"os"

	"github.com/marceloguedes/bxsync/bitrix"
	"github.com/marceloguedes/bxsync/config"
	"github.com/marceloguedes/bxsync/github"
	"github.com/marceloguedes/bxsync/sync"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize clients
	githubClient := github.NewClient(cfg.GithubToken, cfg.GithubOwner, cfg.GithubRepo)
	bitrixClient := bitrix.NewClient(cfg.BitrixDomain, cfg.BitrixUserId, cfg.BitrixWebhookCode)

	// Initialize sync processor
	processor := sync.NewProcessor(githubClient, bitrixClient, cfg)

	// Set up router
	mux := http.NewServeMux()

	// Bitrix24 Webhook endpoint
	mux.HandleFunc("/webhooks/bitrix", bitrix.MakeHandler(processor))

	// GitHub Webhook endpoint
	mux.HandleFunc("/webhooks/github", github.MakeHandler(processor, cfg.GithubWebhookSecret))

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
