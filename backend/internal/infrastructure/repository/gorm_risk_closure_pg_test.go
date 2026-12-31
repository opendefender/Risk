// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	riskapp "github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
)

type pgMembers []domain.OrganizationMember

func (m pgMembers) AllMembers(context.Context, uuid.UUID) ([]domain.OrganizationMember, error) {
	return m, nil
}

type pgNoPlans struct{}

func (pgNoPlans) SnapshotForRisk(context.Context, uuid.UUID, uuid.UUID) ([]riskapp.MitigationSnapshot, error) {
	return nil, nil
}

// #1965 on PostgreSQL: the request, the closed risk and the trail entry commit
// together, two simultaneous requests leave one, and another tenant sees none.
func TestRiskClosure_PG(t *testing.T) {
	db := throwawayPG(t)
	// As in production: risks and mitigations reference each other.
	db.DisableForeignKeyConstraintWhenMigrating = true
	require.NoError(t, db.AutoMigrate(&domain.Risk{}, &domain.RiskHistory{}, &domain.RiskClosureRequest{},
		&domain.AuditEvent{}, &domain.AuditChainSeal{}))
	ctx := context.Background()

	tenant, owner, ciso := uuid.New(), uuid.New(), uuid.New()
	r := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: "Fuite S3", Score: 18.9}
	r.OwnerID = &owner
	r.SetState(domain.StateIdentified)
	require.NoError(t, db.Create(r).Error)

	store := NewGormRiskClosureRepository(db)
	member := func(id uuid.UUID, role domain.BusinessRoleKey) domain.OrganizationMember {
		return domain.OrganizationMember{UserID: id, Role: domain.RoleUser, BusinessRole: role, IsActive: true, Status: domain.MembershipActive, User: &domain.User{ID: id, IsActive: true}}
	}
	uc := riskapp.NewTransitionRiskStateUseCase(NewGormRiskRepository(db), RunLifecycleTx(db, NewGormAuditChainRepository(db))).
		WithMitigations(pgNoPlans{}).
		WithClosures(store, pgMembers{member(owner, domain.BusinessRoleRiskOwner), member(ciso, domain.BusinessRoleRSSI)})

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, who := range []uuid.UUID{owner, ciso} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = uc.RequestClosure(ctx, tenant, r.ID, riskapp.RequestClosureInput{Reason: "Doublon", Actor: who})
		}()
	}
	wg.Wait()
	require.True(t, (errs[0] == nil) != (errs[1] == nil), "exactly one request wins: %v", errs)

	req, err := store.Latest(ctx, tenant, r.ID)
	require.NoError(t, err)
	require.Equal(t, domain.ClosurePending, req.Status)
	foreign, err := store.Latest(ctx, uuid.New(), r.ID)
	require.NoError(t, err)
	require.Nil(t, foreign, "another tenant sees no request")

	dup := *req
	dup.ID = uuid.New()
	require.Error(t, db.Create(&dup).Error, "the index refuses a second pending request")

	approver := ciso
	if req.RequestedBy == ciso {
		approver = owner
	}
	_, err = uc.DecideClosure(ctx, tenant, r.ID, riskapp.DecideClosureInput{RequestID: req.ID, Decision: riskapp.ClosureApprove, Actor: approver})
	require.NoError(t, err)

	var got domain.Risk
	require.NoError(t, db.First(&got, "id = ? AND tenant_id = ?", r.ID, tenant).Error)
	require.Equal(t, domain.StateClosed, got.State())
	req, err = store.Latest(ctx, tenant, r.ID)
	require.NoError(t, err)
	require.Equal(t, domain.ClosureApproved, req.Status)
	require.InDelta(t, 18.9, *req.ScoreAtClosure, 0.001)
	require.WithinDuration(t, time.Now(), *req.DecidedAt, time.Minute)

	var trail []domain.AuditEvent
	require.NoError(t, db.Order("sequence").Find(&trail, "tenant_id = ?", tenant).Error)
	require.Len(t, trail, 2)
	require.Equal(t, "Doublon", trail[1].After["closure_reason"])

	// Moved by the bulk store: the approval no longer describes the risk.
	_, err = NewRiskBulkStore(db).ApplyBulk(ctx, tenant, []uuid.UUID{r.ID}, domain.BulkChange{Action: domain.BulkActionChangeStatus, Status: "mitigated"})
	require.NoError(t, err)
	req, err = store.Latest(ctx, tenant, r.ID)
	require.NoError(t, err)
	require.Equal(t, domain.ClosureSuperseded, req.Status)
}
