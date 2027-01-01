// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/middleware"
)

// verificationStore keeps one account's links the way the repository does.
type verificationStore struct {
	user *domain.User
	sent int
	hash string
	err  error
}

func (s *verificationStore) Reserve(_ context.Context, t *domain.EmailVerificationToken, max int, _ time.Time) (domain.EmailVerificationReservation, error) {
	if s.err != nil {
		return 0, s.err
	}
	if s.user.EmailUnconfirmedSince == nil {
		return domain.EmailVerificationNotNeeded, nil
	}
	if s.sent >= max {
		return domain.EmailVerificationBudgetSpent, nil
	}
	s.sent++
	t.Email, s.hash = s.user.Email, t.TokenHash
	return domain.EmailVerificationReserved, nil
}

func (s *verificationStore) Confirm(_ context.Context, hash string, _ *domain.AuthAuditLog) (*domain.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.hash == "" || s.hash != hash {
		return nil, nil
	}
	s.hash, s.user.EmailUnconfirmedSince = "", nil
	return s.user, nil
}

type verificationMailer struct{ links, locales []string }

func (m *verificationMailer) SendEmailVerification(_ context.Context, _, _, link, locale string) error {
	m.links, m.locales = append(m.links, link), append(m.locales, locale)
	return nil
}
func (m *verificationMailer) SendWelcome(context.Context, string, string, string) error { return nil }
func (m *verificationMailer) SendUnconfirmedAccountNotice(context.Context, string, string, string, time.Time, string) error {
	return nil
}

func verificationApp(store *verificationStore, mailer *verificationMailer, enforced bool, signedIn uuid.UUID) *fiber.App {
	var send *appauth.SendEmailVerificationUseCase
	if enforced {
		send = appauth.NewSendEmailVerificationUseCase(store, mailer, "https://risk.example.test")
	}
	h := NewEmailVerificationHandler(send, appauth.NewConfirmEmailVerificationUseCase(store),
		&emailUsers{all: []*domain.User{store.user}}, nil)
	app := fiber.New()
	app.Post("/verify", h.Verify)
	app.Post("/resend", func(c *fiber.Ctx) error {
		if signedIn != uuid.Nil {
			middleware.SetContext(c, &middleware.RequestContext{UserID: signedIn})
		}
		return c.Next()
	}, h.Resend)
	return app
}

func unconfirmedUser() *domain.User {
	at := time.Now()
	return &domain.User{ID: uuid.New(), Email: "awa@example.test", IsActive: true, EmailUnconfirmedSince: &at}
}

func postVerification(t *testing.T, app *fiber.App, path, body string) (*http.Response, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	out := map[string]any{}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&out))
	return resp, out
}

func TestEmailVerificationHTTP_ResendThenConfirmOnce(t *testing.T) {
	store, mailer := &verificationStore{user: unconfirmedUser()}, &verificationMailer{}
	app := verificationApp(store, mailer, true, store.user.ID)

	resp, body := postVerification(t, app, "/resend", `{"locale":"en"}`)
	assert.Equal(t, http.StatusAccepted, resp.StatusCode)
	assert.Equal(t, "sent", body["status"])
	require.Len(t, mailer.links, 1)
	assert.Equal(t, "en", mailer.locales[0])
	link, err := url.Parse(mailer.links[0])
	require.NoError(t, err)
	assert.Equal(t, "/verify-email", link.Path)
	token := link.Query().Get("token")
	assert.NotEqual(t, token, store.hash, "only the hash is stored")

	resp, body = postVerification(t, app, "/verify", `{"token":"`+token+`"}`)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "confirmed", body["status"])

	resp, body = postVerification(t, app, "/verify", `{"token":"`+token+`","locale":"en"}`)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, "invalid_token", body["code"])
	assert.Contains(t, body["error"], "no longer valid")

	resp, body = postVerification(t, app, "/resend", ``)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "confirmed", body["status"])
	assert.Len(t, mailer.links, 1, "nothing left to confirm, nothing sent")
}

func TestEmailVerificationHTTP_ResendLimit(t *testing.T) {
	store := &verificationStore{user: unconfirmedUser(), sent: domain.EmailVerificationMaxPerHour}
	resp, body := postVerification(t, verificationApp(store, &verificationMailer{}, true, store.user.ID), "/resend", `{}`)
	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	assert.Equal(t, "rate_limited", body["code"])
	assert.NotEmpty(t, resp.Header.Get("Retry-After"))
	assert.Greater(t, body["retry_after"], float64(0))
}

func TestEmailVerificationHTTP_ResendRefusals(t *testing.T) {
	store := &verificationStore{user: unconfirmedUser()}
	resp, _ := postVerification(t, verificationApp(store, &verificationMailer{}, true, uuid.Nil), "/resend", `{}`)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	resp, _ = postVerification(t, verificationApp(store, &verificationMailer{}, true, uuid.New()), "/resend", `{}`)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp, body := postVerification(t, verificationApp(store, &verificationMailer{}, false, store.user.ID), "/resend", `{}`)
	assert.Equal(t, http.StatusOK, resp.StatusCode, "the step is off")
	assert.Equal(t, "confirmed", body["status"])
}

func TestEmailVerificationHTTP_AFailureIsNotAnInvalidLink(t *testing.T) {
	store := &verificationStore{user: unconfirmedUser(), err: errors.New("connection refused to db-1")}
	resp, body := postVerification(t, verificationApp(store, &verificationMailer{}, true, store.user.ID), "/verify", `{"token":"abc"}`)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assert.Equal(t, "internal", body["code"])
	assert.NotContains(t, body["error"], "db-1")
}

func TestMe_ReportsWhetherTheAddressIsConfirmed(t *testing.T) {
	user := unconfirmedUser()
	org := uuid.New()
	_, body := callMe(t, meApp(t, handlerWith(user, nil).WithEmailConfirmation(true), user.ID, org))
	assert.Equal(t, false, body["email_verified"])
	_, body = callMe(t, meApp(t, handlerWith(user, nil), user.ID, org))
	assert.Equal(t, true, body["email_verified"], "nothing to confirm while the step is off")
	user.EmailUnconfirmedSince = nil
	_, body = callMe(t, meApp(t, handlerWith(user, nil).WithEmailConfirmation(true), user.ID, org))
	assert.Equal(t, true, body["email_verified"])
}

func TestRegisterHTTP_RefusesAnAddressMailCannotReach(t *testing.T) {
	app := fiber.New()
	app.Post("/register", NewHandler(nil, appauth.NewRegisterUseCase(nil, nil, nil, nil), nil, nil, nil, nil).Register)
	for _, email := range []string{"a@b", "a@", "awa example.test"} {
		resp, body := postVerification(t, app, "/register",
			`{"email":"`+email+`","password":"Ancre-Vitrail7-Cobalt","full_name":"Awa","company_name":"Acme"}`)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode, email)
		assert.Equal(t, "INVALID_EMAIL", body["code"], email)
	}
}
