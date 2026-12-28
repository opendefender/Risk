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
	old := domain.ComplianceControl{ReferenceCode: "8.5", PackKey: iso27005Key, PackItemKey: "8.5", PackVersion: "1.0.0"}
	renamed, deleted := old, old
	renamed.ReferenceCode = "RTP"
	deleted.DeletedAt = gorm.DeletedAt{Valid: true}
	for name, tc := range map[string]struct {
		catalogKey string
		row        domain.ComplianceControl
	}{
		"row stamped 1.0.0":         {iso27005Key, old},
		"row renamed by the tenant": {iso27005Key, renamed},
		// Its tombstone would keep the new 8.5 from ever being created.
		"row deleted by the tenant": {iso27005Key, deleted},
		"row from before provenance": {"", domain.ComplianceControl{
			ReferenceCode: "8.5", Name: "Risk Treatment Plan", SourceReference: "ISO/IEC 27005:2022, Clause 8.5"}},
	} {
		t.Run(name, func(t *testing.T) {
			fw := &domain.ComplianceFramework{ID: uuid.New(), TenantID: uuid.New(), Name: "Mon 27005", CatalogKey: tc.catalogKey}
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
	for name, row := range map[string]domain.ComplianceControl{
		"re-import at the current version":    {ReferenceCode: "8.5", PackKey: iso27005Key, PackItemKey: "8.5", PackVersion: cat.ContentVersion},
		"old row whose code kept its meaning": {ReferenceCode: "8.1", PackKey: iso27005Key, PackItemKey: "8.1", PackVersion: "1.0.0"},
		"hand-made row":                       {ReferenceCode: "8.5", Name: "Our own rule"},
	} {
		t.Run(name, func(t *testing.T) {
			fw := &domain.ComplianceFramework{ID: uuid.New(), TenantID: uuid.New(), Name: "27005", CatalogKey: iso27005Key}
			_, res, err := importISO27005(t, fw, []domain.ComplianceControl{row})
			require.NoError(t, err)
			assert.Equal(t, 1, res.Skipped)
			assert.Equal(t, len(cat.Controls)-1, res.Imported)
		})
	}
}
