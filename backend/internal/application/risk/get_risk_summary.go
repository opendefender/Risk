// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"math"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/crq"
)

// FinancialEntitlement answers whether a tenant's plan includes financial
// quantification, the gate on every ALE figure.
type FinancialEntitlement interface {
	HasFinancialQuantification(ctx context.Context, tenantID uuid.UUID) (bool, error)
}

// GetRiskSummaryUseCase backs GET /risks/summary (#913).
type GetRiskSummaryUseCase struct {
	repo        domain.RiskSummaryRepository
	quantifier  *crq.Quantifier
	entitlement FinancialEntitlement
	presenters  *FinancialPresenterFactory // optional; nil → XAF
}

// NewGetRiskSummaryUseCase builds the use case. A nil entitlement means the
// deployment has no plan gate (the route-level gates behave the same way); a nil
// quantifier cannot produce an ALE, so the figure stays null.
func NewGetRiskSummaryUseCase(repo domain.RiskSummaryRepository, q *crq.Quantifier, ent FinancialEntitlement) *GetRiskSummaryUseCase {
	return &GetRiskSummaryUseCase{repo: repo, quantifier: q, entitlement: ent}
}

// WithPresenters attaches the tenant currency and rate.
func (uc *GetRiskSummaryUseCase) WithPresenters(f *FinancialPresenterFactory) *GetRiskSummaryUseCase {
	uc.presenters = f
	return uc
}

// Execute computes the summary for the tenant. tenantID == uuid.Nil is
// unauthenticated (401): the fail-closed answer, never "all tenants".
//
// ale_xaf is null unless the plan has financial quantification; when the
// entitlement cannot be read it is null too, because a figure shown by mistake
// cannot be taken back. With the entitlement it is still null while fewer than
// MinQuantifiedRisks active risks are quantified, and the sum holds those risks
// only (ADR 0019).
func (uc *GetRiskSummaryUseCase) Execute(ctx context.Context, tenantID, userID uuid.UUID, view domain.RiskView, search string) (*domain.RiskSummary, error) {
	if tenantID == uuid.Nil {
		return nil, domain.NewUnauthorizedError("tenant required")
	}
	if view == "" {
		view = domain.RiskViewAll
	}

	views, err := uc.repo.ViewCounts(ctx, tenantID, userID)
	if err != nil {
		return nil, domain.NewInternalError("failed to count risk views")
	}
	bands, err := uc.repo.CriticalityCounts(ctx, tenantID, userID, view, search)
	if err != nil {
		return nil, domain.NewInternalError("failed to count risks by criticality")
	}

	summary := &domain.RiskSummary{Views: views, ByCriticality: bands}

	// The display currency is a setting of the organisation, not a paid feature:
	// the form that takes the amounts needs it on every plan.
	fx := uc.presenters.For(ctx, tenantID).FX()

	if uc.canQuantify(ctx, tenantID) {
		inputs, err := uc.repo.ActiveExposureInputs(ctx, tenantID)
		if err != nil {
			return nil, domain.NewInternalError("failed to read active risk exposure")
		}
		var total float64
		var quantified int64
		for _, in := range inputs {
			if !in.Quantified {
				continue
			}
			ale, _ := uc.quantifier.AnnualLoss(exposureFinancialInputs(in))
			total += ale
			quantified++
		}
		active := domain.RiskActiveSummary{
			Count:           int64(len(inputs)),
			QuantifiedRisks: &quantified,
			DataStatus:      FinancialDataOK,
			FX:              fx,
		}
		if quantified < MinQuantifiedRisks {
			active.DataStatus = FinancialDataInsufficient
		} else {
			total = math.Round(total*100) / 100
			active.ALEXAF = &total
		}
		summary.Active = active
		return summary, nil
	}

	n, err := uc.repo.CountActive(ctx, tenantID)
	if err != nil {
		return nil, domain.NewInternalError("failed to count active risks")
	}
	summary.Active = domain.RiskActiveSummary{Count: n, FX: fx}
	return summary, nil
}

// exposureFinancialInputs maps a register exposure row onto the CRQ inputs,
// with the loss components, so a risk carrying only fines, downtime or a
// data-loss cost is valued by its composed SLE, as on GET /analytics/financial
// (#1867).
func exposureFinancialInputs(in domain.RiskExposureInput) crq.FinancialInputs {
	return crq.FinancialInputs{
		SLEXAF:                in.SLEXAF,
		ARO:                   in.ARO,
		DowntimeHours:         in.DowntimeHours,
		HourlyDowntimeCostXAF: in.HourlyDowntimeCostXAF,
		DataLossCostXAF:       in.DataLossCostXAF,
		FinesXAF:              in.FinesXAF,
		OtherDirectCostXAF:    in.OtherDirectCostXAF,
	}
}

func (uc *GetRiskSummaryUseCase) canQuantify(ctx context.Context, tenantID uuid.UUID) bool {
	if uc.quantifier == nil {
		return false
	}
	if uc.entitlement == nil {
		return true
	}
	ok, err := uc.entitlement.HasFinancialQuantification(ctx, tenantID)
	return err == nil && ok
}
