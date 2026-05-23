// Package gemini provides an interface and implementation for evaluating
// real estate due diligence cases using Google's Gemini API.
package gemini

import (
	"context"
	"encoding/json"
	"fmt"

	"google.golang.org/genai"
	"due-diligence-agent/internal/models"
)

// Evaluator defines the contract for AI-based risk evaluation.
type Evaluator interface {
	Evaluate(ctx context.Context, caseData models.DueDiligenceCase) (*models.RiskReport, error)
}

// GeminiEvaluator uses the Google Gen AI Go SDK to perform evaluations.
type GeminiEvaluator struct {
	client    *genai.Client
	modelName string
	config    *genai.GenerateContentConfig
}

// NewGeminiEvaluator creates a new evaluator, initializing the Gemini client.
func NewGeminiEvaluator(ctx context.Context, apiKey, modelName string) (*GeminiEvaluator, error) {
	// Note: We're passing the API key implicitly via the environment for simplicity
	// in this example, but the client could also be configured explicitly.
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("creating gemini client: %w", err)
	}

	// Standardizing structured output schema (RiskReport mappings)
	schema := &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"asset_id":            {Type: genai.TypeString},
			"risk_level":          {Type: genai.TypeString},
			"discrepancy_summary": {Type: genai.TypeString},
			"recommended_actions": {
				Type: genai.TypeArray,
				Items: &genai.Schema{
					Type: genai.TypeString,
				},
			},
			"estimated_capex": {Type: genai.TypeNumber},
		},
		Required: []string{"asset_id", "risk_level", "discrepancy_summary", "recommended_actions", "estimated_capex"},
	}

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				{Text: "You are an expert real estate fraud auditor and due diligence engine. Perform a 'Three-Way Match' reconciliation by comparing what a seller claims, what visual evidence shows, and what municipal records state to generate a structured risk report."},
			},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema:   schema,
		Temperature:      genai.Ptr[float32](0.0),
	}

	return &GeminiEvaluator{
		client:    client,
		modelName: modelName,
		config:    config,
	}, nil
}

// Evaluate performs a Three-Way Match evaluation on the given case.
func (e *GeminiEvaluator) Evaluate(ctx context.Context, caseData models.DueDiligenceCase) (*models.RiskReport, error) {
	caseJSON, err := json.MarshalIndent(caseData, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling case data: %w", err)
	}

	prompt := fmt.Sprintf("Analyze the following due diligence case data and provide a strictly-formatted risk report according to the schema:\n\n%s", string(caseJSON))

	result, err := e.client.Models.GenerateContent(ctx, e.modelName, genai.Text(prompt), e.config)
	if err != nil {
		return nil, fmt.Errorf("calling Gemini API: %w", err)
	}

	if len(result.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates returned from Gemini")
	}

	part := result.Candidates[0].Content.Parts[0]
	if part.Text == "" {
		return nil, fmt.Errorf("empty text returned from Gemini")
	}

	var report models.RiskReport
	if err := json.Unmarshal([]byte(part.Text), &report); err != nil {
		return nil, fmt.Errorf("parsing structured output: %w (Raw Output: %s)", err, part.Text)
	}

	return &report, nil
}
