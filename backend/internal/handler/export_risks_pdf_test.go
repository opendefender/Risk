// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"bytes"
	"testing"

	"github.com/opendefender/openrisk/internal/domain"
)

// The built-in PDF fonts are cp1252. Text handed over as UTF-8 prints "Ã‰" for "É".
func TestBuildRisksPDF_EncodesAccents(t *testing.T) {
	pdf := buildRisksPDF([]domain.Risk{{
		Title:  "Fuite de données",
		Assets: []*domain.Asset{{Name: "Hôpital"}},
	}})
	pdf.SetCompression(false)
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		t.Fatalf("output: %v", err)
	}
	for _, want := range []string{"\xc9valuation", "Impact\xe9s", "donn\xe9es", "H\xf4pital"} {
		if !bytes.Contains(buf.Bytes(), []byte(want)) {
			t.Errorf("PDF does not contain %q in cp1252", want)
		}
	}
}
