// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
)

// Lowering the severity of an incident (#1964). It used to be a plain edit, so
// one request could make a critical incident medium and close it with no
// post-mortem. It is now a request with a reason, decided by somebody else, and
// the post-mortem obligation follows the highest severity reached whatever the
// decision.

// Machine codes of the refusals, so the interface can explain them in its own
// language.
const (
	ReasonDowngradeNeedsApproval = "incident_downgrade_needs_approval"
	ReasonDowngradeSelfApproval  = "incident_downgrade_self_approval"
	ReasonDowngradePending       = "incident_downgrade_pending"
	ReasonPostMortemRequired     = "incident_post_mortem_required"
	ReasonIncidentChanged        = "incident_changed"
)

const maxDowngradeText = 2000

func downgradeNeedsApprovalError(inc *domain.Incident, to string) error {
	msg := fmt.Sprintf("the severity cannot be lowered from %s to %s by an edit: request the downgrade with a reason, and a second person approves it",
		inc.Severity, to)
	if domain.RequiresPostMortem(inc.HighestSeverity()) {
		msg += ". This incident is or has been CRITICAL, so it needs a published post-mortem before it closes, whatever its severity becomes"
	}
	return domain.WithReason(domain.NewValidationErrorWithFields(msg,
		[]domain.FieldError{{Field: "severity", Message: "a lower severity needs a reason and a second person"}}),
		ReasonDowngradeNeedsApproval)
}

func incidentChangedError() error {
	return domain.WithReason(&domain.AppError{
		Err: domain.ErrConflict, Code: http.StatusConflict, Message: "the incident changed in the meantime: reload it and try again",
	}, ReasonIncidentChanged)
}

func clearDowngrade(updates map[string]any) {
	updates["downgrade_to"] = ""
	updates["downgrade_reason"] = ""
	updates["downgrade_requested_by"] = ""
	updates["downgrade_requested_at"] = nil
}

// incidentForDowngrade checks the caller and loads the incident of its tenant.
func (s *IncidentService) incidentForDowngrade(tenantID string, incidentID uint, actor uuid.UUID) (*domain.Incident, error) {
	if tid, err := uuid.Parse(tenantID); err != nil || tid == uuid.Nil {
		return nil, domain.NewUnauthorizedError("no tenant")
	}
	if actor == uuid.Nil {
		return nil, domain.NewUnauthorizedError("no user")
	}
	inc, err := s.GetIncident(tenantID, incidentID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.NewNotFoundError("incident", fmt.Sprint(incidentID))
	}
	return inc, err
}

// RequestDowngrade records that actor wants a lower severity, and why. Nothing
// changes until somebody else approves.
func (s *IncidentService) RequestDowngrade(tenantID string, incidentID uint, req domain.IncidentDowngradeRequest, actor uuid.UUID) (*domain.Incident, error) {
	inc, err := s.incidentForDowngrade(tenantID, incidentID, actor)
	if err != nil {
		return nil, err
	}
	switch req.Severity {
	case "high", "medium", "low":
	default:
		return nil, domain.NewValidationError("severity must be one of high, medium, low")
	}
	if domain.IncidentSeverityRank(req.Severity) >= domain.IncidentSeverityRank(inc.Severity) {
		return nil, domain.NewValidationError("severity must be lower than the current one (" + inc.Severity + ")")
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return nil, domain.NewValidationErrorWithFields("a downgrade needs a reason",
			[]domain.FieldError{{Field: "reason", Message: "say why the severity should be lower"}})
	}
	if utf8.RuneCountInString(reason) > maxDowngradeText {
		return nil, domain.NewValidationError(fmt.Sprintf("reason can hold at most %d characters", maxDowngradeText))
	}
	pending := domain.WithReason(&domain.AppError{
		Err: domain.ErrConflict, Code: http.StatusConflict, Message: "a downgrade of this incident is already waiting for a decision",
	}, ReasonDowngradePending)
	if inc.DowngradeTo != "" {
		return nil, pending
	}

	now := time.Now()
	err = s.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&domain.Incident{}).
			Where("tenant_id = ? AND id = ? AND severity = ? AND COALESCE(downgrade_to, '') = ''", tenantID, incidentID, inc.Severity).
			Updates(map[string]any{
				"downgrade_to": req.Severity, "downgrade_reason": reason,
				"downgrade_requested_by": actor.String(), "downgrade_requested_at": now, "updated_at": now,
			})
		if res.Error != nil {
			return fmt.Errorf("failed to record the downgrade request: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return incidentChangedError()
		}
		return addTimelineEntry(tx, incidentID, "severity_downgrade",
			fmt.Sprintf("Severity downgrade requested from %s to %s: %s", inc.Severity, req.Severity, reason),
			map[string]string{"decision": "requested", "from": inc.Severity, "to": req.Severity, "reason": reason, "requested_by": actor.String()},
			actor.String())
	})
	if err != nil {
		return nil, err
	}
	fresh, err := s.GetIncident(tenantID, incidentID)
	if err != nil {
		return nil, err
	}
	if s.notifier != nil {
		s.notifier.NotifyDowngradeRequested(context.Background(), fresh)
	}
	return fresh, nil
}

// DecideDowngrade answers the pending request. Whoever made it may withdraw it
// and never approve it, administrator or not.
func (s *IncidentService) DecideDowngrade(tenantID string, incidentID uint, in domain.IncidentDowngradeDecision, actor uuid.UUID) (*domain.Incident, error) {
	inc, err := s.incidentForDowngrade(tenantID, incidentID, actor)
	if err != nil {
		return nil, err
	}
	if in.Decision != "approve" && in.Decision != "reject" {
		return nil, domain.NewValidationError("decision must be 'approve' or 'reject'")
	}
	if inc.DowngradeTo == "" {
		return nil, domain.NewValidationError("no downgrade of this incident is waiting for a decision")
	}
	if in.Severity != inc.DowngradeTo {
		return nil, incidentChangedError()
	}
	comment := strings.TrimSpace(in.Comment)
	if utf8.RuneCountInString(comment) > maxDowngradeText {
		return nil, domain.NewValidationError(fmt.Sprintf("comment can hold at most %d characters", maxDowngradeText))
	}
	own := strings.EqualFold(inc.DowngradeRequestedBy, actor.String())
	approve := in.Decision == "approve"
	if approve && own {
		refusal := domain.NewForbiddenError("the requester cannot approve their own downgrade")
		refusal.Message = "you requested this downgrade, so somebody else has to approve it"
		return nil, domain.WithReason(refusal, ReasonDowngradeSelfApproval)
	}
	if !approve && !own && comment == "" {
		return nil, domain.NewValidationErrorWithFields("a refusal needs a comment",
			[]domain.FieldError{{Field: "comment", Message: "say why the severity should stay"}})
	}

	verb := "refused"
	switch {
	case approve:
		verb = "approved"
	case own:
		verb = "withdrawn"
	}
	message := fmt.Sprintf("Severity downgrade %s from %s to %s", verb, inc.Severity, inc.DowngradeTo)
	if comment != "" {
		message += ": " + comment
	}

	updates := map[string]any{"updated_at": time.Now()}
	clearDowngrade(updates)
	if approve {
		updates["severity"] = inc.DowngradeTo
		updates["peak_severity"] = inc.HighestSeverity()
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// Only the request that was read is decided: a concurrent decision,
		// replacement or severity change leaves nothing to match.
		res := tx.Model(&domain.Incident{}).
			Where("tenant_id = ? AND id = ? AND severity = ? AND downgrade_to = ? AND downgrade_requested_by = ? AND downgrade_reason = ? AND COALESCE(peak_severity, '') = ?",
				tenantID, incidentID, inc.Severity, inc.DowngradeTo, inc.DowngradeRequestedBy, inc.DowngradeReason, inc.PeakSeverity).
			Updates(updates)
		if res.Error != nil {
			return fmt.Errorf("failed to decide the downgrade: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return incidentChangedError()
		}
		if err := addTimelineEntry(tx, incidentID, "severity_downgrade", message, map[string]string{
			"decision": verb, "from": inc.Severity, "to": inc.DowngradeTo, "reason": inc.DowngradeReason,
			"requested_by": inc.DowngradeRequestedBy, "decided_by": actor.String(), "comment": comment,
		}, actor.String()); err != nil {
			return err
		}
		if !approve {
			return nil
		}
		return addTimelineEntry(tx, incidentID, "severity_change",
			fmt.Sprintf("Severity changed from %s to %s", inc.Severity, inc.DowngradeTo),
			map[string]string{"data": inc.DowngradeTo}, actor.String())
	})
	if err != nil {
		return nil, err
	}
	if approve {
		s.notifySeverityChanged(tenantID, incidentID, inc.Severity, inc.DowngradeTo)
	}
	return s.GetIncident(tenantID, incidentID)
}

// notifySeverityChanged re-reads the incident so the alert carries the new values.
func (s *IncidentService) notifySeverityChanged(tenantID string, incidentID uint, from, to string) {
	if s.notifier == nil {
		return
	}
	if fresh, err := s.GetIncident(tenantID, incidentID); err == nil {
		s.notifier.NotifySeverityChanged(context.Background(), fresh, from, to)
	}
}
