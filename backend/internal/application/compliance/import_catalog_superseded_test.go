// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	pkgcompliance "github.com/opendefender/openrisk/pkg/compliance"
)

// #1893: ISO 27005 content 2.0.0 gives 6.3, 8.4, 8.5 and 10.2 another meaning. A
// framework holding the old rows is refused, never completed.

const iso27005Key = "iso27005-2022"

func importISO27005(t *testing.T, fw *domain.ComplianceFramework, held []domain.ComplianceControl) (*MockComplianceRepository, *ImportCatalogResult, error) {
	t.Helper()
	repo := mismatchRepo(t, fw, held)
	res, err := NewImportCatalogUseCase(repo).Execute(context.Background(), fw.TenantID, ImportCatalogInput{FrameworkID: fw.ID, CatalogKey: iso27005Key})
	return repo, res, err
}

func TestImportCatalog_Conflict_FrameworkHoldsOldNumbering(t *testing.T) {
	for name, tc := range map[string]struct {
		fwVersion string
		row       domain.ComplianceControl
	}{
		"row stamped 1.0.0":          {"1.0.0", domain.ComplianceControl{ReferenceCode: "8.5", PackKey: iso27005Key, PackItemKey: "8.5", PackVersion: "1.0.0"}},
		"row renamed by the tenant":  {"1.0.0", domain.ComplianceControl{ReferenceCode: "RTP", PackKey: iso27005Key, PackItemKey: "8.5", PackVersion: "1.0.0"}},
		"row from before provenance": {"", domain.ComplianceControl{ReferenceCode: "10.2"}},
	} {
		t.Run(name, func(t *testing.T) {
			fw := &domain.ComplianceFramework{ID: uuid.New(), TenantID: uuid.New(), Name: "Mon 27005", CatalogKey: iso27005Key, CatalogContentVersion: tc.fwVersion}
			repo, _, err := importISO27005(t, fw, []domain.ComplianceControl{tc.row})

			require.ErrorIs(t, err, domain.ErrConflict)
			assert.Equal(t, ReasonCatalogSuperseded, domain.ReasonFromError(err))
			assert.Contains(t, domain.MessageFromError(err), "Mon 27005")
			assert.Empty(t, repo.appliedPlans, "nothing written")
		})
	}
}

func TestImportCatalog_Success_NoOldNumberingHeld(t *testing.T) {
	cat, _ := pkgcompliance.Get(iso27005Key)
	for name, tc := range map[string]struct {
		key, version string
		row          domain.ComplianceControl
		skipped      int
	}{
		"re-import at the current version":    {iso27005Key, cat.ContentVersion, domain.ComplianceControl{ReferenceCode: "8.5", PackKey: iso27005Key, PackItemKey: "8.5", PackVersion: cat.ContentVersion}, 1},
		"old row whose code kept its meaning": {iso27005Key, "1.0.0", domain.ComplianceControl{ReferenceCode: "8.1", PackKey: iso27005Key, PackItemKey: "8.1", PackVersion: "1.0.0"}, 1},
		"hand-made row, unstamped framework":  {"", "", domain.ComplianceControl{ReferenceCode: "8.5"}, 1},
		"old row the tenant deleted":          {iso27005Key, "1.0.0", domain.ComplianceControl{ReferenceCode: "8.5", PackKey: iso27005Key, PackItemKey: "8.5", PackVersion: "1.0.0", DeletedAt: gorm.DeletedAt{Valid: true}}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			fw := &domain.ComplianceFramework{ID: uuid.New(), TenantID: uuid.New(), Name: "27005", CatalogKey: tc.key, CatalogContentVersion: tc.version}
			_, res, err := importISO27005(t, fw, []domain.ComplianceControl{tc.row})
			require.NoError(t, err)
			assert.Equal(t, tc.skipped, res.Skipped)
			assert.Equal(t, len(cat.Controls)-tc.skipped, res.Imported)
		})
	}
}
