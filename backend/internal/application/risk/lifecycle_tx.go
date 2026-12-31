// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/rs/zerolog/log"
)

// LifecycleTx is what a lifecycle change may do inside its transaction.
type LifecycleTx interface {
	// GetForUpdate locks the row until the transaction ends. (nil, nil) when the
	// risk is absent from the tenant.
	GetForUpdate(ctx context.Context, riskID, tenantID uuid.UUID) (*domain.Risk, error)
	Update(ctx context.Context, r *domain.Risk) error
	// PendingClosure returns the pending closure request, or nil.
	PendingClosure(ctx context.Context, tenantID, riskID uuid.UUID) (*domain.RiskClosureRequest, error)
	SaveClosure(ctx context.Context, req *domain.RiskClosureRequest) error
	// AppendAudit must be the last call of the transaction: it takes the
	// tenant's trail lock, held until the commit.
	AppendAudit(ctx context.Context, e *domain.AuditEvent) error
}

// LifecycleTxRunner runs fn in one transaction, committed only when fn returns
// nil.
type LifecycleTxRunner func(ctx context.Context, fn func(tx LifecycleTx) error) error

// LifecycleResult is a saved lifecycle change.
type LifecycleResult struct {
	Risk *domain.Risk
	// AuditEvent is the sealed entry written with the change.
	AuditEvent *domain.AuditEvent
}

const reasonRiskChanged = "risk_changed"

var errNoLifecycleTx = errors.New("no lifecycle transaction runner wired")

// lifecycleChange is a decision taken on a risk read outside the transaction,
// waiting to be applied to the locked row.
type lifecycleChange struct {
	tenantID uuid.UUID
	riskID   uuid.UUID
	// decidedOn is the lifecycle snapshot the guards ran against.
	decidedOn map[string]interface{}
	// within runs on the locked row before apply, and returns what it adds to
	// the trail entry. Nil for a plain transition.
	within  func(tx LifecycleTx, locked *domain.Risk) (map[string]interface{}, error)
	apply   func(r *domain.Risk)
	summary func() string
	in      TransitionRiskStateInput
}

func lifecycleSnapshot(r *domain.Risk) map[string]interface{} {
	out := r.AcceptanceSnapshot()
	out["status"] = string(r.Status)
	out["lifecycle_phase"] = string(r.LifecyclePhase)
	return out
}

// riskChangedMessage is shown to the user as is, in the locale evaluate reads.
func riskChangedMessage(locale string) string {
	if strings.HasPrefix(strings.ToLower(locale), "en") {
		return "the risk changed while this request was being processed, reload it and try again"
	}
	return "le risque a changé pendant le traitement de cette demande, rechargez-le puis recommencez"
}

func validateComment(comment string) error {
	if len(comment) > 1000 {
		return domain.NewValidationError("comment must be 1000 characters or less")
	}
	// The database cannot store either.
	if !utf8.ValidString(comment) || strings.ContainsRune(comment, 0) {
		return domain.NewValidationError("comment contains characters that cannot be saved")
	}
	return nil
}

// commit applies the change to the locked row and writes it with its trail
// entry, or neither.
func (uc *TransitionRiskStateUseCase) commit(ctx context.Context, ch lifecycleChange) (*LifecycleResult, error) {
	var res LifecycleResult
	step := "audit"
	err := errNoLifecycleTx
	if uc.runTx != nil {
		step = "read"
		err = uc.runTx(ctx, func(tx LifecycleTx) error {
			r, err := tx.GetForUpdate(ctx, ch.riskID, ch.tenantID)
			if err != nil {
				return err
			}
			if r == nil {
				return domain.NewNotFoundError("risk", ch.riskID)
			}
			before := lifecycleSnapshot(r)
			if !reflect.DeepEqual(before, ch.decidedOn) {
				return &domain.AppError{
					Err:     domain.ErrConflict,
					Reason:  reasonRiskChanged,
					Message: riskChangedMessage(ch.in.Locale),
					Code:    http.StatusConflict,
				}
			}
			var extra map[string]interface{}
			if ch.within != nil {
				step = "closure"
				if extra, err = ch.within(tx, r); err != nil {
					return err
				}
			}
			from := r.State()
			ch.apply(r)

			step = "update"
			// tenant: r was locked under ch.tenantID, and Update filters on r.TenantID.
			if err := tx.Update(ctx, r); err != nil {
				return err
			}

			// A risk that moved leaves its pending closure request behind: the
			// request was about the state it was in.
			if ch.within == nil && r.State() != from {
				step = "closure"
				if err := cancelPendingClosure(ctx, tx, ch, r); err != nil {
					return err
				}
			}

			step = "audit"
			ev := ch.event(r, before)
			for k, v := range extra {
				ev.After[k] = v
			}
			if extra != nil {
				ev.ChangedFields = append(ev.ChangedFields, "closure_status", "closure_reason")
			}
			if err := tx.AppendAudit(ctx, ev); err != nil {
				return err
			}
			res = LifecycleResult{Risk: r, AuditEvent: ev}
			step = "commit"
			return nil
		})
	}
	if err == nil {
		return &res, nil
	}
	if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrConflict) {
		return nil, err
	}
	log.Error().Err(err).
		Str("tenant_id", ch.tenantID.String()).
		Str("risk_id", ch.riskID.String()).
		Str("step", step).
		Msg("risk lifecycle change not saved")
	// The cause stays in the log, it can quote the database.
	return nil, domain.NewInternalError("risk lifecycle change was not saved")
}

func cancelPendingClosure(ctx context.Context, tx LifecycleTx, ch lifecycleChange, r *domain.Risk) error {
	pending, err := tx.PendingClosure(ctx, ch.tenantID, ch.riskID)
	if err != nil || pending == nil {
		return err
	}
	at := r.UpdatedAt
	pending.Status, pending.DecidedAt = domain.ClosureCancelled, &at
	return tx.SaveClosure(ctx, pending)
}

// event is the trail entry of the change, r being the row after apply.
func (ch lifecycleChange) event(r *domain.Risk, before map[string]interface{}) *domain.AuditEvent {
	after := lifecycleSnapshot(r)
	changed := domain.BulkChangedFields(before, after)
	summary := fmt.Sprintf("%s: %s", ch.summary(), riskLabel(r))
	if r.State() == domain.StateClosed {
		after["score"] = r.Score // the score the risk was closed at
	}
	if ch.in.Comment != "" {
		after["comment"] = ch.in.Comment
	}
	var actorID *uuid.UUID
	if ch.in.Actor != uuid.Nil {
		a := ch.in.Actor
		actorID = &a
	}
	ev := &domain.AuditEvent{
		ID:            uuid.New(),
		TenantID:      ch.tenantID,
		ActorID:       actorID,
		ActorType:     domain.AuditActorUser,
		Action:        domain.AuditActionUpdate,
		EntityType:    "risk",
		EntityID:      r.ID.String(),
		Summary:       summary,
		Before:        domain.JSONMap(before),
		After:         domain.JSONMap(after),
		ChangedFields: domain.StringList(changed),
		Source:        domain.AuditSourceExplicit,
	}
	ch.in.Origin.Stamp(ev)
	return ev
}
