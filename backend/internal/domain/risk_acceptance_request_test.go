// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestPlanAcceptance(t *testing.T) {
	owner, ciso, ciso2, analyst, admin := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	member := func(id uuid.UUID, admin bool, roles ...string) AcceptanceMember {
		return AcceptanceMember{UserID: id, IsAdmin: admin, Roles: roles}
	}
	everyone := []AcceptanceMember{
		member(owner, false, "user", "risk_owner"), member(ciso, false, "user", "rssi"),
		member(analyst, false, "user", "security_analyst"), member(admin, true, "admin"),
	}
	steps := DefaultAcceptanceWorkflow(uuid.New()).Steps
	manager := []WorkflowStep{{Name: "m", ApproverRole: "rssi", MinApprovals: 1}}

	for _, c := range []struct {
		name      string
		steps     []WorkflowStep
		requester uuid.UUID
		owner     *uuid.UUID
		members   []AcceptanceMember
		want      [][]uuid.UUID
		blocker   AcceptanceBlocker
	}{
		{"somebody else asks: owner then CISO", steps, analyst, &owner, everyone, [][]uuid.UUID{{owner}, {ciso}}, ""},
		{"the owner asks: CISO only", steps, owner, &owner, everyone, [][]uuid.UUID{{ciso}}, ""},
		{"the CISO asks: owner only", steps, ciso, &owner, everyone, [][]uuid.UUID{{owner}}, ""},
		{"the owner is the CISO and asks: another CISO", steps, ciso, &ciso,
			append([]AcceptanceMember{member(ciso2, false, "user", "rssi")}, everyone...), [][]uuid.UUID{{ciso2}}, ""},
		{"the owner is the only CISO and asks: an administrator", steps, ciso, &ciso, everyone, [][]uuid.UUID{{admin}}, ""},
		{"the owner is the only CISO, somebody else asks: one signature", steps, analyst, &ciso, everyone, [][]uuid.UUID{{ciso}}, ""},
		{"no CISO: an administrator signs", steps, owner, &owner,
			[]AcceptanceMember{everyone[0], everyone[3]}, [][]uuid.UUID{{admin}}, ""},
		{"alone in the organization", steps, admin, &admin, []AcceptanceMember{everyone[3]}, nil, AcceptanceNoApprover},
		{"no owner", steps, analyst, nil, everyone, nil, AcceptanceNoOwner},
		{"owner left", steps, analyst, &ciso2, everyone, nil, AcceptanceOwnerInactive},
		{"a workflow without the owner never drops a step", manager, ciso, nil, everyone, [][]uuid.UUID{{admin}}, ""},
		{"more signatures than people", []WorkflowStep{{ApproverRole: "rssi", MinApprovals: 2}}, analyst, nil, everyone, nil, AcceptanceNoApprover},
	} {
		t.Run(c.name, func(t *testing.T) {
			plan := PlanAcceptance(c.steps, c.requester, c.owner, c.members)
			require.Equal(t, c.blocker, plan.Blocker)
			if c.blocker != "" {
				return
			}
			var got [][]uuid.UUID
			for i, signers := range plan.Signers {
				require.Equal(t, i, plan.Steps[i].Order)
				var ids []uuid.UUID
				for _, s := range signers {
					ids = append(ids, s.UserID)
					require.NotEqual(t, c.requester, s.UserID)
				}
				got = append(got, ids)
			}
			require.Equal(t, c.want, got)
		})
	}
}

func TestAcceptancePlan_Propose(t *testing.T) {
	owner, a, b, other := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	members := []AcceptanceMember{
		{UserID: owner, Roles: []string{"user"}}, {UserID: other, Roles: []string{"user"}},
		{UserID: a, Roles: []string{"user", "rssi"}}, {UserID: b, Roles: []string{"user", "rssi"}},
	}
	plan := PlanAcceptance(DefaultAcceptanceWorkflow(uuid.New()).Steps, owner, &owner, members)
	require.Len(t, plan.Candidates, 2)
	require.False(t, plan.Propose(other))
	require.False(t, plan.Propose(owner))
	require.True(t, plan.Propose(b))

	req := &ApprovalRequest{RequestedBy: owner, Status: ApprovalPending, Steps: plan.Steps}
	step := &req.Steps[0]
	require.True(t, CanSign(req, step, Approver{UserID: b, Roles: []string{"user", "rssi"}}).Eligible)
	require.False(t, CanSign(req, step, Approver{UserID: a, Roles: []string{"user", "rssi"}}).Eligible)

	// Several signatures: naming one person would lower the number required.
	several := PlanAcceptance([]WorkflowStep{{ApproverRole: "rssi", MinApprovals: 2}}, owner, nil, members)
	require.Empty(t, several.Blocker)
	require.Empty(t, several.Candidates)
}
