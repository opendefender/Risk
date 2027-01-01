// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeEmailState struct {
	ok  bool
	err error
}

func (f fakeEmailState) EmailConfirmed(context.Context, uuid.UUID) (bool, error) { return f.ok, f.err }

func TestRequireConfirmedEmail(t *testing.T) {
	for name, tc := range map[string]struct {
		reader   EmailConfirmationReader
		signedIn bool
		status   int
		code     string
	}{
		"confirmed":   {fakeEmailState{ok: true}, true, 200, ""},
		"unconfirmed": {fakeEmailState{}, true, 403, EmailNotConfirmedCode},
		"unreadable":  {fakeEmailState{ok: true, err: errors.New("db down")}, true, 503, EmailStatusUnavailableCode},
		"no session":  {fakeEmailState{ok: true}, false, 401, ""},
		"step off":    {nil, true, 200, ""},
	} {
		t.Run(name, func(t *testing.T) {
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error {
				if tc.signedIn {
					SetContext(c, &RequestContext{UserID: uuid.New(), OrganizationID: uuid.New()})
				}
				return c.Next()
			})
			app.Post("/invite", RequireConfirmedEmail(tc.reader), func(c *fiber.Ctx) error { return c.JSON(fiber.Map{}) })
			resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/invite", nil))
			require.NoError(t, err)
			defer resp.Body.Close()
			assert.Equal(t, tc.status, resp.StatusCode)
			var body struct{ Code string }
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
			assert.Equal(t, tc.code, body.Code)
		})
	}
}
