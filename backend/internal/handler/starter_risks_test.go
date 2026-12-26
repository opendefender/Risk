// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	appactivation "github.com/opendefender/openrisk/internal/application/activation"
	applicationrisk "github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/middleware"
)

// The risk model over HTTP, on the real use cases and the real SQL (#1781).
// newImportApp gives the risks table and the session; the routes are added here.
type modelApp struct{ *importApp }

func newModelApp(t *testing.T) *modelApp {
	t.Helper()
	h := newImportApp(t)
	writer := applicationrisk.NewStarterWriter(repository.NewStarterRowReader(h.db), repository.RunStarterTx(h.db))
	handler := NewActivationHandler(nil, nil, nil).
		WithStarterRisks(appactivation.NewStarterRisksUseCase(nil, writer))
	h.app.Get("/api/v1/onboarding/starter-risks", handler.GetStarterRisks)
	h.app.Post("/api/v1/onboarding/starter-risks", middleware.RequirePermission("risks:create"), handler.AdoptStarterRisks)
	*h.tenant = uuid.New()
	return &modelApp{h}
}

func (h *modelApp) call(t *testing.T, method, path string, body, out any) int {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(method, "/api/v1/onboarding/starter-risks"+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.app.Test(req, -1)
	require.NoError(t, err)
	defer resp.Body.Close()
	if out != nil {
		require.NoError(t, json.NewDecoder(resp.Body).Decode(out))
	}
	return resp.StatusCode
}

type modelOffer struct {
	Risks []struct {
		Key          string `json:"key"`
		Scope        string `json:"scope"`
		AlreadyAdded bool   `json:"already_added"`
	} `json:"risks"`
}

func (h *modelApp) offer(t *testing.T) (keys []string, added int) {
	t.Helper()
	var o modelOffer
	require.Equal(t, fiber.StatusOK, h.call(t, http.MethodGet, "?industry=banking&country=CM", nil, &o))
	for _, r := range o.Risks {
		require.NotEmpty(t, r.Scope, "the statement's own fields are flattened next to already_added")
		keys = append(keys, r.Key)
		if r.AlreadyAdded {
			added++
		}
	}
	return keys, added
}

type modelResult struct {
	Created []string `json:"created"`
	Keys    []string `json:"keys"`
	Skipped []string `json:"skipped"`
}

func TestStarterRisksHTTP_Success(t *testing.T) {
	h := newModelApp(t)
	keys, added := h.offer(t)
	require.Len(t, keys, 11)
	require.Zero(t, added)

	var res modelResult
	require.Equal(t, fiber.StatusCreated, h.call(t, http.MethodPost, "", fiber.Map{"keys": keys[:5], "lang": "en"}, &res))
	require.Equal(t, keys[:5], res.Keys)
	require.Empty(t, res.Skipped)

	rows := h.risksOf(t, *h.tenant)
	require.Len(t, rows, 5)
	for _, r := range rows {
		require.Equal(t, domain.StateDraft, r.LifecycleState)
		require.Equal(t, domain.SourceStarter, r.Source)
		require.InDelta(t, r.Probability*r.Impact, r.Score, 1e-9)
		require.NotNil(t, r.OwnerID)
	}

	// Sent again with two more: only the two are written.
	require.Equal(t, fiber.StatusCreated, h.call(t, http.MethodPost, "", fiber.Map{"keys": keys[:7]}, &res))
	require.Equal(t, keys[5:7], res.Keys)
	require.Equal(t, keys[:5], res.Skipped)
	require.Len(t, h.risksOf(t, *h.tenant), 7)

	// Nothing new to write.
	require.Equal(t, fiber.StatusOK, h.call(t, http.MethodPost, "", fiber.Map{"keys": keys[:7]}, &res))
	require.Len(t, h.risksOf(t, *h.tenant), 7)

	// A deleted risk leaves the model and can be added again.
	gone := h.risksOf(t, *h.tenant)[0]
	require.NoError(t, repository.NewGormRiskRepository(h.db).Delete(context.Background(), gone.ID, *h.tenant))
	_, added = h.offer(t)
	require.Equal(t, 6, added)
}

func TestStarterRisksHTTP_NotFound(t *testing.T) {
	h := newModelApp(t)
	keys, _ := h.offer(t)
	for _, bad := range [][]string{{}, {keys[0], "starter_nope"}, {keys[0], keys[0]}} {
		status := h.call(t, http.MethodPost, "", fiber.Map{"keys": bad}, nil)
		require.GreaterOrEqual(t, status, 400, "%v", bad)
		require.Less(t, status, 500, "%v", bad)
	}
	require.Empty(t, h.risksOf(t, *h.tenant))
}

func TestStarterRisksHTTP_Unauthorized(t *testing.T) {
	h := newModelApp(t)
	keys, _ := h.offer(t)
	*h.perms = []string{"risks:read"}
	require.Equal(t, fiber.StatusForbidden, h.call(t, http.MethodPost, "", fiber.Map{"keys": keys}, nil))
	require.Empty(t, h.risksOf(t, *h.tenant))
}

// The CSV template holds the same statements without their key. Importing it and
// then opening the model must not offer them again (#1781).
func TestStarterRisksHTTP_RecognisesImportedStatements(t *testing.T) {
	h := newModelApp(t)
	keys, _ := h.offer(t)
	status, body := h.upload(t, "modele.csv", "title,probability,impact\n"+
		"Compromission d'un compte à privilèges,0.35,8.5\n"+
		"Systems encrypted by ransomware,0.3,9.5\n"+
		"Un risque à moi,0.5,5\n")
	require.Equal(t, fiber.StatusOK, status, "%v", body)

	_, added := h.offer(t)
	require.Equal(t, 2, added)
	var res modelResult
	require.Equal(t, fiber.StatusCreated, h.call(t, http.MethodPost, "", fiber.Map{"keys": keys}, &res))
	require.ElementsMatch(t, []string{"starter_admin_credentials", "starter_ransomware"}, res.Skipped)
	require.Len(t, h.risksOf(t, *h.tenant), 12)
}

// Present but empty means "no country", which is not "use my answers".
func TestStarterRisksHTTP_FilterReadsAnEmptyValue(t *testing.T) {
	h := newModelApp(t)
	repo := repository.NewStarterRowReader(h.db)
	writer := applicationrisk.NewStarterWriter(repo, repository.RunStarterTx(h.db))
	handler := NewActivationHandler(nil, nil, nil).
		WithStarterRisks(appactivation.NewStarterRisksUseCase(storedAnswers{}, writer))
	h.app.Get("/stored", handler.GetStarterRisks)

	for query, want := range map[string]int{"": 11, "?country=": 9, "?industry=health": 11} {
		resp, err := h.app.Test(httptest.NewRequest(http.MethodGet, "/stored"+query, nil), -1)
		require.NoError(t, err)
		var o modelOffer
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&o))
		_ = resp.Body.Close()
		require.Len(t, o.Risks, want, "query %q", query)
	}
}

// storedAnswers answers Get only: a bank in Cameroon.
type storedAnswers struct{ domain.OnboardingRepository }

func (storedAnswers) Get(context.Context, uuid.UUID, uuid.UUID) (*domain.OnboardingProgress, error) {
	return &domain.OnboardingProgress{Industry: "banking", Country: "CM"}, nil
}

// The writer checks again under the lock: a key that appeared after the use
// case's own check is left out, not written twice.
func TestStarterWriter_LeavesOutAKeyAlreadyThere(t *testing.T) {
	h := newModelApp(t)
	w := applicationrisk.NewStarterWriter(repository.NewStarterRowReader(h.db), repository.RunStarterTx(h.db))
	draft := func(key string) domain.StarterRiskDraft {
		return domain.StarterRiskDraft{StarterKey: key, Title: "T " + key, Probability: 0.5, Impact: 5, CreatedBy: uuid.New()}
	}
	ctx := context.Background()
	_, err := w.CreateStarterRisks(ctx, *h.tenant, []domain.StarterRiskDraft{draft("a")})
	require.NoError(t, err)
	created, err := w.CreateStarterRisks(ctx, *h.tenant, []domain.StarterRiskDraft{draft("a"), draft("b")})
	require.NoError(t, err)
	require.Len(t, created, 1)
	require.Equal(t, "b", created[0].StarterKey)
	require.Len(t, h.risksOf(t, *h.tenant), 2)
}

// Two tenants over the real SQL, for the read flag and for the write.
func TestStarterRisksHTTP_IsTenantScoped(t *testing.T) {
	h := newModelApp(t)
	tenantA, tenantB := *h.tenant, uuid.New()
	keys, _ := h.offer(t)
	require.Equal(t, fiber.StatusCreated, h.call(t, http.MethodPost, "", fiber.Map{"keys": keys}, nil))

	*h.tenant = tenantB
	_, added := h.offer(t)
	require.Zero(t, added, "tenant A's rows must not show as added for tenant B")
	require.Empty(t, h.risksOf(t, tenantB))

	require.Equal(t, fiber.StatusCreated, h.call(t, http.MethodPost, "", fiber.Map{"keys": keys[:2]}, nil))
	require.Len(t, h.risksOf(t, tenantB), 2)
	require.Len(t, h.risksOf(t, tenantA), 11)
}

// A failure on the third row leaves none of the first two behind.
func TestStarterRisksHTTP_WritesAllOrNothing(t *testing.T) {
	h := newModelApp(t)
	keys, _ := h.offer(t)
	n := 0
	require.NoError(t, h.db.Callback().Create().Before("gorm:create").Register("fail_third", func(tx *gorm.DB) {
		if tx.Statement.Table == "risks" {
			if n++; n == 3 {
				_ = tx.AddError(errors.New("disk full"))
			}
		}
	}))
	require.GreaterOrEqual(t, h.call(t, http.MethodPost, "", fiber.Map{"keys": keys}, nil), 500)
	require.Equal(t, 3, n)
	require.Empty(t, h.risksOf(t, *h.tenant))
}
