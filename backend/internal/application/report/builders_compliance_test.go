// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package report

import (
	"archive/zip"
	"bytes"
	"context"
	"html"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
)

type fakeCompliance struct {
	ComplianceSource
	tenant   uuid.UUID
	fw       domain.ComplianceFramework
	controls []domain.ComplianceControl
	evidence map[uuid.UUID]int
}

func (f fakeCompliance) GetFrameworkByID(_ context.Context, id, tenant uuid.UUID) (*domain.ComplianceFramework, error) {
	if tenant != f.tenant || id != f.fw.ID {
		return nil, nil
	}
	return &f.fw, nil
}

func (f fakeCompliance) ListControlsByFramework(_ context.Context, tenant, _ uuid.UUID) ([]domain.ComplianceControl, error) {
	if tenant != f.tenant {
		return nil, nil
	}
	return f.controls, nil
}

func (f fakeCompliance) CountEvidencesByFramework(_ context.Context, tenant, _ uuid.UUID, _ time.Time) (map[uuid.UUID]int, error) {
	if tenant != f.tenant {
		return nil, nil
	}
	return f.evidence, nil
}

// One implemented control without evidence, two not implemented ones that have
// some: the evidence of the second kind must not hide the gap of the first.
func complianceFixture() (Sources, Request) {
	tenant, fw := uuid.New(), uuid.New()
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	req := execRequest(tenant, domain.ReportTypeComplianceByFramework)
	req.FrameworkID = fw
	return Sources{Compliance: fakeCompliance{
		tenant: tenant,
		fw:     domain.ComplianceFramework{ID: fw, Name: "ISO/IEC 27001", Version: "2022"},
		controls: []domain.ComplianceControl{
			{ID: a, ReferenceCode: "A.5.1", Name: "Policies", Status: domain.ControlStatusImplemented},
			{ID: b, ReferenceCode: "A.5.2", Name: "Roles", Status: domain.ControlStatusNotImplemented},
			{ID: c, ReferenceCode: "A.5.3", Name: "Duties", Status: domain.ControlStatusInProgress},
		},
		evidence: map[uuid.UUID]int{b: 1, c: 2},
	}}, req
}

// unzipText returns the text of every part of an Office file.
func unzipText(t *testing.T, doc []byte) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(doc), int64(len(doc)))
	require.NoError(t, err)
	var out strings.Builder
	for _, f := range zr.File {
		r, err := f.Open()
		require.NoError(t, err)
		b, err := io.ReadAll(r)
		require.NoError(t, err)
		require.NoError(t, r.Close())
		out.Write(b)
	}
	return html.UnescapeString(out.String())
}

func TestBuildCompliance_Success(t *testing.T) {
	for _, tc := range []struct {
		locale                                domain.ReportLocale
		title, notice, evidence, figure, body string
	}{
		{domain.ReportLocaleFR, "Rapport d'auto-évaluation — ISO/IEC 27001",
			"Établi à partir des déclarations de l'organisation. Ne constitue pas une certification.",
			"Ce rapport n'en évalue ni le contenu ni la suffisance.",
			"Déclarés mis en œuvre avec preuve valide",
			"1 contrôle(s) déclarés mis en œuvre ne sont pas justifiés"},
		{domain.ReportLocaleEN, "Self-assessment Report — ISO/IEC 27001",
			"Based on the organization's own declarations. This is not a certification.",
			"This report does not assess its content or sufficiency.",
			"Declared implemented with valid evidence",
			"1 control(s) declared implemented are not substantiated"},
	} {
		t.Run(string(tc.locale), func(t *testing.T) {
			src, req := complianceFixture()
			req.Locale = tc.locale
			c, err := Build(context.Background(), src, req, nil)
			require.NoError(t, err)

			assert.Equal(t, tc.title, c.Title)
			assert.Equal(t, "0 / 1", summaryValue(c, tc.figure))
			assert.Contains(t, strings.Join(c.Sections[0].Body, "\n"), tc.body)

			var printed []string
			for _, kv := range c.Meta {
				printed = append(printed, kv.Value)
			}
			assert.Contains(t, printed, tc.notice, "Meta is what the PDF prints")
			assert.Contains(t, strings.Join(printed, "\n"), tc.evidence)

			for _, f := range []domain.ReportFormat{domain.ReportFormatDOCX, domain.ReportFormatXLSX} {
				doc, err := c.Render(f, false)
				require.NoError(t, err)
				text := unzipText(t, doc)
				assert.Contains(t, text, tc.title, f)
				assert.Contains(t, text, tc.notice, f)
				assert.Contains(t, text, tc.evidence, f)
				assert.Contains(t, text, tc.figure, f)
				assert.Contains(t, text, "0 / 1", f)
			}
			pdf, err := c.Render(domain.ReportFormatPDF, false)
			require.NoError(t, err)
			assert.True(t, bytes.HasPrefix(pdf, []byte("%PDF-")))
		})
	}
}

func TestBuildCompliance_NotFound(t *testing.T) {
	src, req := complianceFixture()
	req.FrameworkID = uuid.New()
	_, err := Build(context.Background(), src, req, nil)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

// Another tenant's framework answers as if it did not exist.
func TestBuildCompliance_Unauthorized(t *testing.T) {
	src, req := complianceFixture()
	req.TenantID = uuid.New()
	_, err := Build(context.Background(), src, req, nil)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestTemplates_NeverClaimToAttest(t *testing.T) {
	for _, tpl := range all {
		for _, texts := range []map[domain.ReportLocale]string{tpl.Titles, tpl.Descriptions} {
			for l, s := range texts {
				for _, banned := range []string{"attestation", "officiel", "official"} {
					assert.NotContains(t, strings.ToLower(s), banned, "%s %s", tpl.Key, l)
				}
			}
		}
	}
}
