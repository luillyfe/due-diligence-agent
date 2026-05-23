// Package models defines the domain types for the due diligence agent.
// This package has zero external dependencies and contains only data structures.
package models

import "time"

// Claim represents data extracted from seller documents.
type Claim struct {
	AssetType      string    `json:"asset_type"`
	Action         string    `json:"action"`
	DateClaimed    time.Time `json:"date_claimed"`
	CostClaimed    float64   `json:"cost_claimed"`
	ContractorName string    `json:"contractor_name"`
}

// VisualObservation represents the physical ground truth
// (simulating Gemini Omni output from property inspections).
type VisualObservation struct {
	AssetType       string  `json:"asset_type"`
	ObservedState   string  `json:"observed_state"`
	ConfidenceScore float64 `json:"confidence_score"`
	Notes           string  `json:"notes"`
}

// PermitRecord represents municipal log entries from local government.
type PermitRecord struct {
	PermitNumber string    `json:"permit_number"`
	AssetType    string    `json:"asset_type"`
	Status       string    `json:"status"`
	DateIssued   time.Time `json:"date_issued"`
}

// DueDiligenceCase aggregates the three data streams for evaluation.
type DueDiligenceCase struct {
	AssetID      string            `json:"asset_id"`
	SellerClaim  Claim             `json:"seller_claim"`
	VisualTruth  VisualObservation `json:"visual_truth"`
	LegalReality PermitRecord      `json:"legal_reality"`
}

// RiskReport is the structured output from the AI evaluator.
type RiskReport struct {
	AssetID            string   `json:"asset_id"`
	RiskLevel          string   `json:"risk_level"` // e.g., "Low", "Medium", "High", "Critical"
	DiscrepancySummary string   `json:"discrepancy_summary"`
	RecommendedActions []string `json:"recommended_actions"`
	EstimatedCapEx     float64  `json:"estimated_capex"`
}
