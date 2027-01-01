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
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
)

const (
	reasonClosurePending = "closure_pending"
	reasonClosureStale   = "closure_stale"
)

var errClosuresUnavailable = errors.New("closure requests are not wired")

// RequestClosureInput is the body of POST /risks/:id/closure.
type RequestClosureInput struct {
	Reason string
	// SecondApproverID is required when the owner is also the only CISO, and
	// refused otherwise.
	SecondApproverID *uuid.UUID
	Actor            uuid.UUID
	Locale           string
	Origin           domain.AuditOrigin
}

// ClosureResult is a recorded step of a closure.
type ClosureResult struct {
	Request *domain.RiskClosureRequest
	// Risk is set when the step closed it.
	Risk       *domain.Risk
	AuditEvent *domain.AuditEvent
}

func forbidden(msg string) error {
	return &domain.AppError{Err: domain.ErrForbidden, Message: msg, Code: http.StatusForbidden}
}

func conflict(reason, msg string) error {
	return &domain.AppError{Err: domain.ErrConflict, Reason: reason, Message: msg, Code: http.StatusConflict}
}

// closureParties resolves who may agree. Only active accounts holding
// risks:update count: the others could not act on the request.
func (uc *TransitionRiskStateUseCase) closureParties(ctx context.Context, tenantID uuid.UUID, r *domain.Risk) (domain.ClosureParties, error) {
	p := domain.ClosureParties{OwnerID: r.OwnerID}
	if uc.members == nil || uc.closures == nil {
		return p, errClosuresUnavailable
	}
	rows, err := uc.members.AllMembers(ctx, tenantID)
	if err != nil {
		return p, err
	}
	for i := range rows {
		m := &rows[i]
		if m.User == nil || !m.User.IsActive || !m.IsActive || m.EffectiveStatus() != domain.MembershipActive || !mayUpdateRisks(m) {
			continue
		}
		name := strings.TrimSpace(m.User.FullName)
		if name == "" {
			name = m.User.Email
		}
		p.Members = append(p.Members, domain.ClosureMember{
			UserID: m.UserID, Name: name, IsCISO: m.BusinessRole == domain.BusinessRoleRSSI,
		})
	}
	return p, nil
}

func mayUpdateRisks(m *domain.OrganizationMember) bool {
	for _, p := range m.EffectivePermissions() {
		if p == "*" || p == "risks:*" || p == "risks:update" {
			return true
		}
	}
	return false
}

func closureBlockerMessage(b domain.ClosureBlocker, en bool) string {
	switch b {
	case domain.ClosureNoOwner:
		return pick(en,
			"Ce risque n'a pas de responsable. Nommez-en un avant de demander la clôture.",
			"This risk has no owner. Name one before asking for the closure.")
	case domain.ClosureOwnerCannotAct:
		return pick(en,
			"Le responsable de ce risque n'est plus un membre actif ou ne peut pas modifier les risques. Nommez un autre responsable.",
			"The owner of this risk is no longer an active member or may not change risks. Name another owner.")
	case domain.ClosureNoCISO:
		return pick(en,
			"Aucun membre actif n'a le rôle RSSI. Un administrateur doit l'attribuer dans les membres de l'organisation.",
			"No active member has the CISO role. An administrator has to assign it in the organization's members.")
	}
	return ""
}

// live reports that a pending request can still be decided: the risk has neither
// moved nor changed owner, and somebody is there to approve.
func live(req *domain.RiskClosureRequest, r *domain.Risk, p domain.ClosureParties) bool {
	return req != nil && req.Status == domain.ClosurePending && req.FromState == r.State() &&
		r.OwnerID != nil && *r.OwnerID == req.OwnerID &&
		len(p.Approvers(req.RequestedBy, req.SecondApproverID)) > 0
}

// RequestClosure records one of the two agreements, with the reason. The risk
// stays open until the other person approves.
func (uc *TransitionRiskStateUseCase) RequestClosure(ctx context.Context, tenantID, riskID uuid.UUID, in RequestClosureInput) (*ClosureResult, error) {
	en := isEN(in.Locale)
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, domain.NewValidationError(pick(en,
			"Le motif est obligatoire pour clore un risque non traité.",
			"A reason is required to close an untreated risk."))
	}
	if utf8.RuneCountInString(reason) > domain.MaxClosureReason {
		return nil, domain.NewValidationError(pick(en,
			"Le motif ne peut pas dépasser 1000 caractères.", "The reason must be 1000 characters or less."))
	}
	if !utf8.ValidString(reason) || strings.ContainsRune(reason, 0) {
		return nil, domain.NewValidationError("reason contains characters that cannot be saved")
	}

	r, err := uc.closableRisk(ctx, tenantID, riskID, en)
	if err != nil {
		return nil, err
	}
	parties, err := uc.closureParties(ctx, tenantID, r)
	if err != nil {
		return nil, err
	}
	if b := parties.Blocker(); b != "" {
		return nil, domain.NewValidationError(closureBlockerMessage(b, en))
	}
	if !parties.CanRequest(in.Actor) {
		return nil, forbidden(pick(en,
			"Seuls le responsable du risque et le RSSI peuvent demander sa clôture.",
			"Only the risk owner and the CISO can ask to close it."))
	}
	if !parties.NeedsSecondApprover() {
		if in.SecondApproverID != nil {
			return nil, domain.NewValidationError(pick(en,
				"Un second approbateur ne se désigne que si le responsable est aussi le seul RSSI.",
				"A second approver is only named when the owner is also the only CISO."))
		}
	} else if len(parties.Approvers(in.Actor, in.SecondApproverID)) == 0 {
		return nil, domain.NewValidationError(pick(en,
			"Le responsable de ce risque est aussi le RSSI. Désignez une autre personne, active et autorisée à modifier les risques, pour approuver la clôture.",
			"The owner of this risk is also the CISO. Name another active member who may change risks to approve the closure."))
	}

	now := uc.clock()
	req := &domain.RiskClosureRequest{
		ID: uuid.New(), TenantID: tenantID, RiskID: riskID,
		Status: domain.ClosurePending, Reason: reason, FromState: r.State(),
		OwnerID: *r.OwnerID, RequestedBy: in.Actor, RequestedAt: now, SecondApproverID: in.SecondApproverID,
	}
	res := &ClosureResult{Request: req}
	err = uc.closureTx(ctx, tenantID, riskID, func(tx LifecycleTx, locked *domain.Risk) error {
		if locked.State() != req.FromState || !sameOwner(locked, r) {
			return conflict(reasonRiskChanged, riskChangedMessage(in.Locale))
		}
		pending, err := tx.PendingClosure(ctx, tenantID, riskID)
		if err != nil {
			return err
		}
		if live(pending, locked, parties) {
			return conflict(reasonClosurePending, pick(en,
				"Une demande de clôture est déjà en attente pour ce risque.",
				"A closure request is already pending for this risk."))
		}
		if pending != nil {
			pending.Status, pending.DecidedAt = domain.ClosureCancelled, &now
			if err := tx.SaveClosure(ctx, pending); err != nil {
				return err
			}
		}
		if err := tx.SaveClosure(ctx, req); err != nil {
			return err
		}
		res.AuditEvent = closureEvent(locked, domain.AuditActionSubmit, "risk closure requested", in.Actor, in.Origin, req)
		return tx.AppendAudit(ctx, res.AuditEvent)
	})
	if err != nil {
		return nil, err
	}

	title := riskLabel(r)
	who := memberName(parties, in.Actor)
	for _, to := range parties.Approvers(in.Actor, in.SecondApproverID) {
		uc.closureNotice(ctx, tenantID, riskID, to, title,
			fmt.Sprintf("Clôture à approuver : « %s »", title),
			fmt.Sprintf("%s demande de clore « %s », qui n'est pas traité. Motif : %s. Le risque reste ouvert tant que vous n'avez pas répondu.", who, title, strings.TrimRight(reason, ".")),
			fmt.Sprintf("Closure to approve: “%s”", title),
			fmt.Sprintf("%s asks to close “%s”, which is not treated. Reason: %s. The risk stays open until you answer.", who, title, strings.TrimRight(reason, ".")))
	}
	return res, nil
}

// closableRisk reads the risk and refuses one that has nothing to ask for:
// already closed, still a draft, or treated and therefore free to close.
func (uc *TransitionRiskStateUseCase) closableRisk(ctx context.Context, tenantID, riskID uuid.UUID, en bool) (*domain.Risk, error) {
	r, err := uc.riskRepo.GetByID(ctx, riskID, tenantID)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, domain.NewNotFoundError("risk", riskID)
	}
	if !r.State().CanTransitionTo(domain.StateClosed) {
		return nil, domain.NewValidationError(pick(en,
			"Ce risque ne peut pas être clos à son étape actuelle.", "This risk cannot be closed at its current step."))
	}
	ok, err := uc.isTreated(ctx, tenantID, r)
	if err != nil {
		return nil, err
	}
	if ok {
		return nil, domain.NewValidationError(pick(en,
			"Ce risque est traité : il se clôt directement, sans demande.",
			"This risk is treated: close it directly, no request is needed."))
	}
	return r, nil
}

// closureTx runs fn on the locked risk. Nothing is kept unless it returns nil.
func (uc *TransitionRiskStateUseCase) closureTx(ctx context.Context, tenantID, riskID uuid.UUID, fn func(tx LifecycleTx, locked *domain.Risk) error) error {
	if uc.runTx == nil {
		return errNoLifecycleTx
	}
	return uc.runTx(ctx, func(tx LifecycleTx) error {
		locked, err := tx.GetForUpdate(ctx, riskID, tenantID)
		if err != nil {
			return err
		}
		if locked == nil {
			return domain.NewNotFoundError("risk", riskID)
		}
		return fn(tx, locked)
	})
}

func sameOwner(a, b *domain.Risk) bool {
	if a.OwnerID == nil || b.OwnerID == nil {
		return a.OwnerID == b.OwnerID
	}
	return *a.OwnerID == *b.OwnerID
}

// closureFields is what the trail keeps of a request.
func closureFields(req *domain.RiskClosureRequest) map[string]interface{} {
	out := map[string]interface{}{
		"closure_request_id":   req.ID.String(),
		"closure_status":       string(req.Status),
		"closure_reason":       req.Reason,
		"closure_risk_owner":   req.OwnerID.String(),
		"closure_requested_by": req.RequestedBy.String(),
		"closure_requested_at": req.RequestedAt.UTC().Format(time.RFC3339),
	}
	if req.SecondApproverID != nil {
		out["closure_second_approver"] = req.SecondApproverID.String()
	}
	if req.DecidedBy != nil && req.DecidedAt != nil {
		out["closure_decided_by"] = req.DecidedBy.String()
		out["closure_decided_at"] = req.DecidedAt.UTC().Format(time.RFC3339)
	}
	if req.DecisionComment != "" {
		out["comment"] = req.DecisionComment
	}
	return out
}

// closureEvent is the entry of a step that leaves the risk open.
func closureEvent(r *domain.Risk, action domain.AuditAction, summary string, actor uuid.UUID, origin domain.AuditOrigin, req *domain.RiskClosureRequest) *domain.AuditEvent {
	after := closureFields(req)
	after["score"] = r.Score
	ev := &domain.AuditEvent{
		ID: uuid.New(), TenantID: r.TenantID, ActorID: &actor, ActorType: domain.AuditActorUser,
		Action: action, EntityType: "risk", EntityID: r.ID.String(),
		Summary:       fmt.Sprintf("%s: %s", summary, riskLabel(r)),
		After:         domain.JSONMap(after),
		ChangedFields: domain.StringList{"closure_status", "closure_reason"},
		Source:        domain.AuditSourceExplicit,
	}
	origin.Stamp(ev)
	return ev
}

func memberName(p domain.ClosureParties, id uuid.UUID) string {
	if m := p.Member(id); m != nil {
		return m.Name
	}
	return ""
}

// closureNotice tells one person about a closure. Best-effort.
func (uc *TransitionRiskStateUseCase) closureNotice(ctx context.Context, tenantID, riskID, to uuid.UUID, title, subjectFR, lineFR, subjectEN, lineEN string) {
	if uc.notices == nil {
		return
	}
	id := riskID
	_ = uc.notices.Deliver(ctx, domain.Notice{
		TenantID: tenantID, UserID: to, Type: domain.NotificationTypeRiskStateChanged,
		ResourceID: &id, ResourceType: "risk", ResourceTitle: title,
		Compose: func(locale string) domain.NoticeMessage {
			if isEN(locale) {
				return domain.NoticeMessage{Subject: subjectEN, Lines: []string{lineEN}}
			}
			return domain.NoticeMessage{Subject: subjectFR, Lines: []string{lineFR}}
		},
	})
}
