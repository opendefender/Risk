// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package activation

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/onboarding"
)

// ---------------------------------------------------------------------------
// Writer double, keyed BY TENANT.
//
// A double that ignored the tenant argument could not fail the isolation test,
// and a test that cannot fail proves nothing (#438 criterion 10).
// ---------------------------------------------------------------------------

type fakeStarterWriter struct {
	written  map[uuid.UUID][]domain.StarterRiskDraft
	failRead bool
	failOn   bool
	calls    int
}

func newFakeStarterWriter() *fakeStarterWriter {
	return &fakeStarterWriter{written: map[uuid.UUID][]domain.StarterRiskDraft{}}
}

func (f *fakeStarterWriter) AdoptedStarterKeys(_ context.Context, tenantID uuid.UUID) (map[string]bool, error) {
	if f.failRead {
		return nil, errors.New("risk store down")
	}
	keys := map[string]bool{}
	for _, d := range f.written[tenantID] {
		keys[d.StarterKey] = true
	}
	return keys, nil
}

func (f *fakeStarterWriter) CreateStarterRisks(_ context.Context, tenantID uuid.UUID, drafts []domain.StarterRiskDraft) ([]domain.CreatedStarterRisk, error) {
	f.calls++
	if f.failOn {
		return nil, errors.New("risk store down")
	}
	var out []domain.CreatedStarterRisk
	for _, d := range drafts {
		f.written[tenantID] = append(f.written[tenantID], d)
		out = append(out, domain.CreatedStarterRisk{ID: uuid.New(), StarterKey: d.StarterKey})
	}
	return out, nil
}

func modelKeys() []string {
	var keys []string
	for _, r := range onboarding.StarterRisksFor("banking", "CM") {
		keys = append(keys, r.Key)
	}
	return keys
}

func threeKeys(t *testing.T) []string {
	t.Helper()
	return modelKeys()[:3]
}

func seedAnswers(repo *fakeRepo, tenantID, userID uuid.UUID, industry, country string) {
	repo.progress[userID.String()] = &domain.OnboardingProgress{
		TenantID: tenantID,
		UserID:   userID,
		Industry: industry,
		Country:  country,
	}
}

// ---------------------------------------------------------------------------
// RULE #4 — the trio
// ---------------------------------------------------------------------------

func TestAdoptStarterRisks_Success(t *testing.T) {
	repo, writer := newFakeRepo(), newFakeStarterWriter()
	tenant, user := uuid.New(), uuid.New()
	seedAnswers(repo, tenant, user, "banking", "CM")
	keys := threeKeys(t)

	got, err := NewStarterRisksUseCase(repo, writer).Adopt(context.Background(), tenant, user, keys, "fr")
	if err != nil {
		t.Fatalf("Adopt: %v", err)
	}
	if len(got.Created) != 3 {
		t.Errorf("created %d risks, want %d", len(got.Created), 3)
	}
	if len(writer.written[tenant]) != 3 {
		t.Fatalf("wrote %d rows", len(writer.written[tenant]))
	}

	// THE property that matters: the content is the catalogue's, not the
	// caller's. Nothing in the request carried a title.
	for i, draft := range writer.written[tenant] {
		statement, ok := onboarding.StarterRiskByKey(keys[i])
		if !ok {
			t.Fatalf("key %q vanished from the catalogue", keys[i])
		}
		if draft.Title != statement.Title("fr") {
			t.Errorf("title = %q, want the catalogue's %q", draft.Title, statement.Title("fr"))
		}
		if draft.Description != statement.Description("fr") {
			t.Errorf("description for %q did not come from the catalogue", keys[i])
		}
		if draft.Probability != statement.Probability || draft.Impact != statement.Impact {
			t.Errorf("scores for %q did not come from the catalogue", keys[i])
		}
		if draft.StarterKey != statement.Key {
			t.Errorf("provenance key = %q, want %q", draft.StarterKey, statement.Key)
		}
		if draft.CreatedBy != user {
			t.Errorf("createdBy = %v, want the acting user", draft.CreatedBy)
		}
	}
}

// "NotFound" on this path is an unknown catalogue key, and it is a REFUSAL, not
// a skip: silently writing two rows when three were asked for leaves the user
// counting their own register to find out what happened.
func TestAdoptStarterRisks_NotFound(t *testing.T) {
	repo, writer := newFakeRepo(), newFakeStarterWriter()
	tenant, user := uuid.New(), uuid.New()
	seedAnswers(repo, tenant, user, "banking", "CM")
	keys := threeKeys(t)
	keys[2] = "starter_does_not_exist"

	_, err := NewStarterRisksUseCase(repo, writer).Adopt(context.Background(), tenant, user, keys, "fr")
	if err == nil || !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("error = %v, want ErrValidation", err)
	}
	if !strings.Contains(err.Error(), "starter_does_not_exist") {
		t.Errorf("the error must name the offending key, got %q", err.Error())
	}
	if len(writer.written[tenant]) != 0 {
		t.Errorf("a rejected selection wrote %d rows; it must write none", len(writer.written[tenant]))
	}
}

func TestAdoptStarterRisks_Unauthorized(t *testing.T) {
	repo, writer := newFakeRepo(), newFakeStarterWriter()
	tenant, user := uuid.New(), uuid.New()
	uc := NewStarterRisksUseCase(repo, writer)
	keys := threeKeys(t)

	for name, call := range map[string][2]uuid.UUID{
		"no tenant": {uuid.Nil, user},
		"no user":   {tenant, uuid.Nil},
		"neither":   {uuid.Nil, uuid.Nil},
	} {
		if _, err := uc.Adopt(context.Background(), call[0], call[1], keys, "fr"); err == nil || !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("Adopt %s: error = %v, want ErrForbidden", name, err)
		}
		if _, err := uc.List(context.Background(), call[0], call[1], StarterRiskFilter{}); err == nil || !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("List %s: error = %v, want ErrForbidden", name, err)
		}
	}
	if len(writer.written) != 0 {
		t.Error("an unauthorised call wrote rows")
	}
}

// ---------------------------------------------------------------------------
// The properties that keep a customer's register clean
// ---------------------------------------------------------------------------

// THE BUG THIS ARGUMENT EXISTS TO FIX, pinned.
//
// The write language used to be read off the retired `profile` step's answers,
// which nothing writes any more — so every tenant, English ones included, got
// French statements written into their risk register. Rows a customer did not
// author, in a language their colleagues may not read.
func TestAdoptStarterRisks_WritesInTheRequestedLanguage(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		repo, writer := newFakeRepo(), newFakeStarterWriter()
		tenant, user := uuid.New(), uuid.New()
		seedAnswers(repo, tenant, user, "banking", "CM")
		keys := threeKeys(t)

		if _, err := NewStarterRisksUseCase(repo, writer).Adopt(
			context.Background(), tenant, user, keys, lang,
		); err != nil {
			t.Fatalf("%s: Adopt: %v", lang, err)
		}

		for i, draft := range writer.written[tenant] {
			statement, _ := onboarding.StarterRiskByKey(keys[i])
			if draft.Title != statement.Title(lang) {
				t.Errorf("%s: title = %q, want %q", lang, draft.Title, statement.Title(lang))
			}
		}
	}
}

// The language selects one of two SERVER-AUTHORED strings; it can never
// introduce text of the client's own. An unrecognised value stores the statement
// as authored rather than an accidental half-translation.
func TestAdoptStarterRisks_UnknownLanguageFallsBackToFrench(t *testing.T) {
	hostile := "en\u0000; --"
	for _, lang := range []string{"", "de", "EN-GB", hostile} {
		repo, writer := newFakeRepo(), newFakeStarterWriter()
		tenant, user := uuid.New(), uuid.New()
		seedAnswers(repo, tenant, user, "banking", "CM")
		keys := threeKeys(t)

		if _, err := NewStarterRisksUseCase(repo, writer).Adopt(
			context.Background(), tenant, user, keys, lang,
		); err != nil {
			t.Fatalf("%q: Adopt: %v", lang, err)
		}
		statement, _ := onboarding.StarterRiskByKey(keys[0])
		if got := writer.written[tenant][0].Title; got != statement.Title("fr") {
			t.Errorf("%q: title = %q, want the French original", lang, got)
		}
	}

	// Case and padding are tolerated: a client sending "EN" or " en " means en.
	if got := normaliseLang(" EN "); got != "en" {
		t.Errorf("normaliseLang with padding = %q, want en", got)
	}
}

// Both screens are meant to be reopened (#1781): what is already there is
// skipped and named, what is new is written.
func TestAdoptStarterRisks_SkipsWhatTheRegisterAlreadyHas(t *testing.T) {
	repo, writer := newFakeRepo(), newFakeStarterWriter()
	tenant, user := uuid.New(), uuid.New()
	uc := NewStarterRisksUseCase(repo, writer)
	keys := modelKeys()

	if _, err := uc.Adopt(context.Background(), tenant, user, keys[:3], "fr"); err != nil {
		t.Fatalf("first adopt: %v", err)
	}
	got, err := uc.Adopt(context.Background(), tenant, user, keys[1:5], "fr")
	if err != nil {
		t.Fatalf("second adopt: %v", err)
	}
	if strings.Join(got.Keys, ",") != strings.Join(keys[3:5], ",") {
		t.Errorf("created %v, want %v", got.Keys, keys[3:5])
	}
	if strings.Join(got.Skipped, ",") != strings.Join(keys[1:3], ",") {
		t.Errorf("skipped %v, want %v", got.Skipped, keys[1:3])
	}

	// Nothing new: no write is attempted at all.
	calls := writer.calls
	got, err = uc.Adopt(context.Background(), tenant, user, keys[:5], "fr")
	if err != nil || len(got.Created) != 0 || len(got.Skipped) != 5 || writer.calls != calls {
		t.Errorf("repeat adopt: %+v, %v, %d calls", got, err, writer.calls-calls)
	}
}

// Criterion 10 on the write path, which is where it matters most: these rows
// land in a customer's register.
func TestAdoptStarterRisks_NeverWritesToAnotherTenant(t *testing.T) {
	repo, writer := newFakeRepo(), newFakeStarterWriter()
	tenantA, tenantB, user := uuid.New(), uuid.New(), uuid.New()
	seedAnswers(repo, tenantA, user, "banking", "CM")

	if _, err := NewStarterRisksUseCase(repo, writer).Adopt(context.Background(), tenantA, user, threeKeys(t), "fr"); err != nil {
		t.Fatalf("Adopt: %v", err)
	}
	if len(writer.written[tenantB]) != 0 {
		t.Errorf("tenant B received %d rows from tenant A's adoption", len(writer.written[tenantB]))
	}

	// And tenant B's own adoption is not blocked by tenant A's.
	seedAnswers(repo, tenantB, user, "health", "FR")
	if _, err := NewStarterRisksUseCase(repo, writer).Adopt(context.Background(), tenantB, user, threeKeys(t), "fr"); err != nil {
		t.Errorf("tenant B must be able to adopt independently: %v", err)
	}
}

// From one statement to all of them; never none, never the same one twice.
func TestAdoptStarterRisks_AcceptsFromOneToAll(t *testing.T) {
	all := modelKeys()
	for _, n := range []int{1, 2, 4, len(all)} {
		repo, writer := newFakeRepo(), newFakeStarterWriter()
		got, err := NewStarterRisksUseCase(repo, writer).Adopt(context.Background(), uuid.New(), uuid.New(), all[:n], "fr")
		if err != nil || len(got.Created) != n {
			t.Errorf("%d keys: %+v, %v", n, got, err)
		}
	}

	repo, writer := newFakeRepo(), newFakeStarterWriter()
	for name, keys := range map[string][]string{"none": {}, "repeated": {all[0], all[0]}} {
		if _, err := NewStarterRisksUseCase(repo, writer).Adopt(context.Background(), uuid.New(), uuid.New(), keys, "fr"); !errors.Is(err, domain.ErrValidation) {
			t.Errorf("%s: error = %v, want ErrValidation", name, err)
		}
	}
	if writer.calls != 0 {
		t.Error("a rejected selection reached the writer")
	}
}

func TestAdoptStarterRisks_SurfacesAStoreFailure(t *testing.T) {
	for name, writer := range map[string]*fakeStarterWriter{
		"read":  {failRead: true},
		"write": {failOn: true},
	} {
		got, err := NewStarterRisksUseCase(newFakeRepo(), writer).Adopt(context.Background(), uuid.New(), uuid.New(), threeKeys(t), "fr")
		if err == nil || got != nil {
			t.Errorf("%s failure: got %+v, %v", name, got, err)
		}
	}
}

// ---------------------------------------------------------------------------
// List
// ---------------------------------------------------------------------------

func TestListStarterRisks_FilterOverridesTheStoredAnswers(t *testing.T) {
	repo, writer := newFakeRepo(), newFakeStarterWriter()
	tenant, user := uuid.New(), uuid.New()
	seedAnswers(repo, tenant, user, "banking", "CM")
	health, none := "health", ""

	offer, err := NewStarterRisksUseCase(repo, writer).List(context.Background(), tenant, user,
		StarterRiskFilter{Industry: &health, Country: &none})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if offer.Industry != "health" || offer.Country != "" || len(offer.Risks) != 9 {
		t.Errorf("got %q/%q with %d risks, want health, no country, 9", offer.Industry, offer.Country, len(offer.Risks))
	}
}

func TestListStarterRisks_FollowsTheStoredAnswers(t *testing.T) {
	repo, writer := newFakeRepo(), newFakeStarterWriter()
	tenant, user := uuid.New(), uuid.New()
	seedAnswers(repo, tenant, user, "banking", "CM")

	offer, err := NewStarterRisksUseCase(repo, writer).List(context.Background(), tenant, user, StarterRiskFilter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(offer.Risks) != 11 {
		t.Errorf("offered %d statements, want 11", len(offer.Risks))
	}
	if offer.Industry != "banking" || offer.Country != "CM" {
		t.Errorf("the offer must echo the stored answers, got %q/%q", offer.Industry, offer.Country)
	}
	for _, r := range offer.Risks {
		if r.AlreadyAdded {
			t.Errorf("%q reported as added in an empty register", r.Key)
		}
	}

	// A different sector produces a different set — otherwise the scoping is
	// decoration.
	seedAnswers(repo, tenant, user, "health", "FR")
	other, _ := NewStarterRisksUseCase(repo, writer).List(context.Background(), tenant, user, StarterRiskFilter{})
	if other.Risks[0].Key == offer.Risks[0].Key {
		t.Error("changing the sector did not change the offered set")
	}
}

func TestListStarterRisks_NeverEmptyEvenWithNoAnswers(t *testing.T) {
	repo, writer := newFakeRepo(), newFakeStarterWriter()
	offer, err := NewStarterRisksUseCase(repo, writer).List(context.Background(), uuid.New(), uuid.New(), StarterRiskFilter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(offer.Risks) != 9 {
		t.Errorf("a user with no stored answers got %d statements", len(offer.Risks))
	}
}

func TestListStarterRisks_ReportsAnExistingAdoption(t *testing.T) {
	repo, writer := newFakeRepo(), newFakeStarterWriter()
	tenant, user := uuid.New(), uuid.New()
	seedAnswers(repo, tenant, user, "banking", "CM")
	uc := NewStarterRisksUseCase(repo, writer)

	if _, err := uc.Adopt(context.Background(), tenant, user, threeKeys(t), "fr"); err != nil {
		t.Fatalf("Adopt: %v", err)
	}
	offer, err := uc.List(context.Background(), tenant, user, StarterRiskFilter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for i, r := range offer.Risks {
		if r.AlreadyAdded != (i < 3) {
			t.Errorf("%q already_added = %v", r.Key, r.AlreadyAdded)
		}
	}
	// A failing read must not hide the statements.
	writer.failRead = true
	offer, err = uc.List(context.Background(), tenant, user, StarterRiskFilter{})
	if err != nil || len(offer.Risks) != 11 {
		t.Errorf("a failing adoption check must not empty the screen: %v / %d statements", err, len(offer.Risks))
	}
}
