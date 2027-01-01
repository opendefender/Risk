// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package mitigation

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
)

// reorderRepo holds the sub-actions of one tenant; any other id is refused.
type reorderRepo struct {
	repository.MitigationSubActionRepository
	plan   uuid.UUID
	rows   map[uuid.UUID]*domain.MitigationSubAction
	writes int
}

func (r *reorderRepo) GetByIDWithMitigation(_ string, id uuid.UUID) (*domain.MitigationSubAction, *domain.Mitigation, error) {
	if s, ok := r.rows[id]; ok {
		return s, &domain.Mitigation{}, nil
	}
	return nil, nil, domain.ErrNotFound
}

func (r *reorderRepo) Update(string, *domain.MitigationSubAction) error { r.writes++; return nil }

func newReorderRepo() (*reorderRepo, uuid.UUID, uuid.UUID) {
	plan, a, b := uuid.New(), uuid.New(), uuid.New()
	return &reorderRepo{plan: plan, rows: map[uuid.UUID]*domain.MitigationSubAction{
		a: {ID: a, MitigationID: plan}, b: {ID: b, MitigationID: plan}}}, a, b
}

func TestReorderSubActions_Success(t *testing.T) {
	repo, a, b := newReorderRepo()
	require.NoError(t, NewReorderSubActionsUseCase(repo).Execute(ReorderSubActionsInput{
		TenantID: uuid.New(), PlanID: repo.plan, SubActions: []ReorderSubActionItem{{ID: a, Order: 2}, {ID: b, Order: 1}}}))
	require.Equal(t, 2, repo.rows[a].Order)
	require.Equal(t, 1, repo.rows[b].Order)
	require.Equal(t, 2, repo.writes)
}

// One id that is missing or another tenant's refuses the whole list (#1982).
func TestReorderSubActions_NotFound(t *testing.T) {
	repo, a, _ := newReorderRepo()
	err := NewReorderSubActionsUseCase(repo).Execute(ReorderSubActionsInput{
		TenantID: uuid.New(), PlanID: repo.plan, SubActions: []ReorderSubActionItem{{ID: a, Order: 2}, {ID: uuid.New(), Order: 1}}})
	require.ErrorIs(t, err, domain.ErrNotFound)
	require.Zero(t, repo.writes)
}

// The steps of a plan cannot be reordered under the id of another one.
func TestReorderSubActions_OtherPlan(t *testing.T) {
	repo, a, b := newReorderRepo()
	repo.rows[b].MitigationID = uuid.New()
	err := NewReorderSubActionsUseCase(repo).Execute(ReorderSubActionsInput{
		TenantID: uuid.New(), PlanID: repo.plan, SubActions: []ReorderSubActionItem{{ID: a, Order: 2}, {ID: b, Order: 1}}})
	require.ErrorIs(t, err, domain.ErrNotFound)
	require.Zero(t, repo.writes)
}

func TestReorderSubActions_Unauthorized(t *testing.T) {
	repo, a, _ := newReorderRepo()
	require.Error(t, NewReorderSubActionsUseCase(repo).Execute(ReorderSubActionsInput{
		SubActions: []ReorderSubActionItem{{ID: a, Order: 2}}}))
	require.Zero(t, repo.writes)
}
