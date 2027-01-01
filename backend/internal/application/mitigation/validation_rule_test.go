// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).
package mitigation

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
)

// #2001: a plan is finished through a validation, and only then.

func patch(plan *domain.Mitigation, in UpdateMitigationPlanInput) error {
	in.TenantID, in.PlanID = plan.TenantID, plan.ID
	return NewUpdateMitigationPlanUseCase(&reviewRepo{plan: plan}).Execute(in)
}

func validatedPlan() *domain.Mitigation {
	plan, by, at := planInReview(), uuid.New(), time.Now()
	plan.Submit(plan.CreatedBy, at)
	plan.Status, plan.ApprovedBy, plan.ApprovedAt = domain.MitigationDone, &by, &at
	return plan
}

func TestUpdatePlan_DoneIsRefused(t *testing.T) {
	done := domain.MitigationDone
	plan := planInReview()
	err := patch(plan, UpdateMitigationPlanInput{Status: &done, Actor: uuid.New(), Locale: "en"})
	require.ErrorIs(t, err, domain.ErrValidation)
	require.Contains(t, err.Error(), "Submit it for validation")
	require.Equal(t, domain.MitigationReview, plan.Status)
}

func TestSubmitPlan_Success(t *testing.T) {
	review, actor, reviewer := domain.MitigationReview, uuid.New(), uuid.New()
	plan := planInReview()
	plan.Status, plan.ReviewerID = domain.MitigationInProgress, &reviewer
	notices := &noticeRecorder{}
	in := UpdateMitigationPlanInput{TenantID: plan.TenantID, PlanID: plan.ID, Status: &review, Actor: actor}
	uc := NewUpdateMitigationPlanUseCase(&reviewRepo{plan: plan}).WithNotices(notices)

	require.NoError(t, uc.Execute(in))
	require.Equal(t, actor, *plan.SubmittedBy)
	require.NotNil(t, plan.SubmittedAt)
	require.Len(t, notices.got, 1)
	require.Equal(t, reviewer, notices.got[0].UserID)
	require.Equal(t, domain.NotificationTypeMitigationReviewRequested, notices.got[0].Type)

	// Sending the same status again changes neither the name nor the date.
	in.Actor = uuid.New()
	require.NoError(t, uc.Execute(in))
	require.Equal(t, actor, *plan.SubmittedBy)
	require.Len(t, notices.got, 1)
}

func TestSubmitPlan_NotFoundForAnotherTenant(t *testing.T) {
	review := domain.MitigationReview
	plan := planInReview()
	err := NewUpdateMitigationPlanUseCase(&reviewRepo{plan: plan}).Execute(
		UpdateMitigationPlanInput{TenantID: uuid.New(), PlanID: plan.ID, Status: &review})
	require.ErrorIs(t, err, domain.ErrNotFound)
	require.Nil(t, plan.SubmittedAt)
}

func TestValidatedPlan_ContentIsFrozenUntilReopened(t *testing.T) {
	title, same, priority := "Autre chose", "Rotate keys", domain.PriorityHigh
	plan := validatedPlan()
	require.ErrorIs(t, patch(plan, UpdateMitigationPlanInput{Title: &title}), domain.ErrConflict)
	require.ErrorIs(t, patch(plan, UpdateMitigationPlanInput{Description: &title}), domain.ErrConflict)
	require.NoError(t, patch(plan, UpdateMitigationPlanInput{Title: &same, Priority: &priority}))
	require.True(t, plan.Validated())

	again := domain.MitigationInProgress
	require.NoError(t, patch(plan, UpdateMitigationPlanInput{Title: &title, Status: &again}))
	require.Nil(t, plan.ApprovedBy)
	require.Nil(t, plan.SubmittedAt)
	require.Equal(t, title, plan.Title)
}

func TestValidatePlan_FinishedBeforeTheRule(t *testing.T) {
	plan := planInReview()
	plan.Status = domain.MitigationDone
	uc := NewValidateMitigationPlanUseCase(&reviewRepo{plan: plan}, nil)
	in := ValidateMitigationPlanInput{TenantID: plan.TenantID, PlanID: plan.ID, ReviewedBy: plan.CreatedBy}
	require.ErrorIs(t, uc.Execute(in), domain.ErrForbidden)
	in.ReviewedBy = uuid.New()
	require.NoError(t, uc.Execute(in))
	require.True(t, plan.Validated())
	require.ErrorIs(t, uc.Execute(in), domain.ErrConflict, "once is enough")
}
