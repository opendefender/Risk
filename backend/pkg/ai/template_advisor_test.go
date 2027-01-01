// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package ai

import (
	"context"
	"strings"
	"testing"

	"github.com/opendefender/openrisk/pkg/crq"
)

func exposureOf(amount float64, quantified, total int) crq.Exposure {
	return crq.Exposure{Amount: &amount, AmountXAF: &amount, Currency: crq.CurrencyXAF, QuantifiedRisks: quantified, TotalRisks: total}
}

func samplePosture(loc Locale) BoardPosture {
	return BoardPosture{
		Locale:                   loc,
		OrganizationName:         "Banque Atlantique",
		PeriodLabel:              "Juillet 2026",
		RisksCritical:            2,
		RisksHigh:                5,
		RisksMedium:              8,
		RisksLow:                 3,
		RisksTotal:               18,
		Exposure:                 exposureOf(175_000_000, 7, 18),
		OverallCompliancePercent: 62,
		Frameworks: []FrameworkPosture{
			{Name: "ISO 27001", Version: "2022", Total: 93, Applicable: 93, Implemented: 60, PercentComplete: 64},
			{Name: "BCEAO", Version: "", Total: 35, Applicable: 35, Implemented: 14, PercentComplete: 40},
		},
	}
}

func TestTemplateAdvisor_Deterministic(t *testing.T) {
	adv := NewTemplateAdvisor()
	p := samplePosture(LocaleFR)

	a, err := adv.GenerateBoardNarrative(context.Background(), p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b, _ := adv.GenerateBoardNarrative(context.Background(), p)
	if a.ExecutiveSummary != b.ExecutiveSummary || len(a.Recommendations) != len(b.Recommendations) {
		t.Errorf("advisor is not deterministic")
	}
}

func TestTemplateAdvisor_FR_MentionsKeyFigures(t *testing.T) {
	adv := NewTemplateAdvisor()
	n, err := adv.GenerateBoardNarrative(context.Background(), samplePosture(LocaleFR))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(n.ExecutiveSummary, "175 000 000 FCFA") {
		t.Errorf("executive summary should mention the FCFA exposure, got: %q", n.ExecutiveSummary)
	}
	if !strings.Contains(n.ExecutiveSummary, "Banque Atlantique") {
		t.Errorf("executive summary should mention the organization")
	}
	if len(n.Recommendations) == 0 {
		t.Errorf("expected at least one recommendation")
	}
	// 2 critical risks + 62%% compliance => at least the critical-risk and the
	// 80%%-baseline recommendations should appear.
	if len(n.Recommendations) < 2 {
		t.Errorf("expected several recommendations for a weak posture, got %d", len(n.Recommendations))
	}
}

func TestTemplateAdvisor_EN(t *testing.T) {
	adv := NewTemplateAdvisor()
	n, err := adv.GenerateBoardNarrative(context.Background(), samplePosture(LocaleEN))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(n.ExecutiveSummary, "board of directors") {
		t.Errorf("EN summary should be in English, got: %q", n.ExecutiveSummary)
	}
}

func TestTemplateAdvisor_NoCriticalNoFrameworks(t *testing.T) {
	adv := NewTemplateAdvisor()
	p := BoardPosture{Locale: LocaleFR, PeriodLabel: "Août 2026", OverallCompliancePercent: 90}
	n, err := adv.GenerateBoardNarrative(context.Background(), p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(n.RiskCommentary, "Aucun risque de niveau critique") {
		t.Errorf("expected the no-critical-risk sentence, got: %q", n.RiskCommentary)
	}
	if !strings.Contains(n.ComplianceCommentary, "Aucun référentiel") {
		t.Errorf("expected the no-framework sentence, got: %q", n.ComplianceCommentary)
	}
}

func TestNewAdvisor_FallsBackToTemplateWithoutKey(t *testing.T) {
	if got := NewAdvisor("", ""); got.Name() != "template" {
		t.Errorf("without an API key NewAdvisor should return the template advisor, got %q", got.Name())
	}
	if got := NewAdvisor("sk-test", ""); got.Name() == "template" {
		t.Errorf("with an API key NewAdvisor should return the Claude advisor")
	}
}

// Nothing quantified: not one amount in the narrative, in either language.
func TestTemplateAdvisor_NotQuantified(t *testing.T) {
	for loc, want := range map[Locale]string{
		LocaleFR: "Exposition non quantifiée : 18 risques à chiffrer",
		LocaleEN: "Exposure not quantified: 18 risks to quantify",
	} {
		p := samplePosture(loc)
		p.Exposure = crq.Exposure{TotalRisks: 18, Currency: crq.CurrencyEUR}
		n, err := NewTemplateAdvisor().GenerateBoardNarrative(context.Background(), p)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(n.FinancialCommentary, want) {
			t.Errorf("%s: commentary = %q", loc, n.FinancialCommentary)
		}
		if n.HasForeignAmount(p) {
			t.Errorf("%s: an amount appears in %+v", loc, n)
		}
	}
}

func TestHasForeignAmount(t *testing.T) {
	quantified := samplePosture(LocaleFR)
	none := samplePosture(LocaleFR)
	none.Exposure = crq.Exposure{TotalRisks: 18}
	cases := []struct {
		text string
		p    BoardPosture
		want bool
	}{
		{"L'exposition est de 175 000 000 FCFA.", quantified, false},
		{"L'exposition est de 175\u00a0000\u202f000 FCFA.", quantified, false},
		{"Soit environ 175 millions de FCFA.", quantified, true},
		{"L'exposition est de 175 000 000 FCFA.", none, true},
		{"Un incident moyen coûte 4,5 M€.", none, true},
		{"About $2 per record.", none, true},
		{"Budget de 20 k€ à prévoir.", none, true},
		{"Une exposition d'environ 103,5 M FCFA.", none, true},
		{"Soit 2 Md FCFA.", none, true},
		{"Soit 3 Mds FCFA.", none, true},
		{"Soit 103 MFCFA.", none, true},
		{"About FCFA 103,500,000.", none, true},
		{"Environ XAF 5 000 000.", none, true},
		{"About EUR 200,000.", none, true},
		{"About EUR 2.5M.", none, true},
		{"Environ 200 k EUR.", none, true},
		{"Environ 0,2 M EUR.", none, true},
		{"About USD 1.2M.", none, true},
		{"About 3 bn USD.", none, true},
		{"Environ 250 000 francs CFA.", none, true},
		{"Environ 103 500 000 F.", none, true},
		{"Environ **5 000** EUR.", none, true},
		{"Environ 5 000 (FCFA).", none, true},
		{"FCFA : 5 000.", none, true},
		{"Environ cinq millions.", none, true},
		{"Exposition en 2026 (175 000 000 FCFA).", quantified, false},
		{"Environ dix millions de francs CFA.", none, true},
		{"About 2 trillion naira.", none, true},
		{"Environ 12 000 CHF ou 5 000 CAD.", none, true},
		{"Environ 41 327 DT.", none, true},
		{"Environ 1 860 000 DA.", none, true},
		{"Environ 3 MDA.", none, true},
		{"Environ 19 659 $CA.", none, true},
		{"About 5,000 Canadian dollars.", none, true},
		{"About 5,000 Tunisian dinars.", none, true},
		{"4 Canadian sites, 2 dates en 2026, 12 données.", none, false},
		{"L'exposition est de 1 175 000 000 FCFA.", quantified, true},
		{"En 2026, 175 000 000 FCFA sont exposés.", quantified, false},
		{"175 000 000 FCFA, dont 40 M FCFA à court terme.", quantified, true},
		{"18 risques suivis, conformité à 62 %, sous 3 mois, ISO 27001.", none, false},
		{"14 mesures en 2026, dont 3 marquées urgentes.", none, false},
	}
	for _, tc := range cases {
		if got := (BoardNarrative{RiskCommentary: tc.text}).HasForeignAmount(tc.p); got != tc.want {
			t.Errorf("%q: got %v, want %v", tc.text, got, tc.want)
		}
	}
}

// A count of one reads in the singular, and "de" elides before a vowel (#1980).
func TestTemplateAdvisor_CountsAgree(t *testing.T) {
	p := BoardPosture{OrganizationName: "Orange", PeriodLabel: "janvier 2027", RisksTotal: 1, RisksCritical: 1, Locale: LocaleFR}
	fr, _ := NewTemplateAdvisor().GenerateBoardNarrative(context.Background(), p)
	p.Locale = LocaleEN
	en, _ := NewTemplateAdvisor().GenerateBoardNarrative(context.Background(), p)
	for _, n := range []BoardNarrative{fr, en} {
		all := n.ExecutiveSummary + n.RiskCommentary + strings.Join(n.Recommendations, " ")
		if strings.Contains(all, "(s)") {
			t.Errorf("a count does not agree: %s", all)
		}
	}
	if !strings.Contains(fr.ExecutiveSummary, "d'Orange") || !strings.Contains(fr.RiskCommentary, "comprend 1 risque actif : 1 critique, 0 élevé") {
		t.Errorf("unexpected French: %s %s", fr.ExecutiveSummary, fr.RiskCommentary)
	}
	if !strings.Contains(en.RiskCommentary, "holds 1 active risk: 1 critical") {
		t.Errorf("unexpected English: %s", en.RiskCommentary)
	}
}
