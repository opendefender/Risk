// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
)

// #1964: lowering the severity must not be a way round the mandatory
// post-mortem, and takes a reason and a second person.

type fakeGate struct{ published bool }

func (g *fakeGate) PublishedReviewExists(context.Context, string, uint) (bool, string) {
	return g.published, "still to write: summary"
}

type fakeNotifier struct{ requested, changed int }

func (n *fakeNotifier) NotifyDeclared(context.Context, *domain.Incident) {}
func (n *fakeNotifier) NotifySeverityChanged(context.Context, *domain.Incident, string, string) {
	n.changed++
}
func (n *fakeNotifier) NotifyDowngradeRequested(context.Context, *domain.Incident) { n.requested++ }

type downgradeFixture struct {
	svc      *IncidentService
	gate     *fakeGate
	notifier *fakeNotifier
	tenant   string
	id       uint
	asker    uuid.UUID
	other    uuid.UUID
}

func newDowngradeFixture(t *testing.T, severity string) *downgradeFixture {
	t.Helper()
	db := newIncidentRiskDB(t)
	f := &downgradeFixture{gate: &fakeGate{}, notifier: &fakeNotifier{}, tenant: uuid.NewString(), asker: uuid.New(), other: uuid.New()}
	f.svc = NewIncidentService(db).WithPostMortemGate(f.gate).WithNotifier(f.notifier)
	inc, err := f.svc.CreateIncident(context.Background(), f.tenant, domain.IncidentCreateRequest{Title: "i", Severity: severity})
	require.NoError(t, err)
	require.Equal(t, severity, inc.PeakSeverity)
	f.id = inc.ID
	return f
}

func (f *downgradeFixture) put(req domain.IncidentUpdateRequest) error {
	_, err := f.svc.UpdateIncident(context.Background(), f.tenant, f.id, req, f.asker.String())
	return err
}

func (f *downgradeFixture) request(t *testing.T, to string) {
	t.Helper()
	_, err := f.svc.RequestDowngrade(f.tenant, f.id, domain.IncidentDowngradeRequest{Severity: to, Reason: "test account only"}, f.asker)
	require.NoError(t, err)
}

func (f *downgradeFixture) get(t *testing.T) *domain.Incident {
	t.Helper()
	inc, err := f.svc.GetIncident(f.tenant, f.id)
	require.NoError(t, err)
	return inc
}

func (f *downgradeFixture) timeline(t *testing.T) string {
	t.Helper()
	entries, err := f.svc.GetTimeline(f.tenant, f.id)
	require.NoError(t, err)
	var b strings.Builder
	for _, e := range entries {
		b.WriteString(e.Message + "|" + e.CreatedBy + "|" + string(e.Metadata) + "\n")
	}
	return b.String()
}

func TestUpdateIncident_LowerAndCloseInOneRequest_IsRefused(t *testing.T) {
	f := newDowngradeFixture(t, "critical")
	err := f.put(domain.IncidentUpdateRequest{Severity: "medium", Status: "closed"})
	require.ErrorIs(t, err, domain.ErrValidation)
	require.Equal(t, ReasonDowngradeNeedsApproval, domain.ReasonFromError(err))
	require.Contains(t, domain.MessageFromError(err), "post-mortem")
	inc := f.get(t)
	require.Equal(t, "critical", inc.Severity)
	require.Equal(t, "open", inc.Status)
}

func TestUpdateIncident_NeverLowersASeverity(t *testing.T) {
	for _, c := range [][2]string{{"critical", "high"}, {"high", "medium"}, {"medium", "low"}} {
		f := newDowngradeFixture(t, c[0])
		require.ErrorIs(t, f.put(domain.IncidentUpdateRequest{Severity: c[1]}), domain.ErrValidation, c)
		require.Equal(t, c[0], f.get(t).Severity)
	}
}

func TestDowngrade_Success_KeepsThePostMortemObligation(t *testing.T) {
	f := newDowngradeFixture(t, "critical")
	f.request(t, "medium")
	require.Equal(t, 1, f.notifier.requested)
	require.Equal(t, "critical", f.get(t).Severity, "a request changes nothing yet")

	_, err := f.svc.DecideDowngrade(f.tenant, f.id, domain.IncidentDowngradeDecision{Decision: "approve", Severity: "medium"}, f.other)
	require.NoError(t, err)
	inc := f.get(t)
	require.Equal(t, "medium", inc.Severity)
	require.Equal(t, "critical", inc.PeakSeverity)
	require.Empty(t, inc.DowngradeTo)
	require.Empty(t, inc.DowngradeRequestedBy)
	require.Nil(t, inc.DowngradeRequestedAt)
	require.Equal(t, 1, f.notifier.changed)

	log := f.timeline(t)
	require.Contains(t, log, "Severity downgrade requested from critical to medium: test account only|"+f.asker.String())
	require.Contains(t, log, "Severity downgrade approved from critical to medium|"+f.other.String())
	require.Contains(t, log, "Severity changed from critical to medium|"+f.other.String())

	for _, status := range []string{"closed", "resolved"} {
		err = f.put(domain.IncidentUpdateRequest{Status: status})
		require.ErrorIs(t, err, domain.ErrValidation, status)
		require.Equal(t, ReasonPostMortemRequired, domain.ReasonFromError(err))
	}
	f.gate.published = true
	require.NoError(t, f.put(domain.IncidentUpdateRequest{Status: "closed"}))
	require.Equal(t, "closed", f.get(t).Status)
}

func TestDowngrade_RequesterCannotApprove_ButMayWithdraw(t *testing.T) {
	f := newDowngradeFixture(t, "critical")
	f.request(t, "low")
	_, err := f.svc.DecideDowngrade(f.tenant, f.id, domain.IncidentDowngradeDecision{Decision: "approve", Severity: "low"}, f.asker)
	require.ErrorIs(t, err, domain.ErrForbidden)
	require.Equal(t, 403, domain.HTTPStatusFromError(err))
	require.Equal(t, ReasonDowngradeSelfApproval, domain.ReasonFromError(err))
	require.Equal(t, "critical", f.get(t).Severity)

	_, err = f.svc.DecideDowngrade(f.tenant, f.id, domain.IncidentDowngradeDecision{Decision: "reject", Severity: "low"}, f.asker)
	require.NoError(t, err)
	require.Empty(t, f.get(t).DowngradeTo)
	require.Contains(t, f.timeline(t), "downgrade withdrawn")
}

func TestDowngrade_RefusalNeedsAComment(t *testing.T) {
	f := newDowngradeFixture(t, "critical")
	f.request(t, "low")
	in := domain.IncidentDowngradeDecision{Decision: "reject", Severity: "low", Comment: "  "}
	_, err := f.svc.DecideDowngrade(f.tenant, f.id, in, f.other)
	require.ErrorIs(t, err, domain.ErrValidation)
	in.Comment = "data did leak"
	_, err = f.svc.DecideDowngrade(f.tenant, f.id, in, f.other)
	require.NoError(t, err)
	require.Equal(t, "critical", f.get(t).Severity)
	require.Contains(t, f.timeline(t), "downgrade refused from critical to low: data did leak")
}

func TestDowngrade_InvalidRequests(t *testing.T) {
	f := newDowngradeFixture(t, "high")
	for name, in := range map[string]domain.IncidentDowngradeRequest{
		"no reason":    {Severity: "low", Reason: " \n"},
		"same":         {Severity: "high", Reason: "r"},
		"higher":       {Severity: "critical", Reason: "r"},
		"unknown":      {Severity: "none", Reason: "r"},
		"endless text": {Severity: "low", Reason: strings.Repeat("é", 2001)},
	} {
		_, err := f.svc.RequestDowngrade(f.tenant, f.id, in, f.asker)
		require.ErrorIs(t, err, domain.ErrValidation, name)
	}
	_, err := f.svc.DecideDowngrade(f.tenant, f.id, domain.IncidentDowngradeDecision{Decision: "approve", Severity: "low"}, f.other)
	require.ErrorIs(t, err, domain.ErrValidation, "nothing pending")
}

func TestDowngrade_OnePendingAndOnlyTheOneShown(t *testing.T) {
	f := newDowngradeFixture(t, "critical")
	f.request(t, "high")
	_, err := f.svc.RequestDowngrade(f.tenant, f.id, domain.IncidentDowngradeRequest{Severity: "low", Reason: "r"}, f.other)
	require.ErrorIs(t, err, domain.ErrConflict)
	require.Equal(t, 409, domain.HTTPStatusFromError(err))
	_, err = f.svc.DecideDowngrade(f.tenant, f.id, domain.IncidentDowngradeDecision{Decision: "approve", Severity: "low"}, f.other)
	require.ErrorIs(t, err, domain.ErrConflict, "the decider was shown another request")
}

func TestDowngrade_NotFound(t *testing.T) {
	f := newDowngradeFixture(t, "critical")
	f.request(t, "low")
	foreign := uuid.NewString()
	_, err := f.svc.RequestDowngrade(foreign, f.id, domain.IncidentDowngradeRequest{Severity: "low", Reason: "r"}, f.other)
	require.ErrorIs(t, err, domain.ErrNotFound)
	_, err = f.svc.DecideDowngrade(foreign, f.id, domain.IncidentDowngradeDecision{Decision: "approve", Severity: "low"}, f.other)
	require.ErrorIs(t, err, domain.ErrNotFound)
	require.Equal(t, 404, domain.HTTPStatusFromError(err))
	require.Equal(t, "critical", f.get(t).Severity)
}

func TestDowngrade_Unauthorized(t *testing.T) {
	f := newDowngradeFixture(t, "critical")
	_, err := f.svc.RequestDowngrade(f.tenant, f.id, domain.IncidentDowngradeRequest{Severity: "low", Reason: "r"}, uuid.Nil)
	require.Equal(t, 401, domain.HTTPStatusFromError(err))
	_, err = f.svc.DecideDowngrade("", f.id, domain.IncidentDowngradeDecision{Decision: "approve", Severity: "low"}, f.other)
	require.Equal(t, 401, domain.HTTPStatusFromError(err))
}

func TestUpdateIncident_RaisingCancelsAPendingDowngrade(t *testing.T) {
	f := newDowngradeFixture(t, "high")
	f.request(t, "low")
	require.NoError(t, f.put(domain.IncidentUpdateRequest{Severity: "critical"}))
	inc := f.get(t)
	require.Equal(t, "critical", inc.PeakSeverity)
	require.Empty(t, inc.DowngradeTo)
	require.Contains(t, f.timeline(t), "cancelled")
}

func TestUpdateIncident_RaisingAClosedIncidentToCritical_NeedsTheReview(t *testing.T) {
	f := newDowngradeFixture(t, "low")
	require.NoError(t, f.put(domain.IncidentUpdateRequest{Status: "closed"}))
	require.ErrorIs(t, f.put(domain.IncidentUpdateRequest{Severity: "critical"}), domain.ErrValidation)
	require.NoError(t, f.put(domain.IncidentUpdateRequest{Severity: "critical", Status: "open"}))
}

// A downgrade requested between the read and the write of a raise must not
// survive it: the raise is refused instead, and the retry cancels the request.
func TestUpdateIncident_RaiseRacingADowngradeRequest_Conflicts(t *testing.T) {
	f := newDowngradeFixture(t, "high")
	raced := false
	require.NoError(t, f.svc.db.Callback().Update().Before("gorm:update").Register("race", func(tx *gorm.DB) {
		if raced {
			return
		}
		raced = true
		tx.Session(&gorm.Session{NewDB: true}).Exec("UPDATE incidents SET downgrade_to = 'low' WHERE id = ?", f.id)
	}))
	require.ErrorIs(t, f.put(domain.IncidentUpdateRequest{Severity: "critical"}), domain.ErrConflict)
	require.True(t, raced)
	require.Equal(t, "high", f.get(t).Severity)
}

// A row from before the peak was recorded still counts its current severity.
func TestUpdateIncident_LegacyRowWithoutPeak(t *testing.T) {
	f := newDowngradeFixture(t, "critical")
	require.NoError(t, f.svc.db.Exec("UPDATE incidents SET peak_severity = NULL").Error)
	require.ErrorIs(t, f.put(domain.IncidentUpdateRequest{Status: "closed"}), domain.ErrValidation)
	require.NoError(t, f.put(domain.IncidentUpdateRequest{Title: "renamed"}))
	require.Equal(t, "critical", f.get(t).PeakSeverity)
}
