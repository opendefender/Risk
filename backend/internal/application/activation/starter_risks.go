// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package activation

import (
	"context"
	"log"
	"strings"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
	ent "github.com/opendefender/openrisk/pkg/entitlements"
	"github.com/opendefender/openrisk/pkg/onboarding"
)

// ---------------------------------------------------------------------------
// The risk model (#438 step 2, #1781): the pre-written statements for a sector
// and a country, from which the user keeps as many as they want. Two screens
// use it, the onboarding tunnel and the register's "Start from a model", and
// each kept statement becomes a REAL ROW in their register.
//
// This is the most dangerous write in the whole issue and the code is shaped
// around that. These rows land in a customer's risk register, so:
//
//   • NOTHING the client sends becomes content. The request carries catalogue
//     KEYS; the statement is re-read from `pkg/onboarding` server-side. A client
//     that could post a title and a description would be an unvalidated write
//     into a GRC register — content the customer did not author, attributed to
//     them, which is a credibility loss no support ticket recovers.
//   • Provenance is recorded twice: `Source = "starter"` (indexed, so the rows
//     are queryable as a set) and `ExternalID = "starter:<key>"` (so a human
//     reading one row can trace it to the catalogue entry).
//   • Adoption is IDEMPOTENT PER KEY. Both screens are meant to be reopened, so
//     a statement already in the register is skipped, never written twice.
// ---------------------------------------------------------------------------

// StarterRisksUseCase serves and adopts the starter catalogue.
type StarterRisksUseCase struct {
	repo   domain.OnboardingRepository
	writer domain.StarterRiskWriter
	quota  RiskQuota
}

// RiskQuota reads a tenant's risk cap and usage (the entitlements service).
// Optional (nil-safe): without it, adoption is uncapped.
type RiskQuota interface {
	Capacity(ctx context.Context, tenant uuid.UUID, key ent.LimitKey) (allowed bool, limit, used int, plan ent.Plan, err error)
}

// WithQuota holds an adoption to the plan's risk cap (D-078, #783): the route
// writes several rows at once, so the gate's "one more" check cannot cover it.
func (uc *StarterRisksUseCase) WithQuota(q RiskQuota) *StarterRisksUseCase { uc.quota = q; return uc }

// NewStarterRisksUseCase builds the use case. Both dependencies are required:
// unlike the rest of this package there is no useful degraded mode — a screen
// that offers statements it cannot write is worse than no screen.
func NewStarterRisksUseCase(repo domain.OnboardingRepository, writer domain.StarterRiskWriter) *StarterRisksUseCase {
	return &StarterRisksUseCase{repo: repo, writer: writer}
}

// OfferedStarterRisk is one statement and whether the register already has it.
type OfferedStarterRisk struct {
	onboarding.StarterRisk
	AlreadyAdded bool `json:"already_added"`
}

// StarterRiskOffer is the payload of GET /onboarding/starter-risks.
type StarterRiskOffer struct {
	Risks []OfferedStarterRisk `json:"risks"`
	// Industry and Country say which answers produced this set, so the screen can
	// explain itself instead of presenting statements from nowhere.
	Industry string `json:"industry,omitempty"`
	Country  string `json:"country,omitempty"`
}

// StarterRiskFilter overrides the stored sector and country. A nil field keeps
// the stored answer; an empty string means "none", which a user may choose.
type StarterRiskFilter struct {
	Industry *string
	Country  *string
}

// List returns every statement for a sector and a country: the caller's stored
// onboarding answers, unless the filter says otherwise.
//
// Typed errors: ErrForbidden without a tenant or a user. There is deliberately
// no ErrNotFound: an unknown sector falls back to "other", so the list is never
// empty.
func (uc *StarterRisksUseCase) List(ctx context.Context, tenantID, userID uuid.UUID, filter StarterRiskFilter) (*StarterRiskOffer, error) {
	if tenantID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.NewForbiddenError("a tenant and a user are required to read starter risks")
	}

	industry, country := uc.answers(ctx, tenantID, userID)
	if filter.Industry != nil {
		industry = *filter.Industry
	}
	if filter.Country != nil {
		country = *filter.Country
	}

	var adopted map[string]bool
	if uc.writer != nil {
		// A read failure here must not hide the statements: the worst case is a
		// statement offered again, which the write then skips.
		if keys, err := uc.writer.AdoptedStarterKeys(ctx, tenantID); err == nil {
			adopted = keys
		} else {
			log.Printf("starter risks: could not read what the register already has, tenant=%s: %v", tenantID, err)
		}
	}

	statements := onboarding.StarterRisksFor(industry, country)
	offer := &StarterRiskOffer{
		Risks:    make([]OfferedStarterRisk, 0, len(statements)),
		Industry: industry,
		Country:  country,
	}
	for _, s := range statements {
		offer.Risks = append(offer.Risks, OfferedStarterRisk{StarterRisk: s, AlreadyAdded: adopted[s.Key]})
	}
	return offer, nil
}

// AdoptResult is the payload of POST /onboarding/starter-risks.
type AdoptResult struct {
	Created []uuid.UUID `json:"created"`
	Keys    []string    `json:"keys"`
	// Skipped are the requested keys the register already had.
	Skipped []string `json:"skipped"`
}

// Adopt writes the chosen statements as real risks, all of them or none.
//
// Typed errors, each meaning something different to the client:
//
//   - ErrForbidden — no tenant or no user on the session.
//   - ErrValidation — no key, a repeated key, or a key that is not in the
//     catalogue. An unknown key is REFUSED rather than skipped: silently
//     writing two rows when three were asked for would leave the user counting.
//   - LimitReachedError — the new rows would pass the plan's risk cap.
//
// A key already in the register is not an error: it is reported in Skipped.
func (uc *StarterRisksUseCase) Adopt(ctx context.Context, tenantID, userID uuid.UUID, keys []string, lang string) (*AdoptResult, error) {
	if tenantID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.NewForbiddenError("a tenant and a user are required to adopt starter risks")
	}
	if uc.writer == nil {
		return nil, domain.NewInternalError("starter risk writer is not wired")
	}
	if len(keys) == 0 {
		return nil, domain.NewValidationError("at least one starter risk must be selected")
	}

	writeLang := normaliseLang(lang)

	// Resolve EVERY key before anything is written, so a bad request is refused
	// with the key that is wrong. Uniqueness bounds the loop to the catalogue.
	drafts := make([]domain.StarterRiskDraft, 0, len(keys))
	seen := map[string]bool{}
	for _, key := range keys {
		if seen[key] {
			return nil, domain.NewValidationError("the same starter risk was selected twice: " + key)
		}
		seen[key] = true

		statement, ok := onboarding.StarterRiskByKey(key)
		if !ok {
			return nil, domain.NewValidationError("unknown starter risk: " + key)
		}

		drafts = append(drafts, domain.StarterRiskDraft{
			StarterKey:  statement.Key,
			Title:       statement.Title(writeLang),
			Description: statement.Description(writeLang),
			Probability: statement.Probability,
			Impact:      statement.Impact,
			Tags:        statement.Tags,
			CreatedBy:   userID,
		})
	}

	// Only the rows that will really be written count against the cap.
	adopted, err := uc.writer.AdoptedStarterKeys(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	fresh := drafts[:0:0]
	for _, d := range drafts {
		if !adopted[d.StarterKey] {
			fresh = append(fresh, d)
		}
	}

	// All of them fit, or none is written. A quota read error fails OPEN, like
	// RequireCapacity (and is logged there).
	if uc.quota != nil && len(fresh) > 0 {
		_, limit, used, _, qErr := uc.quota.Capacity(ctx, tenantID, ent.LimitRisks)
		if qErr == nil && limit != ent.Unlimited && used+len(fresh) > limit {
			return nil, domain.NewLimitReachedError(string(ent.LimitRisks), limit, used)
		}
	}

	var created []domain.CreatedStarterRisk
	if len(fresh) > 0 {
		if created, err = uc.writer.CreateStarterRisks(ctx, tenantID, fresh); err != nil {
			return nil, err
		}
	}

	result := &AdoptResult{
		Created: make([]uuid.UUID, 0, len(created)),
		Keys:    make([]string, 0, len(created)),
		Skipped: []string{},
	}
	wrote := map[string]bool{}
	for _, c := range created {
		wrote[c.StarterKey] = true
		result.Created = append(result.Created, c.ID)
		result.Keys = append(result.Keys, c.StarterKey)
	}
	for _, key := range keys {
		if !wrote[key] {
			result.Skipped = append(result.Skipped, key)
		}
	}
	return result, nil
}

// answers reads the sector and country the user gave in step 1.
func (uc *StarterRisksUseCase) answers(ctx context.Context, tenantID, userID uuid.UUID) (industry, country string) {
	if uc.repo == nil {
		return "", ""
	}
	progress, err := uc.repo.Get(ctx, tenantID, userID)
	if err != nil || progress == nil {
		return "", ""
	}
	return progress.Industry, progress.Country
}

// normaliseLang resolves the language the rows are WRITTEN in.
//
// This used to read a `language` answer off the `profile` step. #438 retired
// that route, and nothing writes that answer any more — so every tenant, English
// ones included, got French statements written into their risk register. Rows a
// customer did not author, in a language their colleagues may not read, is the
// precise failure ADR 0003 and this file's header set out to avoid.
//
// The language now comes from the caller, because it is a PREFERENCE and not
// CONTENT: it selects which of two server-authored strings to store, and it
// cannot introduce text of the client's own. Anything unrecognised falls back to
// French — the catalogue's source language, so an unknown value stores the
// statement as authored rather than an accidental half-translation.
func normaliseLang(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "en":
		return "en"
	case "fr":
		return "fr"
	default:
		return "fr"
	}
}
