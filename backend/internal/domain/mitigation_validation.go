// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// A mitigation is finished once somebody other than its author validated it
// (#2001, owner decision 2027-01-01). Without that, one person could finish a
// token mitigation, mark the risk treated and close it alone.

// NotificationTypeMitigationReviewRequested tells the named validator that a
// mitigation waits for them.
const NotificationTypeMitigationReviewRequested NotificationType = "mitigation_review_requested"

// MitigationSteps is what the rule needs to know of a plan's checklist.
type MitigationSteps struct {
	Open        int
	CompletedBy []uuid.UUID
}

// ValidationBlocker says why a mitigation cannot be validated by somebody.
type ValidationBlocker string

const (
	ValidationNotSubmitted ValidationBlocker = "not_submitted"
	ValidationAlreadyDone  ValidationBlocker = "already_validated"
	ValidationStepsOpen    ValidationBlocker = "steps_open"
	ValidationIsAuthor     ValidationBlocker = "is_author"
)

// MitigationValidation is the validation of a plan as one caller sees it.
type MitigationValidation struct {
	Validated   bool              `json:"validated"`
	CanValidate bool              `json:"can_validate"`
	Blocker     ValidationBlocker `json:"blocker,omitempty"`
}

// Validated reports that somebody other than the author agreed the work is
// done. A plan marked DONE before the rule has no submission date: it does not
// count, even when it names an approver, who may have been its author.
func (m *Mitigation) Validated() bool {
	if m == nil || m.Status != MitigationDone || m.SubmittedAt == nil || m.ApprovedBy == nil || *m.ApprovedBy == uuid.Nil {
		return false
	}
	return *m.ApprovedBy != m.CreatedBy && !isUser(m.SubmittedBy, *m.ApprovedBy)
}

func isUser(p *uuid.UUID, id uuid.UUID) bool { return p != nil && *p == id }

// IsAuthor reports that a user created the plan, answers for it, carried it
// out, or submitted it, now or at any time before.
func (m *Mitigation) IsAuthor(user uuid.UUID, steps MitigationSteps) bool {
	if m.CreatedBy == user || isUser(m.SubmittedBy, user) || isUser(m.OwnerID, user) || isUser(m.AssigneeID, user) {
		return true
	}
	for _, id := range m.Contributors {
		if id == user {
			return true
		}
	}
	for _, id := range m.AssignedTo {
		if id == user {
			return true
		}
	}
	for _, id := range steps.CompletedBy {
		if id == user {
			return true
		}
	}
	return false
}

// ValidationFor says whether a user may validate the plan now.
func (m *Mitigation) ValidationFor(user uuid.UUID, steps MitigationSteps) MitigationValidation {
	switch {
	case m.Validated():
		return MitigationValidation{Validated: true, Blocker: ValidationAlreadyDone}
	case m.Status != MitigationReview && m.Status != MitigationDone:
		return MitigationValidation{Blocker: ValidationNotSubmitted}
	case steps.Open > 0:
		return MitigationValidation{Blocker: ValidationStepsOpen}
	case user == uuid.Nil || m.IsAuthor(user, steps):
		return MitigationValidation{Blocker: ValidationIsAuthor}
	}
	return MitigationValidation{CanValidate: true}
}

// Submit puts the plan up for validation in the name of one person. by is
// uuid.Nil when a scanner finished the checklist.
func (m *Mitigation) Submit(by uuid.UUID, at time.Time) {
	m.Status = MitigationReview
	m.SubmittedAt = &at
	m.SubmittedBy = nil
	if by != uuid.Nil {
		m.SubmittedBy = &by
	}
	m.ApprovedBy, m.ApprovedAt = nil, nil
}

// ClearSubmission forgets a submission and its validation: the work resumed.
func (m *Mitigation) ClearSubmission() {
	m.SubmittedBy, m.SubmittedAt, m.ApprovedBy, m.ApprovedAt = nil, nil, nil, nil
}

func mitigationText(locale, fr, en string) string {
	if strings.HasPrefix(strings.ToLower(locale), "en") {
		return en
	}
	return fr
}

// NewMitigationNeedsValidationError refuses a direct write of DONE.
func NewMitigationNeedsValidationError(locale string) *AppError {
	return &AppError{Err: ErrValidation, Code: http.StatusBadRequest, Reason: "mitigation_needs_validation",
		Message: mitigationText(locale,
			"Un plan de traitement est terminé quand une autre personne l'a validé. Soumettez-le à validation.",
			"A mitigation is finished once somebody else has validated it. Submit it for validation.")}
}

// NewMitigationValidatedError refuses a change to what was validated.
func NewMitigationValidatedError(locale string) *AppError {
	return &AppError{Err: ErrConflict, Code: http.StatusConflict, Reason: "mitigation_validated",
		Message: mitigationText(locale,
			"Ce plan de traitement est validé. Rouvrez-le avant de modifier son contenu ou ses étapes.",
			"This mitigation is validated. Reopen it before changing its content or its steps.")}
}

// NewMitigationChangedError reports that the plan moved while it was written.
func NewMitigationChangedError(locale string) *AppError {
	return &AppError{Err: ErrConflict, Code: http.StatusConflict, Reason: "mitigation_changed",
		Message: mitigationText(locale,
			"Ce plan de traitement a changé entre-temps. Rechargez-le et recommencez.",
			"This mitigation changed in the meantime. Reload it and try again.")}
}

// Err words a refused validation, or returns nil.
func (b ValidationBlocker) Err(locale string) error {
	e := &AppError{Err: ErrValidation, Code: http.StatusBadRequest, Reason: "mitigation_" + string(b)}
	switch b {
	case ValidationNotSubmitted:
		e.Message = mitigationText(locale,
			"Ce plan de traitement n'est pas soumis à validation.",
			"This mitigation has not been submitted for validation.")
	case ValidationStepsOpen:
		e.Message = mitigationText(locale,
			"Des étapes de ce plan de traitement restent à terminer.",
			"Some steps of this mitigation are still open.")
	case ValidationAlreadyDone:
		e.Err, e.Code = ErrConflict, http.StatusConflict
		e.Message = mitigationText(locale,
			"Ce plan de traitement est déjà validé.",
			"This mitigation is already validated.")
	case ValidationIsAuthor:
		e.Err, e.Code = ErrForbidden, http.StatusForbidden
		e.Message = mitigationText(locale,
			"Vous avez créé, réalisé ou soumis ce plan de traitement, ou vous en avez été responsable. Une autre personne doit le valider.",
			"You created, carried out or submitted this mitigation, or you have been in charge of it. Somebody else has to validate it.")
	default:
		return nil
	}
	return e
}
