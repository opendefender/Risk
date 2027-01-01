// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package ai

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/opendefender/openrisk/pkg/i18n"
)

// TemplateAdvisor writes a correct, board-appropriate narrative purely from the
// numbers, with no network call and no API key. It is deterministic: the same
// posture always yields the same prose. It is both the zero-config default and
// the fallback the use case drops to when the Claude call is unavailable.
type TemplateAdvisor struct{}

// NewTemplateAdvisor returns a ready-to-use deterministic advisor.
func NewTemplateAdvisor() *TemplateAdvisor { return &TemplateAdvisor{} }

func (a *TemplateAdvisor) Name() string { return "template" }

// GenerateBoardNarrative never returns an error — it is the safety net.
func (a *TemplateAdvisor) GenerateBoardNarrative(_ context.Context, p BoardPosture) (BoardNarrative, error) {
	if p.Locale.Normalize() == LocaleEN {
		return a.english(p), nil
	}
	return a.french(p), nil
}

// grade classifies the overall posture into a short qualitative label used to
// colour the tone of the summary. Thresholds mirror the compliance report's
// headline colour bands so the documents agree.
func (a *TemplateAdvisor) grade(p BoardPosture) (fr, en string) {
	switch {
	case p.RisksCritical == 0 && p.OverallCompliancePercent >= 80:
		return "maîtrisée", "well under control"
	case p.RisksCritical <= 2 && p.OverallCompliancePercent >= 50:
		return "globalement satisfaisante mais perfectible", "broadly acceptable but improvable"
	default:
		return "à renforcer en priorité", "in need of priority attention"
	}
}

func (a *TemplateAdvisor) french(p BoardPosture) BoardNarrative {
	org := p.OrganizationName
	if org == "" {
		org = "l'organisation"
	}
	gradeFR, _ := a.grade(p)

	exec := i18n.Agree(i18n.FR,
		"Ce rapport présente au conseil d'administration la posture de risque et de conformité %s pour la période de %s. "+
			"La situation d'ensemble est %s. À ce jour, le registre suit %d risque(s), dont %d de niveau critique et %d de niveau élevé. "+
			"Le niveau de conformité réglementaire consolidé atteint %.0f %%, et %s.",
		ofFR(org), p.PeriodLabel, gradeFR, p.RisksTotal, p.RisksCritical, p.RisksHigh, p.OverallCompliancePercent, exposureClauseFR(p))

	risk := i18n.Agree(i18n.FR,
		"Le registre des risques comprend %d risque(s) actif(s) : %d critique(s), %d élevé(s), %d moyen(s) et %d faible(s). ",
		p.RisksTotal, p.RisksCritical, p.RisksHigh, p.RisksMedium, p.RisksLow)
	if p.RisksCritical > 0 {
		risk += i18n.Agree(i18n.FR, "À traiter immédiatement, avec un plan de traitement : %d risque(s) critique(s). ", p.RisksCritical)
	} else {
		risk += "Aucun risque de niveau critique n'est ouvert, ce qui traduit une bonne maîtrise des menaces les plus graves. "
	}

	comp := fmt.Sprintf(
		"La conformité réglementaire consolidée se situe à %.0f %% des contrôles applicables mis en œuvre. ",
		p.OverallCompliancePercent)
	comp += a.frameworkSentenceFR(p.Frameworks)

	return BoardNarrative{
		ExecutiveSummary:     exec,
		RiskCommentary:       risk,
		ComplianceCommentary: comp,
		FinancialCommentary:  financialFR(p),
		Recommendations:      a.recommendationsFR(p),
	}
}

func (a *TemplateAdvisor) english(p BoardPosture) BoardNarrative {
	org := p.OrganizationName
	if org == "" {
		org = "the organization"
	}
	_, gradeEN := a.grade(p)

	exec := i18n.Agree(i18n.EN,
		"This report presents to the board of directors the risk and compliance posture of %s for the %s period. "+
			"The overall situation is %s. As of today, the register tracks %d risk(s), including %d critical and %d high. "+
			"Consolidated regulatory compliance stands at %.0f%%, and %s.",
		org, p.PeriodLabel, gradeEN, p.RisksTotal, p.RisksCritical, p.RisksHigh, p.OverallCompliancePercent, exposureClauseEN(p))

	risk := i18n.Agree(i18n.EN,
		"The risk register holds %d active risk(s): %d critical, %d high, %d medium and %d low. ",
		p.RisksTotal, p.RisksCritical, p.RisksHigh, p.RisksMedium, p.RisksLow)
	if p.RisksCritical > 0 {
		risk += i18n.Agree(i18n.EN, "To treat immediately, with a treatment plan: %d critical risk(s). ", p.RisksCritical)
	} else {
		risk += "No critical risk is open, reflecting good control over the most severe threats. "
	}

	comp := fmt.Sprintf(
		"Consolidated regulatory compliance stands at %.0f%% of applicable controls implemented. ",
		p.OverallCompliancePercent)
	comp += a.frameworkSentenceEN(p.Frameworks)

	return BoardNarrative{
		ExecutiveSummary:     exec,
		RiskCommentary:       risk,
		ComplianceCommentary: comp,
		FinancialCommentary:  financialEN(p),
		Recommendations:      a.recommendationsEN(p),
	}
}

// ofFR is "de" before a name, elided before a vowel: "d'Orange".
func ofFR(name string) string {
	if r, _ := utf8.DecodeRuneInString(name); strings.ContainsRune("aeiouyàâéèêëîïôùûAEIOUYÀÂÉÈÊËÎÏÔÙÛ", r) {
		return "d'" + name
	}
	return "de " + name
}

func exposureClauseFR(p BoardPosture) string {
	if !p.Exposure.Quantified() {
		return "l'exposition financière n'est pas quantifiée"
	}
	return fmt.Sprintf("l'exposition financière annuelle estimée s'établit à %s (%s)", p.Exposure.Label(false), p.Exposure.Coverage(false))
}

func exposureClauseEN(p BoardPosture) string {
	if !p.Exposure.Quantified() {
		return "the financial exposure is not quantified"
	}
	return fmt.Sprintf("the estimated annual financial exposure is %s (%s)", p.Exposure.Label(true), p.Exposure.Coverage(true))
}

func financialFR(p BoardPosture) string {
	if !p.Exposure.Quantified() {
		return fmt.Sprintf("Exposition non quantifiée : %s. Aucun risque actif n'a à la fois un montant de perte et une fréquence annuelle. "+
			"Renseignez-les dans l'onglet Financier de chaque risque pour obtenir une exposition.", p.Exposure.Coverage(false))
	}
	return fmt.Sprintf("L'exposition financière annuelle estimée est de %s, pour %s.", p.Exposure.Label(false), p.Exposure.Coverage(false))
}

func financialEN(p BoardPosture) string {
	if !p.Exposure.Quantified() {
		return fmt.Sprintf("Exposure not quantified: %s. No active risk has both a loss amount and an annual frequency. "+
			"Enter them in the Financial tab of each risk to obtain an exposure.", p.Exposure.Coverage(true))
	}
	return fmt.Sprintf("The estimated annual financial exposure is %s, for %s.", p.Exposure.Label(true), p.Exposure.Coverage(true))
}

// weakestFrameworks returns up to n frameworks with the lowest completion,
// deterministically ordered (by percent asc, then name).
func weakestFrameworks(fw []FrameworkPosture, n int) []FrameworkPosture {
	sorted := make([]FrameworkPosture, len(fw))
	copy(sorted, fw)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].PercentComplete != sorted[j].PercentComplete {
			return sorted[i].PercentComplete < sorted[j].PercentComplete
		}
		return sorted[i].Name < sorted[j].Name
	})
	if len(sorted) > n {
		sorted = sorted[:n]
	}
	return sorted
}

func (a *TemplateAdvisor) frameworkSentenceFR(fw []FrameworkPosture) string {
	if len(fw) == 0 {
		return "Aucun référentiel de conformité n'est encore suivi ; l'ajout d'un référentiel (ISO 27001, BCEAO, COBAC…) est recommandé pour structurer la démarche."
	}
	var parts []string
	for _, f := range weakestFrameworks(fw, 3) {
		parts = append(parts, fmt.Sprintf("%s (%.0f %%)", f.Name, f.PercentComplete))
	}
	return "Les référentiels les moins avancés sont : " + strings.Join(parts, ", ") + "."
}

func (a *TemplateAdvisor) frameworkSentenceEN(fw []FrameworkPosture) string {
	if len(fw) == 0 {
		return "No compliance framework is tracked yet; adding one (ISO 27001, BCEAO, COBAC…) is recommended to structure the effort."
	}
	var parts []string
	for _, f := range weakestFrameworks(fw, 3) {
		parts = append(parts, fmt.Sprintf("%s (%.0f%%)", f.Name, f.PercentComplete))
	}
	return "The least advanced frameworks are: " + strings.Join(parts, ", ") + "."
}

func (a *TemplateAdvisor) recommendationsFR(p BoardPosture) []string {
	var recs []string
	if p.RisksCritical > 0 {
		recs = append(recs, i18n.Agree(i18n.FR, "Traiter en priorité, sous 30 jours : %d risque(s) critique(s) (plan d'action, responsable, échéance).", p.RisksCritical))
	}
	if p.OverallCompliancePercent < 80 {
		recs = append(recs, "Renforcer la mise en œuvre des contrôles de conformité pour atteindre un socle d'au moins 80 %.")
	}
	if weak := weakestFrameworks(p.Frameworks, 1); len(weak) > 0 && weak[0].PercentComplete < 60 {
		recs = append(recs, fmt.Sprintf("Concentrer l'effort sur le référentiel « %s » (%.0f %%), le moins avancé.", weak[0].Name, weak[0].PercentComplete))
	}
	recs = append(recs, "Réviser ce rapport au prochain conseil et suivre l'évolution de l'exposition financière trimestre après trimestre.")
	return recs
}

func (a *TemplateAdvisor) recommendationsEN(p BoardPosture) []string {
	var recs []string
	if p.RisksCritical > 0 {
		recs = append(recs, i18n.Agree(i18n.EN, "Treat as top priority, within 30 days: %d critical risk(s) (action plan, owner, deadline).", p.RisksCritical))
	}
	if p.OverallCompliancePercent < 80 {
		recs = append(recs, "Strengthen compliance control implementation to reach a baseline of at least 80%.")
	}
	if weak := weakestFrameworks(p.Frameworks, 1); len(weak) > 0 && weak[0].PercentComplete < 60 {
		recs = append(recs, fmt.Sprintf("Focus effort on the \"%s\" framework (%.0f%%), the least advanced.", weak[0].Name, weak[0].PercentComplete))
	}
	recs = append(recs, "Review this report at the next board meeting and track financial exposure quarter over quarter.")
	return recs
}
