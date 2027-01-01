// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
)

// RenewAcceptanceInput is the payload of POST /risks/:id/acceptance/renew.
type RenewAcceptanceInput = TransitionRiskStateInput

// RenewAcceptance extends a residual-risk acceptance that still stands (#811).
//
// Renewing is a new decision, so it needs a new approved governance request:
// an approval decided before the current acceptance began was spent on it and
// is refused. Nobody can move the end date any other way — the update
// endpoint does not accept the acceptance fields at all.
//
// It shares the transition use case's ports (approvals, tenant policy, trail)
// because it is the same decision taken again, not a different one.
func (uc *TransitionRiskStateUseCase) RenewAcceptance(ctx context.Context, tenantID, riskID uuid.UUID, in RenewAcceptanceInput) (*LifecycleResult, error) {
	if err := validateComment(in.Comment); err != nil {
		return nil, err
	}
	r, err := uc.riskRepo.GetByID(ctx, riskID, tenantID)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, domain.NewNotFoundError("risk", riskID)
	}
	if r.State() != domain.StateResidualAccepted {
		return nil, domain.NewValidationError(fmt.Sprintf(
			"only an accepted residual risk can be renewed (risk is %s)", r.State()))
	}

	// Same guard as the transition, and the same honest refusal when it
	// cannot be checked.
	if _, reason, err := uc.evaluate(ctx, tenantID, r, domain.StateResidualAccepted, in.Locale); err != nil {
		return nil, err
	} else if reason != "" {
		return nil, domain.NewValidationError(reason)
	}
	approval, _, err := uc.approvals.AcceptanceApproval(ctx, tenantID, r.ID, r.AcceptedAt)
	if err != nil {
		return nil, err
	}
	if approval == nil {
		return nil, domain.NewValidationError("no unspent governance approval for this renewal")
	}

	now := uc.clock()
	expiresAt, err := uc.resolveExpiry(ctx, tenantID, now, in.AcceptanceExpiresAt, approval.Months)
	if err != nil {
		return nil, err
	}
	return uc.commit(ctx, lifecycleChange{
		tenantID:  tenantID,
		riskID:    riskID,
		decidedOn: lifecycleSnapshot(r),
		in:        in,
		apply: func(locked *domain.Risk) {
			locked.BeginAcceptance(now, expiresAt, *approval)
			locked.UpdatedAt = now
		},
		summary: func() string { return "residual risk acceptance renewed" },
	})
}
