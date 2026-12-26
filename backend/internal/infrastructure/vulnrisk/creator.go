// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// Package vulnrisk wires the vulnerability register to the Risk Register: a
// high-priority (P1 / CISA-KEV) vulnerability attributed to an asset is turned
// into a risk. It mirrors internal/ctimatch (the CVE→CPE→risk path) but starts
// from an already-prioritised, asset-linked Vulnerability row.
package vulnrisk

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
)

// RiskOpener scores a risk, links its asset and writes both
// (application/risk.OpenSystemRiskUseCase).
type RiskOpener interface {
	Execute(ctx context.Context, tenantID uuid.UUID, r *domain.Risk, assetID *uuid.UUID) error
}

// RiskCreator implements vulnerability.RiskProposer over GORM.
type RiskCreator struct {
	db     *gorm.DB
	opener RiskOpener
}

// NewRiskCreator builds a RiskCreator.
func NewRiskCreator(db *gorm.DB, opener RiskOpener) *RiskCreator {
	return &RiskCreator{db: db, opener: opener}
}

// ProposeFromVulnerability creates (once) a risk for the given vulnerability.
// Idempotent by (tenant, asset, cve) — or (tenant, asset, name) for non-CVE
// findings — so repeated scans/ingests never duplicate.
func (c *RiskCreator) ProposeFromVulnerability(ctx context.Context, tenantID uuid.UUID, v *domain.Vulnerability, reason string) (uuid.UUID, error) {
	if tenantID == uuid.Nil {
		return uuid.Nil, domain.NewForbiddenError("no tenant in context")
	}
	if v.AssetID == nil {
		return uuid.Nil, fmt.Errorf("vulnerability has no asset to attribute a risk to")
	}

	title := riskTitle(v)

	// Idempotency guard.
	guard := c.db.WithContext(ctx).
		Where("tenant_id = ? AND asset_id = ? AND source = ? AND deleted_at IS NULL",
			tenantID, *v.AssetID, domain.SourceScanAuto)
	if v.CVEID != "" {
		guard = guard.Where("source_cve_id = ?", v.CVEID)
	} else {
		guard = guard.Where("name = ?", title)
	}
	var existing domain.Risk
	err := guard.First(&existing).Error
	if err == nil {
		return existing.ID, nil
	}
	if err != gorm.ErrRecordNotFound {
		return uuid.Nil, fmt.Errorf("failed to check existing risk: %w", err)
	}

	prob, impact := vulnToProbabilityImpact(v)
	now := time.Now()

	desc := v.Description
	if v.RemediationHint != "" {
		desc = strings.TrimSpace(desc + "\n\nRecommended action: " + v.RemediationHint)
	}
	if v.KEV {
		desc = strings.TrimSpace("⚠ Listed in CISA KEV (known exploited).\n\n" + desc)
	}
	if v.PriorityExplanation != "" {
		desc = strings.TrimSpace(desc + "\n\nPrioritisation: " + v.PriorityExplanation)
	}

	risk := &domain.Risk{
		Name:          title,
		Title:         title,
		Description:   desc,
		Probability:   prob,
		Impact:        impact,
		CreatedBy:     uuid.Nil, // auto-generated, no human author
		Source:        domain.SourceScanAuto,
		Tags:          pq.StringArray{"vulnerability", "auto", string(v.Source)},
		TreatmentPlan: domain.RiskTreatment("mitigate"),
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// DRAFT, ALWAYS. A machine may propose a risk; it may not enter one into the
	// register as live work. An auto-created risk landing in an active state
	// would silently inflate the register, distort every posture number computed
	// from it, and assign work nobody agreed to — and it would do so on every
	// scan. SetState is used rather than assigning Status directly because it is
	// the single writer that keeps status and lifecycle_phase derived from the
	// state (see domain/risk_state.go).
	risk.SetState(domain.StateDraft)

	if v.CVEID != "" {
		cve := v.CVEID
		risk.SourceCVEID = &cve
	}
	// Tracked origin: which finding proposed this, and on what grounds.
	vulnID := v.ID
	risk.SourceVulnerabilityID = &vulnID
	risk.SourceRuleReason = reason

	if err := c.opener.Execute(ctx, tenantID, risk, v.AssetID); err != nil {
		return uuid.Nil, fmt.Errorf("failed to auto-create risk from vulnerability: %w", err)
	}
	return risk.ID, nil
}

// ---- helpers (kept local; mirror ctimatch semantics) ----------------------

func riskTitle(v *domain.Vulnerability) string {
	tag := v.CVEID
	if tag == "" {
		tag = strings.ToUpper(string(v.Source))
	}
	return fmt.Sprintf("[%s] %s", tag, shortDesc(v.Title))
}

// vulnToProbabilityImpact maps a vulnerability to the Score Engine scales
// (probability 0.0–1.0, impact 0.0–10.0). Impact tracks CVSS; probability is
// elevated for KEV (actively exploited) and available exploits.
func vulnToProbabilityImpact(v *domain.Vulnerability) (prob, impact float64) {
	impact = v.CVSSScore
	if impact <= 0 {
		switch strings.ToLower(string(v.Severity)) {
		case "critical":
			impact = 9.5
		case "high":
			impact = 7.5
		case "medium":
			impact = 5.0
		default:
			impact = 3.0
		}
	}
	if impact > 10 {
		impact = 10
	}
	switch {
	case v.KEV:
		prob = 0.9
	case v.ExploitAvailable:
		prob = 0.75
	case strings.EqualFold(string(v.Severity), "critical"):
		prob = 0.7
	case strings.EqualFold(string(v.Severity), "high"):
		prob = 0.55
	default:
		prob = 0.4
	}
	return prob, impact
}

func shortDesc(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "Vulnerability detected on asset"
	}
	if len(s) > 90 {
		return strings.TrimSpace(s[:90]) + "…"
	}
	return s
}
