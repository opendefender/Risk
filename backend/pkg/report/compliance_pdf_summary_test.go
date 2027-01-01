// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package report

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/go-pdf/fpdf"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var textOp = regexp.MustCompile(`([\d.]+) Tf ET|BT ([\d.]+) [\d.]+ Td \((.*)\)Tj ET`)

// printedSpan returns where a text starts and ends on the page, in mm, as the
// PDF places it and at the font size in force.
func printedSpan(t *testing.T, stream, text string) (start, end float64) {
	t.Helper()
	size := 0.0
	for _, m := range textOp.FindAllStringSubmatch(stream, -1) {
		if m[1] != "" {
			size, _ = strconv.ParseFloat(m[1], 64)
			continue
		}
		if m[3] != text {
			continue
		}
		x, err := strconv.ParseFloat(m[2], 64)
		require.NoError(t, err)
		pdf := fpdf.New("P", "mm", "A4", "")
		pdf.SetFont("Arial", "", size)
		start = x * 25.4 / 72
		return start, start + pdf.GetStringWidth(pdf.UnicodeTranslatorFromDescriptor("")(text))
	}
	require.Failf(t, "text not printed", "%q", text)
	return 0, 0
}

// The four counts share one line of the summary card: none may leave the card
// or run into the next one (#1977).
func TestRenderCompliancePDF_CountsStayInsideTheSummaryCard(t *testing.T) {
	const cardRight = pageMarginLeft + usableWidth
	names := map[Locale][]string{
		LocaleFR: {"Mis en œuvre", "En cours", "Non mis en œuvre", "Non applicable"},
		LocaleEN: {"Implemented", "In progress", "Not implemented", "Not applicable"},
	}
	for locale, labels := range names {
		for _, n := range []int{0, 7, 88, 888, 8888} {
			t.Run(fmt.Sprintf("%s/%d", locale, n), func(t *testing.T) {
				out, err := RenderCompliancePDF(ComplianceReportData{
					Locale: locale, FrameworkName: "ISO/IEC 27001",
					Total: 4 * n, Applicable: 3 * n,
					Implemented: n, InProgress: n, NotImplemented: n, NotApplicable: n,
				})
				require.NoError(t, err)
				stream := printedText(t, out)

				previousEnd := 0.0
				for _, label := range labels {
					start, end := printedSpan(t, stream, fmt.Sprintf(" %s%s %d", label, labelsFor(locale).colon, n))
					// 3 mm of coloured square sits between two counts.
					assert.Greater(t, start-3, previousEnd, "%s overlaps the count before it", label)
					assert.Less(t, end, cardRight-1, "%s leaves the card", label)
					previousEnd = end
				}
			})
		}
	}
}
