// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/middleware"
)

// The PDF is the risk register. It needs the permission GET /risks needs.
func TestExportRisksPDF_RouteRequiresRisksRead(t *testing.T) {
	var bodies []string
	for _, r := range parseRegistrations(t, readMainGo(t)) {
		if r.method == http.MethodGet && r.path == "/export/pdf" {
			bodies = append(bodies, r.body)
		}
	}
	require.Len(t, bodies, 1, "expected exactly one GET /export/pdf registration in main.go")
	guard := strings.Index(bodies[0], `middleware.RequirePermission("risks:read")`)
	require.GreaterOrEqual(t, guard, 0, "GET /export/pdf is mounted without risks:read: %s", bodies[0])
	assert.Less(t, guard, strings.Index(bodies[0], "ExportRisksPDF"), "the guard must run before the handler")
}

func TestExportRisksPDF_PermissionDecision(t *testing.T) {
	cases := []struct {
		name  string
		perms []string
		want  int
	}{
		{"no permission", []string{}, http.StatusForbidden},
		{"another permission", []string{"assets:read"}, http.StatusForbidden},
		{"risks:read", []string{"risks:read"}, http.StatusOK},
		{"owner wildcard", []string{"*"}, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()
			app.Get("/export/pdf", func(c *fiber.Ctx) error {
				c.Locals("permissions", tc.perms)
				return c.Next()
			}, middleware.RequirePermission("risks:read"), func(c *fiber.Ctx) error {
				return c.SendStatus(http.StatusOK)
			})
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/export/pdf", nil), -1)
			require.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()
			assert.Equal(t, tc.want, resp.StatusCode)
		})
	}
}
