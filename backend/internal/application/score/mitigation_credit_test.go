// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package score

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/domain/scoring"
)

type stubRegister struct {
	risks []domain.Risk
	asked uuid.UUID
}

func (s *stubRegister) ListRisksForFinancial(_ context.Context, tenantID uuid.UUID) ([]domain.Risk, error) {
	s.asked = tenantID
	return s.risks, nil
}

func (s *stubRegister) GetByID(_ context.Context, id, tenantID uuid.UUID) (*domain.Risk, error) {
	s.asked = tenantID
	for i := range s.risks {
		if s.risks[i].ID == id {
			return &s.risks[i], nil
		}
	}
	return nil, domain.NewNotFoundError("risk", id)
}

type stubPlans struct {
	counts map[uuid.UUID]scoring.PlanCounts
	err    error
	asked  uuid.UUID
	risks  []uuid.UUID
}

func (s *stubPlans) CountPlansByRisk(_ context.Context, tenantID uuid.UUID, riskIDs ...uuid.UUID) (map[uuid.UUID]scoring.PlanCounts, error) {
	s.asked, s.risks = tenantID, riskIDs
	return s.counts, s.err
}

func creditUseCase(plans scoring.PlanCounts) (*UseCase, *stubRegister, *stubPlans) {
	declared := 0.5
	id := uuid.New()
	reg := &stubRegister{risks: []domain.Risk{{ID: id, Probability: 0.9, Impact: 9, MitigationEffectiveness: &declared}}}
	pl := &stubPlans{counts: map[uuid.UUID]scoring.PlanCounts{id: plans}}
	uc := New().WithRiskCounts(&stubRiskCounts{counts: map[string]int{"critical": 1}}).
		WithRisk(reg).WithRisks(reg).WithPlans(pl)
	return uc, reg, pl
}

// #2037: the two reported cases, for the organisation and for one risk.
func TestMitigationCredit_Success(t *testing.T) {
	for _, scope := range []scoring.Scope{scoring.ScopeTenant, scoring.ScopeRisk} {
		t.Run(string(scope), func(t *testing.T) {
			at := func(p scoring.PlanCounts) *scoring.Result {
				uc, reg, pl := creditUseCase(p)
				tenant := uuid.New()
				r, err := uc.Execute(context.Background(), tenant, scope, reg.risks[0].ID)
				require.NoError(t, err)
				assert.Equal(t, tenant, pl.asked)
				assert.Equal(t, tenant, reg.asked)
				return r
			}
			none, open := at(scoring.PlanCounts{}), at(scoring.PlanCounts{Total: 2})
			half, all := at(scoring.PlanCounts{Finished: 1, Total: 2}), at(scoring.PlanCounts{Finished: 2, Total: 2})

			assert.Equal(t, none.Inherent, none.Residual, "a declared figure with no plan removes nothing")
			assert.Equal(t, open.Inherent, open.Residual, "an open plan removes nothing")
			assert.InDelta(t, half.Inherent*0.75, half.Residual, 0.06)
			assert.InDelta(t, all.Inherent*0.5, all.Residual, 0.06)
			assert.Equal(t, all.Residual, none.Mitigation.PlannedResidual, "the expected score is the one reached once all is finished")
			assert.Equal(t, 1, half.Mitigation.FinishedPlans)
			assert.Equal(t, 2, half.Mitigation.TotalPlans)
		})
	}
}

func TestMitigationCredit_RiskScopeCountsThatRiskOnly(t *testing.T) {
	uc, reg, pl := creditUseCase(scoring.PlanCounts{})
	_, err := uc.Execute(context.Background(), uuid.New(), scoring.ScopeRisk, reg.risks[0].ID)
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{reg.risks[0].ID}, pl.risks)
}

// Plans that cannot be read: no credit, and no "0 plans" either.
func TestMitigationCredit_UnreadablePlans(t *testing.T) {
	uc, reg, pl := creditUseCase(scoring.PlanCounts{Finished: 1, Total: 1})
	pl.err = errors.New("db down")
	for _, scope := range []scoring.Scope{scoring.ScopeTenant, scoring.ScopeRisk} {
		r, err := uc.Execute(context.Background(), uuid.New(), scope, reg.risks[0].ID)
		require.NoError(t, err)
		assert.Equal(t, r.Inherent, r.Residual)
		assert.Nil(t, r.Mitigation)
	}
}

func TestMitigationCredit_NotFound(t *testing.T) {
	uc, _, _ := creditUseCase(scoring.PlanCounts{})
	_, err := uc.Execute(context.Background(), uuid.New(), scoring.ScopeRisk, uuid.New())
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestMitigationCredit_Unauthorized(t *testing.T) {
	uc, _, pl := creditUseCase(scoring.PlanCounts{})
	_, err := uc.Execute(context.Background(), uuid.Nil, scoring.ScopeTenant, uuid.Nil)
	assert.ErrorIs(t, err, domain.ErrValidation)
	assert.Equal(t, uuid.Nil, pl.asked, "nothing is read without a tenant")
}
