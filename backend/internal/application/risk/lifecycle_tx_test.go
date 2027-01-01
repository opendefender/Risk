// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// #1516 — a lifecycle change and its trail entry commit together or not at all.

// fakeLifecycleTx commits the risk and the entry only when the closure succeeds.
type fakeLifecycleTx struct {
	repo  *stateRepo
	risk  *domain.Risk
	event *domain.AuditEvent
	saved []domain.RiskClosureRequest
}

func (f *fakeLifecycleTx) PendingClosure(_ context.Context, tenantID, riskID uuid.UUID) (*domain.RiskClosureRequest, error) {
	for _, c := range f.repo.closures {
		if c.TenantID == tenantID && c.RiskID == riskID && c.Status == domain.ClosurePending {
			return &c, nil
		}
	}
	return nil, nil
}

func (f *fakeLifecycleTx) SaveClosure(_ context.Context, req *domain.RiskClosureRequest) error {
	f.saved = append(f.saved, *req)
	return nil
}

func (f *fakeLifecycleTx) RetireClosures(_ context.Context, tenantID, riskID uuid.UUID, at time.Time) error {
	for _, c := range f.repo.closures {
		if c.TenantID != tenantID || c.RiskID != riskID {
			continue
		}
		switch c.Status {
		case domain.ClosurePending:
			c.Status, c.DecidedAt = domain.ClosureCancelled, &at
		case domain.ClosureApproved:
			c.Status = domain.ClosureSuperseded
		default:
			continue
		}
		f.saved = append(f.saved, c)
	}
	return nil
}

func (f *fakeLifecycleTx) GetForUpdate(ctx context.Context, riskID, tenantID uuid.UUID) (*domain.Risk, error) {
	if f.repo.beforeLock != nil {
		f.repo.beforeLock(f.repo.risk)
	}
	return f.repo.GetByID(ctx, riskID, tenantID)
}

func (f *fakeLifecycleTx) Update(_ context.Context, r *domain.Risk) error {
	f.repo.calls = append(f.repo.calls, "update")
	if f.repo.failUpdate != nil {
		return f.repo.failUpdate
	}
	f.risk = r
	return nil
}

func (f *fakeLifecycleTx) AppendAudit(_ context.Context, e *domain.AuditEvent) error {
	f.repo.calls = append(f.repo.calls, "audit")
	if f.repo.failAudit != nil {
		return f.repo.failAudit
	}
	f.event = e
	return nil
}

func (r *stateRepo) runTx(_ context.Context, fn func(tx LifecycleTx) error) error {
	tx := &fakeLifecycleTx{repo: r}
	if err := fn(tx); err != nil {
		return err
	}
	if r.failCommit != nil {
		return r.failCommit
	}
	if tx.risk != nil {
		r.risk, r.updated = tx.risk, tx.risk
	}
	for _, c := range tx.saved {
		i := slices.IndexFunc(r.closures, func(x domain.RiskClosureRequest) bool { return x.ID == c.ID })
		if i < 0 {
			r.closures = append(r.closures, c)
		} else {
			r.closures[i] = c
		}
	}
	if tx.event != nil {
		r.events = append(r.events, tx.event)
	}
	return nil
}

func newLifecycleUC(repo *stateRepo) *TransitionRiskStateUseCase {
	return NewTransitionRiskStateUseCase(repo, repo.runTx)
}

func TestTransition_Success_WritesOneEntryInTheTransaction(t *testing.T) {
	repo, tenant, id := newFixture(domain.StateIdentified)
	actor := uuid.New()
	res, err := newLifecycleUC(repo).Execute(context.Background(), tenant, id, TransitionRiskStateInput{
		To: domain.StateAssessed, Comment: "scored with the RSSI", Actor: actor,
		Origin: domain.AuditOrigin{ActorType: domain.AuditActorServiceToken, ActorLabel: "tok", RequestID: "req-1"},
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(repo.events) != 1 {
		t.Fatalf("got %d entries, want 1", len(repo.events))
	}
	ev := repo.events[0]
	if res.AuditEvent != ev || res.Risk.State() != domain.StateAssessed {
		t.Fatal("the result must carry the written entry and the changed risk")
	}
	if ev.TenantID != tenant || ev.EntityType != "risk" || ev.EntityID != id.String() {
		t.Fatalf("entry mis-addressed: %+v", ev)
	}
	if ev.ActorID == nil || *ev.ActorID != actor || ev.ActorType != domain.AuditActorServiceToken || ev.RequestID != "req-1" {
		t.Fatalf("entry lost who and from where: %+v", ev)
	}
	if ev.Action != domain.AuditActionUpdate || ev.Source != domain.AuditSourceExplicit {
		t.Fatalf("action=%s source=%s", ev.Action, ev.Source)
	}
	if ev.Summary != "risk lifecycle moved from identified to assessed: Fuite S3" {
		t.Fatalf("summary = %q", ev.Summary)
	}
	if ev.Before["lifecycle_state"] != "identified" || ev.After["lifecycle_state"] != "assessed" {
		t.Fatalf("move not recorded: %v -> %v", ev.Before, ev.After)
	}
	for _, k := range []string{"status", "lifecycle_phase"} {
		if _, ok := ev.After[k].(string); !ok {
			t.Fatalf("after lacks %q: %v", k, ev.After)
		}
	}
	if ev.After["comment"] != "scored with the RSSI" {
		t.Fatal("the comment must be part of the trail")
	}
	if !strings.Contains(strings.Join(ev.ChangedFields, ","), "lifecycle_state") || strings.Contains(strings.Join(ev.ChangedFields, ","), "comment") {
		t.Fatalf("changed fields = %v", ev.ChangedFields)
	}
}

func TestTransition_NotFound(t *testing.T) {
	repo, tenant, _ := newFixture(domain.StateIdentified)
	_, err := newLifecycleUC(repo).Execute(context.Background(), tenant, uuid.New(), TransitionRiskStateInput{To: domain.StateAssessed})
	if !errors.Is(err, domain.ErrNotFound) || len(repo.events) != 0 {
		t.Fatalf("want ErrNotFound and no entry, got %v", err)
	}
}

func TestTransition_Unauthorized(t *testing.T) {
	repo, _, id := newFixture(domain.StateIdentified)
	for _, tenant := range []uuid.UUID{uuid.New(), uuid.Nil} {
		_, err := newLifecycleUC(repo).Execute(context.Background(), tenant, id, TransitionRiskStateInput{To: domain.StateAssessed})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	}
	if repo.updated != nil || len(repo.events) != 0 {
		t.Fatal("a foreign call wrote something")
	}
}

// failingChange is one of the three recorded actions, ready to run.
type failingChange struct {
	repo    *stateRepo
	tenant  uuid.UUID
	id      uuid.UUID
	notices *recordedNotices
	run     func() (*LifecycleResult, error)
}

func lifecycleActions() map[string]func() failingChange {
	build := func(state domain.RiskState, to domain.RiskState, renew bool) failingChange {
		repo, tenant, id := newFixture(state)
		owner := uuid.New()
		repo.risk.OwnerID = &owner
		if renew {
			began, ends := acceptNow.AddDate(0, -11, 0), acceptNow.AddDate(0, 0, 20)
			repo.risk.AcceptedAt, repo.risk.AcceptanceExpiresAt = &began, &ends
		}
		ap, _ := approvalAt(acceptNow.Add(-time.Hour))
		notices := &recordedNotices{}
		uc := acceptUC(repo, &approvalsSince{approvals: []domain.AcceptanceApproval{ap}}, nil).WithNotices(notices)
		in := TransitionRiskStateInput{To: to, Actor: uuid.New()}
		return failingChange{repo: repo, tenant: tenant, id: id, notices: notices, run: func() (*LifecycleResult, error) {
			if renew {
				return uc.RenewAcceptance(context.Background(), tenant, id, in)
			}
			return uc.Execute(context.Background(), tenant, id, in)
		}}
	}
	return map[string]func() failingChange{
		"transition": func() failingChange { return build(domain.StateIdentified, domain.StateAssessed, false) },
		"accept":     func() failingChange { return build(domain.StateInTreatment, domain.StateResidualAccepted, false) },
		"renew":      func() failingChange { return build(domain.StateResidualAccepted, domain.StateResidualAccepted, true) },
	}
}

func assertNothingChanged(t *testing.T, c failingChange, before domain.Risk, res *LifecycleResult, err error) {
	t.Helper()
	if err == nil || res != nil {
		t.Fatalf("want an error and no result, got %v %v", res, err)
	}
	if c.repo.updated != nil || c.repo.risk.LifecycleState != before.LifecycleState ||
		c.repo.risk.AcceptedAt != before.AcceptedAt || c.repo.risk.AcceptanceExpiresAt != before.AcceptanceExpiresAt {
		t.Fatal("the risk changed although the request failed")
	}
	if len(c.repo.events) != 0 {
		t.Fatal("an entry survived a failed request")
	}
	if len(c.notices.got) != 0 {
		t.Fatal("the owner was told about a change that was not saved")
	}
}

func trailFailure(t *testing.T, action string) {
	t.Helper()
	c := lifecycleActions()[action]()
	c.repo.failAudit = errors.New("boom")
	before := *c.repo.risk
	res, err := c.run()
	assertNothingChanged(t, c, before, res, err)
}

func TestTransition_TrailFailure_LeavesRiskUnchangedAndTellsNobody(t *testing.T) {
	trailFailure(t, "transition")
}

func TestAcceptResidual_TrailFailure_LeavesRiskUnchangedAndTellsNobody(t *testing.T) {
	trailFailure(t, "accept")
}

func TestRenewAcceptance_TrailFailure_LeavesRiskUnchangedAndTellsNobody(t *testing.T) {
	trailFailure(t, "renew")
}

func TestLifecycle_TrailFailure_LogsTenantAndRisk(t *testing.T) {
	for action, build := range lifecycleActions() {
		var buf bytes.Buffer
		old := log.Logger
		log.Logger = zerolog.New(&buf)
		c := build()
		c.repo.failAudit = errors.New("boom")
		_, _ = c.run()
		log.Logger = old

		line := buf.String()
		for _, want := range []string{`"level":"error"`, `"tenant_id":"` + c.tenant.String(), `"risk_id":"` + c.id.String(), `"step":"audit"`} {
			if !strings.Contains(line, want) {
				t.Fatalf("%s: log lacks %s: %q", action, want, line)
			}
		}
	}
}

func TestLifecycle_ErrorDoesNotExposeTheCause(t *testing.T) {
	cause := errors.New(`ERROR: relation "audit_events" (SQLSTATE 42P01)`)
	for _, fail := range []func(*stateRepo){
		func(r *stateRepo) { r.failUpdate = cause },
		func(r *stateRepo) { r.failAudit = cause },
		func(r *stateRepo) { r.failCommit = cause },
	} {
		c := lifecycleActions()["transition"]()
		fail(c.repo)
		before := *c.repo.risk
		res, err := c.run()
		assertNothingChanged(t, c, before, res, err)
		if !errors.Is(err, domain.ErrInternal) {
			t.Fatalf("want ErrInternal, got %v", err)
		}
		var app *domain.AppError
		if !errors.As(err, &app) || strings.Contains(app.Message+app.Detail+err.Error(), "SQLSTATE") {
			t.Fatalf("the cause leaked: %v", err)
		}
	}
}

func TestTransition_ConcurrentChange_IsConflict(t *testing.T) {
	c := lifecycleActions()["transition"]()
	c.repo.beforeLock = func(r *domain.Risk) { r.SetState(domain.StateClosed) }
	res, err := c.run()
	if res != nil || !errors.Is(err, domain.ErrConflict) || domain.ReasonFromError(err) != "risk_changed" {
		t.Fatalf("want a risk_changed conflict, got %v", err)
	}
	if c.repo.updated != nil || len(c.repo.events) != 0 || len(c.notices.got) != 0 {
		t.Fatal("a conflicting request wrote something")
	}
}

func TestRenewAcceptance_ApprovalSpentMeanwhile_IsConflict(t *testing.T) {
	c := lifecycleActions()["renew"]()
	c.repo.beforeLock = func(r *domain.Risk) {
		ap, _ := approvalAt(acceptNow.Add(-time.Minute))
		r.BeginAcceptance(acceptNow.Add(-time.Second), acceptNow.AddDate(1, 0, 0), ap)
	}
	res, err := c.run()
	if res != nil || !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
	if c.repo.updated != nil || len(c.repo.events) != 0 {
		t.Fatal("the approval was spent twice")
	}
}

func TestLifecycle_NoRunner_FailsClosed(t *testing.T) {
	repo, tenant, id := newFixture(domain.StateIdentified)
	_, err := NewTransitionRiskStateUseCase(repo, nil).
		Execute(context.Background(), tenant, id, TransitionRiskStateInput{To: domain.StateAssessed})
	if !errors.Is(err, domain.ErrInternal) {
		t.Fatalf("want ErrInternal, got %v", err)
	}
	if repo.updated != nil {
		t.Fatal("the risk was written without a trail")
	}
}

func TestTransition_CommentWithNUL_IsValidation(t *testing.T) {
	for _, comment := range []string{"a\x00b", "a\xffb"} {
		for action, build := range lifecycleActions() {
			c := build()
			var err error
			in := TransitionRiskStateInput{To: domain.StateAssessed, Comment: comment}
			uc := newLifecycleUC(c.repo)
			if action == "renew" {
				_, err = uc.RenewAcceptance(context.Background(), c.tenant, c.id, in)
			} else {
				_, err = uc.Execute(context.Background(), c.tenant, c.id, in)
			}
			if !errors.Is(err, domain.ErrValidation) || c.repo.updated != nil {
				t.Fatalf("%s: want ErrValidation and no write, got %v", action, err)
			}
		}
	}
}

func TestTransition_AuditIsTheLastWrite(t *testing.T) {
	for action, build := range lifecycleActions() {
		c := build()
		if _, err := c.run(); err != nil {
			t.Fatalf("%s: %v", action, err)
		}
		if strings.Join(c.repo.calls, ",") != "update,audit" {
			t.Fatalf("%s: writes = %v", action, c.repo.calls)
		}
		if len(c.repo.events) != 1 || len(c.notices.got) > 1 {
			t.Fatalf("%s: entries=%d notices=%d", action, len(c.repo.events), len(c.notices.got))
		}
	}
}

func TestTransition_ConflictMessageFollowsTheLocale(t *testing.T) {
	for locale, want := range map[string]string{
		"":      "le risque a changé pendant le traitement de cette demande, rechargez-le puis recommencez",
		"fr":    "le risque a changé pendant le traitement de cette demande, rechargez-le puis recommencez",
		"en":    "the risk changed while this request was being processed, reload it and try again",
		"en-GB": "the risk changed while this request was being processed, reload it and try again",
	} {
		repo, tenant, id := newFixture(domain.StateIdentified)
		repo.beforeLock = func(r *domain.Risk) { r.SetState(domain.StateClosed) }
		_, err := newLifecycleUC(repo).Execute(context.Background(), tenant, id,
			TransitionRiskStateInput{To: domain.StateAssessed, Locale: locale})
		if got := domain.MessageFromError(err); got != want {
			t.Fatalf("locale %q: %q", locale, got)
		}
	}
}

// decidedOnRead dates each approval at the moment it is read, moving the clock.
type decidedOnRead struct {
	clock *time.Time
	last  time.Time
}

func (d *decidedOnRead) AcceptanceApproval(context.Context, uuid.UUID, uuid.UUID, *time.Time) (*domain.AcceptanceApproval, *uuid.UUID, error) {
	*d.clock = d.clock.Add(time.Minute)
	d.last = *d.clock
	return &domain.AcceptanceApproval{RequestID: uuid.New(), ApprovedAt: d.last}, nil, nil
}

// An approval dated after accepted_at would count as unspent and serve twice.
func TestAcceptResidual_IsDatedAfterTheApprovalItSpends(t *testing.T) {
	repo, tenant, id := newFixture(domain.StateInTreatment)
	clock := acceptNow
	approvals := &decidedOnRead{clock: &clock}
	uc := acceptUC(repo, approvals, nil).WithClock(func() time.Time { return clock })

	res, err := uc.Execute(context.Background(), tenant, id, TransitionRiskStateInput{To: domain.StateResidualAccepted})
	if err != nil {
		t.Fatal(err)
	}
	if res.Risk.AcceptedAt.Before(approvals.last) {
		t.Fatalf("accepted_at %v is before the approval it spends, %v", res.Risk.AcceptedAt, approvals.last)
	}
}
