// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/database"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// IncidentNotifier delivers an incident alert across the tenant's configured
// channels. Optional and best-effort: a channel outage must never stop an
// incident from being recorded — but a silent one must never look like a
// delivered one either, which is why the caller logs what came back.
type IncidentNotifier interface {
	NotifyDeclared(ctx context.Context, inc *domain.Incident)
	NotifySeverityChanged(ctx context.Context, inc *domain.Incident, from, to string)
	// NotifyDowngradeRequested says a lower severity waits for approval (#1964).
	NotifyDowngradeRequested(ctx context.Context, inc *domain.Incident)
}

// PostMortemGate answers whether a critical incident may be closed yet.
type PostMortemGate interface {
	// PublishedReviewExists reports whether a published post-mortem exists, and
	// what is still missing when it does not.
	PublishedReviewExists(ctx context.Context, tenantID string, incidentID uint) (bool, string)
}

// IncidentService handles incident management operations
type IncidentService struct {
	db       *gorm.DB
	notifier IncidentNotifier
	gate     PostMortemGate
}

// NewIncidentService creates a new incident service
func NewIncidentService(db *gorm.DB) *IncidentService {
	return &IncidentService{
		db: db,
	}
}

// WithNotifier attaches multi-channel incident alerting.
func (s *IncidentService) WithNotifier(n IncidentNotifier) *IncidentService {
	s.notifier = n
	return s
}

// WithPostMortemGate attaches the review requirement for closing a critical
// incident. Without it, closure is unguarded — which is the behaviour that let
// critical incidents close with nothing learned.
func (s *IncidentService) WithPostMortemGate(g PostMortemGate) *IncidentService {
	s.gate = g
	return s
}

// CreateIncident creates a new incident. ctx carries the caller to the audit
// trail: without it the creation is journaled twice, once unattributed (#1982).
func (s *IncidentService) CreateIncident(ctx context.Context, tenantID string, req domain.IncidentCreateRequest) (*domain.Incident, error) {
	// Validate severity
	validSeverities := map[string]bool{"critical": true, "high": true, "medium": true, "low": true}
	if !validSeverities[req.Severity] {
		return nil, domain.NewValidationErrorWithFields("invalid incident", []domain.FieldError{{
			Field:   "severity",
			Message: "severity is required and must be one of critical, high, medium, low",
		}})
	}

	// #1520: every risk the incident names must be this tenant's. Checked before
	// anything is written, so a refusal leaves no incident behind.
	riskIDs, err := s.checkRiskIDs(tenantID, req.RiskIDs)
	if err != nil {
		return nil, err
	}
	// #1878: same rule for assets. The form offers only the tenant's inventory,
	// and the server holds the line for any other client.
	assetIDs, err := s.checkAssetIDs(tenantID, req.AssetIDs)
	if err != nil {
		return nil, err
	}

	// Convert assets to JSON
	assetsJSON, _ := json.Marshal(req.ImpactedAssets)

	origin := strings.ToLower(strings.TrimSpace(req.Origin))
	if origin == "" {
		origin = domain.OriginManual
	}

	incident := &domain.Incident{
		TenantID:       tenantID,
		Title:          req.Title,
		Description:    req.Description,
		IncidentType:   req.IncidentType,
		Severity:       req.Severity,
		Status:         "open",
		Source:         req.Source,
		ReportedBy:     req.ReportedBy,
		RiskID:         req.RiskID,
		ImpactedAssets: assetsJSON,
		RiskIDs:        domain.StringList(riskIDs),
		AssetIDs:       domain.StringList(assetIDs),
		Stakeholders:   domain.IncidentStakeholderList(req.Stakeholders),

		Origin:            origin,
		OriginRuleID:      req.OriginRuleID,
		OriginRuleName:    req.OriginRuleName,
		OriginExecutionID: req.OriginExecutionID,
		OriginDetail:      req.OriginDetail,

		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(incident).Error; err != nil {
		log.Printf("Error creating incident: %v", err)
		return nil, fmt.Errorf("failed to create incident: %w", err)
	}

	// Add initial timeline entry
	opened := "Incident created"
	if domain.IsAutomaticOrigin(origin) {
		opened = "Incident opened automatically"
		if req.OriginRuleName != "" {
			opened += " by rule \"" + req.OriginRuleName + "\""
		}
		if req.OriginDetail != "" {
			opened += " (" + req.OriginDetail + ")"
		}
	}
	if err := s.AddTimelineEntry(incident.ID, "status_change", opened, "open", req.ReportedBy); err != nil {
		log.Printf("Warning: failed to add timeline entry for incident %d: %v", incident.ID, err)
	}

	// Telling people is part of declaring, not a separate step someone remembers.
	if s.notifier != nil {
		s.notifier.NotifyDeclared(context.Background(), incident)
	}

	s.resolveReporters(incident)
	return incident, nil
}

// checkRiskIDs verifies, with one tenant-scoped query, that each entry of
// risk_ids is a risk of the tenant. An entry that is not a UUID is a validation
// error; a well-formed id that is not the tenant's, foreign or unknown, is
// not-found with the same message for both, so the answer is no existence
// oracle (#1520). Duplicates are collapsed before the lookup.
func (s *IncidentService) checkRiskIDs(tenantID string, riskIDs []string) ([]string, error) {
	return s.checkOwnedIDs(tenantID, riskIDs, linkRisks, "risk", "risk_ids")
}

// checkAssetIDs is checkRiskIDs for asset_ids (#1878): one tenant-scoped query,
// and a foreign id answers exactly like an unknown one.
func (s *IncidentService) checkAssetIDs(tenantID string, assetIDs []string) ([]string, error) {
	return s.checkOwnedIDs(tenantID, assetIDs, linkAssets, "asset", "asset_ids")
}

// checkControlIDs is the same rule for control_ids (#1933): ids of the tenant's
// live internal controls.
func (s *IncidentService) checkControlIDs(tenantID string, controlIDs []string) ([]string, error) {
	return s.checkOwnedIDs(tenantID, controlIDs, linkControls, "control", "control_ids")
}

// linkSource says where a linked kind lives and which column names it. The
// three tables are tenant-keyed and soft-deleted (deleted_at); every query
// built from one goes through linkQuery, which applies both.
type linkSource struct {
	table, label string
}

var (
	linkRisks    = linkSource{table: "risks", label: "title"}
	linkAssets   = linkSource{table: "assets", label: "name"}
	linkControls = linkSource{table: "controls", label: "name"}
)

// linkQuery scopes a lookup of src to the tenant and to live rows. Table and
// column names come only from the fixed linkSource values above.
func (s *IncidentService) linkQuery(db *gorm.DB, src linkSource, tid uuid.UUID, ids []uuid.UUID) *gorm.DB {
	return db.Table(src.table).Where("tenant_id = ? AND id IN ? AND deleted_at IS NULL", tid, ids)
}

// checkOwnedIDs verifies that every id belongs to the tenant, in the table of
// model, and returns the ids canonicalised and de-duplicated.
func (s *IncidentService) checkOwnedIDs(tenantID string, rawIDs []string, src linkSource, kind, field string) ([]string, error) {
	if len(rawIDs) == 0 {
		return rawIDs, nil
	}
	tid, err := uuid.Parse(tenantID)
	if err != nil || tid == uuid.Nil {
		return nil, domain.NewUnauthorizedError("no tenant")
	}
	seen := map[uuid.UUID]struct{}{}
	ids := make([]uuid.UUID, 0, len(rawIDs))
	canonical := make([]string, 0, len(rawIDs))
	for _, raw := range rawIDs {
		id, perr := uuid.Parse(strings.TrimSpace(raw))
		if perr != nil {
			return nil, domain.NewValidationError(field + " must contain " + kind + " ids (UUIDs)")
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
		canonical = append(canonical, id.String())
	}
	var found []string
	if err := s.linkQuery(s.db, src, tid, ids).
		Pluck("id", &found).Error; err != nil {
		return nil, fmt.Errorf("failed to verify %s: %w", field, err)
	}
	owned := make(map[uuid.UUID]struct{}, len(found))
	for _, f := range found {
		if id, perr := uuid.Parse(f); perr == nil {
			owned[id] = struct{}{}
		}
	}
	for _, id := range ids {
		if _, ok := owned[id]; !ok {
			return nil, domain.NewNotFoundError(kind, id.String())
		}
	}
	return canonical, nil
}

// GetIncident retrieves an incident by ID
func (s *IncidentService) GetIncident(tenantID string, incidentID uint) (*domain.Incident, error) {
	incident, err := s.loadIncident(tenantID, incidentID)
	if err != nil {
		return nil, err
	}
	s.resolveReporters(incident)
	return incident, nil
}

// loadIncident reads the row alone, tenant-scoped.
func (s *IncidentService) loadIncident(tenantID string, incidentID uint) (*domain.Incident, error) {
	var incident domain.Incident
	// NOTE: no Preload("Risk") — domain.Incident has no Risk association (it only
	// carries a RiskID), and risks use uuid PKs while RiskID is *uint, so the two
	// can't be joined. Eager-loading a non-existent relation errors, which is why
	// this endpoint used to 500. RiskID is returned as-is.
	if err := s.db.Where("tenant_id = ? AND id = ?", tenantID, incidentID).
		First(&incident).Error; err != nil {
		// #1319: a missing or foreign id is the typed ErrNotFound, so the handler
		// answers 404 instead of a 500 that confirms nothing but breaks the
		// oracle-equality rule of the cross-tenant suite.
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("incident not found: %w", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("incident not found: %w", err)
	}
	return &incident, nil
}

// ListIncidents lists incidents with filtering
func (s *IncidentService) ListIncidents(tenantID string, query domain.IncidentQuery) ([]domain.Incident, int64, error) {
	var incidents []domain.Incident
	var total int64

	q := s.db.Where("tenant_id = ?", tenantID)

	// Apply filters
	if query.Status != "" {
		q = q.Where("status = ?", query.Status)
	}
	if query.Severity != "" {
		q = q.Where("severity = ?", query.Severity)
	}
	if query.Type != "" {
		q = q.Where("incident_type = ?", query.Type)
	}
	if query.RiskID != nil {
		q = q.Where("risk_id = ?", *query.RiskID)
	}
	// #1933: incidents carrying a linked id. The id is a parsed UUID (the
	// handler refuses anything else), quoted so it matches one whole list
	// entry. The text cast keeps the query portable; the tenant filter above
	// bounds the scan.
	for col, id := range map[string]string{
		"risk_ids": query.LinkedRiskID, "asset_ids": query.LinkedAssetID, "control_ids": query.LinkedControlID,
	} {
		if id != "" {
			q = q.Where("CAST("+col+" AS TEXT) LIKE ?", `%"`+id+`"%`)
		}
	}

	// Count total
	q.Model(&domain.Incident{}).Count(&total)

	// Apply pagination
	if query.Limit == 0 {
		query.Limit = 20
	}

	if err := q.Order("created_at DESC").
		Limit(query.Limit).
		Offset(query.Offset).
		Find(&incidents).Error; err != nil { // no Preload("Risk") — see GetIncident
		return nil, 0, fmt.Errorf("failed to list incidents: %w", err)
	}

	ptrs := make([]*domain.Incident, len(incidents))
	for i := range incidents {
		ptrs[i] = &incidents[i]
	}
	s.resolveReporters(ptrs...)
	return incidents, total, nil
}

// MaxIncidentLinks bounds each list of one links request, so a single call
// cannot turn into a giant IN query and a flood of timeline rows.
const MaxIncidentLinks = 200

// GetIncidentDetail is GetIncident plus the names of everything the incident
// is linked to (#1933), for the sheet.
func (s *IncidentService) GetIncidentDetail(tenantID string, incidentID uint) (*domain.Incident, error) {
	incident, err := s.GetIncident(tenantID, incidentID)
	if err != nil {
		return nil, err
	}
	links, err := s.resolveLinks(s.db, tenantID, incident)
	if err != nil {
		return nil, err
	}
	incident.Links = links
	return incident, nil
}

// UpdateIncidentLinks replaces the risks, assets and controls an incident is
// linked to (#1933). Every id is checked against the tenant before anything
// is written; the new lists and one timeline entry per added or removed link
// are written in one transaction, so the history never disagrees with the
// links.
func (s *IncidentService) UpdateIncidentLinks(tenantID string, incidentID uint, req domain.IncidentLinksUpdateRequest, actor string) (*domain.Incident, error) {
	tid, err := uuid.Parse(tenantID)
	if err != nil || tid == uuid.Nil {
		return nil, domain.NewUnauthorizedError("no tenant")
	}
	if _, err := s.GetIncident(tenantID, incidentID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			// Typed, so the handler answers 404 and not a 500.
			return nil, domain.NewNotFoundError("incident", fmt.Sprint(incidentID))
		}
		return nil, err
	}

	type change struct {
		kind, column string
		src          linkSource
		after        []string
	}
	var changes []change
	plan := []struct {
		kind, column string
		src          linkSource
		in           *[]string
		check        func(string, []string) ([]string, error)
	}{
		{"risk", "risk_ids", linkRisks, req.RiskIDs, s.checkRiskIDs},
		{"asset", "asset_ids", linkAssets, req.AssetIDs, s.checkAssetIDs},
		{"control", "control_ids", linkControls, req.ControlIDs, s.checkControlIDs},
	}
	for _, p := range plan {
		if p.in == nil {
			continue
		}
		if len(*p.in) > MaxIncidentLinks {
			return nil, domain.NewValidationError(fmt.Sprintf("%s can hold at most %d ids", p.column, MaxIncidentLinks))
		}
		after, err := p.check(tenantID, *p.in)
		if err != nil {
			return nil, err
		}
		if after == nil {
			after = []string{}
		}
		changes = append(changes, change{p.kind, p.column, p.src, after})
	}
	if len(changes) == 0 {
		return nil, domain.NewValidationError("risk_ids, asset_ids or control_ids is required")
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		// The lists the history is diffed against are read here, locked, so two
		// edits at once cannot both record a change computed from the same old
		// lists. (SQLite ignores the lock; Postgres holds it to commit.)
		var current domain.Incident
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id", "risk_ids", "asset_ids", "control_ids").
			Where("tenant_id = ? AND id = ?", tenantID, incidentID).
			First(&current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.NewNotFoundError("incident", fmt.Sprint(incidentID))
			}
			return fmt.Errorf("failed to read incident links: %w", err)
		}
		before := map[string][]string{
			"risk_ids": current.RiskIDs, "asset_ids": current.AssetIDs, "control_ids": current.ControlIDs,
		}
		updates := map[string]any{"updated_at": time.Now()}
		for _, c := range changes {
			updates[c.column] = domain.StringList(c.after)
		}
		res := tx.Model(&domain.Incident{}).
			Where("tenant_id = ? AND id = ?", tenantID, incidentID).
			Updates(updates)
		if res.Error != nil {
			return fmt.Errorf("failed to update incident links: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return domain.NewNotFoundError("incident", fmt.Sprint(incidentID))
		}
		for _, c := range changes {
			added, removed := diffIDs(before[c.column], c.after)
			if len(added)+len(removed) == 0 {
				continue
			}
			labels, err := s.linkLabels(tx, c.src, tid, append(append([]string{}, added...), removed...))
			if err != nil {
				return err
			}
			for _, verb := range []struct {
				word string
				ids  []string
			}{{"Linked", added}, {"Unlinked", removed}} {
				for _, id := range verb.ids {
					name := labels[id]
					if name == "" {
						name = id
					}
					entry := &domain.IncidentTimeline{
						IncidentID: incidentID,
						EventType:  "link_change",
						Message:    fmt.Sprintf("%s %s: %s", verb.word, c.kind, name),
						Metadata:   linkChangeMetadata(c.kind, id, verb.word == "Linked"),
						CreatedBy:  actor,
						CreatedAt:  time.Now(),
					}
					if err := tx.Create(entry).Error; err != nil {
						return fmt.Errorf("failed to record link change: %w", err)
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetIncidentDetail(tenantID, incidentID)
}

func linkChangeMetadata(kind, id string, linked bool) datatypes.JSON {
	b, _ := json.Marshal(map[string]any{"kind": kind, "id": id, "linked": linked})
	return datatypes.JSON(b)
}

// diffIDs returns the ids in after and not before, and in before and not after.
func diffIDs(before, after []string) (added, removed []string) {
	in := func(list []string, id string) bool {
		for _, x := range list {
			if strings.EqualFold(x, id) {
				return true
			}
		}
		return false
	}
	for _, id := range after {
		if !in(before, id) {
			added = append(added, id)
		}
	}
	for _, id := range before {
		if !in(after, id) {
			removed = append(removed, id)
		}
	}
	return added, removed
}

// linkLabels names ids of src, tenant-scoped. An id that is not a UUID, or no
// longer the tenant's live record, is simply absent from the map.
func (s *IncidentService) linkLabels(db *gorm.DB, src linkSource, tid uuid.UUID, raw []string) (map[string]string, error) {
	out := map[string]string{}
	ids := make([]uuid.UUID, 0, len(raw))
	for _, r := range raw {
		if id, err := uuid.Parse(strings.TrimSpace(r)); err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		ID    string
		Label string
	}
	if err := s.linkQuery(db, src, tid, ids).
		Select("id, " + src.label + " AS label").
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to name %s links: %w", src.table, err)
	}
	for _, r := range rows {
		if id, err := uuid.Parse(r.ID); err == nil {
			out[id.String()] = r.Label
		}
	}
	return out, nil
}

// resolveLinks names every link of incident, one tenant-scoped query per kind.
func (s *IncidentService) resolveLinks(db *gorm.DB, tenantID string, incident *domain.Incident) (*domain.IncidentLinks, error) {
	tid, err := uuid.Parse(tenantID)
	if err != nil || tid == uuid.Nil {
		return nil, domain.NewUnauthorizedError("no tenant")
	}
	name := func(src linkSource, ids []string) ([]domain.IncidentLink, error) {
		out := make([]domain.IncidentLink, 0, len(ids))
		if len(ids) == 0 {
			return out, nil
		}
		labels, err := s.linkLabels(db, src, tid, ids)
		if err != nil {
			return nil, err
		}
		for _, raw := range ids {
			key := raw
			if id, perr := uuid.Parse(strings.TrimSpace(raw)); perr == nil {
				key = id.String()
			}
			label, ok := labels[key]
			out = append(out, domain.IncidentLink{ID: key, Label: label, Deleted: !ok})
		}
		return out, nil
	}
	links := &domain.IncidentLinks{}
	if links.Risks, err = name(linkRisks, incident.RiskIDs); err != nil {
		return nil, err
	}
	if links.Assets, err = name(linkAssets, incident.AssetIDs); err != nil {
		return nil, err
	}
	if links.Controls, err = name(linkControls, incident.ControlIDs); err != nil {
		return nil, err
	}
	return links, nil
}

// resolveReporters fills ReporterName from reported_by, in one lookup per call
// (#1878). Users are global rows; the ids come from incidents already read
// under the caller's tenant filter, so the query is gated through its parent
// entity, the same rule as GormUserRepository.EmailsByIDs. That gate holds
// because IncidentHandler.CreateIncident always stamps reported_by with the
// caller's id and refuses a request without one: never let a client set it.
//
// A reported_by that is a user id nobody holds any more is flagged deleted. A
// value that is not a UUID is a legacy free-text name and is left as it is.
// A failed lookup degrades to no names, never to a failed read.
func (s *IncidentService) resolveReporters(incidents ...*domain.Incident) {
	seen := map[uuid.UUID]struct{}{}
	ids := make([]uuid.UUID, 0, len(incidents))
	for _, inc := range incidents {
		if inc == nil {
			continue
		}
		// downgrade_requested_by is stamped by the server like reported_by, so
		// the same gate covers it (#1964).
		for _, raw := range []string{inc.ReportedBy, inc.DowngradeRequestedBy} {
			id, err := uuid.Parse(strings.TrimSpace(raw))
			if err != nil || id == uuid.Nil {
				continue
			}
			if _, dup := seen[id]; !dup {
				seen[id] = struct{}{}
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	var rows []struct {
		ID       uuid.UUID
		Email    string
		FullName string
	}
	if err := s.db.Model(&domain.User{}).
		Select("id", "email", "full_name").
		Where("id IN ?", ids).
		Find(&rows).Error; err != nil {
		log.Printf("Warning: failed to resolve incident reporters: %v", err)
		return
	}
	names := make(map[uuid.UUID]string, len(rows))
	for _, r := range rows {
		name := strings.TrimSpace(r.FullName)
		if name == "" {
			name = r.Email
		}
		names[r.ID] = name
	}
	for _, inc := range incidents {
		if inc == nil {
			continue
		}
		if id, err := uuid.Parse(strings.TrimSpace(inc.DowngradeRequestedBy)); err == nil {
			inc.DowngradeRequestedByName = names[id]
		}
		id, err := uuid.Parse(strings.TrimSpace(inc.ReportedBy))
		if err != nil || id == uuid.Nil {
			continue
		}
		if name, ok := names[id]; ok {
			inc.ReporterName = name
		} else {
			inc.ReporterDeleted = true
		}
	}
}

// UpdateIncident updates an incident. ctx carries the caller to the audit
// trail, as in CreateIncident.
func (s *IncidentService) UpdateIncident(ctx context.Context, tenantID string, incidentID uint, req domain.IncidentUpdateRequest, updatedBy string) (*domain.Incident, error) {
	// Without the names computed on read: they are not columns, and the trail
	// would list them as changed.
	incident, err := s.loadIncident(tenantID, incidentID)
	if err != nil {
		return nil, err
	}

	// Track status/severity changes for the timeline and for alerting.
	oldStatus := incident.Status
	oldSeverity := incident.Severity

	// Validate status if provided
	if req.Status != "" {
		validStatuses := map[string]bool{"open": true, "in_progress": true, "resolved": true, "closed": true}
		if !validStatuses[req.Status] {
			return nil, fmt.Errorf("invalid status: %s", req.Status)
		}
	}

	// Validate severity if provided
	if req.Severity != "" {
		validSeverities := map[string]bool{"critical": true, "high": true, "medium": true, "low": true}
		if !validSeverities[req.Severity] {
			return nil, domain.NewValidationErrorWithFields("invalid incident", []domain.FieldError{{
				Field:   "severity",
				Message: "severity is required and must be one of critical, high, medium, low",
			}})
		}
	}

	// #1964: an edit never lowers a severity. That takes a reason and a second
	// person, or anyone could step under the post-mortem obligation.
	raised := false
	if req.Severity != "" {
		from, to := domain.IncidentSeverityRank(oldSeverity), domain.IncidentSeverityRank(req.Severity)
		if to < from {
			return nil, downgradeNeedsApprovalError(incident, req.Severity)
		}
		raised = to > from
	}

	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}

	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if req.Severity != "" {
		updates["severity"] = req.Severity
	}
	if req.AssignedTo != "" {
		updates["assigned_to"] = req.AssignedTo
	}
	if req.Resolution != "" {
		updates["resolution"] = req.Resolution
		if req.Status == "resolved" || req.Status == "closed" {
			updates["resolved_at"] = time.Now()
		}
	}

	oldPeak, oldDowngrade := incident.PeakSeverity, incident.DowngradeTo
	peakBefore := incident.HighestSeverity()
	peak := domain.MaxIncidentSeverity(peakBefore, req.Severity)
	updates["peak_severity"] = peak

	// An incident that has been CRITICAL may not be closed until its review is
	// published. An incident that closes with nothing learned is how the same
	// incident happens twice. The highest severity reached decides, not the
	// current one (#1964), and raising a closed incident to critical is held to
	// the same rule.
	finalStatus := oldStatus
	if req.Status != "" {
		finalStatus = req.Status
	}
	closed := finalStatus == "closed" || finalStatus == "resolved"
	newlyBound := finalStatus != oldStatus || !domain.RequiresPostMortem(peakBefore)
	if closed && newlyBound && domain.RequiresPostMortem(peak) && s.gate != nil {
		published, missing := s.gate.PublishedReviewExists(context.Background(), tenantID, incidentID)
		if !published {
			detail := "publish its post-mortem first"
			if missing != "" {
				detail = missing
			}
			return nil, domain.WithReason(domain.NewValidationError(
				"an incident that is or has been CRITICAL cannot be closed without a published post-mortem — "+detail),
				ReasonPostMortemRequired)
		}
	}

	droppedDowngrade := ""
	if raised && incident.DowngradeTo != "" {
		// The request was argued against the severity of the time.
		droppedDowngrade = incident.DowngradeTo
		clearDowngrade(updates)
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The rules above were decided on the row as read. If its severity, peak
		// or status moved since, they were decided on the wrong one. So does a
		// downgrade requested since: a raise has to cancel it.
		res := tx.Model(incident).
			Where("tenant_id = ? AND severity = ? AND status = ? AND COALESCE(peak_severity, '') = ? AND COALESCE(downgrade_to, '') = ?",
				tenantID, oldSeverity, oldStatus, oldPeak, oldDowngrade).
			Updates(updates)
		if res.Error != nil {
			return fmt.Errorf("failed to update incident: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return incidentChangedError()
		}
		if req.Status != "" && req.Status != oldStatus {
			if err := addTimelineEntry(tx, incidentID, "status_change",
				fmt.Sprintf("Status changed from %s to %s", oldStatus, req.Status),
				map[string]string{"data": req.Status}, updatedBy); err != nil {
				return err
			}
		}
		if req.AssignedTo != "" {
			if err := addTimelineEntry(tx, incidentID, "assignment",
				fmt.Sprintf("Assigned to %s", req.AssignedTo),
				map[string]string{"data": req.AssignedTo}, updatedBy); err != nil {
				return err
			}
		}
		if raised {
			if err := addTimelineEntry(tx, incidentID, "severity_change",
				fmt.Sprintf("Severity changed from %s to %s", oldSeverity, req.Severity),
				map[string]string{"data": req.Severity}, updatedBy); err != nil {
				return err
			}
		}
		if droppedDowngrade != "" {
			return addTimelineEntry(tx, incidentID, "severity_downgrade",
				fmt.Sprintf("Severity downgrade to %s cancelled: the severity was raised", droppedDowngrade),
				map[string]string{"decision": "cancelled", "to": droppedDowngrade}, updatedBy)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// A severity change is the moment the audience changes: a medium incident
	// that becomes critical needs the people who were not watching it.
	if raised {
		s.notifySeverityChanged(tenantID, incidentID, oldSeverity, req.Severity)
	}

	s.resolveReporters(incident)
	return incident, nil
}

// DeleteIncident soft deletes an incident. ctx carries the caller to the audit
// trail: without it the deletion is journaled twice, once unattributed (#1968).
func (s *IncidentService) DeleteIncident(ctx context.Context, tenantID string, incidentID uint) error {
	res := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, incidentID).
		Delete(&domain.Incident{})
	if res.Error != nil {
		return fmt.Errorf("failed to delete incident: %w", res.Error)
	}
	// #1319: deleting a row that is not this tenant's affects nothing and must
	// say so, with the same answer as an id that never existed.
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// ownsIncident verifies that the incident belongs to the given tenant.
// Returns domain.ErrNotFound when the incident does not exist for that tenant,
// so callers never expose (or mutate) another tenant's incident by guessing its
// sequential integer ID (RULE #2: filter by tenant_id on every DB query).
func (s *IncidentService) ownsIncident(tenantID string, incidentID uint) error {
	var count int64
	if err := s.db.Model(&domain.Incident{}).
		Where("id = ? AND tenant_id = ?", incidentID, tenantID).
		Count(&count).Error; err != nil {
		return fmt.Errorf("failed to verify incident ownership: %w", err)
	}
	if count == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// AddTimelineEntry adds an event to incident timeline
func (s *IncidentService) AddTimelineEntry(incidentID uint, eventType, message, metadata, createdBy string) error {
	var data map[string]string
	if metadata != "" {
		data = map[string]string{"data": metadata}
	}
	return addTimelineEntry(s.db, incidentID, eventType, message, data, createdBy)
}

// addTimelineEntry writes one timeline event on db, which may be a transaction.
// The caller has already read the incident under its tenant.
func addTimelineEntry(db *gorm.DB, incidentID uint, eventType, message string, metadata map[string]string, createdBy string) error {
	entry := domain.IncidentTimeline{
		IncidentID: incidentID,
		EventType:  eventType,
		Message:    message,
		CreatedBy:  createdBy,
		CreatedAt:  time.Now(),
	}
	if len(metadata) > 0 {
		raw, err := json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("failed to encode timeline metadata: %w", err)
		}
		entry.Metadata = datatypes.JSON(raw)
	}
	if err := db.Create(&entry).Error; err != nil {
		return fmt.Errorf("failed to add timeline entry: %w", err)
	}
	return nil
}

// GetTimeline retrieves incident timeline (tenant-scoped)
func (s *IncidentService) GetTimeline(tenantID string, incidentID uint) ([]domain.IncidentTimeline, error) {
	if err := s.ownsIncident(tenantID, incidentID); err != nil {
		return nil, err
	}
	var timeline []domain.IncidentTimeline
	if err := s.db.Where("incident_id = ?", incidentID).
		Order("created_at ASC").
		Find(&timeline).Error; err != nil {
		return nil, fmt.Errorf("failed to get timeline: %w", err)
	}
	return timeline, nil
}

// CreateIncidentAction creates a mitigation action for incident (tenant-scoped)
func (s *IncidentService) CreateIncidentAction(tenantID string, incidentID uint, title, description string, dueDate time.Time, assignedTo string) (*domain.IncidentAction, error) {
	if err := s.ownsIncident(tenantID, incidentID); err != nil {
		return nil, err
	}
	action := &domain.IncidentAction{
		IncidentID:  incidentID,
		Title:       title,
		Description: description,
		DueDate:     dueDate,
		AssignedTo:  assignedTo,
		Status:      "pending",
		Priority:    "high",
		CreatedAt:   time.Now(),
	}

	if err := s.db.Create(action).Error; err != nil {
		return nil, fmt.Errorf("failed to create action: %w", err)
	}

	return action, nil
}

// GetIncidentActions retrieves all actions for incident (tenant-scoped)
func (s *IncidentService) GetIncidentActions(tenantID string, incidentID uint) ([]domain.IncidentAction, error) {
	if err := s.ownsIncident(tenantID, incidentID); err != nil {
		return nil, err
	}
	var actions []domain.IncidentAction
	if err := s.db.Where("incident_id = ?", incidentID).
		Order("created_at ASC").
		Find(&actions).Error; err != nil {
		return nil, fmt.Errorf("failed to get actions: %w", err)
	}
	return actions, nil
}

// UpdateIncidentAction updates action status (tenant-scoped: the action's parent
// incident must belong to the tenant, so an integer actionID from another tenant
// can never be mutated).
func (s *IncidentService) UpdateIncidentAction(tenantID string, actionID uint, status string) error {
	// Resolve the action's parent incident and confirm tenant ownership.
	var action domain.IncidentAction
	if err := s.db.Where("id = ?", actionID).First(&action).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("failed to load action: %w", err)
	}
	if err := s.ownsIncident(tenantID, action.IncidentID); err != nil {
		return err
	}
	if err := s.db.Model(&domain.IncidentAction{}).
		Where("id = ?", actionID).
		Updates(map[string]interface{}{"status": status, "updated_at": time.Now()}).Error; err != nil {
		return fmt.Errorf("failed to update action: %w", err)
	}
	return nil
}

// CountByOrigin counts a tenant's incidents per origin, for the "where do
// incidents come from?" page. Returning real counts alongside the catalogue is
// what stops that page from being a brochure: a source that has never fired
// shows zero rather than implying it is in use.
//
// The "_total" key carries the tenant's overall count.
func (s *IncidentService) CountByOrigin(tenantID string) map[string]int64 {
	out := map[string]int64{}
	var rows []struct {
		Origin string
		Count  int64
	}
	s.db.Model(&domain.Incident{}).
		Where("tenant_id = ?", tenantID).
		Select("COALESCE(NULLIF(origin, ''), 'manual') AS origin, COUNT(*) AS count").
		Group("origin").
		Scan(&rows)
	var total int64
	for _, r := range rows {
		out[r.Origin] = r.Count
		total += r.Count
	}
	out["_total"] = total
	return out
}

// openIncidentStatuses is what "open" means everywhere: open, in_progress (the
// status the incident API writes for an incident under way) or investigating
// (older rows), as the Action Center reads it (#902).
var openIncidentStatuses = []string{"open", "in_progress", "investigating"}

// GetIncidentStats returns statistics for a tenant. Its open count and the one
// the organisation score reads (OpenIncidentCountsBySeverity) are the same: the
// dashboard used to say "0 open" while two incidents were under way (#1948).
// critical_incidents counts the critical ones still open.
func (s *IncidentService) GetIncidentStats(tenantID string) map[string]interface{} {
	stats := make(map[string]interface{})

	var total, open, resolved, critical int64
	s.db.Where("tenant_id = ?", tenantID).Model(&domain.Incident{}).Count(&total)
	s.db.Where("tenant_id = ? AND status IN ?", tenantID, openIncidentStatuses).Model(&domain.Incident{}).Count(&open)
	s.db.Where("tenant_id = ? AND status IN ?", tenantID, []string{"resolved", "closed"}).Model(&domain.Incident{}).Count(&resolved)
	s.db.Where("tenant_id = ? AND severity = ? AND status IN ?", tenantID, "critical", openIncidentStatuses).Model(&domain.Incident{}).Count(&critical)

	stats["total_incidents"] = total
	stats["open_incidents"] = open
	stats["resolved_incidents"] = resolved
	stats["critical_incidents"] = critical

	// Prevent division by zero
	if total > 0 {
		stats["resolution_rate"] = float64(resolved) / float64(total) * 100
	} else {
		stats["resolution_rate"] = 0.0
	}

	return stats
}

// OpenIncidentCountsBySeverity counts the tenant's open incidents by severity,
// for the organisation score (#1665). Open means open, in_progress (the status
// the incident API writes for an incident under way) or investigating (older
// rows), as the Action Center reads it (#902). A resolved or closed incident
// counts for nothing. One tenant-scoped query; an empty or nil tenant is refused
// rather than counted across every tenant.
func (s *IncidentService) OpenIncidentCountsBySeverity(tenantID string) (map[string]int, error) {
	if tenantID == "" || tenantID == uuid.Nil.String() {
		return nil, domain.ErrForbidden
	}
	var rows []struct {
		Severity string
		Count    int
	}
	err := s.db.Model(&domain.Incident{}).
		Where("tenant_id = ? AND status IN ?", tenantID, openIncidentStatuses).
		Select("severity, COUNT(*) AS count").
		Group("severity").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.Severity] = r.Count
	}
	return out, nil
}

// IncidentTrendData is one month of the incident histogram.
type IncidentTrendData struct {
	Month    string
	Total    int
	Critical int
	High     int
}

// IncidentAnalyticsData is the incident slice consumed by the executive dashboard
// (spec §11). Kept as a plain service struct so this legacy service stays
// decoupled from the application layer — a thin adapter in main.go maps it onto
// the dashboard port.
type IncidentAnalyticsData struct {
	Total          int
	OpenCount      int
	CriticalOpen   int
	AvgMTTRDays    float64
	ResolutionRate float64
	Trend          []IncidentTrendData
}

// GetIncidentAnalytics computes tenant incident analytics for the executive
// dashboard: open/critical volume, mean-time-to-resolve (over resolved incidents),
// resolution rate and a monthly trend for the last `months` months. Tenant-scoped
// on every query.
func (s *IncidentService) GetIncidentAnalytics(tenantID string, months int) (*IncidentAnalyticsData, error) {
	if months <= 0 {
		months = 6
	}
	out := &IncidentAnalyticsData{Trend: []IncidentTrendData{}}

	var total, open, resolved, criticalOpen int64
	s.db.Model(&domain.Incident{}).Where("tenant_id = ?", tenantID).Count(&total)
	s.db.Model(&domain.Incident{}).Where("tenant_id = ? AND status IN ?", tenantID, []string{"open", "investigating"}).Count(&open)
	s.db.Model(&domain.Incident{}).Where("tenant_id = ? AND status IN ?", tenantID, []string{"resolved", "closed"}).Count(&resolved)
	s.db.Model(&domain.Incident{}).Where("tenant_id = ? AND severity = ? AND status IN ?", tenantID, "critical", []string{"open", "investigating"}).Count(&criticalOpen)

	out.Total = int(total)
	out.OpenCount = int(open)
	out.CriticalOpen = int(criticalOpen)
	if total > 0 {
		out.ResolutionRate = float64(resolved) / float64(total) * 100
	}

	// Mean time to resolve (days) over incidents that carry a resolved_at.
	var mttr struct{ AvgDays float64 }
	s.db.Model(&domain.Incident{}).
		Where("tenant_id = ? AND resolved_at IS NOT NULL", tenantID).
		Select("COALESCE(AVG(EXTRACT(EPOCH FROM (resolved_at - created_at)) / 86400.0), 0) AS avg_days").
		Scan(&mttr)
	out.AvgMTTRDays = mttr.AvgDays

	// Monthly trend over the window.
	now := time.Now().UTC()
	since := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -(months - 1), 0)
	type trendRow struct {
		Month    string
		Total    int
		Critical int
		High     int
	}
	var rows []trendRow
	s.db.Model(&domain.Incident{}).
		Where("tenant_id = ? AND created_at >= ?", tenantID, since).
		Select("to_char(created_at, 'YYYY-MM') AS month, " +
			"COUNT(*) AS total, " +
			"COUNT(*) FILTER (WHERE severity = 'critical') AS critical, " +
			"COUNT(*) FILTER (WHERE severity = 'high') AS high").
		Group("month").
		Order("month").
		Scan(&rows)
	for _, r := range rows {
		out.Trend = append(out.Trend, IncidentTrendData{Month: r.Month, Total: r.Total, Critical: r.Critical, High: r.High})
	}
	return out, nil
}

// GetIncidentMetrics retrieves comprehensive incident analytics metrics
func (s *IncidentService) GetIncidentMetrics(tenantID string) map[string]interface{} {
	metrics := make(map[string]interface{})

	// Get status breakdown
	var statusBreakdown []struct {
		Status string
		Count  int64
	}
	database.DB.Where("tenant_id = ?", tenantID).
		Model(&domain.Incident{}).
		Group("status").
		Select("status, count(*) as count").
		Scan(&statusBreakdown)

	// Get severity breakdown
	var severityBreakdown []struct {
		Severity string
		Count    int64
	}
	database.DB.Where("tenant_id = ?", tenantID).
		Model(&domain.Incident{}).
		Group("severity").
		Select("severity, count(*) as count").
		Scan(&severityBreakdown)

	// Get incident type breakdown
	var typeBreakdown []struct {
		IncidentType string
		Count        int64
	}
	s.db.Where("tenant_id = ?", tenantID).
		Model(&domain.Incident{}).
		Group("incident_type").
		Select("incident_type, count(*) as count").
		Scan(&typeBreakdown)

	// Calculate MTTR (Mean Time To Resolve)
	var mttrData []struct {
		ResolvedAt *time.Time
		CreatedAt  time.Time
	}
	s.db.Where("tenant_id = ? AND status IN ?", tenantID, []string{"resolved", "closed"}).
		Model(&domain.Incident{}).
		Select("resolved_at, created_at").
		Scan(&mttrData)

	var totalResolutionTime int64
	if len(mttrData) > 0 {
		for _, incident := range mttrData {
			if incident.ResolvedAt != nil {
				totalResolutionTime += incident.ResolvedAt.Sub(incident.CreatedAt).Nanoseconds()
			}
		}
		metrics["mttr_hours"] = float64(totalResolutionTime) / float64(len(mttrData)) / 3.6e12
	}

	// Get trend data (incidents per day, last 30 days)
	var trendData []struct {
		Date  time.Time
		Count int64
	}
	s.db.Where("tenant_id = ? AND created_at > ?", tenantID, time.Now().AddDate(0, 0, -30)).
		Model(&domain.Incident{}).
		Group("DATE(created_at)").
		Select("DATE(created_at) as date, count(*) as count").
		Order("date").
		Scan(&trendData)

	metrics["status_breakdown"] = statusBreakdown
	metrics["severity_breakdown"] = severityBreakdown
	metrics["incident_type_breakdown"] = typeBreakdown
	metrics["trend_30_days"] = trendData

	return metrics
}

// GetIncidentTrendData returns incidents grouped by time period
func (s *IncidentService) GetIncidentTrendData(tenantID string, days int) ([]map[string]interface{}, error) {
	var results []struct {
		Date  string
		Count int64
	}

	query := fmt.Sprintf("DATE_TRUNC('day', created_at)")
	if s.db.Dialector.Name() == "sqlite" {
		query = "DATE(created_at)"
	}

	if err := s.db.Where("tenant_id = ? AND created_at > ?", tenantID, time.Now().AddDate(0, 0, -days)).
		Model(&domain.Incident{}).
		Group(query).
		Select(query + " as date, count(*) as count").
		Order("date").
		Scan(&results).Error; err != nil {
		return nil, fmt.Errorf("failed to get trend data: %w", err)
	}

	var trendData []map[string]interface{}
	for _, result := range results {
		trendData = append(trendData, map[string]interface{}{
			"date":  result.Date,
			"count": result.Count,
		})
	}

	return trendData, nil
}
