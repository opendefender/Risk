// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The answer follows ?locale, then the language the interface sends, then
// French (#1989).
func TestLocale_FollowsTheInterfaceLanguage(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString(locale(c, "")) })

	for _, tc := range []struct{ target, header, want string }{
		{"/", "en", "en"},
		{"/", "fr", "fr"},
		{"/", "", "fr"},
		{"/", "en-US,en;q=0.9", "en"},
		{"/?locale=fr", "en", "fr"},
		{"/?locale=en", "fr", "en"},
	} {
		req := httptest.NewRequest("GET", tc.target, nil)
		if tc.header != "" {
			req.Header.Set("Accept-Language", tc.header)
		}
		resp, err := app.Test(req)
		require.NoError(t, err)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		assert.Equal(t, tc.want, string(body), "%s with %q", tc.target, tc.header)
	}
}
