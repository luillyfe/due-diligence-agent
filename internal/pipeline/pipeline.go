// Package pipeline orchestrates the due diligence evaluation process.
package pipeline

import (
	"context"
	"fmt"
	"log/slog"

	"due-diligence-agent/internal/gemini"
	"due-diligence-agent/internal/models"
	"due-diligence-agent/internal/repository"
)

// Pipeline manages the evaluation workflow.
type Pipeline struct {
	repo      repository.CaseRepository
	evaluator gemini.Evaluator
	logger    *slog.Logger
}

// Newcreates a new evaluation pipeline.
func New(repo repository.CaseRepository, evaluator gemini.Evaluator, logger *slog.Logger) *Pipeline {
	if logger == nil {
		logger = slog.Default()
	}
	return &Pipeline{
		repo:      repo,
		evaluator: evaluator,
		logger:    logger,
	}
}

// RunOne executes the evaluation for a single asset ID.
func (p *Pipeline) RunOne(ctx context.Context, assetID string) (*models.RiskReport, error) {
	p.logger.Info("Starting evaluation", "asset_id", assetID)

	caseData, err := p.repo.GetCase(assetID)
	if err != nil {
		return nil, fmt.Errorf("fetching case data: %w", err)
	}

	report, err := p.evaluator.Evaluate(ctx, caseData)
	if err != nil {
		return nil, fmt.Errorf("evaluating case: %w", err)
	}

	p.logger.Info("Evaluation complete",
		"asset_id", report.AssetID,
		"risk_level", report.RiskLevel,
	)

	return report, nil
}

// RunAll executes the evaluation for all assets in the repository.
func (p *Pipeline) RunAll(ctx context.Context) ([]*models.RiskReport, error) {
	assetIDs := p.repo.ListAssetIDs()
	p.logger.Info("Starting batch evaluation", "count", len(assetIDs))

	var reports []*models.RiskReport
	for _, id := range assetIDs {
		report, err := p.RunOne(ctx, id)
		if err != nil {
			p.logger.Error("Failed to evaluate asset",
				"asset_id", id,
				"error", err,
			)
			// Continue with other cases even if one fails
			continue
		}
		reports = append(reports, report)
	}

	p.logger.Info("Batch evaluation complete", "success_count", len(reports))
	return reports, nil
}
