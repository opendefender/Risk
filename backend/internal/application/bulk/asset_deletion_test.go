// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package bulk

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
)

type announced struct {
	tenant uuid.UUID
	ids    []uuid.UUID
	calls  int
}

func (a *announced) AssetsDeleted(_ context.Context, tenantID uuid.UUID, ids []uuid.UUID) {
	a.calls++
	a.tenant, a.ids = tenantID, ids
}

func TestAnnounceDeletedAssets(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	tenant := uuid.New()
	a, b := store.seed(tenant, "a", "open"), store.seed(tenant, "b", "open")
	foreign := store.seed(uuid.New(), "foreign", "open")
	rec := &announced{}
	e, _ := newEngine(store)
	e.WithAfterApply(AnnounceDeletedAssets(rec))
	caller := Caller{TenantID: tenant, UserID: uuid.New()}
	del := domain.BulkChange{Action: domain.BulkActionDelete}

	_, err := e.Apply(ctx, caller, Request{IDs: []uuid.UUID{a}, Change: statusChange("closed")})
	require.NoError(t, err)
	assert.Zero(t, rec.calls, "only a deletion is announced")

	_, err = e.Apply(ctx, caller, Request{IDs: []uuid.UUID{a, foreign}, Change: del})
	require.ErrorIs(t, err, domain.ErrNotFound)
	assert.Zero(t, rec.calls, "a refused batch announces nothing")

	_, err = e.Apply(ctx, caller, Request{IDs: []uuid.UUID{a, b}, Change: del})
	require.NoError(t, err)
	assert.Equal(t, 1, rec.calls)
	assert.Equal(t, tenant, rec.tenant)
	assert.ElementsMatch(t, []uuid.UUID{a, b}, rec.ids)
}
