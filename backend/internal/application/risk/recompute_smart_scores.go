// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/scoring"
)

// OutdatedSmartScoreLister lists the risks whose stored smart score comes from
// another version of the model. GormRiskRepository satisfies it.
type OutdatedSmartScoreLister interface {
	ListOutdatedSmartScores(ctx context.Context, tenantID uuid.UUID, formulaVersion string, after uuid.UUID, limit int) ([]uuid.UUID, error)
}

const recomputeBatch = 200

// RecomputeSmartScoresUseCase brings a tenant's stored smart scores to the
// current version of the model. A score is otherwise refreshed only when
// someone opens the risk, so after a change of model a tenant would keep, for
// months, scores computed two different ways side by side (ADR 0019).
type RecomputeSmartScoresUseCase struct {
	lister  OutdatedSmartScoreLister
	compute *ComputeSmartScoreUseCase
}

// NewRecomputeSmartScoresUseCase builds the use case.
func NewRecomputeSmartScoresUseCase(lister OutdatedSmartScoreLister, compute *ComputeSmartScoreUseCase) *RecomputeSmartScoresUseCase {
	return &RecomputeSmartScoresUseCase{lister: lister, compute: compute}
}

// Execute recomputes every outdated score of the tenant and returns how many
// were done and how many failed. It moves by id, so a risk that keeps failing
// is passed over instead of being retried forever; the next boot tries again.
func (uc *RecomputeSmartScoresUseCase) Execute(ctx context.Context, tenantID uuid.UUID) (done, failed int, err error) {
	if tenantID == uuid.Nil {
		return 0, 0, domain.NewUnauthorizedError("tenant required")
	}
	after := uuid.Nil
	for {
		ids, err := uc.lister.ListOutdatedSmartScores(ctx, tenantID, scoring.SmartFormulaVersion, after, recomputeBatch)
		if err != nil {
			return done, failed, err
		}
		for _, id := range ids {
			if err := ctx.Err(); err != nil {
				return done, failed, err
			}
			if err := uc.compute.Refresh(ctx, tenantID, id); err != nil {
				failed++
				continue
			}
			done++
		}
		if len(ids) < recomputeBatch {
			return done, failed, nil
		}
		after = ids[len(ids)-1]
	}
}
