// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// #2017 — the CSV export reads the register page by page. Risks that share a
// score need a fixed order, or a row moves between two pages and the file
// repeats one risk and misses another.
func TestRiskList_Success_TiedRowsKeepOneOrderAcrossPages(t *testing.T) {
	repo, db := setupRiskMitigationScope(t)
	tenantA, tenantB := uuid.New(), uuid.New()
	for range 12 {
		seedTxRisk(t, db, tenantA)
	}
	foreign := seedTxRisk(t, db, tenantB)
	require.NoError(t, db.Exec(`UPDATE risks SET score = 3, created_at = '2026-12-31 10:00:00'`).Error)

	for _, sort := range []string{"score", "created_at", "status"} {
		var ids []string
		for page := 1; page <= 3; page++ {
			res, err := repo.List(context.Background(), tenantA,
				domain.RiskQuery{Page: page, Limit: 5, SortBy: sort, SortOrder: "desc"})
			require.NoError(t, err)
			for _, r := range res.Data {
				ids = append(ids, r.ID.String())
			}
		}
		require.Len(t, ids, 12)
		assert.NotContains(t, ids, foreign.String())
		assert.IsIncreasing(t, ids, "%s: ties are broken by id", sort)
	}
}
