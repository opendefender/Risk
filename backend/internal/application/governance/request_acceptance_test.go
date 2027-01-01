// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package governance

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
)

type fakeParties struct {
	risk    *domain.Risk
	members []domain.AcceptanceMember
}

func (f *fakeParties) Risk(_ context.Context, tenantID, riskID uuid.UUID) (*domain.Risk, error) {
	if f.risk.TenantID != tenantID || f.risk.ID != riskID {
		return nil, nil
	}
	return f.risk, nil
}

func (f *fakeParties) Members(context.Context, uuid.UUID) ([]domain.AcceptanceMember, error) {
	return f.members, nil
}

type fixedMonths int

func (m fixedMonths) MaxAcceptanceMonths(context.Context, uuid.UUID) (int, error) { return int(m), nil }

type fakeApplier struct {
	err   error
	calls []uuid.UUID
}

func (f *fakeApplier) ApplyAcceptance(_ context.Context, _, riskID, _ uuid.UUID) error {
	f.calls = append(f.calls, riskID)
	return f.err
}

type acceptanceFixture struct {
	repo                 *fakeApprovalRepo
	parties              *fakeParties
	submit               *SubmitApprovalRequestUseCase
	uc                   *RequestAcceptanceUseCase
	tenant, owner, ciso  uuid.UUID
	analyst, risk, admin uuid.UUID
}

func newAcceptanceFixture(t *testing.T) *acceptanceFixture {
	t.Helper()
	f := &acceptanceFixture{
		repo: newFakeApprovalRepo(), tenant: uuid.New(), owner: uuid.New(), ciso: uuid.New(),
		analyst: uuid.New(), risk: uuid.New(), admin: uuid.New(),
	}
	require.NoError(t, f.repo.CreateWorkflow(context.Background(), domain.DefaultAcceptanceWorkflow(f.tenant)))
	r := &domain.Risk{ID: f.risk, TenantID: f.tenant, Title: "Log4Shell"}
	r.OwnerID = &f.owner
	r.SetState(domain.StateInTreatment)
	f.parties = &fakeParties{risk: r, members: []domain.AcceptanceMember{
		{UserID: f.owner, Name: "Awa", Roles: []string{"user"}},
		{UserID: f.ciso, Name: "Karim", Roles: []string{"user", "rssi"}},
		{UserID: f.analyst, Name: "Lina", Roles: []string{"user"}},
	}}
	f.submit = NewSubmitApprovalRequestUseCase(f.repo, f.repo).
		WithEntities(fakeEntities{risks: map[[2]uuid.UUID]bool{{f.tenant, f.risk}: true}}).
		WithAcceptanceParties(f.parties)
	f.uc = NewRequestAcceptanceUseCase(f.submit, f.repo, f.repo, f.parties, fixedMonths(12))
	return f
}

func input() RequestAcceptanceInput {
	return RequestAcceptanceInput{Reason: "  replaced in March ", Months: 6, Measures: "network isolation"}
}

func TestRequestAcceptance_Success(t *testing.T) {
	f := newAcceptanceFixture(t)
	ctx := context.Background()
	in := input()
	in.ProposedApproverID = &f.ciso
	req, err := f.uc.Execute(ctx, f.tenant, f.owner, f.risk, in)
	require.NoError(t, err)
	require.Equal(t, "risk_acceptance", req.EntityType)
	require.Equal(t, "accept", req.Action)
	require.Equal(t, f.risk.String(), req.EntityID)
	require.Equal(t, "replaced in March", req.Description)
	require.Equal(t, 6, req.AcceptanceMonths())
	require.Len(t, req.Steps, 1)
	require.Equal(t, []string{f.ciso.String()}, req.Steps[0].ApproverUserIDs)

	view, err := f.uc.View(ctx, f.tenant, f.owner, f.risk)
	require.NoError(t, err)
	require.NotNil(t, view.Pending)
	require.Equal(t, "Awa", view.Pending.RequestedBy.Name)
	require.Equal(t, []AcceptancePerson{{UserID: f.ciso, Name: "Karim"}}, view.Pending.WaitingFor)
	require.True(t, view.Pending.CanCancel)

	// One request at a time.
	_, err = f.uc.Execute(ctx, f.tenant, f.ciso, f.risk, input())
	require.ErrorIs(t, err, domain.ErrConflict)
}

func TestRequestAcceptance_NotFound(t *testing.T) {
	f := newAcceptanceFixture(t)
	for _, c := range [][2]uuid.UUID{{f.tenant, uuid.New()}, {uuid.New(), f.risk}} {
		_, err := f.uc.Execute(context.Background(), c[0], f.owner, c[1], input())
		require.ErrorIs(t, err, domain.ErrNotFound)
		_, err = f.uc.View(context.Background(), c[0], f.owner, c[1])
		require.ErrorIs(t, err, domain.ErrNotFound)
	}
	require.Empty(t, f.repo.requests)
}

func TestRequestAcceptance_Unauthorized(t *testing.T) {
	f := newAcceptanceFixture(t)
	_, err := f.uc.Execute(context.Background(), uuid.Nil, f.owner, f.risk, input())
	require.ErrorIs(t, err, domain.ErrUnauthorized)
	require.Empty(t, f.repo.requests)
}

func TestRequestAcceptance_Refusals(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*acceptanceFixture, *RequestAcceptanceInput)
		reason string
	}{
		"no reason":         {func(_ *acceptanceFixture, in *RequestAcceptanceInput) { in.Reason = " " }, ""},
		"no duration":       {func(_ *acceptanceFixture, in *RequestAcceptanceInput) { in.Months = 0 }, ""},
		"above the maximum": {func(_ *acceptanceFixture, in *RequestAcceptanceInput) { in.Months = 13 }, ""},
		"ineligible choice": {func(f *acceptanceFixture, in *RequestAcceptanceInput) { in.ProposedApproverID = &f.analyst }, ""},
		"not in treatment":  {func(f *acceptanceFixture, _ *RequestAcceptanceInput) { f.parties.risk.SetState(domain.StateDraft) }, "not_in_treatment"},
		"no owner":          {func(f *acceptanceFixture, _ *RequestAcceptanceInput) { f.parties.risk.OwnerID = nil }, "no_owner"},
		"nobody else":       {func(f *acceptanceFixture, _ *RequestAcceptanceInput) { f.parties.members = f.parties.members[:1] }, "no_approver"},
		"workflow was deleted": {func(f *acceptanceFixture, _ *RequestAcceptanceInput) {
			for id := range f.repo.workflows {
				delete(f.repo.workflows, id)
			}
		}, "no_workflow"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newAcceptanceFixture(t)
			in := input()
			c.change(f, &in)
			_, err := f.uc.Execute(context.Background(), f.tenant, f.owner, f.risk, in)
			require.ErrorIs(t, err, domain.ErrValidation)
			require.Equal(t, c.reason, domain.ReasonFromError(err))
			require.Empty(t, f.repo.requests)
		})
	}
}

// The request made from the Governance page goes through the same resolution.
func TestSubmitApproval_ResolvesTheRiskOwner(t *testing.T) {
	f := newAcceptanceFixture(t)
	in := SubmitApprovalInput{EntityType: "risk_acceptance", Action: "accept", EntityID: f.risk.String(), Title: "t"}
	req, err := f.submit.Execute(context.Background(), f.tenant, f.analyst, in)
	require.NoError(t, err)
	require.Len(t, req.Steps, 2)
	require.Equal(t, []string{f.owner.String()}, req.Steps[0].ApproverUserIDs)

	in.EntityID = ""
	_, err = f.submit.Execute(context.Background(), f.tenant, f.analyst, in)
	require.ErrorIs(t, err, domain.ErrValidation)
}

type businessRoles map[uuid.UUID][]string

func (b businessRoles) RolesFor(_ context.Context, _, id uuid.UUID) ([]string, error) {
	return b[id], nil
}

// Owner, then CISO: the risk moves with the last approval and not before. The
// CISO is recognised by the business role, which the token does not carry.
func TestDecideApproval_LastApprovalMovesTheRisk(t *testing.T) {
	for _, applyErr := range []error{nil, errors.New("the risk moved")} {
		f := newAcceptanceFixture(t)
		ctx := context.Background()
		applier := &fakeApplier{err: applyErr}
		decide := NewDecideApprovalUseCase(f.repo).WithAcceptance(applier).
			WithDelegations(nil, businessRoles{f.ciso: {"user", "rssi"}})
		req, err := f.uc.Execute(ctx, f.tenant, f.analyst, f.risk, input())
		require.NoError(t, err)
		approve := func(who uuid.UUID) (*domain.ApprovalRequest, error) {
			return decide.Execute(ctx, f.tenant, req.ID, ApproverIdentity{UserID: who, Roles: []string{"user"}}, DecideInput{Decision: "approve"})
		}

		_, err = approve(f.ciso)
		require.ErrorIs(t, err, domain.ErrForbidden, "the owner signs first")
		got, err := approve(f.owner)
		require.NoError(t, err)
		require.Nil(t, got.RiskAccepted)
		require.Empty(t, applier.calls)

		got, err = approve(f.ciso)
		require.NoError(t, err)
		require.Equal(t, domain.ApprovalApproved, got.Status, "the approval stands either way")
		require.Equal(t, []uuid.UUID{f.risk}, applier.calls)
		require.Equal(t, applyErr == nil, *got.RiskAccepted)
	}
}

func TestDecideApproval_RefusalLeavesTheRisk(t *testing.T) {
	f := newAcceptanceFixture(t)
	applier := &fakeApplier{}
	req, err := f.uc.Execute(context.Background(), f.tenant, f.owner, f.risk, input())
	require.NoError(t, err)
	_, err = NewDecideApprovalUseCase(f.repo).WithAcceptance(applier).Execute(context.Background(), f.tenant, req.ID,
		ApproverIdentity{UserID: f.ciso, Roles: []string{"rssi"}}, DecideInput{Decision: "reject", Comment: "too long"})
	require.NoError(t, err)
	require.Empty(t, applier.calls)
}
