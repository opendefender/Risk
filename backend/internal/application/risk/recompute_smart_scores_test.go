// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"bytes"
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/scoring"
)

// outdatedLister pages a tenant's outdated risks by id, as the repository does.
type outdatedLister struct {
	byTenant map[uuid.UUID][]uuid.UUID
	calls    int
	err      error
}

func (l *outdatedLister) ListOutdatedSmartScores(_ context.Context, tenant uuid.UUID, _ string, after uuid.UUID, limit int) ([]uuid.UUID, error) {
	l.calls++
	if l.err != nil {
		return nil, l.err
	}
	ids := append([]uuid.UUID(nil), l.byTenant[tenant]...)
	sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
	var out []uuid.UUID
	for _, id := range ids {
		if bytes.Compare(id[:], after[:]) > 0 && len(out) < limit {
			out = append(out, id)
		}
	}
	return out, nil
}

func recomputeFixture(tenant uuid.UUID, persister *mockPersister) *ComputeSmartScoreUseCase {
	repo := &MockRiskRepository{getByIDFunc: func(_ context.Context, id, tid uuid.UUID) (*domain.Risk, error) {
		if tid != tenant {
			return nil, nil
		}
		return &domain.Risk{ID: id, TenantID: tid, Impact: 8}, nil
	}}
	return NewComputeSmartScoreUseCase(repo, &mockWeightsRepo{}).WithPersister(persister)
}

func TestRecomputeSmartScores_Success(t *testing.T) {
	tenant := uuid.New()
	ids := make([]uuid.UUID, recomputeBatch+3) // two pages
	for i := range ids {
		ids[i] = uuid.New()
	}
	p := &mockPersister{failOn: ids[5]}
	lister := &outdatedLister{byTenant: map[uuid.UUID][]uuid.UUID{tenant: ids}}

	done, failed, err := NewRecomputeSmartScoresUseCase(lister, recomputeFixture(tenant, p)).
		Execute(context.Background(), tenant)
	require.NoError(t, err)
	assert.Equal(t, len(ids)-1, done)
	assert.Equal(t, 1, failed, "a failed write is reported and passed over, not retried forever")
	assert.Equal(t, 2, lister.calls)
	assert.ElementsMatch(t, ids, p.stored, "each risk is computed exactly once")
	assert.Equal(t, scoring.SmartFormulaVersion, p.version)
}

func TestRecomputeSmartScores_NotFound(t *testing.T) {
	// Nothing outdated: one query, nothing written. A risk deleted between the
	// listing and the computation counts as failed and stops nothing.
	tenant := uuid.New()
	p := &mockPersister{}
	done, failed, err := NewRecomputeSmartScoresUseCase(&outdatedLister{}, recomputeFixture(tenant, p)).
		Execute(context.Background(), tenant)
	require.NoError(t, err)
	assert.Zero(t, done+failed)
	assert.False(t, p.called)

	other := uuid.New()
	done, failed, err = NewRecomputeSmartScoresUseCase(
		&outdatedLister{byTenant: map[uuid.UUID][]uuid.UUID{other: {uuid.New()}}}, recomputeFixture(tenant, p)).
		Execute(context.Background(), other)
	require.NoError(t, err)
	assert.Zero(t, done)
	assert.Equal(t, 1, failed)

	_, _, err = NewRecomputeSmartScoresUseCase(&outdatedLister{err: errors.New("db down")}, recomputeFixture(tenant, p)).
		Execute(context.Background(), tenant)
	require.Error(t, err)
}

func TestRecomputeSmartScores_Unauthorized(t *testing.T) {
	lister := &outdatedLister{}
	_, _, err := NewRecomputeSmartScoresUseCase(lister, recomputeFixture(uuid.New(), &mockPersister{})).
		Execute(context.Background(), uuid.Nil)
	require.ErrorIs(t, err, domain.ErrUnauthorized)
	assert.Zero(t, lister.calls, "nothing is read for a nil tenant")
}

// The score replaced by the change of model stays available, before the risk is
// recomputed (still stored) and after (kept beside the new one).
func TestPreviousSmartScore(t *testing.T) {
	at, prev := time.Now(), 75.0
	for name, tc := range map[string]struct {
		risk domain.Risk
		want *scoring.PreviousSmartScore
	}{
		"never scored":                {domain.Risk{}, nil},
		"scored by the current model": {domain.Risk{SmartComputedAt: &at, SmartScore: 72, SmartFormulaVersion: scoring.SmartFormulaVersion}, nil},
		"stored by the former model": {domain.Risk{SmartComputedAt: &at, SmartScore: 75, SmartLevel: "critical"},
			&scoring.PreviousSmartScore{Score: 75, Criticality: "critical"}},
		"replaced": {domain.Risk{SmartComputedAt: &at, SmartScore: 72, SmartFormulaVersion: scoring.SmartFormulaVersion,
			SmartPreviousScore: &prev, SmartPreviousLevel: "critical"}, &scoring.PreviousSmartScore{Score: 75, Criticality: "critical"}},
	} {
		t.Run(name, func(t *testing.T) { assert.Equal(t, tc.want, previousSmartScore(&tc.risk)) })
	}
}
