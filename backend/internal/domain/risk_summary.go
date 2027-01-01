// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/pkg/crq"
)

// RiskSummary feeds the register header, the view tabs and the band pills
// (GET /risks/summary, #913).
type RiskSummary struct {
	// Views counts every view over the whole register, ignoring the view and
	// search the caller is looking at: a tab shows its own size.
	Views map[RiskView]int64 `json:"views"`
	// ByCriticality counts inside the selected view and search. The other list
	// filters are ignored so a band pill shows what picking it would add.
	ByCriticality map[CriticalityLevel]int64 `json:"by_criticality"`
	Active        RiskActiveSummary          `json:"active"`
}

// RiskActiveSummary is the not-closed part of the register, whole tenant.
type RiskActiveSummary struct {
	Count int64 `json:"count"`
	// ALEXAF is the summed annual loss expectancy, null when the tenant's plan
	// does not include financial quantification (never 0: 0 is a figure), and
	// null too while no active risk is quantified (Risk.IsQuantified). It adds
	// the quantified risks only; QuantifiedRisks out of Count says how many.
	ALEXAF *float64 `json:"ale_xaf"`
	// DataStatus and QuantifiedRisks are set only with the entitlement. They use
	// the financial summary's vocabulary: "ok" or "insufficient_data".
	DataStatus      string `json:"data_status,omitempty"`
	QuantifiedRisks *int64 `json:"quantified_risks,omitempty"`
	// FX is the organisation's display currency and the dated rate amounts are
	// converted at, so the register needs no other request to show them.
	FX *crq.FXReference `json:"fx,omitempty"`
}

// RiskExposureInput is what the per-risk ALE is computed from: the explicit
// SLE and ARO, and the loss components the SLE is composed from when there is
// no explicit SLE (#1867), so the register values a risk as
// GET /financial/summary does.
type RiskExposureInput struct {
	SLEXAF *float64
	ARO    *float64
	// SLE components (XAF, downtime in hours); nil when not entered.
	FinesXAF              *float64
	DataLossCostXAF       *float64
	OtherDirectCostXAF    *float64
	DowntimeHours         *float64
	HourlyDowntimeCostXAF *float64
	// Quantified is Risk.IsQuantified.
	Quantified bool
}

// RiskSummaryRepository reads the aggregates behind RiskSummary. Every method
// is scoped to the tenant it is given.
type RiskSummaryRepository interface {
	// ViewCounts counts every view over the tenant's register. userID resolves
	// the "mine" view.
	ViewCounts(ctx context.Context, tenantID, userID uuid.UUID) (map[RiskView]int64, error)
	// CriticalityCounts counts by criticality level inside a view and a search.
	CriticalityCounts(ctx context.Context, tenantID, userID uuid.UUID, view RiskView, search string) (map[CriticalityLevel]int64, error)
	// CountActive counts the tenant's risks that are not closed.
	CountActive(ctx context.Context, tenantID uuid.UUID) (int64, error)
	// ActiveExposureInputs returns the ALE inputs of every not-closed risk.
	ActiveExposureInputs(ctx context.Context, tenantID uuid.UUID) ([]RiskExposureInput, error)
}

// RiskTrendReader reads, for a page of risks in one batch, the snapshots the
// trend baseline is chosen from. It is tenant-scoped through the parent risk:
// risk_histories has no tenant column.
type RiskTrendReader interface {
	TrendSnapshots(ctx context.Context, tenantID uuid.UUID, riskIDs []uuid.UUID, cutoff time.Time) (map[uuid.UUID]TrendSnapshots, error)
}
