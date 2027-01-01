// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package governance

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/opendefender/openrisk/internal/domain"
)

// AcceptanceParties reads what decides who signs an acceptance. Both reads are
// scoped to the tenant.
type AcceptanceParties interface {
	// Risk returns (nil, nil) for an absent or foreign id.
	Risk(ctx context.Context, tenantID, riskID uuid.UUID) (*domain.Risk, error)
	// Members lists the active members.
	Members(ctx context.Context, tenantID uuid.UUID) ([]domain.AcceptanceMember, error)
}

// AcceptanceApplier moves a risk to "residual risk accepted" on the strength of
// its approved request.
type AcceptanceApplier interface {
	ApplyAcceptance(ctx context.Context, tenantID, riskID, actor uuid.UUID) error
}

// AcceptancePolicyReader answers the organization's longest acceptance, in months.
type AcceptancePolicyReader interface {
	MaxAcceptanceMonths(ctx context.Context, tenantID uuid.UUID) (int, error)
}

// planAcceptance resolves the steps of an acceptance workflow for one risk.
func planAcceptance(ctx context.Context, parties AcceptanceParties, tenantID, requester uuid.UUID, entityType, entityID string, steps []domain.WorkflowStep) (*domain.AcceptancePlan, error) {
	riskID, err := uuid.Parse(strings.TrimSpace(entityID))
	if err != nil || entityType != entityTypeRiskAcceptance {
		return nil, domain.NewValidationError("this workflow asks the owner of a risk: name the risk")
	}
	if parties == nil {
		return nil, domain.NewForbiddenError("approvers cannot be resolved: no member directory is configured")
	}
	r, err := parties.Risk(ctx, tenantID, riskID)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, domain.NewNotFoundError("risk", riskID.String())
	}
	members, err := parties.Members(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	plan := domain.PlanAcceptance(steps, requester, r.OwnerID, members)
	if plan.Blocker != "" {
		return nil, blocked(plan.Blocker, "")
	}
	return &plan, nil
}

// RequestAcceptanceUseCase is the way in to accepting a risk from its sheet
// (#1985). The person gives a reason, a duration, the compensating measures and
// an approver; everything the approval engine needs is filled in here.
type RequestAcceptanceUseCase struct {
	submit    *SubmitApprovalRequestUseCase
	workflows domain.ApprovalWorkflowRepository
	requests  domain.ApprovalRequestRepository
	parties   AcceptanceParties
	policy    AcceptancePolicyReader
}

func NewRequestAcceptanceUseCase(submit *SubmitApprovalRequestUseCase, w domain.ApprovalWorkflowRepository, r domain.ApprovalRequestRepository, parties AcceptanceParties, policy AcceptancePolicyReader) *RequestAcceptanceUseCase {
	return &RequestAcceptanceUseCase{submit: submit, workflows: w, requests: r, parties: parties, policy: policy}
}

// AcceptancePerson is a member named on the form.
type AcceptancePerson struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
}

// AcceptancePending is the request already waiting on a risk.
type AcceptancePending struct {
	ID          uuid.UUID        `json:"id"`
	RequestedBy AcceptancePerson `json:"requested_by"`
	RequestedAt time.Time        `json:"requested_at"`
	Reason      string           `json:"reason"`
	Months      int              `json:"months,omitempty"`
	Measures    string           `json:"compensating_measures,omitempty"`
	// WaitingFor is who can sign now.
	WaitingFor []AcceptancePerson `json:"waiting_for"`
	CanCancel  bool               `json:"can_cancel"`
}

// AcceptanceView is the body of GET /risks/:id/acceptance.
type AcceptanceView struct {
	// Blocker is empty when a request can be made.
	Blocker       domain.AcceptanceBlocker `json:"blocker,omitempty"`
	State         domain.RiskState         `json:"state"`
	MaxMonths     int                      `json:"max_months"`
	DefaultMonths int                      `json:"default_months"`
	// Circuit is who signs, step after step.
	Circuit [][]AcceptancePerson `json:"circuit"`
	// Candidates is who can be proposed for the last step.
	Candidates []AcceptancePerson `json:"candidates"`
	Pending    *AcceptancePending `json:"pending,omitempty"`
}

// RequestAcceptanceInput is the body of POST /risks/:id/acceptance.
type RequestAcceptanceInput struct {
	Reason             string
	Months             int
	Measures           string
	ProposedApproverID *uuid.UUID
	Locale             string
}

// View says whether the risk can be accepted now, by whom, or what is missing.
func (uc *RequestAcceptanceUseCase) View(ctx context.Context, tenantID, actor, riskID uuid.UUID) (*AcceptanceView, error) {
	r, err := uc.risk(ctx, tenantID, riskID)
	if err != nil {
		return nil, err
	}
	maxMonths, err := uc.maxMonths(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	members, err := uc.parties.Members(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	view := &AcceptanceView{
		State: r.State(), MaxMonths: maxMonths,
		DefaultMonths: min(domain.DefaultAcceptanceMonths, maxMonths),
		Circuit:       [][]AcceptancePerson{}, Candidates: []AcceptancePerson{},
	}
	pending, err := uc.pending(ctx, tenantID, riskID)
	if err != nil {
		return nil, err
	}
	if pending != nil {
		view.Pending = pendingView(pending, actor, members)
	}
	plan, err := uc.plan(ctx, tenantID, actor, r, members)
	if err != nil {
		return nil, err
	}
	if view.Blocker = plan.Blocker; plan.Blocker != "" {
		return view, nil
	}
	for _, signers := range plan.Signers {
		view.Circuit = append(view.Circuit, people(signers))
	}
	view.Candidates = people(plan.Candidates)
	return view, nil
}

// Execute sends the request.
func (uc *RequestAcceptanceUseCase) Execute(ctx context.Context, tenantID, actor, riskID uuid.UUID, in RequestAcceptanceInput) (*domain.ApprovalRequest, error) {
	en := strings.HasPrefix(strings.ToLower(in.Locale), "en")
	reason, measures := strings.TrimSpace(in.Reason), strings.TrimSpace(in.Measures)
	if reason == "" {
		return nil, domain.NewValidationError(pick(en, "Dites pourquoi ce risque peut être accepté.", "Say why this risk can be accepted."))
	}
	for _, text := range []string{reason, measures} {
		if utf8.RuneCountInString(text) > domain.MaxAcceptanceText {
			return nil, domain.NewValidationError(pick(en,
				"Le motif et les mesures compensatoires ne peuvent pas dépasser 1000 caractères chacun.",
				"The reason and the compensating measures must be 1000 characters or less each."))
		}
		if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
			return nil, domain.NewValidationError("the text contains characters that cannot be saved")
		}
	}

	r, err := uc.risk(ctx, tenantID, riskID)
	if err != nil {
		return nil, err
	}
	maxMonths, err := uc.maxMonths(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if in.Months < 1 || in.Months > maxMonths {
		return nil, domain.NewValidationError(fmt.Sprintf(pick(en,
			"La durée doit être comprise entre 1 et %d mois.", "The duration must be between 1 and %d months."), maxMonths))
	}
	members, err := uc.parties.Members(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	plan, err := uc.plan(ctx, tenantID, actor, r, members)
	if err != nil {
		return nil, err
	}
	if plan.Blocker != "" {
		return nil, blocked(plan.Blocker, in.Locale)
	}
	if in.ProposedApproverID != nil && !plan.Propose(*in.ProposedApproverID) {
		return nil, domain.NewValidationError(pick(en,
			"Cette personne ne peut pas approuver l'acceptation de ce risque. Choisissez-en une autre dans la liste.",
			"This person cannot approve the acceptance of this risk. Choose somebody else from the list."))
	}
	pending, err := uc.pending(ctx, tenantID, riskID)
	if err != nil {
		return nil, err
	}
	if pending != nil {
		return nil, &domain.AppError{
			Err: domain.ErrConflict, Reason: "acceptance_pending", Code: http.StatusConflict,
			Message: pick(en,
				"Une demande d'acceptation est déjà en attente pour ce risque.",
				"An acceptance request is already waiting for this risk."),
		}
	}

	payload := domain.JSONMap{domain.AcceptancePayloadMonths: in.Months}
	journal := domain.JSONMap{domain.AcceptancePayloadMonths: in.Months, "reason": reason}
	if measures != "" {
		payload[domain.AcceptancePayloadMeasures] = measures
		journal[domain.AcceptancePayloadMeasures] = measures
	}
	if len(plan.Agreed) > 0 {
		payload[domain.AcceptancePayloadAgreed] = plan.Agreed
		journal[domain.AcceptancePayloadAgreed] = plan.Agreed
	}
	return uc.submit.Execute(ctx, tenantID, actor, SubmitApprovalInput{
		EntityType:  entityTypeRiskAcceptance,
		EntityID:    riskID.String(),
		Action:      acceptAction,
		Title:       acceptanceTitle(r, en),
		Description: reason,
		Payload:     payload,
		steps:       plan.Steps,
		journal:     journal,
	})
}

const acceptAction = "accept"

// titleMax is the width of approval_requests.title.
const titleMax = 255

func acceptanceTitle(r *domain.Risk, en bool) string {
	name := r.Title
	if name == "" {
		name = r.Name
	}
	title := []rune(pick(en, "Accepter le risque : ", "Accept the risk: ") + name)
	if len(title) > titleMax {
		title = append(title[:titleMax-1], '…')
	}
	return string(title)
}

func (uc *RequestAcceptanceUseCase) risk(ctx context.Context, tenantID, riskID uuid.UUID) (*domain.Risk, error) {
	if tenantID == uuid.Nil {
		return nil, domain.NewUnauthorizedError("no tenant")
	}
	r, err := uc.parties.Risk(ctx, tenantID, riskID)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, domain.NewNotFoundError("risk", riskID.String())
	}
	return r, nil
}

func (uc *RequestAcceptanceUseCase) maxMonths(ctx context.Context, tenantID uuid.UUID) (int, error) {
	m, err := uc.policy.MaxAcceptanceMonths(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	return domain.NormalizeAcceptanceMax(m), nil
}

func (uc *RequestAcceptanceUseCase) plan(ctx context.Context, tenantID, actor uuid.UUID, r *domain.Risk, members []domain.AcceptanceMember) (*domain.AcceptancePlan, error) {
	if !r.State().CanTransitionTo(domain.StateResidualAccepted) {
		return &domain.AcceptancePlan{Blocker: domain.AcceptanceNotInTreatment}, nil
	}
	wf, err := uc.workflows.FindWorkflow(ctx, tenantID, entityTypeRiskAcceptance, acceptAction)
	if err != nil {
		return nil, err
	}
	if wf == nil || len(wf.Steps) == 0 {
		return &domain.AcceptancePlan{Blocker: domain.AcceptanceNoWorkflow}, nil
	}
	plan := domain.PlanAcceptance(wf.Steps, actor, r.OwnerID, members)
	return &plan, nil
}

// pending returns the live request on a risk. One past its deadline does not
// count: the sweep closes it, and nobody can sign it any more.
func (uc *RequestAcceptanceUseCase) pending(ctx context.Context, tenantID, riskID uuid.UUID) (*domain.ApprovalRequest, error) {
	rows, err := uc.requests.ListRequests(ctx, tenantID, domain.ApprovalRequestFilter{
		Status: string(domain.ApprovalPending), EntityType: entityTypeRiskAcceptance,
	})
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	for i := range rows {
		if rows[i].EntityType == entityTypeRiskAcceptance && rows[i].EntityID == riskID.String() && !domain.IsExpired(&rows[i], now) {
			return &rows[i], nil
		}
	}
	return nil, nil
}

func pendingView(req *domain.ApprovalRequest, actor uuid.UUID, members []domain.AcceptanceMember) *AcceptancePending {
	out := &AcceptancePending{
		ID: req.ID, RequestedBy: AcceptancePerson{UserID: req.RequestedBy}, RequestedAt: req.CreatedAt,
		Reason: req.Description, Months: req.AcceptanceMonths(), WaitingFor: []AcceptancePerson{},
		CanCancel: req.RequestedBy == actor,
	}
	out.Measures, _ = req.Payload[domain.AcceptancePayloadMeasures].(string)
	for _, m := range members {
		if m.UserID == req.RequestedBy {
			out.RequestedBy.Name = m.Name
		}
	}
	seen := map[uuid.UUID]bool{}
	for _, step := range domain.OpenSteps(req) {
		for _, asAdmin := range []bool{false, true} {
			found := false
			for _, m := range members {
				who := domain.Approver{UserID: m.UserID, Roles: m.Roles, IsAdmin: asAdmin && m.IsAdmin}
				if !domain.CanSign(req, step, who).Eligible {
					continue
				}
				if found = true; !seen[m.UserID] {
					seen[m.UserID] = true
					out.WaitingFor = append(out.WaitingFor, AcceptancePerson{UserID: m.UserID, Name: m.Name})
				}
			}
			if found { // administrators are named only when nobody else can sign
				break
			}
		}
	}
	return out
}

func people(members []domain.AcceptanceMember) []AcceptancePerson {
	out := make([]AcceptancePerson, 0, len(members))
	for _, m := range members {
		out = append(out, AcceptancePerson{UserID: m.UserID, Name: m.Name})
	}
	return out
}

// blocked turns a blocker into the message that says what to do about it.
func blocked(b domain.AcceptanceBlocker, locale string) error {
	fr, en := "", ""
	switch b {
	case domain.AcceptanceNotInTreatment:
		fr, en = "Un risque s'accepte une fois en traitement.", "A risk can be accepted once it is in treatment."
	case domain.AcceptanceNoWorkflow:
		fr, en = "Aucun circuit d'approbation n'est configuré pour accepter un risque. Un administrateur peut en créer un dans Gouvernance.",
			"No approval workflow is configured for accepting a risk. An administrator can create one in Governance."
	case domain.AcceptanceNoOwner:
		fr, en = "Ce risque n'a pas de responsable. Nommez-en un avant de demander son acceptation.",
			"This risk has no owner. Name one before asking for its acceptance."
	case domain.AcceptanceOwnerInactive:
		fr, en = "Le responsable de ce risque n'est plus un membre actif. Nommez un autre responsable.",
			"The owner of this risk is no longer an active member. Name another owner."
	case domain.AcceptanceNoApprover:
		fr, en = "Personne d'autre que vous ne peut approuver. Attribuez le rôle RSSI à un autre membre.",
			"Nobody but you can approve. Give the CISO role to another member."
	}
	return &domain.AppError{
		Err: domain.ErrValidation, Reason: string(b), Code: http.StatusBadRequest,
		Message: pick(strings.HasPrefix(strings.ToLower(locale), "en"), fr, en),
	}
}

func pick(en bool, frText, enText string) string {
	if en {
		return enText
	}
	return frText
}

// applyAcceptance moves the risk once its acceptance is fully approved.
//
// The approval is already saved and stays valid whatever happens here: a risk
// that changed step in the meantime is left where it is, and can still be
// accepted by hand on this approval once it is back in treatment.
func (uc *DecideApprovalUseCase) applyAcceptance(ctx context.Context, tenantID, actor uuid.UUID, req *domain.ApprovalRequest) {
	// Only a request that names a duration comes from the risk's sheet. The
	// others keep their two steps: approved here, applied from the risk.
	if uc.acceptance == nil || req.Status != domain.ApprovalApproved ||
		req.EntityType != entityTypeRiskAcceptance || req.AcceptanceMonths() < 1 {
		return
	}
	riskID, err := uuid.Parse(req.EntityID)
	if err != nil {
		return
	}
	err = uc.acceptance.ApplyAcceptance(ctx, tenantID, riskID, actor)
	if err != nil {
		log.Warn().Err(err).Str("tenant_id", tenantID.String()).Str("risk_id", riskID.String()).
			Str("request_id", req.ID.String()).Msg("acceptance approved, risk not moved")
	}
	done := err == nil
	req.RiskAccepted = &done
}
