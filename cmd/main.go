package main

import (
	"log"
	"log/slog"
	"net/http"
	"vcenter/handlers"
	"context"
	"vcenter/config"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Start VM caching
	go handlers.StartVMCaching(ctx, cfg, 10*time.Minute) // Refresh every 10 minutes

	http.HandleFunc("/sshconfig", handlers.SSHConfigHandler)
	http.HandleFunc("/health", handlers.Health)
	slog.Info("Server started at :8080")
	http.ListenAndServe(":8080", nil)
}
