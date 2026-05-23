package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	"due-diligence-agent/internal/config"
	"due-diligence-agent/internal/gemini"
	"due-diligence-agent/internal/pipeline"
	"due-diligence-agent/internal/repository"
)

func main() {
	// 1. Setup structured logging
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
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

	// 5. Build and run pipeline
	p := pipeline.New(repo, evaluator, logger)

	fmt.Println("Starting Strategic Search and Sourcing AI Agent (Due Diligence)")
	fmt.Println("=============================================================")

	reports, err := p.RunAll(ctx)
	if err != nil {
		logger.Error("Pipeline execution failed", "error", err)
		os.Exit(1)
	}

	// Print formatted results
	for _, report := range reports {
		out, _ := json.MarshalIndent(report, "", "  ")
		fmt.Printf("\nRisk Report for %s:\n", report.AssetID)
		fmt.Println(string(out))
		fmt.Println("-------------------------------------------------------------")
	}
}
