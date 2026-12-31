// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package report

import (
	"bytes"
	"compress/zlib"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// printedText inflates the page streams of a PDF and returns them as UTF-8, so
// a test reads what is printed and not what the label table holds.
func printedText(t *testing.T, doc []byte) string {
	t.Helper()
	var out strings.Builder
	for _, part := range bytes.Split(doc, []byte("stream\n")) {
		zr, err := zlib.NewReader(bytes.NewReader(part))
		if err != nil {
			continue
		}
		raw, err := io.ReadAll(zr)
		require.NoError(t, err)
		for _, b := range raw { // cp1252 matches Latin-1 for every letter asserted here
			if b == 0x9c {
				out.WriteRune('œ')
				continue
			}
			out.WriteRune(rune(b))
		}
	}
	require.NotEmpty(t, out.String())
	return out.String()
}

// BUG-008 (#1975): a report on 1 control out of 93 called itself an official
// attestation of compliance.
func TestRenderCompliancePDF_SaysItIsASelfAssessment(t *testing.T) {
	for _, tc := range []struct {
		locale Locale
		want   []string
	}{
		{LocaleFR, []string{
			"RAPPORT D'AUTO-ÉVALUATION",
			"Établi à partir des déclarations de l'organisation. Ne constitue pas une certification.",
			"Preuve valide : version en vigueur, au statut",
			"Contrôles déclarés mis en œuvre avec une preuve valide : 0 sur 1",
		}},
		{LocaleEN, []string{
			"SELF-ASSESSMENT REPORT",
			"Based on the organization's own declarations. This is not a certification.",
			"Valid evidence: current version, with the status",
			"Controls declared implemented with valid evidence: 0 of 1",
		}},
	} {
		t.Run(string(tc.locale), func(t *testing.T) {
			out, err := RenderCompliancePDF(ComplianceReportData{
				Locale: tc.locale, FrameworkName: "ISO/IEC 27001",
				Total: 93, Applicable: 93, Implemented: 1, NotImplemented: 92, PercentComplete: 100.0 / 93,
			})
			require.NoError(t, err)
			text := printedText(t, out)
			for _, w := range tc.want {
				assert.Contains(t, text, w)
			}
			for _, banned := range []string{"attestation", "officiel", "official"} {
				assert.NotContains(t, strings.ToLower(text), banned)
			}
		})
	}
}

// Every fixed string of every template in this package, not only the ones one
// sample document happens to print.
func TestReportTemplates_NeverClaimToAttest(t *testing.T) {
	for _, f := range []string{"compliance_pdf.go", "board_pdf.go", "generic_pdf.go", "office.go"} {
		src, err := os.ReadFile(f)
		require.NoError(t, err)
		for i, line := range strings.Split(string(src), "\n") {
			code, _, _ := strings.Cut(line, "//")
			for _, banned := range []string{"attestation", "officiel", "official"} {
				assert.NotContains(t, strings.ToLower(code), banned, "%s:%d", f, i+1)
			}
		}
	}
}
