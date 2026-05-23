// Package config provides centralized configuration management
// loaded from environment variables.
package config

import (
	"fmt"
	"os"
)

// Config holds all application configuration.
type Config struct {
	// GeminiAPIKey is the API key for authenticating with the Gemini API.
	GeminiAPIKey string

	// ModelName is the Gemini model to use for evaluations.
	ModelName string

	// DataPath is the filesystem path to the JSON cases file.
	DataPath string

	// Port is the HTTP server port (default: 8080). Required for Cloud Run.
	Port string
}

// Load reads configuration from environment variables and validates
// required fields. It returns an error if any required config is missing.
func Load() (*Config, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY environment variable is required")
	}

	modelName := os.Getenv("GEMINI_MODEL")
	if modelName == "" {
		modelName = "gemini-2.5-flash"
	}

	dataPath := os.Getenv("DATA_PATH")
	if dataPath == "" {
		dataPath = "data/synthetic_cases.json"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Config{
		GeminiAPIKey: apiKey,
		ModelName:    modelName,
		DataPath:     dataPath,
		Port:         port,
	}, nil
}
