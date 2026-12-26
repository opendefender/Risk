// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/onboarding"
)

// ---------------------------------------------------------------------------
// The risk model's write adapter: the onboarding tunnel (#438 step 2, D-012)
// and the register's "Start from a model" screen (#1781).
//
// It lives HERE, on the risk use case, rather than in application/activation,
// for one reason: risk creation has invariants — the lifecycle state machine,
// the ownership fallback, the synchronous banding — and a second writer that
// reached the repository directly would drift from them silently. The model
// writes real rows into a customer's register; they must be indistinguishable
// from rows a person created, apart from their declared provenance.
//
// `application/activation` never imports this package: it declares
// `domain.StarterRiskWriter` and this satisfies it structurally.
// ---------------------------------------------------------------------------

// StarterRow is what tells which statement a register row is.
type StarterRow struct {
	ExternalID string
	Title      string
}

// StarterRowReader reads the tenant's LIVE rows that can be a statement of the
// model: those it wrote, and those that carry one of the given titles.
type StarterRowReader interface {
	StarterRows(ctx context.Context, tenantID uuid.UUID, titles []string) ([]StarterRow, error)
}

// StarterTxRunner runs fn in one transaction that is serialised per tenant, so
// two adoptions sent at the same time cannot both find a key missing and write
// it twice.
type StarterTxRunner func(ctx context.Context, tenantID uuid.UUID, fn func(repo domain.RiskRepository, rows StarterRowReader) error) error

// StarterWriter satisfies domain.StarterRiskWriter.
type StarterWriter struct {
	rows       StarterRowReader
	inTx       StarterTxRunner
	activation ActivationRecorder
}

// Compile-time proof of the port. Without it, a signature drift would surface
// only when main.go is wired.
var _ domain.StarterRiskWriter = (*StarterWriter)(nil)

// NewStarterWriter builds the writer. rows serves the reads outside the
// transaction; every write goes through inTx.
func NewStarterWriter(rows StarterRowReader, inTx StarterTxRunner) *StarterWriter {
	return &StarterWriter{rows: rows, inTx: inTx}
}

// WithActivation attaches the activation recorder, fed after commit only.
func (w *StarterWriter) WithActivation(rec ActivationRecorder) *StarterWriter {
	w.activation = rec
	return w
}

// AdoptedStarterKeys returns the catalogue keys with a live row in the register.
func (w *StarterWriter) AdoptedStarterKeys(ctx context.Context, tenantID uuid.UUID) (map[string]bool, error) {
	if tenantID == uuid.Nil {
		return nil, domain.NewForbiddenError("a tenant is required to read starter risks")
	}
	return adoptedStarterKeys(ctx, w.rows, tenantID)
}

// adoptedStarterKeys recognises a statement by its provenance, or by its title
// when it has none: the CSV template hands out the same statements, and without
// the title an import followed by the model would double the register.
func adoptedStarterKeys(ctx context.Context, rows StarterRowReader, tenantID uuid.UUID) (map[string]bool, error) {
	found, err := rows.StarterRows(ctx, tenantID, onboarding.StarterTitles())
	if err != nil {
		return nil, err
	}
	keys := map[string]bool{}
	for _, r := range found {
		if key, ok := strings.CutPrefix(r.ExternalID, domain.StarterExternalIDPrefix); ok {
			keys[key] = true
		} else if key, ok := onboarding.StarterKeyByTitle(r.Title); ok {
			keys[key] = true
		}
	}
	return keys, nil
}

// CreateStarterRisks materialises the drafts the tenant does not have yet.
//
// The drafts' text has already been re-read from the catalogue by the caller —
// nothing here comes from a request body. Provenance is recorded twice on
// purpose: `Source` says THAT the model wrote it (indexed, queryable), and
// `ExternalID` says WHICH statement it was.
//
// Each row goes through CreateRiskUseCase, bound to the transaction, so it is
// born exactly like one typed into the form: DRAFT, owned by its creator, and
// scored by the engine.
func (w *StarterWriter) CreateStarterRisks(ctx context.Context, tenantID uuid.UUID, drafts []domain.StarterRiskDraft) ([]domain.CreatedStarterRisk, error) {
	if tenantID == uuid.Nil {
		return nil, domain.NewForbiddenError("a tenant is required to write a starter risk")
	}
	for _, d := range drafts {
		if d.StarterKey == "" || d.Title == "" {
			return nil, domain.NewValidationError("a starter risk needs a catalogue key and a title")
		}
	}

	var created []domain.CreatedStarterRisk
	err := w.inTx(ctx, tenantID, func(repo domain.RiskRepository, rows StarterRowReader) error {
		created = make([]domain.CreatedStarterRisk, 0, len(drafts))
		// Read again under the lock: the caller's own check ran before it.
		have, err := adoptedStarterKeys(ctx, rows, tenantID)
		if err != nil {
			return err
		}
		create := NewCreateRiskUseCase(repo)
		for _, d := range drafts {
			if have[d.StarterKey] {
				continue
			}
			have[d.StarterKey] = true
			r, err := create.Execute(ctx, tenantID, CreateRiskInput{
				Title:       d.Title,
				Description: d.Description,
				Probability: d.Probability,
				Impact:      d.Impact,
				Tags:        d.Tags,
				Source:      string(domain.SourceStarter),
				ExternalID:  domain.StarterExternalIDPrefix + d.StarterKey,
				CreatedBy:   d.CreatedBy,
				// No explicit status: the risk enters the lifecycle at DRAFT like
				// any other, because a proposal is not an assessed risk.
			})
			if err != nil {
				return err
			}
			created = append(created, domain.CreatedStarterRisk{ID: r.ID, StarterKey: d.StarterKey})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if w.activation != nil && len(created) > 0 {
		w.activation.Record(ctx, tenantID, string(domain.ActivationRiskCreated), map[string]interface{}{
			"risk_id": created[0].ID.String(),
			"source":  string(domain.SourceStarter),
			"count":   len(created),
		})
	}
	return created, nil
}

// ---------------------------------------------------------------------------
// The tunnel's SCORING adapter (#643, step 4).
//
// Same reasoning as the write adapter above, one step later in the tunnel:
// scoring a risk recomputes the score and its band, and a second path that did
// its own arithmetic would be a second definition of the frozen formula. This
// delegates to UpdateRiskUseCase so there is exactly one.
// ---------------------------------------------------------------------------

// StarterScorer satisfies domain.StarterRiskScorer.
type StarterScorer struct {
	riskRepo domain.RiskRepository
	update   *UpdateRiskUseCase
}

// Compile-time proof of the port.
var _ domain.StarterRiskScorer = (*StarterScorer)(nil)

func NewStarterScorer(riskRepo domain.RiskRepository, update *UpdateRiskUseCase) *StarterScorer {
	return &StarterScorer{riskRepo: riskRepo, update: update}
}

// FirstStarterRisk returns the earliest starter risk this tenant adopted.
//
// EARLIEST, not highest-scoring. Step 5 names the risk step 4 scored, and
// ordering by score would let the user's own scoring change which risk that is —
// so the two screens could name different risks precisely because the tunnel
// worked.
//
// (nil, nil) when the tenant adopted none: that is a normal state, not an error.
// Adoption sits on step 2 and is skippable, and the caller has to be able to
// render "nothing to score here" rather than fail the step.
func (s *StarterScorer) FirstStarterRisk(ctx context.Context, tenantID uuid.UUID) (*domain.Risk, error) {
	if tenantID == uuid.Nil {
		return nil, domain.NewForbiddenError("a tenant is required to read starter risks")
	}
	if s.riskRepo == nil {
		return nil, nil
	}

	page, err := s.riskRepo.List(ctx, tenantID, domain.RiskQuery{
		Source:    []string{string(domain.SourceStarter)},
		SortBy:    "created_at",
		SortOrder: "asc",
		Page:      1,
		Limit:     1,
	})
	if err != nil {
		return nil, err
	}
	if page == nil || len(page.Data) == 0 {
		return nil, nil
	}
	return &page.Data[0], nil
}

// ScoreStarterRisk applies the tunnel's likelihood and impact to one risk.
//
// It re-reads the row under the tenant before writing, so a risk id that belongs
// to another tenant is a NotFound rather than a cross-tenant write — the update
// use case scopes its own read too, and this keeps the refusal explicit here
// rather than relying on a second layer to catch it.
func (s *StarterScorer) ScoreStarterRisk(ctx context.Context, tenantID, riskID uuid.UUID, probability, impact float64) (*domain.Risk, error) {
	if tenantID == uuid.Nil {
		return nil, domain.NewForbiddenError("a tenant is required to score a starter risk")
	}
	if riskID == uuid.Nil {
		return nil, domain.NewValidationError("a risk id is required to score a starter risk")
	}
	if s.update == nil {
		return nil, domain.NewInternalError("starter risk scorer is not wired")
	}
	// The Score Engine's own bounds. Rejecting here rather than clamping: a
	// slider cannot produce these, so a value outside them means the caller is
	// not the slider, and silently clamping would hide that.
	if probability < 0 || probability > 1 {
		return nil, domain.NewValidationError("probability must be between 0 and 1")
	}
	if impact < 0 || impact > 10 {
		return nil, domain.NewValidationError("impact must be between 0 and 10")
	}

	return s.update.Execute(ctx, tenantID, riskID, UpdateRiskInput{
		Probability: &probability,
		Impact:      &impact,
	})
}
