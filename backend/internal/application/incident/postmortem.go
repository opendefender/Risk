// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// Package incident holds the use cases that make the incident module real:
// declaring one with everything it touches, telling the people who must know,
// and the structured review that turns an incident into work that gets done.
package incident

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/opendefender/openrisk/internal/domain"
)

// IncidentReader is the slice of the incident store this package needs. Narrow
// on purpose: the legacy IncidentService keeps owning incident CRUD, and this
// package does not inherit its surface.
type IncidentReader interface {
	GetIncident(tenantID string, incidentID uint) (*domain.Incident, error)
}

// MitigationCreator turns a corrective action into a real, tracked plan. This is
// the whole point of the corrective-actions field: decisions taken in a review
// have to leave the document, or the review was theatre.
type MitigationCreator interface {
	CreateFromCorrectiveAction(ctx context.Context, in CorrectiveActionPlan) (mitigationID string, err error)
}

// CorrectiveActionPlan is what a corrective action becomes.
type CorrectiveActionPlan struct {
	TenantID    uuid.UUID
	RiskID      uuid.UUID // the risk the plan hangs off
	IncidentID  uint
	Title       string
	Description string
	OwnerID     string
	DueDate     *time.Time
	Priority    string
	CreatedBy   uuid.UUID
}

// PostMortemInput is the editable body of a review.
type PostMortemInput struct {
	Summary             string
	RootCause           string
	ContributingFactors string
	Impact              string
	Detection           string
	WhatWentWell        string
	LessonsLearned      string
	Timeline            []domain.PostMortemTimelineEntry
	CorrectiveActions   []domain.CorrectiveAction
}

// PostMortemService owns the review lifecycle.
type PostMortemService struct {
	repo        domain.IncidentPostMortemRepository
	incidents   IncidentReader
	mitigations MitigationCreator
	lookup      UserLookup
}

// UserLookup resolves emails for display.
type UserLookup interface {
	EmailsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
}

// NewPostMortemService builds the service. mitigations is optional: without it,
// publishing still works and each action is reported as un-converted rather than
// silently dropped.
func NewPostMortemService(repo domain.IncidentPostMortemRepository, incidents IncidentReader) *PostMortemService {
	return &PostMortemService{repo: repo, incidents: incidents}
}

func (s *PostMortemService) WithMitigations(m MitigationCreator) *PostMortemService {
	s.mitigations = m
	return s
}
func (s *PostMortemService) WithUserLookup(l UserLookup) *PostMortemService {
	s.lookup = l
	return s
}

// PostMortemView is a review plus what still stands between it and publication.
type PostMortemView struct {
	PostMortem *domain.IncidentPostMortem `json:"post_mortem"`
	// Missing is the checklist a reviewer works through. Empty means publishable.
	Missing []string `json:"missing"`
	// Required says whether the highest severity this incident reached makes the
	// review mandatory before closing (#1964).
	Required bool `json:"required"`
	// BlocksClosure is the sentence the incident screen shows when the review is
	// the reason the close button is disabled.
	BlocksClosure string `json:"blocks_closure,omitempty"`
}

// Get returns the review for an incident, creating an empty draft view when none
// exists yet — so the UI always has a shape to render rather than a 404 to
// special-case.
func (s *PostMortemService) Get(ctx context.Context, tenantID uuid.UUID, incidentID uint) (*PostMortemView, error) {
	inc, err := s.incidents.GetIncident(tenantID.String(), incidentID)
	if err != nil || inc == nil {
		return nil, domain.NewNotFoundError("incident", incidentID)
	}
	pm, err := s.repo.Get(ctx, tenantID, incidentID)
	if err != nil {
		return nil, err
	}
	if pm == nil {
		pm = &domain.IncidentPostMortem{
			TenantID:   tenantID,
			IncidentID: incidentID,
			Status:     domain.PostMortemDraft,
			Timeline:   domain.PostMortemTimeline{},
			// Seed the review with what the platform already knows, so a reviewer
			// starts from the record rather than from a blank page.
			CorrectiveActions: domain.CorrectiveActionList{},
		}
		pm.Timeline = seedTimeline(inc)
	}
	s.resolveAuthor(ctx, pm)
	return s.view(pm, inc), nil
}

// seedTimeline pre-fills the moments the platform can prove: when the incident
// was opened and when it was resolved. Everything else is authored.
func seedTimeline(inc *domain.Incident) domain.PostMortemTimeline {
	tl := domain.PostMortemTimeline{
		{At: inc.CreatedAt, Title: "Incident declared", Kind: "detection",
			Detail: "Opened as " + strings.ToUpper(inc.Severity) + " (" + originLabel(inc) + ")"},
	}
	if inc.ResolvedAt != nil {
		tl = append(tl, domain.PostMortemTimelineEntry{
			At: *inc.ResolvedAt, Title: "Incident resolved", Kind: "resolution", Detail: inc.Resolution,
		})
	}
	return tl
}

func originLabel(inc *domain.Incident) string {
	if o, ok := domain.FindIncidentOrigin(inc.Origin); ok {
		return o.Label
	}
	return "source inconnue"
}

// Save creates or updates the draft. A published review is immutable: it is the
// organisation's record of what it concluded, and editing it after the fact
// would make every earlier reading of it worthless.
func (s *PostMortemService) Save(ctx context.Context, tenantID uuid.UUID, incidentID uint, authorID uuid.UUID, in PostMortemInput) (*PostMortemView, error) {
	inc, err := s.incidents.GetIncident(tenantID.String(), incidentID)
	if err != nil || inc == nil {
		return nil, domain.NewNotFoundError("incident", incidentID)
	}
	pm, err := s.repo.Get(ctx, tenantID, incidentID)
	if err != nil {
		return nil, err
	}
	if pm == nil {
		pm = &domain.IncidentPostMortem{
			ID: uuid.New(), TenantID: tenantID, IncidentID: incidentID, Status: domain.PostMortemDraft,
		}
		if authorID != uuid.Nil {
			a := authorID
			pm.AuthorID = &a
		}
	}
	if pm.Status == domain.PostMortemPublished {
		return nil, domain.NewValidationError("this post-mortem is published and can no longer be edited — it is the record of what was concluded")
	}

	pm.Summary = strings.TrimSpace(in.Summary)
	pm.RootCause = strings.TrimSpace(in.RootCause)
	pm.ContributingFactors = strings.TrimSpace(in.ContributingFactors)
	pm.Impact = strings.TrimSpace(in.Impact)
	pm.Detection = strings.TrimSpace(in.Detection)
	pm.WhatWentWell = strings.TrimSpace(in.WhatWentWell)
	pm.LessonsLearned = strings.TrimSpace(in.LessonsLearned)
	pm.Timeline = domain.PostMortemTimeline(in.Timeline)
	pm.CorrectiveActions = normaliseActions(in.CorrectiveActions, pm.CorrectiveActions)
	// A corrective action may name the risk it addresses (#1941), but only one
	// of the incident's own risks: those were checked against the tenant when
	// the incident was declared, so an arbitrary UUID can never hang a plan off
	// another tenant's risk.
	for _, a := range pm.CorrectiveActions {
		if a.RiskID != "" && !incidentHasRisk(inc, a.RiskID) {
			return nil, domain.NewValidationError("corrective action \"" + a.Title + "\": risk_id must be one of the risks this incident is linked to")
		}
	}

	if err := s.repo.Upsert(ctx, pm); err != nil {
		return nil, err
	}
	s.resolveAuthor(ctx, pm)
	return s.view(pm, inc), nil
}

// PublishResult reports what publication produced.
type PublishResult struct {
	View *PostMortemView `json:"view"`
	// MitigationsCreated is how many corrective actions became tracked plans.
	MitigationsCreated int `json:"mitigations_created"`
	// NotConverted explains, per action, why it did not become a plan — rather
	// than reporting a clean success over silently dropped work.
	NotConverted []string `json:"not_converted,omitempty"`
}

// Publish freezes the review and turns its corrective actions into mitigation
// plans. A corrective action needs a risk to hang off; when the incident is not
// linked to one, the action is kept and the reason is reported, because losing
// the decision would be worse than not tracking it yet.
func (s *PostMortemService) Publish(ctx context.Context, tenantID uuid.UUID, incidentID uint, actorID uuid.UUID) (*PublishResult, error) {
	inc, err := s.incidents.GetIncident(tenantID.String(), incidentID)
	if err != nil || inc == nil {
		return nil, domain.NewNotFoundError("incident", incidentID)
	}
	pm, err := s.repo.Get(ctx, tenantID, incidentID)
	if err != nil {
		return nil, err
	}
	if pm == nil {
		return nil, domain.NewValidationError("there is no post-mortem to publish — write one first")
	}
	if pm.Status == domain.PostMortemPublished {
		return nil, domain.NewValidationError("this post-mortem is already published")
	}
	if missing := pm.MissingForPublication(); len(missing) > 0 {
		return nil, domain.NewValidationError("the post-mortem is incomplete: " + strings.Join(missing, ", ") + " still to fill in")
	}

	result := &PublishResult{}
	defaultRiskID := firstRiskID(inc)

	for i := range pm.CorrectiveActions {
		a := &pm.CorrectiveActions[i]
		if a.Status == domain.CorrectiveActionConverted || a.MitigationID != "" {
			continue
		}
		// The risk the reviewer chose wins; the incident's first risk is only
		// the default for an action that names none (#1941).
		riskID := defaultRiskID
		if a.RiskID != "" {
			if !incidentHasRisk(inc, a.RiskID) {
				result.NotConverted = append(result.NotConverted,
					a.Title+": the chosen risk is no longer linked to this incident — pick another one and publish again, or create the plan by hand")
				continue
			}
			riskID = uuid.MustParse(strings.TrimSpace(a.RiskID))
		}
		if s.mitigations == nil {
			result.NotConverted = append(result.NotConverted,
				a.Title+": mitigation tracking is not available on this deployment")
			continue
		}
		if riskID == uuid.Nil {
			result.NotConverted = append(result.NotConverted,
				a.Title+": this incident is not linked to a risk, so there is nothing to attach the plan to — link a risk and publish again, or create the plan by hand")
			continue
		}
		id, err := s.mitigations.CreateFromCorrectiveAction(ctx, CorrectiveActionPlan{
			TenantID:    tenantID,
			RiskID:      riskID,
			IncidentID:  incidentID,
			Title:       a.Title,
			Description: buildActionDescription(a, inc),
			OwnerID:     a.OwnerID,
			DueDate:     a.DueDate,
			Priority:    a.Priority,
			CreatedBy:   actorID,
		})
		if err != nil {
			result.NotConverted = append(result.NotConverted, a.Title+": "+conversionFailure(err))
			if !isTypedRefusal(err) {
				log.Error().Err(err).
					Str("tenant_id", tenantID.String()).
					Uint("incident_id", incidentID).
					Str("corrective_action_id", a.ID).
					Msg("post-mortem publish: creating the mitigation plan failed")
			}
			continue
		}
		a.MitigationID = id
		a.RiskID = riskID.String()
		a.Status = domain.CorrectiveActionConverted
		result.MitigationsCreated++
	}

	now := time.Now().UTC()
	pm.Status = domain.PostMortemPublished
	pm.PublishedAt = &now
	if actorID != uuid.Nil {
		a := actorID
		pm.PublishedBy = &a
	}
	if err := s.repo.Upsert(ctx, pm); err != nil {
		return nil, err
	}
	s.resolveAuthor(ctx, pm)
	result.View = s.view(pm, inc)
	return result, nil
}

// conversionFailure is the sentence shown to the reviewer when a corrective
// action could not become a plan. It is fixed per typed error (#1943): the raw
// error of the mitigation store is never sent to the client, because an
// unexpected one can carry database detail.
func conversionFailure(err error) string {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return "the risk or the owner this action names no longer exists — create the plan by hand from the risk, in the risk register"
	case errors.Is(err, domain.ErrForbidden):
		return "you are not allowed to create a mitigation plan on this risk — ask someone who can to create it from the risk, in the risk register"
	case errors.Is(err, domain.ErrValidation):
		return "the mitigation plan was refused as invalid — check the action's title, owner and due date, and create the plan by hand from the risk, in the risk register"
	default:
		return "the mitigation plan could not be created because of an internal error — create it by hand from the risk, in the risk register"
	}
}

// isTypedRefusal reports whether err is one of the refusals conversionFailure
// explains. Anything else is unexpected and is logged server-side.
func isTypedRefusal(err error) bool {
	return errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrForbidden) || errors.Is(err, domain.ErrValidation)
}

func buildActionDescription(a *domain.CorrectiveAction, inc *domain.Incident) string {
	var b strings.Builder
	if a.Description != "" {
		b.WriteString(a.Description)
		b.WriteString("\n\n")
	}
	b.WriteString("Corrective action from the post-mortem of incident INC-")
	b.WriteString(strconv.FormatUint(uint64(inc.ID), 10))
	b.WriteString(" (")
	b.WriteString(inc.Title)
	b.WriteString(").")
	return b.String()
}

func firstRiskID(inc *domain.Incident) uuid.UUID {
	for _, raw := range inc.RiskIDs {
		if id, err := uuid.Parse(strings.TrimSpace(raw)); err == nil && id != uuid.Nil {
			return id
		}
	}
	return uuid.Nil
}

// incidentHasRisk reports whether raw is a valid UUID among the incident's
// linked risks.
func incidentHasRisk(inc *domain.Incident, raw string) bool {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil {
		return false
	}
	for _, linked := range inc.RiskIDs {
		if l, err := uuid.Parse(strings.TrimSpace(linked)); err == nil && l == id {
			return true
		}
	}
	return false
}

// normaliseActions cleans the corrective actions a client sent. Status and
// MitigationID are server-owned (#1943): only Publish converts an action, so a
// client value is dropped and the one stored on the action with the same ID is
// kept. Otherwise a caller with incidents:update could mark an action converted,
// or point it at a made-up plan, and Publish would skip it without creating one.
func normaliseActions(in []domain.CorrectiveAction, stored domain.CorrectiveActionList) domain.CorrectiveActionList {
	previous := make(map[string]domain.CorrectiveAction, len(stored))
	for _, a := range stored {
		if a.ID != "" {
			previous[a.ID] = a
		}
	}
	seen := make(map[string]bool, len(in))
	out := make(domain.CorrectiveActionList, 0, len(in))
	for _, a := range in {
		a.Title = strings.TrimSpace(a.Title)
		if a.Title == "" {
			continue // an action with no title is not an action
		}
		// A repeated ID would let a second action inherit the first one's stored
		// state, so only the first occurrence keeps it.
		if a.ID == "" || seen[a.ID] {
			a.ID = uuid.NewString()
		}
		seen[a.ID] = true

		a.Status = domain.CorrectiveActionOpen
		a.MitigationID = ""
		if prev, ok := previous[a.ID]; ok {
			if prev.Status != "" {
				a.Status = prev.Status
			}
			a.MitigationID = prev.MitigationID
		}
		if a.Priority == "" {
			a.Priority = "medium"
		}
		a.RiskID = strings.TrimSpace(a.RiskID)
		out = append(out, a)
	}
	return out
}

func (s *PostMortemService) view(pm *domain.IncidentPostMortem, inc *domain.Incident) *PostMortemView {
	v := &PostMortemView{
		PostMortem: pm,
		Missing:    pm.MissingForPublication(),
		Required:   domain.RequiresPostMortem(inc.HighestSeverity()),
	}
	if v.Required && pm.Status != domain.PostMortemPublished {
		state := "is CRITICAL"
		if !domain.RequiresPostMortem(inc.Severity) {
			state = "has been CRITICAL"
		}
		v.BlocksClosure = "This incident " + state + ", so it cannot be closed until its post-mortem is published. " +
			"Remaining: " + strings.Join(v.Missing, ", ")
		if len(v.Missing) == 0 {
			v.BlocksClosure = "This incident " + state + ". The post-mortem is complete — publish it to allow closure."
		}
	}
	return v
}

func (s *PostMortemService) resolveAuthor(ctx context.Context, pm *domain.IncidentPostMortem) {
	if s.lookup == nil || pm.AuthorID == nil {
		return
	}
	if emails, err := s.lookup.EmailsByIDs(ctx, []uuid.UUID{*pm.AuthorID}); err == nil {
		pm.AuthorEmail = emails[*pm.AuthorID]
	}
}
