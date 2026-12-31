// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package ai

import (
	"context"
	"strings"
	"testing"
)

func TestTemplateAssistant_SuggestTreatmentPlan(t *testing.T) {
	a := NewTemplateAssistant()

	// Critical risk → mitigate strategy with a high-priority first action.
	plan, err := a.SuggestTreatmentPlan(context.Background(), RiskContext{
		Locale:      LocaleFR,
		Name:        "RDP exposé",
		Criticality: "critical",
		Probability: 0.6,
		Impact:      9,
		Score:       16.2,
		AssetName:   "srv-paie-01",
		AnnualLoss:  "76 225 EUR",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.RecommendedStrategy != "mitigate" {
		t.Fatalf("expected mitigate, got %q", plan.RecommendedStrategy)
	}
	if len(plan.Actions) == 0 || plan.Actions[0].Priority != "high" {
		t.Fatalf("expected a high-priority first action, got %+v", plan.Actions)
	}
	if !strings.Contains(plan.Summary, "srv-paie-01") {
		t.Fatalf("summary should mention the asset: %q", plan.Summary)
	}
	if !strings.Contains(plan.Summary, "76 225 EUR") {
		t.Fatalf("summary should state the annual loss in the organisation's currency: %q", plan.Summary)
	}

	// Low risk → accept strategy.
	low, _ := a.SuggestTreatmentPlan(context.Background(), RiskContext{Locale: LocaleEN, Name: "x", Criticality: "low"})
	if low.RecommendedStrategy != "accept" {
		t.Fatalf("expected accept for low risk, got %q", low.RecommendedStrategy)
	}
}

func TestTemplateAssistant_DetectEmergingRisks(t *testing.T) {
	a := NewTemplateAssistant()
	res, err := a.DetectEmergingRisks(context.Background(), IntelInput{
		Locale: LocaleFR,
		Source: "threat-intel",
		Text:   "A new ransomware strain is spreading via phishing emails exploiting CVE-2024-1234.",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// ransomware + phishing + cve- → at least 3 candidate risks.
	if len(res.Risks) < 3 {
		t.Fatalf("expected >=3 emerging risks, got %d: %+v", len(res.Risks), res.Risks)
	}
	for _, r := range res.Risks {
		if r.SuggestedProbability < 0 || r.SuggestedProbability > 1 {
			t.Fatalf("probability out of range: %v", r.SuggestedProbability)
		}
		if r.SuggestedImpact < 0 || r.SuggestedImpact > 10 {
			t.Fatalf("impact out of range: %v", r.SuggestedImpact)
		}
	}

	// Known-risk dedupe.
	deduped, _ := a.DetectEmergingRisks(context.Background(), IntelInput{
		Locale:     LocaleEN,
		Text:       "ransomware outbreak",
		KnownRisks: []string{"Ransomware exposure"},
	})
	for _, r := range deduped.Risks {
		if strings.EqualFold(r.Title, "Ransomware exposure") {
			t.Fatalf("known risk should have been deduped")
		}
	}
}

func TestTemplateAssistant_Answer(t *testing.T) {
	a := NewTemplateAssistant()

	// No context → honest "not found", never a fabricated answer.
	empty, _ := a.Answer(context.Background(), AssistantQuery{Locale: LocaleFR, Question: "?"})
	if len(empty.Sources) != 0 {
		t.Fatalf("expected no sources when no context")
	}

	// With snippets → grounded answer that cites the refs.
	ans, err := a.Answer(context.Background(), AssistantQuery{
		Locale:   LocaleEN,
		Question: "What are our AWS risks?",
		Snippets: []KnowledgeSnippet{
			{Kind: "risk", Ref: "RSK-1", Title: "Exposed S3 bucket", Detail: "public bucket on AWS"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ans.Sources) != 1 || ans.Sources[0] != "RSK-1" {
		t.Fatalf("expected the snippet ref as source, got %+v", ans.Sources)
	}
}

func TestTemplateAssistant_SummarizeAudit(t *testing.T) {
	a := NewTemplateAssistant()
	nar, err := a.SummarizeAudit(context.Background(), AuditContext{
		Locale:          LocaleFR,
		Title:           "Audit ISO 27001",
		Type:            "internal",
		FrameworkName:   "ISO 27001",
		TotalControls:   93,
		Implemented:     70,
		Gaps:            23,
		PercentComplete: 75.2,
		TopGaps:         []AuditGapItem{{Code: "A.8.8", Name: "Vuln mgmt", Status: "not_implemented"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(nar.ExecutiveSummary, "ISO 27001") {
		t.Fatalf("summary should mention the framework: %q", nar.ExecutiveSummary)
	}
	if len(nar.Recommendations) == 0 {
		t.Fatalf("expected recommendations")
	}
	if !strings.Contains(nar.Findings, "A.8.8") {
		t.Fatalf("findings should list the top gap: %q", nar.Findings)
	}
}

func TestTemplateAssistant_AnalyzeEvidence(t *testing.T) {
	a := NewTemplateAssistant()

	// Strong overlap + extracted content → satisfies with decent confidence.
	ok, err := a.AnalyzeEvidence(context.Background(), EvidenceContext{
		Locale:             LocaleEN,
		ControlCode:        "A.5.15",
		ControlName:        "Access control policy",
		ControlDescription: "policy access control review approval",
		EvidenceFilename:   "access-control-policy.pdf",
		EvidenceExcerpt:    "This access control policy defines review and approval of access.",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok.Verdict != "satisfies" {
		t.Fatalf("expected satisfies, got %q (conf %v)", ok.Verdict, ok.Confidence)
	}

	// No content, no overlap → insufficient, never a false satisfies.
	bad, _ := a.AnalyzeEvidence(context.Background(), EvidenceContext{
		Locale:           LocaleEN,
		ControlCode:      "A.5.15",
		ControlName:      "Access control policy",
		EvidenceFilename: "vacation-photos.zip",
	})
	if bad.Verdict == "satisfies" {
		t.Fatalf("must never say satisfies for an unrelated file")
	}
	if bad.Confidence > 0.5 {
		t.Fatalf("confidence should be low without content, got %v", bad.Confidence)
	}
}

// TemplateAssistant must satisfy the Assistant interface.
var _ Assistant = (*TemplateAssistant)(nil)

// #1863: the local plan used to propose MFA and segmentation for every risk,
// including a telecom link outage. Measures now follow the risk's own words.
func TestTemplateAssistant_TreatmentPlanFollowsTheRisk(t *testing.T) {
	a := NewTemplateAssistant()
	text := func(p TreatmentPlan) string {
		var b strings.Builder
		for _, act := range p.Actions {
			b.WriteString(act.Description + " ")
		}
		return b.String()
	}

	outage, _ := a.SuggestTreatmentPlan(context.Background(), RiskContext{
		Locale: LocaleFR, Name: "Panne du lien télécom", Description: "Coupure de la liaison opérateur vers l'agence", Criticality: "high",
	})
	got := text(outage)
	for _, banned := range []string{"MFA", "multifacteur", "segment"} {
		if strings.Contains(got, banned) {
			t.Fatalf("a link outage must not get %q: %s", banned, got)
		}
	}
	if !strings.Contains(got, "opérateur") || !strings.Contains(got, "bascule") {
		t.Fatalf("a link outage needs carrier redundancy and failover: %s", got)
	}
	if !strings.Contains(outage.Rationale, "disponibilité") {
		t.Fatalf("the rationale should name the theme: %s", outage.Rationale)
	}

	rdp, _ := a.SuggestTreatmentPlan(context.Background(), RiskContext{
		Locale: LocaleEN, Name: "Exposed RDP (no VPN)", Criticality: "critical",
	})
	if !strings.Contains(text(rdp), "multi-factor") {
		t.Fatalf("an access risk should get MFA: %s", text(rdp))
	}

	vague, _ := a.SuggestTreatmentPlan(context.Background(), RiskContext{
		Locale: LocaleFR, Name: "Risque stratégique", Criticality: "medium",
	})
	if strings.Contains(text(vague), "MFA") || strings.Contains(text(vague), "segmentation") {
		t.Fatalf("an unrecognised risk must not get technical guesses: %s", text(vague))
	}
	if !strings.Contains(vague.Rationale, "Aucun thème") {
		t.Fatalf("the rationale should say the plan stays general: %s", vague.Rationale)
	}
}

func TestMatchTreatmentTheme_WordBoundaries(t *testing.T) {
	// "backups" contains "ups"; it must not read as a power-supply risk.
	if th := matchTreatmentTheme(RiskContext{Name: "Missing backups"}); th != nil && th.key == "power" {
		t.Fatalf("backups matched the power theme")
	}
	if th := matchTreatmentTheme(RiskContext{Name: "Onduleur (UPS) défaillant"}); th == nil || th.key != "power" {
		t.Fatalf("UPS should match the power theme, got %+v", th)
	}
}

// Review of #1863: raw substrings sent "Powershell" to the power theme and
// "Accounting" to access. Keywords now match on word boundaries.
func TestMatchTreatmentTheme_NoFalseFriends(t *testing.T) {
	cases := []struct{ name, notKey, wantKey string }{
		{"Powershell abuse on admin servers", "power", ""},
		{"Firewall misconfiguration", "power", ""},
		{"Accounting fraud", "access", "fraud"},
		{"Panne électrique du datacenter", "", "power"},
		{"Fuite de données personnelles", "", "data"},
		{"Accès d'un prestataire non révoqué", "", ""},
	}
	for _, c := range cases {
		th := matchTreatmentTheme(RiskContext{Name: c.name})
		key := ""
		if th != nil {
			key = th.key
		}
		if c.notKey != "" && key == c.notKey {
			t.Errorf("%q must not select %q", c.name, c.notKey)
		}
		if c.wantKey != "" && key != c.wantKey {
			t.Errorf("%q: want %q, got %q", c.name, c.wantKey, key)
		}
	}
}
