// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package mitigation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
)

// NoticeDeliverer tells one member about an event, in-app and by e-mail
// (application/notification.Dispatcher). Optional: nil means nobody is told.
type NoticeDeliverer interface {
	Deliver(ctx context.Context, n domain.Notice) error
}

// ValidateMitigationPlanUseCase transitions a plan from REVIEW to DONE (reviewer approval)
type ValidateMitigationPlanUseCase struct {
	mitigationRepo repository.MitigationRepository
	notifier       NoticeDeliverer
}

func NewValidateMitigationPlanUseCase(
	mitigationRepo repository.MitigationRepository,
	notifier NoticeDeliverer,
) *ValidateMitigationPlanUseCase {
	return &ValidateMitigationPlanUseCase{
		mitigationRepo: mitigationRepo,
		notifier:       notifier,
	}
}

type ValidateMitigationPlanInput struct {
	TenantID   uuid.UUID
	PlanID     uuid.UUID
	ReviewedBy uuid.UUID
	Locale     string
}

// Execute validates a plan in the name of somebody other than its author
// (#2001). Administrators get no exemption: the point is a second person.
func (uc *ValidateMitigationPlanUseCase) Execute(input ValidateMitigationPlanInput) error {
	if input.TenantID == uuid.Nil || input.PlanID == uuid.Nil || input.ReviewedBy == uuid.Nil {
		return fmt.Errorf("tenant_id, plan_id, and reviewed_by are required")
	}

	mitigation, err := uc.mitigationRepo.GetByID(input.TenantID.String(), input.PlanID)
	if err != nil {
		return err
	}

	steps, err := uc.mitigationRepo.Steps(input.TenantID.String(), []uuid.UUID{mitigation.ID})
	if err != nil {
		return err
	}
	if v := mitigation.ValidationFor(input.ReviewedBy, steps[mitigation.ID]); !v.CanValidate {
		return v.Blocker.Err(input.Locale)
	}

	now, from := time.Now(), mitigation.Status
	if mitigation.SubmittedAt == nil {
		// Finished before the rule: this validation is its first submission.
		mitigation.SubmittedAt = &now
	}
	mitigation.Status = domain.MitigationDone
	mitigation.ApprovedBy = &input.ReviewedBy
	mitigation.ApprovedAt = &now
	mitigation.UpdatedAt = now

	if err := uc.mitigationRepo.Update(input.TenantID.String(), mitigation, from); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return domain.NewMitigationChangedError(input.Locale)
		}
		return err
	}
	if _, err := uc.mitigationRepo.RecalculateProgress(input.TenantID.String(), mitigation.ID, input.ReviewedBy); err != nil {
		return fmt.Errorf("failed to recalculate progress: %w", err)
	}
	uc.notifyValidated(input.TenantID, mitigation, input.ReviewedBy)
	return nil
}

// notifyValidated tells whoever did the work that the reviewer approved it
// (#757). Best-effort: the plan is already DONE. The reviewer is not told
// about their own approval.
func (uc *ValidateMitigationPlanUseCase) notifyValidated(tenantID uuid.UUID, m *domain.Mitigation, reviewer uuid.UUID) {
	if uc.notifier == nil || m == nil {
		return
	}
	var recipient uuid.UUID
	switch {
	case m.AssigneeID != nil && *m.AssigneeID != uuid.Nil:
		recipient = *m.AssigneeID
	case m.OwnerID != nil && *m.OwnerID != uuid.Nil:
		recipient = *m.OwnerID
	default:
		recipient = m.CreatedBy
	}
	if recipient == uuid.Nil || recipient == reviewer {
		return
	}
	id, title := m.ID, m.Title
	_ = uc.notifier.Deliver(context.Background(), domain.Notice{
		TenantID:      tenantID,
		UserID:        recipient,
		Type:          domain.NotificationTypeMitigationValidated,
		ResourceID:    &id,
		ResourceType:  "mitigation",
		ResourceTitle: title,
		Compose: func(locale string) domain.NoticeMessage {
			if locale == "en" {
				return domain.NoticeMessage{
					Subject: fmt.Sprintf("Mitigation validated: %s", title),
					Lines:   []string{fmt.Sprintf("“%s” was validated. The plan is now done.", title)},
				}
			}
			return domain.NoticeMessage{
				Subject: fmt.Sprintf("Plan de traitement validé : %s", title),
				Lines:   []string{fmt.Sprintf("Le validateur a approuvé « %s ». Le plan est désormais terminé.", title)},
			}
		},
	})
}

// NotifySubmitted tells the named validator that a plan waits for them, when it
// was submitted since before. Best-effort: the submission is already saved.
func NotifySubmitted(repo repository.MitigationRepository, notifier NoticeDeliverer, tenantID, planID uuid.UUID, before *time.Time, actor uuid.UUID) {
	if notifier == nil {
		return
	}
	m, err := repo.GetByID(tenantID.String(), planID)
	if err != nil || m.Status != domain.MitigationReview || m.SubmittedAt == nil ||
		(before != nil && m.SubmittedAt.Equal(*before)) {
		return
	}
	if m.ReviewerID == nil || *m.ReviewerID == uuid.Nil || *m.ReviewerID == actor ||
		m.IsAuthor(*m.ReviewerID, domain.MitigationSteps{}) {
		return
	}
	id, title := m.ID, m.Title
	_ = notifier.Deliver(context.Background(), domain.Notice{
		TenantID:      tenantID,
		UserID:        *m.ReviewerID,
		Type:          domain.NotificationTypeMitigationReviewRequested,
		ResourceID:    &id,
		ResourceType:  "mitigation",
		ResourceTitle: title,
		Compose: func(locale string) domain.NoticeMessage {
			if locale == "en" {
				return domain.NoticeMessage{
					Subject: fmt.Sprintf("Mitigation to validate: %s", title),
					Lines:   []string{fmt.Sprintf("“%s” is finished and waits for your validation.", title)},
				}
			}
			return domain.NoticeMessage{
				Subject: fmt.Sprintf("Plan de traitement à valider : %s", title),
				Lines:   []string{fmt.Sprintf("« %s » est terminé et attend votre validation.", title)},
			}
		},
	})
}
