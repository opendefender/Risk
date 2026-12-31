// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
)

// ClosurePerson is somebody named on the closure panel.
type ClosurePerson struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
}

// ClosureRequestView is a request with its people named.
type ClosureRequestView struct {
	ID              uuid.UUID                   `json:"id"`
	Status          domain.ClosureRequestStatus `json:"status"`
	Reason          string                      `json:"reason"`
	RequestedBy     ClosurePerson               `json:"requested_by"`
	RequestedAt     time.Time                   `json:"requested_at"`
	DecidedBy       *ClosurePerson              `json:"decided_by,omitempty"`
	DecidedAt       *time.Time                  `json:"decided_at,omitempty"`
	DecisionComment string                      `json:"decision_comment,omitempty"`
	ScoreAtClosure  *float64                    `json:"score_at_closure,omitempty"`
}

// ClosureView answers GET /risks/:id/closure for one reader.
type ClosureView struct {
	// Required: the risk can only close through a request.
	Required bool `json:"required"`
	// Blocker says who to name first. Empty when a request is possible.
	Blocker     domain.ClosureBlocker `json:"blocker,omitempty"`
	BlockerText string                `json:"blocker_text,omitempty"`
	// NeedsSecondApprover: the owner is also the only CISO, the request names
	// one of Candidates.
	NeedsSecondApprover bool            `json:"needs_second_approver"`
	Candidates          []ClosurePerson `json:"candidates"`
	// Request is the pending request, or the one that closed the risk.
	Request *ClosureRequestView `json:"request,omitempty"`
	// Approvers may approve the pending request.
	Approvers   []ClosurePerson `json:"approvers"`
	CanRequest  bool            `json:"can_request"`
	CanDecide   bool            `json:"can_decide"`
	CanWithdraw bool            `json:"can_withdraw"`
}

// Closure tells one reader where the closure of a risk stands and what they
// can do about it.
func (uc *TransitionRiskStateUseCase) Closure(ctx context.Context, tenantID, riskID, reader uuid.UUID, locale string) (*ClosureView, error) {
	r, err := uc.riskRepo.GetByID(ctx, riskID, tenantID)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, domain.NewNotFoundError("risk", riskID)
	}
	parties, err := uc.closureParties(ctx, tenantID, r)
	if err != nil {
		return nil, err
	}
	req, err := uc.closures.Latest(ctx, tenantID, riskID)
	if err != nil {
		return nil, err
	}
	view := &ClosureView{Candidates: []ClosurePerson{}, Approvers: []ClosurePerson{}}

	if r.State() == domain.StateClosed {
		if req != nil && req.Status == domain.ClosureApproved {
			view.Request, err = uc.requestView(ctx, tenantID, req)
		}
		return view, err
	}
	if !r.State().CanTransitionTo(domain.StateClosed) {
		return view, nil
	}
	ok, err := uc.isTreated(ctx, tenantID, r)
	if err != nil || ok {
		return view, err
	}

	view.Required = true
	if live(req, r, parties) {
		approvers := parties.Approvers(req.RequestedBy, req.SecondApproverID)
		for _, id := range approvers {
			view.Approvers = append(view.Approvers, ClosurePerson{UserID: id, Name: memberName(parties, id)})
		}
		view.CanDecide = slices.Contains(approvers, reader)
		view.CanWithdraw = reader == req.RequestedBy
		view.Request, err = uc.requestView(ctx, tenantID, req)
		return view, err
	}

	view.Blocker = parties.Blocker()
	view.BlockerText = closureBlockerMessage(view.Blocker, isEN(locale))
	view.CanRequest = parties.CanRequest(reader)
	view.NeedsSecondApprover = parties.NeedsSecondApprover()
	if view.NeedsSecondApprover && view.CanRequest {
		for _, m := range parties.Members {
			if m.UserID != reader {
				view.Candidates = append(view.Candidates, ClosurePerson{UserID: m.UserID, Name: m.Name})
			}
		}
	}
	return view, nil
}

func (uc *TransitionRiskStateUseCase) requestView(ctx context.Context, tenantID uuid.UUID, req *domain.RiskClosureRequest) (*ClosureRequestView, error) {
	// Everyone, not only the eligible: who approved may have left since.
	rows, err := uc.members.ListMembers(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	person := func(id uuid.UUID) ClosurePerson {
		p := ClosurePerson{UserID: id}
		for i := range rows {
			if rows[i].UserID == id && rows[i].User != nil {
				if p.Name = rows[i].User.FullName; p.Name == "" {
					p.Name = rows[i].User.Email
				}
			}
		}
		return p
	}
	v := &ClosureRequestView{
		ID: req.ID, Status: req.Status, Reason: req.Reason,
		RequestedBy: person(req.RequestedBy), RequestedAt: req.RequestedAt,
		DecidedAt: req.DecidedAt, DecisionComment: req.DecisionComment, ScoreAtClosure: req.ScoreAtClosure,
	}
	if req.DecidedBy != nil {
		p := person(*req.DecidedBy)
		v.DecidedBy = &p
	}
	return v, nil
}
