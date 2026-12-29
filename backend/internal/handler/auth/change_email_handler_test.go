// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/middleware"
)

type emailUsers struct{ all []*domain.User }

func (e *emailUsers) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, u := range e.all {
		if domain.NormaliseEmail(u.Email) == domain.NormaliseEmail(email) {
			return u, nil
		}
	}
	return nil, nil
}
func (e *emailUsers) GetByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	for _, u := range e.all {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, nil
}
func (e *emailUsers) Update(context.Context, *domain.User) error { return nil }

type emailTokens struct {
	mu    sync.Mutex
	users *emailUsers
	rows  []*domain.EmailChangeToken
}

func (e *emailTokens) Reserve(_ context.Context, t *domain.EmailChangeToken, max int, since time.Time, replace bool) (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	n := 0
	for _, r := range e.rows {
		if r.UserID == t.UserID && !r.CreatedAt.Before(since) {
			n++
		}
	}
	if n >= max {
		return false, nil
	}
	if replace {
		for _, r := range e.rows {
			if r.UserID == t.UserID && r.UsedAt == nil {
				r.UsedAt = &now
			}
		}
	}
	t.ID, t.CreatedAt = uuid.New(), now
	e.rows = append(e.rows, t)
	return true, nil
}
func (e *emailTokens) SpendPendingForUser(context.Context, uuid.UUID) error { return nil }
func (e *emailTokens) FindByTokenHash(_ context.Context, h string) (*domain.EmailChangeToken, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, r := range e.rows {
		if r.TokenHash == h {
			c := *r
			return &c, nil
		}
	}
	return nil, nil
}
func (e *emailTokens) Apply(_ context.Context, in domain.EmailChangeApplication) (domain.EmailChangeOutcome, string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, r := range e.rows {
		if r.ID != in.TokenID || r.UsedAt != nil {
			continue
		}
		now := time.Now()
		r.UsedAt = &now
		for _, u := range e.users.all {
			if u.ID != in.UserID && domain.NormaliseEmail(u.Email) == in.NewEmail {
				return domain.EmailChangeAddressTaken, "", nil
			}
		}
		for _, u := range e.users.all {
			if u.ID == in.UserID {
				old := u.Email
				u.Email = in.NewEmail
				return domain.EmailChangeApplied, old, nil
			}
		}
	}
	return domain.EmailChangeTokenLost, "", nil
}

type emailMailer struct {
	mu    sync.Mutex
	links []string
	kinds []string
}

func (m *emailMailer) SendEmailChangeLink(_ context.Context, to, _, link, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.links = append(m.links, link)
	m.kinds = append(m.kinds, "link:"+to)
	return nil
}
func (m *emailMailer) SendEmailChangeRequested(_ context.Context, to, _, _, _, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.kinds = append(m.kinds, "requested:"+to)
	return nil
}
func (m *emailMailer) SendEmailChanged(_ context.Context, to, _, _, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.kinds = append(m.kinds, "changed:"+to)
	return nil
}

type emailRevoker struct{ n int }

func (r *emailRevoker) RevokeAllUserTokens(context.Context, uuid.UUID) error { r.n++; return nil }

func TestEmailChangeHTTP(t *testing.T) {
	const pw = "Old-Password-Still-Long-1"
	user := &domain.User{ID: uuid.New(), Email: "john@x.io", Username: "john", FullName: "John", IsActive: true, Password: "h:" + pw}
	other := &domain.User{ID: uuid.New(), Email: "taken@x.io", Username: "t", IsActive: true}
	users := &emailUsers{all: []*domain.User{user, other}}
	tokens := &emailTokens{users: users}
	mailer := &emailMailer{}
	revoker := &emailRevoker{}
	h := NewEmailChangeHandler(
		appauth.NewRequestEmailChangeUseCase(users, tokens, plainHasher{}, mailer),
		appauth.NewConfirmEmailChangeUseCase(users, tokens, revoker, mailer),
		"https://app.test", nil)

	app := fiber.New()
	app.Post("/auth/email/change", func(c *fiber.Ctx) error {
		if c.Get("X-No-Session") == "" {
			middleware.SetContext(c, &middleware.RequestContext{UserID: user.ID, OrganizationID: uuid.New()})
		}
		if c.Get("X-PAT") != "" {
			c.Locals("is_pat", true)
		}
		return c.Next()
	}, h.RequestChange)
	app.Post("/auth/email/confirm", h.ConfirmChange)

	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)

	var lastHeader http.Header
	call := func(path string, body map[string]string, headers map[string]string) (int, map[string]any, http.Header) {
		t.Helper()
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		res, err := app.Test(req, 5000)
		if err != nil {
			t.Fatal(err)
		}
		out, _ := io.ReadAll(res.Body)
		var m map[string]any
		_ = json.Unmarshal(out, &m)
		lastHeader = res.Header
		return res.StatusCode, m, res.Header
	}
	change := func(newEmail, password string) (int, map[string]any, http.Header) {
		return call("/auth/email/change", map[string]string{"new_email": newEmail, "current_password": password, "locale": "en"}, nil)
	}

	// 401 without a session; 403 for a personal access token.
	if code, _, _ := call("/auth/email/change", map[string]string{"new_email": "n@x.io", "current_password": pw}, map[string]string{"X-No-Session": "1"}); code != http.StatusUnauthorized {
		t.Fatalf("no session: want 401, got %d", code)
	}
	if code, _, _ := call("/auth/email/change", map[string]string{"new_email": "n@x.io", "current_password": pw}, map[string]string{"X-PAT": "1"}); code != http.StatusForbidden {
		t.Fatalf("PAT: want 403, got %d", code)
	}
	// Same status and shape as the password change.
	if code, body, _ := change("n@x.io", "wrong-password-here"); code != http.StatusForbidden || body["code"] != "wrong_current_password" {
		t.Fatalf("wrong password: %d %v", code, body)
	}
	if len(mailer.kinds) != 0 {
		t.Fatalf("a wrong password sends no mail: %v", mailer.kinds)
	}
	if code, body, _ := change("", pw); code != http.StatusBadRequest || body["code"] != "invalid_email" {
		t.Fatalf("empty: %d %v", code, body)
	}
	if code, body, _ := change("JOHN@x.io", pw); code != http.StatusBadRequest || body["code"] != "same_email" {
		t.Fatalf("same: %d %v", code, body)
	}
	if code, body, _ := change("Taken@x.io", pw); code != http.StatusConflict || body["code"] != "email_taken" {
		t.Fatalf("taken: %d %v", code, body)
	}

	// 202 pending, mails sent.
	if code, body, _ := change("new@x.io", pw); code != http.StatusAccepted || body["status"] != "pending" {
		t.Fatalf("success: %d %v", code, body)
	}
	if len(mailer.links) != 1 || !strings.HasPrefix(mailer.links[0], "https://app.test/confirm-email?token=") {
		t.Fatalf("link: %v", mailer.links)
	}
	secret := strings.TrimPrefix(mailer.links[0], "https://app.test/confirm-email?token=")

	// 429 with Retry-After on the sixth request of the hour.
	// The refused "taken" attempt above counted as the first of the hour.
	for i := 0; i < 3; i++ {
		if code, _, _ := change("new"+string(rune('a'+i))+"@x.io", pw); code != http.StatusAccepted {
			t.Fatalf("request %d: %d", i+2, code)
		}
	}
	code, body, hdr := change("sixth@x.io", pw)
	if code != http.StatusTooManyRequests || body["code"] != "rate_limited" || hdr.Get("Retry-After") != "3600" || body["retry_after"] != float64(3600) {
		t.Fatalf("sixth: %d %v %v", code, body, hdr)
	}
	// The first link died with the later requests: refused with the generic 400.
	if code, body, _ := call("/auth/email/confirm", map[string]string{"token": secret}, nil); code != http.StatusBadRequest || body["code"] != "invalid_token" {
		t.Fatalf("older link: %d %v", code, body)
	}

	// Confirm the latest link.
	last := strings.TrimPrefix(mailer.links[len(mailer.links)-1], "https://app.test/confirm-email?token=")
	code, body, _ = call("/auth/email/confirm", map[string]string{"token": last}, nil)
	if code != http.StatusOK || body["email"] != "newc@x.io" || body["sessions_revoked"] != true {
		t.Fatalf("confirm: %d %v", code, body)
	}
	// The browser's session cookies are cleared on success: the sessions are dead.
	cleared := map[string]bool{}
	for _, ck := range lastHeader.Values("Set-Cookie") {
		if strings.Contains(ck, "Max-Age=0") || strings.Contains(ck, "max-age=0") || strings.Contains(ck, "1970") || strings.Contains(strings.ToLower(ck), "expires=") {
			cleared[strings.SplitN(ck, "=", 2)[0]] = true
		}
	}
	for _, name := range []string{middleware.AccessTokenCookie, middleware.RefreshTokenCookie, middleware.CSRFCookie} {
		if !cleared[name] {
			t.Fatalf("cookie %s must be cleared on success, got %v", name, lastHeader.Values("Set-Cookie"))
		}
	}
	if revoker.n != 1 || user.Email != "newc@x.io" {
		t.Fatalf("revoked %d, email %s", revoker.n, user.Email)
	}
	// Used link, unknown link and empty token: one generic 400.
	for _, tok := range []string{last, "unknown", ""} {
		if code, body, _ := call("/auth/email/confirm", map[string]string{"token": tok}, nil); code != http.StatusBadRequest || body["code"] != "invalid_token" {
			t.Fatalf("token %q: %d %v", tok, code, body)
		}
	}

	// 409 when the address was taken after the request, token stays spent. The
	// hour's budget is spent, so age the earlier requests out of the window.
	for _, r := range tokens.rows {
		r.CreatedAt = time.Now().Add(-2 * time.Hour)
	}
	if code, _, _ := change("late@x.io", pw); code != http.StatusAccepted {
		t.Fatal("request late")
	}
	late := strings.TrimPrefix(mailer.links[len(mailer.links)-1], "https://app.test/confirm-email?token=")
	other.Email = "late@x.io"
	if code, body, _ := call("/auth/email/confirm", map[string]string{"token": late}, nil); code != http.StatusConflict || body["code"] != "email_taken" {
		t.Fatalf("taken meanwhile: %d %v", code, body)
	}
	if code, body, _ := call("/auth/email/confirm", map[string]string{"token": late}, nil); code != http.StatusBadRequest || body["code"] != "invalid_token" {
		t.Fatalf("spent after conflict: %d %v", code, body)
	}

	// No local password: same status and code as the password change.
	user.Password = ""
	if code, body, _ := change("sso@x.io", pw); code != http.StatusConflict || body["code"] != "no_local_password" {
		t.Fatalf("sso: %d %v", code, body)
	}

	for _, secret := range []string{pw, "wrong-password-here", secret, last, late} {
		if strings.Contains(logs.String(), secret) {
			t.Fatalf("a secret reached the logs: %q", secret)
		}
	}
}
