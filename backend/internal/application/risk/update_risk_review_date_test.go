// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package risk

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
)

func reviewRepo(tenant uuid.UUID, r *domain.Risk) *MockRiskRepository {
	return &MockRiskRepository{
		getByIDFunc: func(_ context.Context, id, tid uuid.UUID) (*domain.Risk, error) {
			if id == r.ID && tid == tenant {
				return r, nil
			}
			return nil, nil
		},
	}
}

func TestUpdateRiskReviewDate_Success(t *testing.T) {
	tenant := uuid.New()
	first := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	next := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	r := &domain.Risk{ID: uuid.New(), OrganizationID: tenant, Title: "T", Impact: 2, Probability: 0.5, NextReviewAt: &first}
	uc := NewUpdateRiskUseCase(reviewRepo(tenant, r))
	run := func(at domain.NullableTime) *time.Time {
		t.Helper()
		got, err := uc.Execute(context.Background(), tenant, r.ID, UpdateRiskInput{NextReviewAt: at})
		if err != nil {
			t.Fatal(err)
		}
		return got.NextReviewAt
	}

	if got := run(domain.NullableTime{}); got == nil || !got.Equal(first) {
		t.Fatalf("an absent date must leave the review alone, got %v", got)
	}
	if got := run(domain.NullableTime{Present: true, Value: &next}); got == nil || !got.Equal(next) {
		t.Fatalf("date not set, got %v", got)
	}
	// Undo puts a late review back.
	if got := run(domain.NullableTime{Present: true, Value: &first}); got == nil || !got.Equal(first) {
		t.Fatalf("past date not restored, got %v", got)
	}
	if got := run(domain.NullableTime{Present: true}); got != nil {
		t.Fatalf("null must clear the review, got %v", got)
	}
}

func TestUpdateRiskReviewDate_NotFound(t *testing.T) {
	tenant := uuid.New()
	r := &domain.Risk{ID: uuid.New(), OrganizationID: tenant, Title: "T"}
	_, err := NewUpdateRiskUseCase(reviewRepo(tenant, r)).Execute(context.Background(), tenant, uuid.New(),
		UpdateRiskInput{NextReviewAt: domain.NullableTime{Present: true}})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

// A member of another organization gets a not-found, and nothing changes.
func TestUpdateRiskReviewDate_Unauthorized(t *testing.T) {
	tenant := uuid.New()
	due := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	r := &domain.Risk{ID: uuid.New(), OrganizationID: tenant, Title: "T", NextReviewAt: &due}
	_, err := NewUpdateRiskUseCase(reviewRepo(tenant, r)).Execute(context.Background(), uuid.New(), r.ID,
		UpdateRiskInput{NextReviewAt: domain.NullableTime{Present: true}})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if r.NextReviewAt == nil {
		t.Fatal("another tenant cleared the review date")
	}
}

// The register shows Name: a rename that only wrote Title changed nothing on screen.
func TestUpdateRisk_RenameReachesTheShownName(t *testing.T) {
	tenant := uuid.New()
	r := &domain.Risk{ID: uuid.New(), OrganizationID: tenant, Title: "Old", Name: "Old", Impact: 2, Probability: 0.5}
	title := "New"
	got, err := NewUpdateRiskUseCase(reviewRepo(tenant, r)).Execute(context.Background(), tenant, r.ID, UpdateRiskInput{Title: &title})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "New" || got.Title != "New" {
		t.Fatalf("name %q, title %q, want New", got.Name, got.Title)
	}
}
