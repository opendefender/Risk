// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/application/bulk"
	"github.com/opendefender/openrisk/internal/domain"
)

// ClosureStore reads the closure requests of a risk. Tenant-scoped.
type ClosureStore interface {
	// Latest returns the pending request, else the last one settled, else nil.
	Latest(ctx context.Context, tenantID, riskID uuid.UUID) (*domain.RiskClosureRequest, error)
}

// MemberDirectory lists every member of a tenant with their user and profile.
// A partial list would let the rule miss the owner or a CISO.
type MemberDirectory interface {
	AllMembers(ctx context.Context, tenantID uuid.UUID) ([]domain.OrganizationMember, error)
}

// WithClosures attaches what the closure of an untreated risk needs. Without
// it, such a closure cannot be requested.
func (uc *TransitionRiskStateUseCase) WithClosures(s ClosureStore, m MemberDirectory) *TransitionRiskStateUseCase {
	uc.closures, uc.members = s, m
	return uc
}

func isEN(locale string) bool { return strings.HasPrefix(strings.ToLower(locale), "en") }

func pick(en bool, frText, enText string) string {
	if en {
		return enText
	}
	return frText
}

func (m MitigationSnapshot) ref() string {
	if m.Ref != "" {
		return m.Ref
	}
	return m.Title
}

func (m MitigationSnapshot) progress() int {
	return domain.ComputeMitigationProgress(m.Status, m.TotalSubActions, m.CompletedSubActions)
}

// settled reports that the plan no longer stands in the way: finished, or
// cancelled with a reason.
func (m MitigationSnapshot) settled() bool {
	if !m.Active {
		return strings.TrimSpace(m.CancelReason) != ""
	}
	return m.finished()
}

// finished reports that the work is over and that somebody other than its
// author validated it (#2001).
func (m MitigationSnapshot) finished() bool {
	return m.Active && m.progress() == 100 && m.Validated
}

// awaitsValidation reports that only the validation is missing.
func (m MitigationSnapshot) awaitsValidation() bool {
	return m.Active && !m.Validated && m.RemainingSubActions() == 0 &&
		(m.Status == domain.MitigationReview || m.Status == domain.MitigationDone || m.progress() == 100)
}

// unsettledReason names the first plan in the way, or "".
func unsettledReason(plans []MitigationSnapshot, en bool) string {
	for _, p := range plans {
		if p.settled() {
			continue
		}
		if !p.Active {
			return fmt.Sprintf(pick(en,
				"Le plan de traitement %s a été annulé sans motif. Indiquez-le, ou reprenez-le.",
				"Mitigation %s was cancelled without a reason. Give one, or resume it."), p.ref())
		}
		if remaining := p.RemainingSubActions(); remaining > 0 {
			return fmt.Sprintf(pick(en,
				"%d sous-action(s) restante(s) sur le plan de traitement %s",
				"%d sub-action(s) remaining on mitigation %s"), remaining, p.ref())
		}
		if p.awaitsValidation() {
			return fmt.Sprintf(pick(en,
				"Le plan de traitement %s attend d'être validé par une autre personne que son auteur.",
				"Mitigation %s waits to be validated by somebody other than its author."), p.ref())
		}
		return fmt.Sprintf(pick(en,
			"Le plan de traitement %s n'est pas terminé (%d %%).",
			"Mitigation %s is not finished (%d%%)."), p.ref(), p.progress())
	}
	return ""
}

// treated reports that a risk may close without anybody's agreement: its
// treatment is over, or its residual risk was accepted, and no mitigation is
// left open.
func treated(state domain.RiskState, plans []MitigationSnapshot) bool {
	if state != domain.StateMitigated && state != domain.StateResidualAccepted {
		return false
	}
	if state == domain.StateMitigated && !anyFinished(plans) {
		return false
	}
	return unsettledReason(plans, false) == ""
}

// anyFinished reports that a mitigation was carried out. Cancelling them all
// treats nothing.
func anyFinished(plans []MitigationSnapshot) bool {
	for _, p := range plans {
		if p.finished() {
			return true
		}
	}
	return false
}

func (uc *TransitionRiskStateUseCase) isTreated(ctx context.Context, tenantID uuid.UUID, r *domain.Risk) (bool, error) {
	if uc.mitigations == nil {
		return false, nil
	}
	plans, err := uc.mitigations.SnapshotForRisk(ctx, tenantID, r.ID)
	if err != nil {
		return false, err
	}
	return treated(r.State(), plans), nil
}

func closureNeededMessage(en bool) string {
	return pick(en,
		"Ce risque n'est pas traité. Sa clôture demande un motif et l'accord du responsable du risque et du RSSI, depuis la section « Cycle de vie » de l'onglet « Traitement ».",
		"This risk is not treated. Closing it takes a reason and the agreement of the risk owner and the CISO, from the Lifecycle section of the Treatment tab.")
}

func errReopenFirst(locale string) error {
	return domain.NewValidationError(pick(isEN(locale),
		"Ce risque est clos. Rouvrez-le avant de changer son statut.",
		"This risk is closed. Reopen it before changing its status."))
}

// CheckStatusWrite applies the guards of "mitigated" and "closed" to the paths
// that write a status without a transition: PATCH /risks/:id and the bulk
// routes (#1965). Any other target passes: what it should do is #1013.
func (uc *TransitionRiskStateUseCase) CheckStatusWrite(ctx context.Context, tenantID uuid.UUID, r *domain.Risk, target domain.RiskState, locale string) error {
	if target != domain.StateMitigated && target != domain.StateClosed {
		return nil
	}
	if r.State() == target {
		return nil
	}
	if r.State().IsTerminal() {
		return errReopenFirst(locale)
	}
	if r.State() == domain.StateDraft {
		return domain.NewValidationError(pick(isEN(locale),
			"Ce risque est un brouillon. Versez-le au registre avant de changer son statut.",
			"This risk is a draft. Add it to the register before changing its status."))
	}
	_, reason, err := uc.evaluate(ctx, tenantID, r, target, locale)
	if err != nil {
		return err
	}
	if reason != "" {
		return domain.NewValidationError(reason)
	}
	return nil
}

// CheckResolved is the condition an automation rule meets before it marks a
// risk mitigated: no mitigation left open. A confirmed remediation needs no
// mitigation plan, so a risk without any passes.
func (uc *TransitionRiskStateUseCase) CheckResolved(ctx context.Context, tenantID, riskID uuid.UUID) error {
	if uc.mitigations == nil {
		return errNoStatusGate
	}
	plans, err := uc.mitigations.SnapshotForRisk(ctx, tenantID, riskID)
	if err != nil {
		return err
	}
	if reason := unsettledReason(plans, true); reason != "" {
		return domain.NewValidationError(reason)
	}
	if len(plans) > 0 && !anyFinished(plans) {
		return domain.NewValidationError("Every mitigation of this risk was cancelled: none was carried out.")
	}
	return nil
}

// CheckBulkStatus is CheckStatusWrite over a selection. The refusal names the
// first risk in the way. An id that does not resolve is left to the store,
// which refuses the whole batch. A working status has no condition of its own,
// but a closed risk is reopened first, whatever the status.
func (uc *TransitionRiskStateUseCase) CheckBulkStatus(ctx context.Context, tenantID uuid.UUID, ids []uuid.UUID, status domain.RiskStatus, locale string) error {
	target := domain.RiskStateFromLegacy(status, "")
	for _, id := range ids {
		r, err := uc.riskRepo.GetByID(ctx, id, tenantID)
		if domain.HTTPStatusFromError(err) == http.StatusNotFound && err != nil {
			continue
		}
		if err != nil {
			return err
		}
		if r == nil {
			continue
		}
		if r.State().IsTerminal() && target != r.State() {
			err = errReopenFirst(locale)
		} else {
			err = uc.CheckStatusWrite(ctx, tenantID, r, target, locale)
		}
		if err != nil {
			if domain.HTTPStatusFromError(err) == http.StatusBadRequest {
				return domain.NewValidationError(fmt.Sprintf("%s : %s", riskLabel(r), domain.MessageFromError(err)))
			}
			return err
		}
	}
	return nil
}

// StatusGate is CheckStatusWrite and CheckBulkStatus as the write paths see
// them. A path without one refuses "mitigated" and "closed".
type StatusGate interface {
	CheckStatusWrite(ctx context.Context, tenantID uuid.UUID, r *domain.Risk, target domain.RiskState, locale string) error
	CheckBulkStatus(ctx context.Context, tenantID uuid.UUID, ids []uuid.UUID, status domain.RiskStatus, locale string) error
}

var errNoStatusGate = domain.NewValidationError("this status cannot be verified here: use the lifecycle transition")

// conditions lists what a step requires, met or not.
func (uc *TransitionRiskStateUseCase) conditions(ctx context.Context, tenantID uuid.UUID, r *domain.Risk, target domain.RiskState, allowed bool, locale string) ([]domain.TransitionCondition, error) {
	en := isEN(locale)
	switch target {
	case domain.StateInTreatment:
		return []domain.TransitionCondition{{
			Label: pick(en, "Au moins un plan de traitement actif", "At least one active mitigation"), Met: allowed,
		}}, nil
	case domain.StateResidualAccepted:
		return []domain.TransitionCondition{{
			Label: pick(en, "Acceptation approuvée par la Gouvernance", "Acceptance approved by Governance"), Met: allowed,
		}}, nil
	case domain.StateMitigated, domain.StateClosed:
	default:
		return nil, nil
	}
	if uc.mitigations == nil {
		return nil, nil
	}
	plans, err := uc.mitigations.SnapshotForRisk(ctx, tenantID, r.ID)
	if err != nil {
		return nil, err
	}
	var out []domain.TransitionCondition
	if target == domain.StateClosed {
		s := r.State()
		out = append(out, domain.TransitionCondition{
			Label: pick(en, "Risque traité, ou risque résiduel accepté", "Risk treated, or residual risk accepted"),
			Met:   s == domain.StateMitigated || s == domain.StateResidualAccepted,
		})
	}
	// Closing a mitigated risk asks for it again: the mitigations may have been
	// cancelled since.
	if (target == domain.StateMitigated || r.State() == domain.StateMitigated) && countActive(plans) == 0 {
		out = append(out, domain.TransitionCondition{
			Label: pick(en, "Au moins un plan de traitement mené à terme", "At least one mitigation carried through"),
		})
	}
	for _, p := range plans {
		name := p.Title
		if name == "" {
			name = p.Ref
		}
		c := domain.TransitionCondition{Met: p.settled()}
		if p.Active && p.awaitsValidation() {
			c.Label = fmt.Sprintf(pick(en, "Plan de traitement « %s » validé par une autre personne que son auteur", "Mitigation “%s” validated by somebody other than its author"), name)
		} else if p.Active {
			c.Label = fmt.Sprintf(pick(en, "Plan de traitement « %s » terminé (%d %%)", "Mitigation “%s” finished (%d%%)"), name, p.progress())
		} else {
			c.Label = fmt.Sprintf(pick(en, "Plan de traitement « %s » annulé avec un motif", "Mitigation “%s” cancelled with a reason"), name)
		}
		out = append(out, c)
	}
	return out, nil
}

// BulkStatusValidator puts the gate on the governed bulk routes, preview
// included, so the preview refuses what the apply would.
func BulkStatusValidator(g StatusGate) bulk.SelectionValidator {
	return func(ctx context.Context, caller bulk.Caller, ids []uuid.UUID, change domain.BulkChange) error {
		if change.Action != domain.BulkActionChangeStatus {
			return nil
		}
		return g.CheckBulkStatus(ctx, caller.TenantID, ids, domain.RiskStatus(change.Status), caller.Locale)
	}
}
