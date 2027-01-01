// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package mitigation

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
)

// #1965: cancelling a mitigation takes a reason, and resuming it drops it.

func setStatus(plan *domain.Mitigation, tenant uuid.UUID, to domain.MitigationStatus, reason *string) error {
	return NewUpdateMitigationPlanUseCase(&reviewRepo{plan: plan}).Execute(UpdateMitigationPlanInput{
		TenantID: tenant, PlanID: plan.ID, Status: &to, CancelReason: reason,
	})
}

func TestCancelPlan_Success(t *testing.T) {
	plan, reason := planInReview(), "  Actif retiré "
	require.NoError(t, setStatus(plan, plan.TenantID, domain.MitigationCancelled, &reason))
	require.Equal(t, domain.MitigationCancelled, plan.Status)
	require.Equal(t, "Actif retiré", plan.CancelReason)

	require.NoError(t, setStatus(plan, plan.TenantID, domain.MitigationInProgress, nil))
	require.Empty(t, plan.CancelReason)
}

func TestCancelPlan_NeedsAReason(t *testing.T) {
	blank, long := "  ", strings.Repeat("é", domain.MaxClosureReason+1)
	for _, reason := range []*string{nil, &blank, &long} {
		plan := planInReview()
		require.ErrorIs(t, setStatus(plan, plan.TenantID, domain.MitigationCancelled, reason), domain.ErrValidation)
		require.Equal(t, domain.MitigationReview, plan.Status)
	}
}

func TestCancelPlan_NotFound(t *testing.T) {
	plan, reason := planInReview(), "x"
	missing := *plan
	missing.ID = uuid.New()
	err := NewUpdateMitigationPlanUseCase(&reviewRepo{plan: plan}).Execute(UpdateMitigationPlanInput{
		TenantID: plan.TenantID, PlanID: missing.ID, CancelReason: &reason,
	})
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestCancelPlan_Unauthorized(t *testing.T) {
	plan, reason := planInReview(), "x"
	require.ErrorIs(t, setStatus(plan, uuid.New(), domain.MitigationCancelled, &reason), domain.ErrNotFound)
	require.Equal(t, domain.MitigationReview, plan.Status)
}
