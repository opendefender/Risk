// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).
package domain

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func submittedPlan() (*Mitigation, uuid.UUID) {
	author := uuid.New()
	m := &Mitigation{ID: uuid.New(), CreatedBy: author}
	m.Submit(author, time.Now())
	return m, author
}

// #2001: who is an author, and so can never validate.
func TestValidationFor_EveryAuthorIsRefused(t *testing.T) {
	user := uuid.New()
	for name, tc := range map[string]struct {
		set   func(*Mitigation)
		steps MitigationSteps
	}{
		"creator":                 {set: func(m *Mitigation) { m.CreatedBy = user }},
		"submitter":               {set: func(m *Mitigation) { m.SubmittedBy = &user }},
		"owner":                   {set: func(m *Mitigation) { m.OwnerID = &user }},
		"assignee":                {set: func(m *Mitigation) { m.AssigneeID = &user }},
		"assignee, older list":    {set: func(m *Mitigation) { m.AssignedTo = UUIDArray{uuid.New(), user} }},
		"completed a step":        {set: func(*Mitigation) {}, steps: MitigationSteps{CompletedBy: []uuid.UUID{uuid.New(), user}}},
		"the validator they name": {set: func(m *Mitigation) { m.CreatedBy, m.ReviewerID = user, &user }},
	} {
		t.Run(name, func(t *testing.T) {
			m, _ := submittedPlan()
			tc.set(m)
			got := m.ValidationFor(user, tc.steps)
			require.False(t, got.CanValidate)
			require.Equal(t, ValidationIsAuthor, got.Blocker)
			require.True(t, m.ValidationFor(uuid.New(), tc.steps).CanValidate, "anybody else may")
		})
	}
}

func TestValidationFor_OtherBlockers(t *testing.T) {
	other := uuid.New()
	m, _ := submittedPlan()
	require.Equal(t, ValidationStepsOpen, m.ValidationFor(other, MitigationSteps{Open: 1}).Blocker)
	require.Equal(t, ValidationIsAuthor, m.ValidationFor(uuid.Nil, MitigationSteps{}).Blocker, "nobody is not a second person")
	for _, s := range []MitigationStatus{MitigationPlanned, MitigationInProgress, MitigationCancelled} {
		m.Status = s
		require.Equal(t, ValidationNotSubmitted, m.ValidationFor(other, MitigationSteps{}).Blocker, s)
	}
	m.Status, m.ApprovedBy = MitigationDone, &other
	got := m.ValidationFor(uuid.New(), MitigationSteps{})
	require.True(t, got.Validated)
	require.Equal(t, ValidationAlreadyDone, got.Blocker)
}

func TestValidated(t *testing.T) {
	m, author := submittedPlan()
	other, now := uuid.New(), time.Now()
	require.False(t, m.Validated(), "submitted only")
	m.Status = MitigationDone
	require.False(t, m.Validated(), "done, nobody approved")
	m.ApprovedBy, m.ApprovedAt = &author, &now
	require.False(t, m.Validated(), "approved by its author")
	m.ApprovedBy = &other
	require.True(t, m.Validated())
	m.SubmittedAt = nil
	require.False(t, m.Validated(), "approved before the rule")
	require.True(t, m.ValidationFor(other, MitigationSteps{}).CanValidate, "and can be, without reopening")
	require.False(t, (*Mitigation)(nil).Validated())
}

func TestValidationBlocker_Err(t *testing.T) {
	require.NoError(t, ValidationBlocker("").Err("fr"))
	for b, code := range map[ValidationBlocker]int{
		ValidationIsAuthor: http.StatusForbidden, ValidationAlreadyDone: http.StatusConflict,
		ValidationStepsOpen: http.StatusBadRequest, ValidationNotSubmitted: http.StatusBadRequest,
	} {
		require.Equal(t, code, HTTPStatusFromError(b.Err("fr")), b)
		require.NotEqual(t, b.Err("fr").Error(), b.Err("en").Error(), b)
	}
}
