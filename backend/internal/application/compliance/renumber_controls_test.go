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

// #1893: ISO 27005 content 2.0.0 gives five items another number. A framework
// holding the old rows is updated in place; no second framework is ever needed.

const iso27005Key = "iso27005-2022"

func importISO27005(t *testing.T, held ...domain.ComplianceControl) (*domain.CatalogImportPlan, *ImportCatalogResult, error) {
	t.Helper()
	fw := &domain.ComplianceFramework{ID: uuid.New(), TenantID: uuid.New(), Name: "Mon 27005", CatalogKey: iso27005Key}
	for i := range held {
		held[i].ID = uuid.New()
	}
	repo := mismatchRepo(t, fw, held)
	res, err := NewImportCatalogUseCase(repo).Execute(context.Background(), fw.TenantID, ImportCatalogInput{FrameworkID: fw.ID, CatalogKey: iso27005Key})
	if len(repo.appliedPlans) == 0 {
		return nil, res, err
	}
	return repo.appliedPlans[0], res, err
}

// oldRow is a row as content 1.0.0 shipped it.
func oldRow(code, name string) domain.ComplianceControl {
	cc := pkgcompliance.CatalogControl{ReferenceCode: code, Name: name, Description: "old text", SourceReference: "ISO/IEC 27005:2022, Clause " + code}
	pb := pkgcompliance.RequirementPackBase(cc)
	return domain.ComplianceControl{ReferenceCode: code, Name: name, Description: "old text", SourceReference: cc.SourceReference,
		Status: domain.ControlStatusImplemented, PackKey: iso27005Key, PackItemKey: code, PackVersion: "1.0.0", PackBase: &pb.JSON, PackBaseHash: &pb.Hash}
}

func legacyRow(code, name string) domain.ComplianceControl {
	c := oldRow(code, name)
	c.PackKey, c.PackItemKey, c.PackVersion, c.PackBase, c.PackBaseHash = "", "", "", nil, nil
	return c
}

func TestImportCatalog_Renumber_Success(t *testing.T) {
	cat, _ := pkgcompliance.Get(iso27005Key)
	names := map[string]string{}
	for _, cc := range cat.Controls {
		names[cc.ReferenceCode] = cc.Name
	}
	want := []RenumberedControl{{"6.3", "6.4"}, {"8.4", "8.5"}, {"8.5", "8.6.1"}, {"8.6", "8.6.3"}, {"10.2", "10.5"}}
	for name, row := range map[string]func(code, name string) domain.ComplianceControl{"with provenance": oldRow, "before provenance": legacyRow} {
		t.Run(name, func(t *testing.T) {
			plan, res, err := importISO27005(t, row("6.3", "Applying Risk Assessment"), row("8.4", "Producing a Statement of Applicability"),
				row("8.5", "Risk Treatment Plan"), row("8.6", "Residual Risk Acceptance"), row("10.2", "Monitoring and Review"))
			require.NoError(t, err)
			assert.Equal(t, want, res.Renumbered)
			assert.Equal(t, len(cat.Controls)-5, res.Imported)
			assert.Empty(t, plan.CatalogKey, "same framework, not restamped")

			codes := map[string]int{}
			for _, m := range plan.Moves {
				codes[m.After.ReferenceCode]++
				assert.Equal(t, m.Before.ID, m.After.ID)
				assert.Equal(t, domain.ControlStatusImplemented, m.After.Status)
				assert.Equal(t, names[m.After.ReferenceCode], m.After.Name)
				assert.Equal(t, "ISO/IEC 27005:2022, Clause "+m.After.ReferenceCode, m.After.SourceReference)
				assert.Equal(t, []string{iso27005Key, m.After.ReferenceCode, "2.0.0"}, []string{m.After.PackKey, m.After.PackItemKey, m.After.PackVersion})
				if m.Before.PackBase == nil {
					assert.Equal(t, "old text", m.After.Description, "cannot be told from an edit")
					assert.Nil(t, m.After.PackBase)
				} else {
					assert.NotEqual(t, "old text", m.After.Description)
				}
			}
			for _, c := range plan.Controls {
				codes[c.ReferenceCode]++
			}
			assert.Len(t, codes, len(cat.Controls))
			for code, n := range codes {
				assert.Equal(t, 1, n, code)
			}
		})
	}
}

func TestImportCatalog_Renumber_KeepsTenantEdits(t *testing.T) {
	row := oldRow("8.5", "Risk Treatment Plan")
	row.ReferenceCode, row.Name, row.Description = "RTP", "Notre plan", "Notre texte"
	plan, _, err := importISO27005(t, row)
	require.NoError(t, err)
	require.Len(t, plan.Moves, 1)
	a := plan.Moves[0].After
	assert.Equal(t, []string{"RTP", "Notre plan", "Notre texte", "8.6.1"}, []string{a.ReferenceCode, a.Name, a.Description, a.PackItemKey})
}

func TestImportCatalog_Renumber_KeepsAnEditedCitationWithoutProvenance(t *testing.T) {
	row := legacyRow("8.5", "Risk Treatment Plan")
	row.SourceReference = "Politique interne 12"
	plan, _, err := importISO27005(t, row)
	require.NoError(t, err)
	require.Len(t, plan.Moves, 1)
	assert.Equal(t, "8.6.1", plan.Moves[0].After.ReferenceCode)
	assert.Equal(t, "Politique interne 12", plan.Moves[0].After.SourceReference)
}

// The old and the new 6.3 have the same name. A framework exported at the current
// version and imported from the file has no provenance, and must not move.
func TestImportCatalog_Renumber_FrameworkFromAnExportedFileStays(t *testing.T) {
	cat, _ := pkgcompliance.Get(iso27005Key)
	fromFile := func(code, description string) domain.ComplianceControl {
		for _, cc := range cat.Controls {
			if cc.ReferenceCode == code {
				if description == "" {
					description = cc.Description
				}
				return domain.ComplianceControl{ReferenceCode: code, Name: cc.Name, Description: description, SourceReference: cc.SourceReference}
			}
		}
		t.Fatal(code)
		return domain.ComplianceControl{}
	}
	for name, rows := range map[string][]domain.ComplianceControl{
		"text as shipped, 6.4 deleted since": {fromFile("6.3", "")},
		"text edited, 6.4 held":              {fromFile("6.3", "Notre texte"), fromFile("6.4", "")},
	} {
		t.Run(name, func(t *testing.T) {
			plan, _, err := importISO27005(t, rows...)
			require.NoError(t, err)
			assert.Empty(t, plan.Moves)
		})
	}
}

// The tenant deleted the old 8.4 (Statement of Applicability). Today's 8.4 is
// another item and is created; the deleted item, now 8.5, stays deleted.
func TestImportCatalog_Renumber_DeletedRowFollowsItsItem(t *testing.T) {
	row := oldRow("8.4", "Producing a Statement of Applicability")
	row.DeletedAt = gorm.DeletedAt{Valid: true}
	plan, res, err := importISO27005(t, row)
	require.NoError(t, err)
	require.Len(t, plan.Moves, 1)
	assert.Empty(t, res.Renumbered, "nothing visible was renumbered")
	created := map[string]bool{}
	for _, c := range plan.Controls {
		created[c.ReferenceCode] = true
	}
	assert.True(t, created["8.4"])
	assert.False(t, created["8.5"])
}

func TestImportCatalog_Renumber_NothingToMove(t *testing.T) {
	cat, _ := pkgcompliance.Get(iso27005Key)
	current := oldRow("8.5", "x")
	current.PackVersion = cat.ContentVersion
	for name, row := range map[string]domain.ComplianceControl{
		"already at the current version":     current,
		"code kept its meaning":              oldRow("8.1", "General Risk Treatment Approach"),
		"hand-made row":                      {ReferenceCode: "8.5", Name: "Our own rule"},
		"current row carried by a file":      legacyRow("8.5", "Producing a Statement of Applicability"),
		"row of another code, no provenance": legacyRow("7.1", "General Risk Assessment Approach"),
	} {
		t.Run(name, func(t *testing.T) {
			plan, res, err := importISO27005(t, row)
			require.NoError(t, err)
			assert.Empty(t, plan.Moves)
			assert.Equal(t, len(cat.Controls)-1, res.Imported)
		})
	}
}

func TestImportCatalog_Renumber_Conflict_NeverGuesses(t *testing.T) {
	ownCode := oldRow("8.4", "Producing a Statement of Applicability")
	ownCode.ReferenceCode = "6.4"
	for name, tc := range map[string]struct {
		rows []domain.ComplianceControl
		code string
	}{
		"new code taken by a hand-made row":   {[]domain.ComplianceControl{oldRow("6.3", "Applying Risk Assessment"), {ReferenceCode: "6.4", Name: "Nos critères"}}, "6.4"},
		"new code kept by another moving row": {[]domain.ComplianceControl{oldRow("6.3", "Applying Risk Assessment"), ownCode}, "6.4"},
		"renamed row without provenance":      {[]domain.ComplianceControl{legacyRow("8.5", "Notre plan")}, "8.5"},
	} {
		t.Run(name, func(t *testing.T) {
			plan, _, err := importISO27005(t, tc.rows...)
			require.ErrorIs(t, err, domain.ErrConflict)
			assert.Equal(t, ReasonCatalogRenumbering, domain.ReasonFromError(err))
			assert.Contains(t, domain.MessageFromError(err), tc.code)
			assert.Nil(t, plan, "nothing written")
		})
	}
}
