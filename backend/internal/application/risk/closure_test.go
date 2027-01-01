// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/application/bulk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/stretchr/testify/require"
)

// #1965 — closing an untreated risk takes a reason and two people.

func (r *stateRepo) Latest(_ context.Context, tenantID, riskID uuid.UUID) (*domain.RiskClosureRequest, error) {
	var last *domain.RiskClosureRequest
	for i := range r.closures {
		if c := r.closures[i]; c.TenantID == tenantID && c.RiskID == riskID {
			last = &c
		}
	}
	return last, nil
}

type fakeMembers struct{ rows []domain.OrganizationMember }

func (f *fakeMembers) AllMembers(context.Context, uuid.UUID) ([]domain.OrganizationMember, error) {
	return f.rows, nil
}

func (f *fakeMembers) add(name string, role domain.BusinessRoleKey) uuid.UUID {
	id := uuid.New()
	f.rows = append(f.rows, domain.OrganizationMember{
		UserID: id, Role: domain.RoleUser, BusinessRole: role, IsActive: true,
		Status: domain.MembershipActive, User: &domain.User{ID: id, FullName: name, IsActive: true},
	})
	return id
}

type closureFixture struct {
	repo                *stateRepo
	uc                  *TransitionRiskStateUseCase
	members             *fakeMembers
	notices             *recordedNotices
	plans               *fakeInspector
	tenant, risk        uuid.UUID
	owner, ciso, bystdr uuid.UUID
}

func halfDone() MitigationSnapshot {
	return MitigationSnapshot{ID: uuid.New(), Ref: "MIT-50", Title: "Chiffrer", Active: true, Status: domain.MitigationInProgress}
}

func newClosureFixture(state domain.RiskState) *closureFixture {
	f := &closureFixture{members: &fakeMembers{}, notices: &recordedNotices{}, plans: &fakeInspector{plans: []MitigationSnapshot{halfDone()}}}
	f.repo, f.tenant, f.risk = newFixture(state)
	f.owner = f.members.add("Awa", domain.BusinessRoleRiskOwner)
	f.ciso = f.members.add("Bilal", domain.BusinessRoleRSSI)
	f.bystdr = f.members.add("Chloé", domain.BusinessRoleRiskManager)
	f.repo.risk.OwnerID = &f.owner
	f.repo.risk.Score = 18.9
	f.uc = newLifecycleUC(f.repo).WithMitigations(f.plans).WithClosures(f.repo, f.members).WithNotices(f.notices)
	return f
}

func (f *closureFixture) request(actor uuid.UUID, reason string, second *uuid.UUID) (*ClosureResult, error) {
	return f.uc.RequestClosure(context.Background(), f.tenant, f.risk,
		RequestClosureInput{Reason: reason, Actor: actor, SecondApproverID: second, Locale: "fr"})
}

func (f *closureFixture) decide(actor, req uuid.UUID, d ClosureDecision) (*ClosureResult, error) {
	return f.uc.DecideClosure(context.Background(), f.tenant, f.risk,
		DecideClosureInput{RequestID: req, Decision: d, Actor: actor, Locale: "fr"})
}

func (f *closureFixture) stillOpen(t *testing.T) {
	t.Helper()
	require.NotEqual(t, domain.StateClosed, f.repo.risk.State(), "the risk must stay open")
}

func TestClosure_Success_OwnerAsksCISOApproves(t *testing.T) {
	f := newClosureFixture(domain.StateInTreatment)
	req, err := f.request(f.owner, " Doublon du risque R-12 ", nil)
	require.NoError(t, err)
	f.stillOpen(t)
	require.Len(t, f.notices.got, 1)
	require.Equal(t, f.ciso, f.notices.got[0].UserID)

	res, err := f.decide(f.ciso, req.Request.ID, ClosureApprove)
	require.NoError(t, err)
	require.Equal(t, domain.StateClosed, f.repo.risk.State())
	require.Equal(t, domain.RiskClosed, f.repo.risk.Status)
	require.Equal(t, 18.9, *res.Request.ScoreAtClosure)

	require.Len(t, f.repo.events, 2)
	require.Equal(t, domain.AuditActionSubmit, f.repo.events[0].Action)
	after := f.repo.events[1].After
	require.Equal(t, "Doublon du risque R-12", after["closure_reason"])
	require.Equal(t, f.owner.String(), after["closure_requested_by"])
	require.Equal(t, f.ciso.String(), after["closure_decided_by"])
	require.NotEmpty(t, after["closure_requested_at"])
	require.NotEmpty(t, after["closure_decided_at"])
	require.Equal(t, 18.9, after["score"])
	require.Equal(t, "closed", after["lifecycle_state"])
}

func TestClosure_Success_CISOAsksOwnerApproves(t *testing.T) {
	f := newClosureFixture(domain.StateIdentified)
	req, err := f.request(f.ciso, "Sans objet", nil)
	require.NoError(t, err)
	_, err = f.decide(f.owner, req.Request.ID, ClosureApprove)
	require.NoError(t, err)
	require.Equal(t, domain.StateClosed, f.repo.risk.State())
}

// The "done when" of the issue: 50 % mitigation, and every way of closing it alone.
func TestClosure_HalfDoneMitigation_NeverClosesAlone(t *testing.T) {
	f := newClosureFixture(domain.StateInTreatment)
	ctx := context.Background()

	for _, to := range []domain.RiskState{domain.StateMitigated, domain.StateClosed} {
		_, err := f.uc.Execute(ctx, f.tenant, f.risk, TransitionRiskStateInput{To: to, Actor: f.ciso, Comment: "x"})
		require.ErrorIs(t, err, domain.ErrValidation, "transition to %s", to)
	}
	_, err := f.request(f.owner, "   ", nil)
	require.ErrorIs(t, err, domain.ErrValidation, "no reason")

	req, err := f.request(f.owner, "Doublon", nil)
	require.NoError(t, err)
	_, err = f.decide(f.owner, req.Request.ID, ClosureApprove)
	require.ErrorIs(t, err, domain.ErrForbidden, "same person twice")
	_, err = f.decide(f.bystdr, req.Request.ID, ClosureApprove)
	require.ErrorIs(t, err, domain.ErrForbidden, "a third member")
	f.stillOpen(t)

	// The mitigation is finished: no agreement needed.
	f.plans.plans[0].Status = domain.MitigationDone
	f.plans.plans[0].Validated = true
	for _, to := range []domain.RiskState{domain.StateMitigated, domain.StateClosed} {
		_, err := f.uc.Execute(ctx, f.tenant, f.risk, TransitionRiskStateInput{To: to, Actor: f.owner})
		require.NoError(t, err, "transition to %s", to)
	}
	require.Equal(t, domain.ClosureCancelled, f.repo.closures[0].Status, "the request was overtaken")
}

func TestClosure_Forbidden_ThirdMemberCannotAsk(t *testing.T) {
	f := newClosureFixture(domain.StateAssessed)
	_, err := f.request(f.bystdr, "Doublon", nil)
	require.ErrorIs(t, err, domain.ErrForbidden)
	require.Empty(t, f.repo.closures)
}

func TestClosure_Unauthorized_AnotherTenant(t *testing.T) {
	f := newClosureFixture(domain.StateAssessed)
	req, err := f.request(f.owner, "Doublon", nil)
	require.NoError(t, err)
	other, ctx := uuid.New(), context.Background()

	_, err = f.uc.Closure(ctx, other, f.risk, f.owner, "fr")
	require.ErrorIs(t, err, domain.ErrNotFound)
	_, err = f.uc.RequestClosure(ctx, other, f.risk, RequestClosureInput{Reason: "x", Actor: f.owner})
	require.ErrorIs(t, err, domain.ErrNotFound)
	_, err = f.uc.DecideClosure(ctx, other, f.risk, DecideClosureInput{RequestID: req.Request.ID, Decision: ClosureApprove, Actor: f.ciso})
	require.ErrorIs(t, err, domain.ErrNotFound)
	require.Len(t, f.repo.closures, 1)
	f.stillOpen(t)
}

func TestClosure_NotFound(t *testing.T) {
	f := newClosureFixture(domain.StateAssessed)
	_, err := f.decide(f.ciso, uuid.New(), ClosureApprove)
	require.ErrorIs(t, err, domain.ErrNotFound)
	_, err = f.uc.RequestClosure(context.Background(), f.tenant, uuid.New(), RequestClosureInput{Reason: "x", Actor: f.owner})
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestClosure_OwnerIsTheOnlyCISO_NamesASecondApprover(t *testing.T) {
	f := newClosureFixture(domain.StateAssessed)
	f.repo.risk.OwnerID = &f.ciso

	view, err := f.uc.Closure(context.Background(), f.tenant, f.risk, f.ciso, "fr")
	require.NoError(t, err)
	require.True(t, view.NeedsSecondApprover)
	require.Len(t, view.Candidates, 2)

	_, err = f.request(f.ciso, "Doublon", nil)
	require.ErrorIs(t, err, domain.ErrValidation, "nobody named")
	_, err = f.request(f.ciso, "Doublon", &f.ciso)
	require.ErrorIs(t, err, domain.ErrValidation, "named themselves")
	stranger := uuid.New()
	_, err = f.request(f.ciso, "Doublon", &stranger)
	require.ErrorIs(t, err, domain.ErrValidation, "not a member")

	req, err := f.request(f.ciso, "Doublon", &f.bystdr)
	require.NoError(t, err)
	_, err = f.decide(f.owner, req.Request.ID, ClosureApprove)
	require.ErrorIs(t, err, domain.ErrForbidden, "not the person named")
	_, err = f.decide(f.bystdr, req.Request.ID, ClosureApprove)
	require.NoError(t, err)
	require.Equal(t, domain.StateClosed, f.repo.risk.State())
}

func TestClosure_AnotherCISOApprovesForAnOwnerWhoIsCISO(t *testing.T) {
	f := newClosureFixture(domain.StateAssessed)
	second := f.members.add("Dora", domain.BusinessRoleRSSI)
	f.repo.risk.OwnerID = &f.ciso
	_, err := f.request(f.ciso, "Doublon", &f.bystdr)
	require.ErrorIs(t, err, domain.ErrValidation, "a second approver is not theirs to pick")
	req, err := f.request(f.ciso, "Doublon", nil)
	require.NoError(t, err)
	_, err = f.decide(second, req.Request.ID, ClosureApprove)
	require.NoError(t, err)
}

func TestClosure_SaysWhoToName(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		break_ func(*closureFixture)
		want   domain.ClosureBlocker
	}{
		"no owner":            {func(f *closureFixture) { f.repo.risk.OwnerID = nil }, domain.ClosureNoOwner},
		"owner left":          {func(f *closureFixture) { f.members.rows[0].Status = domain.MembershipRevoked }, domain.ClosureOwnerCannotAct},
		"owner is read-only":  {func(f *closureFixture) { f.members.rows[0].BusinessRole = domain.BusinessRoleViewer }, domain.ClosureOwnerCannotAct},
		"no CISO":             {func(f *closureFixture) { f.members.rows[1].BusinessRole = domain.BusinessRoleDSI }, domain.ClosureNoCISO},
		"the CISO is dormant": {func(f *closureFixture) { f.members.rows[1].IsActive = false }, domain.ClosureNoCISO},
	} {
		t.Run(name, func(t *testing.T) {
			f := newClosureFixture(domain.StateAssessed)
			tc.break_(f)
			view, err := f.uc.Closure(ctx, f.tenant, f.risk, f.owner, "fr")
			require.NoError(t, err)
			require.Equal(t, tc.want, view.Blocker)
			require.NotEmpty(t, view.BlockerText)
			require.False(t, view.CanRequest)
			_, err = f.request(f.owner, "Doublon", nil)
			require.ErrorIs(t, err, domain.ErrValidation)
			require.Equal(t, view.BlockerText, domain.MessageFromError(err))
		})
	}
}

// Roles and ownership are read again at the approval.
func TestClosure_StaleRequestCannotBeApproved(t *testing.T) {
	for name, change := range map[string]func(*closureFixture){
		"the risk moved":            func(f *closureFixture) { f.repo.risk.SetState(domain.StateTreatmentPlanned) },
		"the owner changed":         func(f *closureFixture) { f.repo.risk.OwnerID = &f.bystdr },
		"the requester was revoked": func(f *closureFixture) { f.members.rows[0].Status = domain.MembershipRevoked },
	} {
		t.Run(name, func(t *testing.T) {
			f := newClosureFixture(domain.StateAssessed)
			req, err := f.request(f.owner, "Doublon", nil)
			require.NoError(t, err)
			change(f)
			_, err = f.decide(f.ciso, req.Request.ID, ClosureApprove)
			require.ErrorIs(t, err, domain.ErrConflict)
			f.stillOpen(t)
		})
	}
}

func TestClosure_RejectAndWithdrawLeaveTheRiskOpen(t *testing.T) {
	f := newClosureFixture(domain.StateAssessed)
	first, err := f.request(f.owner, "Doublon", nil)
	require.NoError(t, err)
	_, err = f.request(f.ciso, "Doublon", nil)
	require.ErrorIs(t, err, domain.ErrConflict, "one pending request at a time")
	_, err = f.decide(f.ciso, first.Request.ID, ClosureWithdraw)
	require.ErrorIs(t, err, domain.ErrForbidden)
	_, err = f.decide(f.ciso, first.Request.ID, ClosureReject)
	require.NoError(t, err)
	f.stillOpen(t)
	_, err = f.decide(f.ciso, first.Request.ID, ClosureApprove)
	require.ErrorIs(t, err, domain.ErrConflict, "a refused request is over")

	second, err := f.request(f.owner, "Vraiment un doublon", nil)
	require.NoError(t, err)
	_, err = f.decide(f.owner, second.Request.ID, ClosureWithdraw)
	require.NoError(t, err)
	f.stillOpen(t)
	require.Len(t, f.repo.events, 4)
}

func TestClosure_ApprovalNotSavedLeavesNothing(t *testing.T) {
	f := newClosureFixture(domain.StateAssessed)
	req, err := f.request(f.owner, "Doublon", nil)
	require.NoError(t, err)
	f.repo.failAudit = context.DeadlineExceeded
	_, err = f.decide(f.ciso, req.Request.ID, ClosureApprove)
	require.Error(t, err)
	f.stillOpen(t)
	require.Equal(t, domain.ClosurePending, f.repo.closures[0].Status)
}

func TestMitigated_EveryPlanFinishedOrCancelledWithAReason(t *testing.T) {
	cancelled := MitigationSnapshot{Ref: "MIT-C", Status: domain.MitigationCancelled}
	justified := cancelled
	justified.CancelReason = "Actif retiré"
	for name, tc := range map[string]struct {
		plans []MitigationSnapshot
		ok    bool
	}{
		"in progress, no sub-actions":  {[]MitigationSnapshot{halfDone()}, false},
		"done, sub-actions left":       {[]MitigationSnapshot{{Active: true, Validated: true, Status: domain.MitigationDone, TotalSubActions: 2, CompletedSubActions: 1}}, false},
		"finished":                     {[]MitigationSnapshot{donePlan()}, true},
		"done, not validated":          {[]MitigationSnapshot{{Active: true, Status: domain.MitigationDone}}, false},
		"steps done, not validated":    {[]MitigationSnapshot{{Active: true, Status: domain.MitigationReview, TotalSubActions: 2, CompletedSubActions: 2}}, false},
		"one validated, one waiting":   {[]MitigationSnapshot{donePlan(), {Active: true, Status: domain.MitigationReview}}, false},
		"finished + cancelled, silent": {[]MitigationSnapshot{donePlan(), cancelled}, false},
		"finished + cancelled, reason": {[]MitigationSnapshot{donePlan(), justified}, true},
		"only cancelled":               {[]MitigationSnapshot{justified}, false},
	} {
		t.Run(name, func(t *testing.T) {
			f := newClosureFixture(domain.StateInTreatment)
			f.plans.plans = tc.plans
			_, err := f.uc.Execute(context.Background(), f.tenant, f.risk, TransitionRiskStateInput{To: domain.StateMitigated})
			require.Equal(t, tc.ok, err == nil, "%v", err)
		})
	}
}

// The rule holds on the paths that write a status directly.
func TestStatusWrites_PassTheSameGuards(t *testing.T) {
	ctx := context.Background()
	for _, status := range []domain.RiskStatus{domain.RiskClosed, domain.RiskMitigated, domain.StatusMitigated} {
		f := newClosureFixture(domain.StateInTreatment)
		in := UpdateRiskInput{Status: &status, Actor: f.ciso}

		_, err := NewUpdateRiskUseCase(f.repo).WithStatusGate(f.uc).Execute(ctx, f.tenant, f.risk, in)
		require.ErrorIs(t, err, domain.ErrValidation, "PATCH %s", status)
		_, err = NewUpdateRiskUseCase(f.repo).Execute(ctx, f.tenant, f.risk, in)
		require.ErrorIs(t, err, domain.ErrValidation, "PATCH %s with no gate", status)

		req := BulkActionRequest{Type: BulkActionChangeStatus, RiskIDs: []uuid.UUID{f.risk}, Status: &status}
		_, err = NewBulkActionUseCase(f.repo, nil).WithStatusGate(f.uc).Execute(ctx, f.tenant, req, f.ciso)
		require.ErrorIs(t, err, domain.ErrValidation, "legacy bulk %s", status)
		_, err = NewBulkActionUseCase(f.repo, nil).Execute(ctx, f.tenant, req, f.ciso)
		require.ErrorIs(t, err, domain.ErrValidation, "legacy bulk %s with no gate", status)

		err = BulkStatusValidator(f.uc)(ctx, bulk.Caller{TenantID: f.tenant, UserID: f.ciso, Locale: "fr"},
			[]uuid.UUID{uuid.New(), f.risk}, domain.BulkChange{Action: domain.BulkActionChangeStatus, Status: string(status)})
		require.ErrorIs(t, err, domain.ErrValidation, "governed bulk %s", status)
		require.Contains(t, domain.MessageFromError(err), "Fuite S3", "the refusal names the risk")
		f.stillOpen(t)
	}

	closed := domain.RiskClosed
	f := newClosureFixture(domain.StateMitigated)
	f.plans.plans = []MitigationSnapshot{donePlan()}
	got, err := NewUpdateRiskUseCase(f.repo).WithStatusGate(f.uc).Execute(ctx, f.tenant, f.risk, UpdateRiskInput{Status: &closed})
	require.NoError(t, err)
	require.Equal(t, domain.StateClosed, got.State(), "the lifecycle state follows")
}

func TestAvailableTransitions_ListsConditions(t *testing.T) {
	f := newClosureFixture(domain.StateInTreatment)
	view, err := f.uc.WithClock(time.Now).AvailableTransitions(context.Background(), f.tenant, f.risk, "en")
	require.NoError(t, err)
	for _, o := range view.Options {
		if o.To == domain.StateMitigated {
			require.Equal(t, []domain.TransitionCondition{{Label: "Mitigation “Chiffrer” finished (50%)"}}, o.Conditions)
			return
		}
	}
	t.Fatal("no mitigated option")
}

// An automation rule marks a risk mitigated on a confirmed remediation, but not
// over a mitigation that is still open.
func TestCheckResolved(t *testing.T) {
	f := newClosureFixture(domain.StateInTreatment)
	ctx := context.Background()
	require.ErrorIs(t, f.uc.CheckResolved(ctx, f.tenant, f.risk), domain.ErrValidation)
	f.plans.plans = []MitigationSnapshot{donePlan()}
	require.NoError(t, f.uc.CheckResolved(ctx, f.tenant, f.risk))
	f.plans.plans = nil
	require.NoError(t, f.uc.CheckResolved(ctx, f.tenant, f.risk))
}

// Cancelling every mitigation treats nothing: a mitigated risk left without a
// finished one needs both agreements again.
func TestClosure_MitigatedWithNothingFinishedIsNotTreated(t *testing.T) {
	justified := MitigationSnapshot{Ref: "MIT-C", Status: domain.MitigationCancelled, CancelReason: "Actif retiré"}
	for name, plans := range map[string][]MitigationSnapshot{"all cancelled": {justified}, "none left": nil} {
		f := newClosureFixture(domain.StateMitigated)
		f.plans.plans = plans
		_, err := f.uc.Execute(context.Background(), f.tenant, f.risk, TransitionRiskStateInput{To: domain.StateClosed, Actor: f.bystdr})
		require.ErrorIs(t, err, domain.ErrValidation, name)
		f.stillOpen(t)
	}
	f := newClosureFixture(domain.StateInTreatment)
	f.plans.plans = []MitigationSnapshot{justified}
	require.ErrorIs(t, f.uc.CheckResolved(context.Background(), f.tenant, f.risk), domain.ErrValidation)
}

func TestClosureView_ForgetsTheApprovalOfAnEarlierClosure(t *testing.T) {
	f := newClosureFixture(domain.StateInTreatment)
	ctx := context.Background()
	req, err := f.request(f.owner, "Doublon", nil)
	require.NoError(t, err)
	_, err = f.decide(f.ciso, req.Request.ID, ClosureApprove)
	require.NoError(t, err)
	view, err := f.uc.Closure(ctx, f.tenant, f.risk, f.owner, "fr")
	require.NoError(t, err)
	require.NotNil(t, view.Request)

	f.plans.plans = []MitigationSnapshot{donePlan()}
	for _, to := range []domain.RiskState{domain.StateReopened, domain.StateInTreatment, domain.StateMitigated, domain.StateClosed} {
		_, err = f.uc.Execute(ctx, f.tenant, f.risk, TransitionRiskStateInput{To: to, Actor: f.owner})
		require.NoError(t, err, to)
	}
	view, err = f.uc.Closure(ctx, f.tenant, f.risk, f.owner, "fr")
	require.NoError(t, err)
	require.Nil(t, view.Request, "this closure was not made by two agreements")
	require.Equal(t, domain.ClosureSuperseded, f.repo.closures[0].Status)
}

// An account that cannot sign in agrees to nothing.
func TestRequestClosure_DisabledAccountsDoNotCount(t *testing.T) {
	f := newClosureFixture(domain.StateInTreatment)
	f.members.rows[1].User.IsActive = false // the CISO
	_, err := f.request(f.owner, "Doublon", nil)
	require.ErrorIs(t, err, domain.ErrValidation)
	require.Contains(t, domain.MessageFromError(err), "RSSI")
}

// A closed risk is reopened first: PATCH and the bulk routes do not skip it.
func TestStatusWrites_AClosedRiskIsReopenedFirst(t *testing.T) {
	f := newClosureFixture(domain.StateClosed)
	f.plans.plans = []MitigationSnapshot{donePlan()}
	mitigated := domain.RiskMitigated
	_, err := NewUpdateRiskUseCase(f.repo).WithStatusGate(f.uc).Execute(context.Background(), f.tenant, f.risk, UpdateRiskInput{Status: &mitigated})
	require.ErrorIs(t, err, domain.ErrValidation)
	require.ErrorIs(t, f.uc.CheckBulkStatus(context.Background(), f.tenant, []uuid.UUID{f.risk}, mitigated, "fr"), domain.ErrValidation)
}

// Readers ignore case and spaces: only the exact stored values are written.
func TestStatusWrites_RefuseOtherSpellings(t *testing.T) {
	for _, status := range []domain.RiskStatus{"CLOSED", "Closed", " closed", "done", "Mitigated", "Accepted", "nonsense"} {
		f := newClosureFixture(domain.StateInTreatment)
		_, err := NewUpdateRiskUseCase(f.repo).WithStatusGate(f.uc).Execute(context.Background(), f.tenant, f.risk, UpdateRiskInput{Status: &status, Actor: f.bystdr})
		require.ErrorIs(t, err, domain.ErrValidation, "%q", status)
		f.stillOpen(t)
	}
}

// The CISO asked the owner of the day: a new owner does not answer for them.
func TestDecideClosure_ANewOwnerDoesNotInheritTheRequest(t *testing.T) {
	f := newClosureFixture(domain.StateAssessed)
	req, err := f.request(f.ciso, "Doublon", nil)
	require.NoError(t, err)
	f.repo.risk.OwnerID = &f.bystdr
	_, err = f.decide(f.bystdr, req.Request.ID, ClosureApprove)
	require.ErrorIs(t, err, domain.ErrConflict)
	f.stillOpen(t)
	_, err = f.request(f.ciso, "Doublon", nil)
	require.NoError(t, err, "a new request can be made")
}

func TestStatusWrites_ClosedAndDraftRisksDoNotSkipSteps(t *testing.T) {
	ctx := context.Background()
	patch := func(f *closureFixture, s domain.RiskStatus) error {
		_, err := NewUpdateRiskUseCase(f.repo).WithStatusGate(f.uc).Execute(ctx, f.tenant, f.risk, UpdateRiskInput{Status: &s})
		return err
	}
	f := newClosureFixture(domain.StateClosed)
	for _, s := range []domain.RiskStatus{domain.RiskOpen, domain.RiskInProgress, domain.StatusActive, domain.StatusDraft} {
		require.ErrorIs(t, patch(f, s), domain.ErrValidation, "closed to %s", s)
	}
	require.NoError(t, patch(f, domain.RiskClosed), "resending the same status is not a change")

	f = newClosureFixture(domain.StateDraft)
	f.plans.plans = []MitigationSnapshot{donePlan()}
	require.ErrorIs(t, patch(f, domain.RiskMitigated), domain.ErrValidation)
}

// #2001: a mitigation its author finished alone treats nothing, on any path.
func TestUnvalidatedMitigation_ClosesNothing(t *testing.T) {
	ctx := context.Background()
	alone := MitigationSnapshot{ID: uuid.New(), Ref: "MIT-1", Title: "Petit correctif", Active: true, Status: domain.MitigationDone}
	dropped := MitigationSnapshot{Ref: "MIT-2", Status: domain.MitigationCancelled, CancelReason: "x"}

	f := newClosureFixture(domain.StateInTreatment)
	f.plans.plans = []MitigationSnapshot{alone, dropped}
	_, err := f.uc.Execute(ctx, f.tenant, f.risk, TransitionRiskStateInput{To: domain.StateMitigated, Actor: f.owner, Locale: "fr"})
	require.ErrorIs(t, err, domain.ErrValidation)
	require.Contains(t, err.Error(), "validé par une autre personne")
	require.ErrorIs(t, f.uc.CheckResolved(ctx, f.tenant, f.risk), domain.ErrValidation, "automation")
	require.ErrorIs(t, f.uc.CheckBulkStatus(ctx, f.tenant, []uuid.UUID{f.risk}, domain.RiskMitigated, "en"), domain.ErrValidation, "bulk")

	// A risk already marked treated before the rule still needs it to close.
	f = newClosureFixture(domain.StateMitigated)
	f.plans.plans = []MitigationSnapshot{alone}
	_, err = f.uc.Execute(ctx, f.tenant, f.risk, TransitionRiskStateInput{To: domain.StateClosed, Actor: f.owner})
	require.ErrorIs(t, err, domain.ErrValidation)
	f.stillOpen(t)
	conds, err := f.uc.conditions(ctx, f.tenant, f.repo.risk, domain.StateClosed, false, "en")
	require.NoError(t, err)
	require.Contains(t, conds, domain.TransitionCondition{Label: "Mitigation “Petit correctif” validated by somebody other than its author"})

	f.plans.plans[0].Validated = true
	_, err = f.uc.Execute(ctx, f.tenant, f.risk, TransitionRiskStateInput{To: domain.StateClosed, Actor: f.owner})
	require.NoError(t, err)
}

// The list says what is missing when every mitigation was cancelled.
func TestConditions_MitigatedWithNothingFinishedSaysSo(t *testing.T) {
	cancelled := MitigationSnapshot{Ref: "MIT-C", Status: domain.MitigationCancelled, CancelReason: "Actif retiré"}
	unmet := func(plans ...MitigationSnapshot) []string {
		f := newClosureFixture(domain.StateMitigated)
		f.plans.plans = plans
		conds, err := f.uc.conditions(context.Background(), f.tenant, f.repo.risk, domain.StateClosed, false, "en")
		require.NoError(t, err)
		var out []string
		for _, c := range conds {
			if !c.Met {
				out = append(out, c.Label)
			}
		}
		return out
	}
	require.Equal(t, []string{"At least one mitigation carried through"}, unmet(cancelled))
	require.Equal(t, []string{"At least one mitigation carried through"}, unmet())
	require.Empty(t, unmet(donePlan(), cancelled))
}

// Both bulk routes reopen a closed risk before any other status.
func TestBulkStatus_AClosedRiskIsReopenedFirst(t *testing.T) {
	ctx := context.Background()
	for _, s := range []domain.RiskStatus{domain.StatusDraft, domain.RiskOpen, domain.RiskInProgress, domain.StatusActive} {
		f := newClosureFixture(domain.StateClosed)
		_, err := NewBulkActionUseCase(f.repo, nil).WithStatusGate(f.uc).
			Execute(ctx, f.tenant, BulkActionRequest{Type: BulkActionChangeStatus, RiskIDs: []uuid.UUID{f.risk}, Status: &s}, f.ciso)
		require.ErrorIs(t, err, domain.ErrValidation, "%s", s)
		err = BulkStatusValidator(f.uc)(ctx, bulk.Caller{TenantID: f.tenant, UserID: f.ciso, Locale: "fr"}, []uuid.UUID{f.risk},
			domain.BulkChange{Action: domain.BulkActionChangeStatus, Status: string(s)})
		require.ErrorIs(t, err, domain.ErrValidation, "%s", s)
		require.Contains(t, domain.MessageFromError(err), "Fuite S3")
		require.Equal(t, domain.StateClosed, f.repo.risk.State())

		f = newClosureFixture(domain.StateAssessed)
		require.NoError(t, f.uc.CheckBulkStatus(ctx, f.tenant, []uuid.UUID{f.risk}, s, "fr"), "an open risk takes %s", s)
	}
	f := newClosureFixture(domain.StateClosed)
	require.NoError(t, f.uc.CheckBulkStatus(ctx, f.tenant, []uuid.UUID{f.risk}, domain.RiskClosed, "fr"))
}
