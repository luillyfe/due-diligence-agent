package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"due-diligence-agent/internal/config"
	"due-diligence-agent/internal/gemini"
	"due-diligence-agent/internal/pipeline"
	"due-diligence-agent/internal/repository"
)

func main() {
	// 1. Setup structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 2. Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// 3. Initialize repository
	repo, err := repository.NewJSONCaseRepository(cfg.DataPath)
	if err != nil {
		logger.Error("Failed to initialize repository", "error", err)
		os.Exit(1)
	}

	// 4. Initialize Gemini Evaluator
	ctx := context.Background()
	evaluator, err := gemini.NewGeminiEvaluator(ctx, cfg.GeminiAPIKey, cfg.ModelName)
	if err != nil {
		logger.Error("Failed to initialize evaluator", "error", err)
		os.Exit(1)
	}

	// 5. Build pipeline
	p := pipeline.New(repo, evaluator, logger)

	// 6. Setup HTTP handlers
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Handle preflight OPTIONS request
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Use the request context so evaluation cancels if the client disconnects
		reports, err := p.RunAll(r.Context())
		if err != nil {
			logger.Error("Pipeline execution failed", "error", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(reports); err != nil {
			logger.Error("Failed to encode response", "error", err)
		}
	})

	// 7. Start the server
	addr := fmt.Sprintf(":%s", cfg.Port)
	logger.Info("Starting server", "port", cfg.Port)
	if err := http.ListenAndServe(addr, nil); err != nil {
		logger.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
