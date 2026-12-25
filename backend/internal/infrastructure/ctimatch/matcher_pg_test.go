// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package ctimatch

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/audittrail"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/testsupport/systemrisktest"
)

func TestAutoRiskCreator_Postgres(t *testing.T) {
	systemrisktest.Postgres(t, func(db *gorm.DB) {
		scenarioOpen(t, db)
		scenarioUnusableAsset(t, db)
	})
}

// The sweep runs in the background: the audit plugin is installed and there is
// no request collector, so it appends to the chain itself.
func TestAutoRiskCreator_AuditPlugin_Postgres(t *testing.T) {
	systemrisktest.Postgres(t, func(db *gorm.DB) {
		// db is a transaction that will be rolled back; so are the entries.
		require.NoError(t, db.Use(audittrail.New(db).WithAppender(repository.NewGormAuditChainRepository(db))))

		scenarioOpen(t, db)
		scenarioUnusableAsset(t, db)

		tenant := uuid.New()
		asset := systemrisktest.Asset(t, db, tenant, domain.CriticalityLow)
		events := func() []domain.AuditEvent {
			var out []domain.AuditEvent
			require.NoError(t, db.Where("tenant_id = ?", tenant).Order("sequence").Find(&out).Error)
			return out
		}
		before := len(events())

		id, err := NewAutoRiskCreator(db, systemrisktest.Opener(db)).
			ProposeRiskFromCVE(context.Background(), tenant, asset, highCVE())
		require.NoError(t, err)
		systemrisktest.AssertStored(t, db, tenant, id, &asset)

		added := events()[before:]
		require.Len(t, added, 1, "one creation, nothing from the link write")
		assert.Equal(t, domain.AuditActionCreate, added[0].Action)
		assert.Equal(t, id.String(), added[0].EntityID)
	})
}
