// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository_test

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/application/mitigation"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #2001 on the real database: who submitted and who validated are saved, a
// reopening clears them, and a stale write cannot bring a validation back.
func TestMitigationValidation_Postgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	root, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), DisableForeignKeyConstraintWhenMigrating: true,
	})
	require.NoError(t, err)
	// Everything below is rolled back.
	db := root.Begin()
	require.NoError(t, db.Error)
	t.Cleanup(func() { db.Rollback() })
	require.NoError(t, db.AutoMigrate(&domain.Mitigation{}, &domain.MitigationSubAction{}))

	plans, steps := repository.NewGormMitigationRepository(db), repository.NewGormMitigationSubActionRepository(db)
	tenant, other := uuid.New(), uuid.New()
	author, helper, validator := uuid.New(), uuid.New(), uuid.New()

	plan := &domain.Mitigation{ID: uuid.New(), TenantID: tenant, RiskID: uuid.New(), Title: "Patch",
		Status: domain.MitigationPlanned, CreatedBy: author, AssignedTo: domain.UUIDArray{}}
	require.NoError(t, db.Create(plan).Error)
	var ids []uuid.UUID
	for _, title := range []string{"a", "b"} {
		s := &domain.MitigationSubAction{ID: uuid.New(), MitigationID: plan.ID, Title: title}
		require.NoError(t, db.Create(s).Error)
		ids = append(ids, s.ID)
	}
	load := func() *domain.Mitigation {
		m, err := plans.GetByID(tenant.String(), plan.ID)
		require.NoError(t, err)
		return m
	}
	complete := func(step, by uuid.UUID) error {
		return mitigation.NewCompleteSubActionUseCase(steps, plans).Execute(
			mitigation.CompleteSubActionInput{TenantID: tenant, SubActionID: step, CompletedBy: by})
	}
	validate := func(in uuid.UUID, by uuid.UUID) error {
		return mitigation.NewValidateMitigationPlanUseCase(plans, nil).Execute(
			mitigation.ValidateMitigationPlanInput{TenantID: in, PlanID: plan.ID, ReviewedBy: by})
	}

	// The last step submits the plan in the name of whoever completed it.
	require.NoError(t, complete(ids[0], helper))
	require.Nil(t, load().SubmittedAt)
	require.NoError(t, complete(ids[1], author))
	got := load()
	require.Equal(t, domain.MitigationReview, got.Status)
	require.Equal(t, author, *got.SubmittedBy)

	// The steps of a plan stay in its tenant.
	sum, err := plans.Steps(tenant.String(), []uuid.UUID{plan.ID})
	require.NoError(t, err)
	require.ElementsMatch(t, []uuid.UUID{author, helper}, sum[plan.ID].CompletedBy)
	sum, err = plans.Steps(other.String(), []uuid.UUID{plan.ID})
	require.NoError(t, err)
	require.Empty(t, sum)

	require.ErrorIs(t, validate(tenant, author), domain.ErrForbidden)
	require.ErrorIs(t, validate(tenant, helper), domain.ErrForbidden, "completed a step")
	require.ErrorIs(t, validate(other, validator), domain.ErrNotFound)
	require.NoError(t, validate(tenant, validator))
	stale := load()
	require.True(t, stale.Validated())
	require.Equal(t, validator, *stale.ApprovedBy)
	require.Equal(t, 100, stale.Progress)

	// Validated: its steps are frozen.
	revert := mitigation.NewRevertSubActionUseCase(steps, plans)
	in := mitigation.RevertSubActionInput{TenantID: tenant, SubActionID: ids[0], RevertedBy: author}
	require.ErrorIs(t, revert.Execute(in), domain.ErrConflict)

	// Reopened: with every step still done it waits for a new validation.
	again := domain.MitigationInProgress
	require.NoError(t, mitigation.NewUpdateMitigationPlanUseCase(plans).Execute(
		mitigation.UpdateMitigationPlanInput{TenantID: tenant, PlanID: plan.ID, Status: &again, Actor: helper}))
	got = load()
	require.Equal(t, domain.MitigationReview, got.Status)
	require.Nil(t, got.ApprovedBy)
	require.Nil(t, got.ApprovedAt)
	require.Equal(t, helper, *got.SubmittedBy)

	// A write loaded while it was validated does not restore the validation.
	stale.Priority = domain.PriorityHigh
	require.ErrorIs(t, plans.Update(tenant.String(), stale, stale.Status), domain.ErrConflict)
	require.False(t, load().Validated())

	// Dropping the open step finishes the checklist in the name of who dropped it.
	require.NoError(t, revert.Execute(in))
	require.NoError(t, steps.Delete(tenant.String(), ids[0]))
	_, err = plans.RecalculateProgress(tenant.String(), plan.ID, validator)
	require.NoError(t, err)
	require.Equal(t, validator, *load().SubmittedBy)
	require.ErrorIs(t, validate(tenant, validator), domain.ErrForbidden)
}
