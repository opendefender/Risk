// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"encoding/json"
	"strings"

	"github.com/google/uuid"
)

// Asking for a risk to be accepted, from its own sheet (#1985).

const (
	// ApproverRoleRiskOwner is a step role filled in per risk: the request
	// replaces it with the owner of the risk it is about. Not to be confused
	// with the business role "risk_owner", which any number of members hold.
	ApproverRoleRiskOwner = "this_risk_owner"

	// Keys of an acceptance request's payload.
	AcceptancePayloadMonths   = "acceptance_months"
	AcceptancePayloadMeasures = "compensating_measures"
	AcceptancePayloadAgreed   = "agreed_by_requester"

	// MaxAcceptanceText bounds the reason and the compensating measures.
	MaxAcceptanceText = 1000
)

// DefaultAcceptanceWorkflow is the workflow every organization starts with: the
// owner of the risk, then the CISO. Migration 0101 writes the same row for the
// organizations that existed before it.
func DefaultAcceptanceWorkflow(tenantID uuid.UUID) *ApprovalWorkflow {
	return &ApprovalWorkflow{
		TenantID:    tenantID,
		Name:        "Acceptation d'un risque",
		Description: "Le responsable du risque, puis le RSSI.",
		EntityType:  "risk_acceptance",
		Action:      "accept",
		RequestType: "risk_acceptance",
		Mode:        ApprovalModeSequential,
		Enabled:     true,
		IsDefault:   true,
		Steps: WorkflowStepList{
			{Order: 0, Name: "Responsable du risque", ApproverRole: ApproverRoleRiskOwner, MinApprovals: 1},
			{Order: 1, Name: "RSSI", ApproverRole: string(BusinessRoleRSSI), MinApprovals: 1},
		},
	}
}

// AcceptanceMonths reads the requested duration. 0 when the request names none.
func (r *ApprovalRequest) AcceptanceMonths() int {
	if r == nil {
		return 0
	}
	switch v := r.Payload[AcceptancePayloadMonths].(type) {
	case int:
		return v
	case float64: // read back from jsonb
		return int(v)
	case json.Number:
		n, _ := v.Int64()
		return int(n)
	}
	return 0
}

// AcceptanceMember is an active member, as the acceptance rules see them.
type AcceptanceMember struct {
	UserID  uuid.UUID
	Name    string
	Roles   []string // organization role and business role
	IsAdmin bool
}

func (m AcceptanceMember) hasRole(role string) bool {
	for _, r := range m.Roles {
		if strings.EqualFold(strings.TrimSpace(r), role) {
			return true
		}
	}
	return false
}

// AcceptanceBlocker says why a request cannot be made.
type AcceptanceBlocker string

const (
	AcceptanceNotInTreatment AcceptanceBlocker = "not_in_treatment"
	AcceptanceNoWorkflow     AcceptanceBlocker = "no_workflow"
	AcceptanceNoOwner        AcceptanceBlocker = "no_owner"
	// AcceptanceOwnerInactive: the owner is no longer an active member.
	AcceptanceOwnerInactive AcceptanceBlocker = "owner_inactive"
	// AcceptanceNoApprover: nobody else can sign one of the steps.
	AcceptanceNoApprover AcceptanceBlocker = "no_approver"
)

// AcceptancePlan is a workflow applied to one risk and one requester.
type AcceptancePlan struct {
	Steps []WorkflowStep
	// Signers is who may sign each step, in the order of Steps.
	Signers [][]AcceptanceMember
	// Candidates is who the requester may propose for the last step. Empty when
	// that step takes several signatures.
	Candidates []AcceptanceMember
	// Agreed names the roles whose agreement is the request itself.
	Agreed  []string
	Blocker AcceptanceBlocker
}

// HasRiskOwnerStep reports that a workflow needs the owner of the risk.
func HasRiskOwnerStep(steps []WorkflowStep) bool {
	for _, s := range steps {
		if isRole(s, ApproverRoleRiskOwner) {
			return true
		}
	}
	return false
}

func isRole(s WorkflowStep, role string) bool {
	return strings.EqualFold(strings.TrimSpace(s.ApproverRole), role)
}

// PlanAcceptance works out who has to sign.
//
// Nobody signs their own request, so a requester who is the owner of the risk
// or the CISO has given their agreement by asking, and that step is dropped.
// The step of the other person always stays: at least one person who is not the
// requester signs. Steps of a workflow without a risk owner step are never
// dropped, they mean what the administrator wrote.
func PlanAcceptance(steps []WorkflowStep, requester uuid.UUID, owner *uuid.UUID, members []AcceptanceMember) AcceptancePlan {
	var plan AcceptancePlan
	ciso := string(BusinessRoleRSSI)
	find := func(id uuid.UUID) *AcceptanceMember {
		for i := range members {
			if members[i].UserID == id {
				return &members[i]
			}
		}
		return nil
	}

	ownerSigns := false
	if HasRiskOwnerStep(steps) {
		if owner == nil || *owner == uuid.Nil {
			plan.Blocker = AcceptanceNoOwner
			return plan
		}
		if find(*owner) == nil {
			plan.Blocker = AcceptanceOwnerInactive
			return plan
		}
		ownerSigns = *owner != requester
	}

	for _, s := range steps {
		if isRole(s, ApproverRoleRiskOwner) {
			if !ownerSigns {
				plan.Agreed = append(plan.Agreed, ApproverRoleRiskOwner)
				continue
			}
			s.ApproverRole, s.ApproverUserIDs = "", []string{owner.String()}
			s.MinApprovals, s.QuorumPercent = 1, 0
		} else if ownerSigns && isRole(s, ciso) && s.MinApprovals <= 1 && len(s.ApproverUserIDs) == 0 {
			if me := find(requester); me != nil && me.hasRole(ciso) {
				plan.Agreed = append(plan.Agreed, ciso)
				continue
			}
			// The owner is the only CISO: one signature says both.
			if find(*owner).hasRole(ciso) && !anotherHolds(members, ciso, requester, *owner) {
				continue
			}
		}

		signers, asAdmin := stepSigners(s, requester, members)
		if len(signers) == 0 || len(signers) < RequiredApprovals(s) {
			plan.Blocker = AcceptanceNoApprover
			return plan
		}
		if asAdmin {
			// Nobody holds the role: the administrators who may sign in their
			// place are named, or the step would notify nobody.
			s.ApproverUserIDs = memberIDs(signers)
		}
		s.Order = len(plan.Steps)
		plan.Steps = append(plan.Steps, s)
		plan.Signers = append(plan.Signers, signers)
	}

	if len(plan.Steps) == 0 {
		plan.Blocker = AcceptanceNoApprover
		return plan
	}
	last := len(plan.Steps) - 1
	if RequiredApprovals(plan.Steps[last]) == 1 {
		plan.Candidates = plan.Signers[last]
	}
	return plan
}

// Propose reserves the last step for one of the candidates. False when the
// person is not one of them.
func (p *AcceptancePlan) Propose(id uuid.UUID) bool {
	for _, c := range p.Candidates {
		if c.UserID != id {
			continue
		}
		last := len(p.Steps) - 1
		p.Steps[last].ApproverRole = ""
		p.Steps[last].ApproverUserIDs = []string{id.String()}
		p.Signers[last] = []AcceptanceMember{c}
		return true
	}
	return false
}

func anotherHolds(members []AcceptanceMember, role string, except ...uuid.UUID) bool {
next:
	for _, m := range members {
		for _, id := range except {
			if m.UserID == id {
				continue next
			}
		}
		if m.hasRole(role) {
			return true
		}
	}
	return false
}

// stepSigners lists who can sign a step, with the rule that decides it at
// signature time. Administrators may sign anything, so they are listed only
// when nobody else can.
func stepSigners(s WorkflowStep, requester uuid.UUID, members []AcceptanceMember) (out []AcceptanceMember, asAdmin bool) {
	req := &ApprovalRequest{RequestedBy: requester}
	pick := func(admin bool) []AcceptanceMember {
		var found []AcceptanceMember
		for _, m := range members {
			who := Approver{UserID: m.UserID, Roles: m.Roles, IsAdmin: admin && m.IsAdmin}
			if CanSign(req, &s, who).Eligible {
				found = append(found, m)
			}
		}
		return found
	}
	if out = pick(false); len(out) > 0 {
		return out, false
	}
	return pick(true), true
}

func memberIDs(members []AcceptanceMember) []string {
	out := make([]string, 0, len(members))
	for _, m := range members {
		out = append(out, m.UserID.String())
	}
	return out
}
