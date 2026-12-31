// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"time"

	"github.com/google/uuid"
)

// Closing a risk that was not treated (#1965, owner decision 2026-12-29).
//
// It takes a reason and two people: the owner of the risk and the CISO. One
// asks, the other approves, and the risk stays open in between. When the owner
// is also the only CISO, the request names a second approver.

// MaxClosureReason bounds the reason, like a transition comment.
const MaxClosureReason = 1000

// ClosureRequestStatus is where a closure request stands.
type ClosureRequestStatus string

const (
	ClosurePending   ClosureRequestStatus = "pending"
	ClosureApproved  ClosureRequestStatus = "approved"
	ClosureRejected  ClosureRequestStatus = "rejected"
	ClosureCancelled ClosureRequestStatus = "cancelled" // withdrawn, or overtaken by another change
	// ClosureSuperseded is an approved closure whose risk was reopened since.
	ClosureSuperseded ClosureRequestStatus = "superseded"
)

// RiskClosureRequest is one request to close an untreated risk. At most one is
// pending per risk (partial unique index).
type RiskClosureRequest struct {
	ID       uuid.UUID            `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID uuid.UUID            `gorm:"type:uuid;not null;index:idx_risk_closure_tenant_risk,priority:1;uniqueIndex:uq_risk_closure_pending,priority:1,where:status = 'pending'" json:"tenant_id"`
	RiskID   uuid.UUID            `gorm:"type:uuid;not null;index:idx_risk_closure_tenant_risk,priority:2;uniqueIndex:uq_risk_closure_pending,priority:2,where:status = 'pending'" json:"risk_id"`
	Status   ClosureRequestStatus `gorm:"type:varchar(16);not null;default:'pending'" json:"status"`
	Reason   string               `gorm:"type:text;not null" json:"reason"`
	// FromState is the state the request was made in. A risk that moved since
	// needs a new request.
	FromState RiskState `gorm:"type:varchar(24);not null" json:"from_state"`
	// OwnerID is the owner of the risk when it was requested. Another owner
	// since then needs a new request, whoever made this one.
	OwnerID     uuid.UUID `gorm:"type:uuid;not null" json:"owner_id"`
	RequestedBy uuid.UUID `gorm:"type:uuid;not null" json:"requested_by"`
	RequestedAt time.Time `gorm:"not null" json:"requested_at"`
	// SecondApproverID is set only when the owner is also the only CISO.
	SecondApproverID *uuid.UUID `gorm:"type:uuid" json:"second_approver_id,omitempty"`
	DecidedBy        *uuid.UUID `gorm:"type:uuid" json:"decided_by,omitempty"`
	DecidedAt        *time.Time `json:"decided_at,omitempty"`
	DecisionComment  string     `gorm:"type:text" json:"decision_comment,omitempty"`
	// ScoreAtClosure is Risk.Score when the closure was approved.
	ScoreAtClosure *float64 `json:"score_at_closure,omitempty"`
}

func (RiskClosureRequest) TableName() string { return "risk_closure_requests" }

// Decide settles a pending request.
func (r *RiskClosureRequest) Decide(status ClosureRequestStatus, by uuid.UUID, comment string, at time.Time) {
	r.Status = status
	r.DecidedBy = &by
	r.DecidedAt = &at
	r.DecisionComment = comment
}

// ClosureMember is an active member who can change risks, as the rule sees them.
type ClosureMember struct {
	UserID uuid.UUID
	Name   string
	IsCISO bool
}

// ClosureParties is who may agree to close one risk.
type ClosureParties struct {
	OwnerID *uuid.UUID
	Members []ClosureMember
}

// ClosureBlocker says who is missing before a closure can be requested.
type ClosureBlocker string

const (
	ClosureNoOwner ClosureBlocker = "no_owner"
	// ClosureOwnerCannotAct: the owner left the organization or may not change risks.
	ClosureOwnerCannotAct ClosureBlocker = "owner_cannot_act"
	ClosureNoCISO         ClosureBlocker = "no_ciso"
)

// Member returns an eligible member, or nil.
func (p ClosureParties) Member(id uuid.UUID) *ClosureMember {
	for i := range p.Members {
		if p.Members[i].UserID == id {
			return &p.Members[i]
		}
	}
	return nil
}

func (p ClosureParties) isOwner(id uuid.UUID) bool {
	return id != uuid.Nil && p.OwnerID != nil && *p.OwnerID == id
}

func (p ClosureParties) isCISO(id uuid.UUID) bool {
	m := p.Member(id)
	return m != nil && m.IsCISO
}

// Blocker returns what is missing, or "".
func (p ClosureParties) Blocker() ClosureBlocker {
	if p.OwnerID == nil || *p.OwnerID == uuid.Nil {
		return ClosureNoOwner
	}
	if p.Member(*p.OwnerID) == nil {
		return ClosureOwnerCannotAct
	}
	for _, m := range p.Members {
		if m.IsCISO {
			return ""
		}
	}
	return ClosureNoCISO
}

// NeedsSecondApprover reports that the owner is also the only CISO.
func (p ClosureParties) NeedsSecondApprover() bool {
	return p.Blocker() == "" && p.isCISO(*p.OwnerID) && len(p.otherCISOs()) == 0
}

func (p ClosureParties) otherCISOs() []uuid.UUID {
	var out []uuid.UUID
	for _, m := range p.Members {
		if m.IsCISO && !p.isOwner(m.UserID) {
			out = append(out, m.UserID)
		}
	}
	return out
}

// CanRequest reports whether a person may ask for the closure.
func (p ClosureParties) CanRequest(id uuid.UUID) bool {
	return p.Blocker() == "" && (p.isOwner(id) || p.isCISO(id))
}

// Approvers is who may approve a request made by requester. It never contains
// the requester, and is empty when nobody can approve it any more: the
// requester lost their role, or the second approver is missing or left.
func (p ClosureParties) Approvers(requester uuid.UUID, second *uuid.UUID) []uuid.UUID {
	if !p.CanRequest(requester) {
		return nil
	}
	if !p.isOwner(requester) {
		return []uuid.UUID{*p.OwnerID}
	}
	if !p.NeedsSecondApprover() {
		return p.otherCISOs()
	}
	if second == nil || *second == requester || p.Member(*second) == nil {
		return nil
	}
	return []uuid.UUID{*second}
}
