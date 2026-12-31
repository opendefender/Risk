// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
)

// ClosureDecision is what a person does with a pending request.
type ClosureDecision string

const (
	ClosureApprove  ClosureDecision = "approve"
	ClosureReject   ClosureDecision = "reject"
	ClosureWithdraw ClosureDecision = "withdraw"
)

// DecideClosureInput is the body of POST /risks/:id/closure/decide.
type DecideClosureInput struct {
	// RequestID is the request the person read, so that nobody approves one
	// that replaced it meanwhile.
	RequestID uuid.UUID
	Decision  ClosureDecision
	Comment   string
	Actor     uuid.UUID
	Locale    string
	Origin    domain.AuditOrigin
}

// DecideClosure settles a pending request. An approval closes the risk in the
// same transaction. The two people are checked again here: roles and ownership
// may have changed since the request.
func (uc *TransitionRiskStateUseCase) DecideClosure(ctx context.Context, tenantID, riskID uuid.UUID, in DecideClosureInput) (*ClosureResult, error) {
	en := isEN(in.Locale)
	if err := validateComment(in.Comment); err != nil {
		return nil, err
	}
	switch in.Decision {
	case ClosureApprove, ClosureReject, ClosureWithdraw:
	default:
		return nil, domain.NewValidationError("decision must be approve, reject or withdraw")
	}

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
	if req == nil || req.ID != in.RequestID {
		return nil, domain.NewNotFoundError("closure request", in.RequestID)
	}
	stale := conflict(reasonClosureStale, pick(en,
		"Cette demande de clôture n'est plus valable : le risque ou les personnes concernées ont changé. Faites-en une nouvelle.",
		"This closure request no longer stands: the risk or the people involved changed. Make a new one."))
	if req.Status != domain.ClosurePending {
		return nil, stale
	}

	if in.Decision == ClosureWithdraw {
		if in.Actor != req.RequestedBy {
			return nil, forbidden(pick(en,
				"Seule la personne qui a demandé la clôture peut retirer sa demande.",
				"Only the person who asked for the closure can withdraw it."))
		}
		return uc.settleOpen(ctx, tenantID, riskID, in, domain.ClosureCancelled, "risk closure request withdrawn", stale)
	}

	if in.Actor == req.RequestedBy {
		return nil, forbidden(pick(en,
			"Vous avez demandé cette clôture : une autre personne doit l'approuver.",
			"You asked for this closure: another person has to approve it."))
	}
	if !live(req, r, parties) {
		return nil, stale
	}
	if !slices.Contains(parties.Approvers(req.RequestedBy, req.SecondApproverID), in.Actor) {
		return nil, forbidden(pick(en,
			"Cette clôture attend l'accord d'une autre personne.",
			"This closure is waiting for somebody else's agreement."))
	}

	title := riskLabel(r)
	who := memberName(parties, in.Actor)
	if in.Decision == ClosureReject {
		res, err := uc.settleOpen(ctx, tenantID, riskID, in, domain.ClosureRejected, "risk closure rejected", stale)
		if err != nil {
			return nil, err
		}
		uc.closureNotice(ctx, tenantID, riskID, req.RequestedBy, title,
			fmt.Sprintf("Clôture refusée : « %s »", title),
			fmt.Sprintf("%s a refusé la clôture de « %s ». Le risque reste ouvert.", who, title),
			fmt.Sprintf("Closure refused: “%s”", title),
			fmt.Sprintf("%s refused to close “%s”. The risk stays open.", who, title))
		return res, nil
	}

	now := uc.clock()
	from := r.State()
	res := &ClosureResult{}
	done, err := uc.commit(ctx, lifecycleChange{
		tenantID:  tenantID,
		riskID:    riskID,
		decidedOn: lifecycleSnapshot(r),
		in:        TransitionRiskStateInput{To: domain.StateClosed, Comment: in.Comment, Actor: in.Actor, Locale: in.Locale, Origin: in.Origin},
		within: func(tx LifecycleTx, locked *domain.Risk) (map[string]interface{}, error) {
			pending, err := tx.PendingClosure(ctx, tenantID, riskID)
			if err != nil {
				return nil, err
			}
			if pending == nil || pending.ID != in.RequestID || !sameOwner(locked, r) {
				return nil, stale
			}
			score := locked.Score
			pending.Decide(domain.ClosureApproved, in.Actor, in.Comment, now)
			pending.ScoreAtClosure = &score
			res.Request = pending
			return closureFields(pending), tx.SaveClosure(ctx, pending)
		},
		apply: func(locked *domain.Risk) {
			locked.SetState(domain.StateClosed)
			locked.UpdatedAt = now
		},
		summary: func() string {
			return fmt.Sprintf("untreated risk closed from %s by two people", from)
		},
	})
	if err != nil {
		return nil, err
	}
	res.Risk, res.AuditEvent = done.Risk, done.AuditEvent
	uc.closureNotice(ctx, tenantID, riskID, req.RequestedBy, title,
		fmt.Sprintf("Clôture approuvée : « %s »", title),
		fmt.Sprintf("%s a approuvé la clôture de « %s ». Le risque est clos.", who, title),
		fmt.Sprintf("Closure approved: “%s”", title),
		fmt.Sprintf("%s approved closing “%s”. The risk is closed.", who, title))
	return res, nil
}

// settleOpen ends a request and leaves the risk where it is.
func (uc *TransitionRiskStateUseCase) settleOpen(ctx context.Context, tenantID, riskID uuid.UUID, in DecideClosureInput, status domain.ClosureRequestStatus, summary string, stale error) (*ClosureResult, error) {
	res := &ClosureResult{}
	err := uc.closureTx(ctx, tenantID, riskID, func(tx LifecycleTx, locked *domain.Risk) error {
		pending, err := tx.PendingClosure(ctx, tenantID, riskID)
		if err != nil {
			return err
		}
		if pending == nil || pending.ID != in.RequestID {
			return stale
		}
		pending.Decide(status, in.Actor, in.Comment, uc.clock())
		if err := tx.SaveClosure(ctx, pending); err != nil {
			return err
		}
		action := domain.AuditActionReject
		if status == domain.ClosureCancelled {
			action = domain.AuditActionUpdate
		}
		res.Request = pending
		res.AuditEvent = closureEvent(locked, action, summary, in.Actor, in.Origin, pending)
		return tx.AppendAudit(ctx, res.AuditEvent)
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}
