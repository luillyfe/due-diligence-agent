// Package repository provides data access for due diligence cases.
package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"due-diligence-agent/internal/models"
)

// CaseRepository defines the contract for case data access.
type CaseRepository interface {
	// GetCase retrieves a single due diligence case by asset ID.
	GetCase(assetID string) (models.DueDiligenceCase, error)

	// ListAssetIDs returns all available asset IDs in deterministic order.
	ListAssetIDs() []string
}

// JSONCaseRepository implements CaseRepository by loading cases from a JSON file.
type JSONCaseRepository struct {
	cases    map[string]models.DueDiligenceCase
	assetIDs []string
}

// NewJSONCaseRepository creates a new repository by reading and parsing
// the JSON file at the given path.
func NewJSONCaseRepository(filePath string) (*JSONCaseRepository, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("reading cases file %q: %w", filePath, err)
	}

	var caseList []models.DueDiligenceCase
	if err := json.Unmarshal(data, &caseList); err != nil {
		return nil, fmt.Errorf("parsing cases JSON: %w", err)
	}

	casesMap := make(map[string]models.DueDiligenceCase, len(caseList))
	assetIDs := make([]string, 0, len(caseList))
	for _, c := range caseList {
		casesMap[c.AssetID] = c
		assetIDs = append(assetIDs, c.AssetID)
	}

	// Sort for deterministic iteration order.
	sort.Strings(assetIDs)

	return &JSONCaseRepository{
		cases:    casesMap,
		assetIDs: assetIDs,
	}, nil
}

// GetCase retrieves a case by asset ID.
func (r *JSONCaseRepository) GetCase(assetID string) (models.DueDiligenceCase, error) {
	c, ok := r.cases[assetID]
	if !ok {
		return models.DueDiligenceCase{}, fmt.Errorf("asset %q not found", assetID)
	}
	return c, nil
}

// ListAssetIDs returns all asset IDs in sorted order.
func (r *JSONCaseRepository) ListAssetIDs() []string {
	return r.assetIDs
}
