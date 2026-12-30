// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	"github.com/opendefender/openrisk/internal/application/setup"
	coreauth "github.com/opendefender/openrisk/internal/auth"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/infrastructure/setuptoken"
	"github.com/opendefender/openrisk/internal/testsupport/registrationdb"
	"github.com/opendefender/openrisk/pkg/pwpolicy"
)

type setupRig struct {
	app       *fiber.App
	db        *gorm.DB
	token     string
	tokenFile string
}

func newSetupRig(t *testing.T) *setupRig {
	t.Helper()
	db, _ := registrationdb.Open(t, true)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	tokenFile := filepath.Join(t.TempDir(), "setup_token")
	store := setuptoken.New(tokenFile)
	_, err = store.Ensure()
	require.NoError(t, err)
	raw, err := os.ReadFile(tokenFile)
	require.NoError(t, err)

	hasher := coreauth.NewArgon2idPasswordHasherWithParams(coreauth.Argon2idParams{Time: 1, Memory: 1024, Threads: 1})
	uc := setup.NewCompleteSetupUseCase(store, repository.NewGormSetupRepository(db), hasher, pwpolicy.New())
	h := NewSetupHandler(uc, nil)

	app := fiber.New()
	app.Get("/setup/status", h.Status)
	app.Post("/setup/admin", h.CompleteSetup)
	return &setupRig{app: app, db: db, token: strings.TrimSpace(string(raw)), tokenFile: tokenFile}
}

func (r *setupRig) post(t *testing.T, body string) (int, map[string]any, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/setup/admin", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return r.do(t, req)
}

func (r *setupRig) do(t *testing.T, req *http.Request) (int, map[string]any, string) {
	t.Helper()
	resp, err := r.app.Test(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var out map[string]any
	require.NoError(t, json.Unmarshal(raw, &out), string(raw))
	return resp.StatusCode, out, string(raw)
}

func (r *setupRig) body(token string) string {
	b, _ := json.Marshal(map[string]string{
		"token": token, "full_name": "Awa Diop", "email": "Awa@Acme-Corp.test",
		"password": "Ancre-Vitrail7-Cobalt", "organization_name": "Acme Corp", "locale": "en",
	})
	return string(b)
}

func TestSetupStatus_ReportsOnlyNeedsSetup(t *testing.T) {
	r := newSetupRig(t)

	status, body, raw := r.do(t, httptest.NewRequest(http.MethodGet, "/setup/status", nil))
	assert.Equal(t, 200, status)
	assert.Equal(t, map[string]any{"needs_setup": true}, body)
	assert.NotContains(t, raw, r.token, "the status never carries the token")
	assert.NotContains(t, raw, r.tokenFile, "nor where it is stored")

	require.NoError(t, r.db.Create(&domain.User{ID: uuid.New(), Email: "x@acme.test", Username: "x"}).Error)
	status, body, _ = r.do(t, httptest.NewRequest(http.MethodGet, "/setup/status", nil))
	assert.Equal(t, 200, status)
	assert.Equal(t, map[string]any{"needs_setup": false}, body)
}

func TestSetupAdmin_Success(t *testing.T) {
	r := newSetupRig(t)

	status, body, raw := r.post(t, r.body(r.token))
	assert.Equal(t, 201, status, raw)
	assert.Equal(t, map[string]any{"email": "awa@acme-corp.test"}, body, "no session, no token, no password hash")
	assert.NoFileExists(t, r.tokenFile)

	_, body, _ = r.do(t, httptest.NewRequest(http.MethodGet, "/setup/status", nil))
	assert.Equal(t, false, body["needs_setup"])
}

func TestSetupAdmin_NotFound(t *testing.T) {
	t.Run("users exist", func(t *testing.T) {
		r := newSetupRig(t)
		require.NoError(t, r.db.Create(&domain.User{ID: uuid.New(), Email: "x@acme.test", Username: "x"}).Error)
		status, body, _ := r.post(t, r.body(r.token))
		assert.Equal(t, 404, status)
		assert.Equal(t, "setup_not_available", body["code"])
	})
	t.Run("no token", func(t *testing.T) {
		r := newSetupRig(t)
		require.NoError(t, os.Remove(r.tokenFile))
		status, body, _ := r.post(t, r.body(r.token))
		assert.Equal(t, 404, status)
		assert.Equal(t, "setup_not_available", body["code"])
	})
}

func TestSetupAdmin_Unauthorized(t *testing.T) {
	r := newSetupRig(t)
	status, body, raw := r.post(t, r.body("wrong-token"))
	assert.Equal(t, 403, status, "403, not 401: a 401 makes the SPA think the session expired")
	assert.Equal(t, "invalid_setup_token", body["code"])
	assert.NotContains(t, raw, r.token)
	assert.FileExists(t, r.tokenFile)
}

func TestSetupAdmin_ValidationStatusMapping(t *testing.T) {
	r := newSetupRig(t)

	weak := strings.Replace(r.body(r.token), "Ancre-Vitrail7-Cobalt", "password", 1)
	status, body, _ := r.post(t, weak)
	assert.Equal(t, 400, status)
	assert.Equal(t, "weak_password", body["code"])
	assessment, ok := body["assessment"].(map[string]any)
	require.True(t, ok, "the assessment travels with the refusal")
	assert.Equal(t, false, assessment["ok"])
	assert.NotEmpty(t, assessment["blocking"])

	badEmail := strings.Replace(r.body(r.token), "Awa@Acme-Corp.test", "not-an-email", 1)
	status, body, _ = r.post(t, badEmail)
	assert.Equal(t, 400, status)
	assert.Equal(t, "invalid_email", body["code"])

	noOrg := strings.Replace(r.body(r.token), "Acme Corp", "", 1)
	status, body, _ = r.post(t, noOrg)
	assert.Equal(t, 400, status)
	assert.Equal(t, "invalid_fields", body["code"])

	status, body, _ = r.post(t, "{not json")
	assert.Equal(t, 400, status)
	assert.Equal(t, "invalid_request", body["code"])

	assert.FileExists(t, r.tokenFile, "refused forms do not spend the token")
}

func TestSetupAdmin_SecondSetupIsRefused(t *testing.T) {
	r := newSetupRig(t)
	status, _, _ := r.post(t, r.body(r.token))
	require.Equal(t, 201, status)

	status, body, _ := r.post(t, r.body(r.token))
	assert.Equal(t, 404, status)
	assert.Equal(t, "setup_not_available", body["code"])
}

type racedWriter struct{}

func (racedWriter) HasUsers(context.Context) (bool, error) { return false, nil }
func (racedWriter) CompleteSetup(context.Context, domain.InitialAdmin) (*domain.User, *domain.Organization, error) {
	return nil, nil, domain.ErrConflict
}

func TestSetupAdmin_LostRaceIsConflict(t *testing.T) {
	r := newSetupRig(t)
	store := setuptoken.New(r.tokenFile)
	hasher := coreauth.NewArgon2idPasswordHasherWithParams(coreauth.Argon2idParams{Time: 1, Memory: 1024, Threads: 1})
	h := NewSetupHandler(setup.NewCompleteSetupUseCase(store, racedWriter{}, hasher, pwpolicy.New()), nil)
	app := fiber.New()
	app.Post("/setup/admin", h.CompleteSetup)
	r.app = app

	status, body, _ := r.post(t, r.body(r.token))
	assert.Equal(t, 409, status)
	assert.Equal(t, "setup_already_done", body["code"])
}

// #1917: while the setup is pending, sign-up answers 403 setup_pending, in the
// caller's language, and creates nothing.
func TestRegister_SetupPending_Returns403(t *testing.T) {
	r := newSetupRig(t)
	hasher := coreauth.NewArgon2idPasswordHasherWithParams(coreauth.Argon2idParams{Time: 1, Memory: 1024, Threads: 1})
	store := setuptoken.New(r.tokenFile)
	gate := setup.NewCompleteSetupUseCase(store, repository.NewGormSetupRepository(r.db), hasher, pwpolicy.New())
	registerUC := appauth.NewRegisterUseCase(repository.NewGormUserRepository(r.db),
		repository.NewGormOrganizationRepository(r.db), nil, hasher).
		WithAccounts(repository.NewGormRegistrationRepository(r.db)).
		WithSetupGate(gate)
	app := fiber.New()
	app.Post("/api/v1/auth/register", NewHandler(nil, registerUC, nil, nil, hasher, nil).Register)
	r.app = app

	for locale, want := range map[string]string{"en": "Finish the administrator setup first.", "fr": "Terminez d'abord la création du compte administrateur."} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(
			`{"email":"x@acme.test","password":"Ancre-Vitrail7-Cobalt","full_name":"X","company_name":"Acme","locale":"`+locale+`"}`))
		req.Header.Set("Content-Type", "application/json")
		status, body, _ := r.do(t, req)
		assert.Equal(t, 403, status)
		assert.Equal(t, "setup_pending", body["code"])
		assert.Equal(t, want, body["error"])
	}
	var n int64
	require.NoError(t, r.db.Model(&domain.User{}).Count(&n).Error)
	assert.Zero(t, n)
}
