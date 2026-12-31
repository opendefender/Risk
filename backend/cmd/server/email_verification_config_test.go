// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/infrastructure/email"
)

func TestLoadEmailVerificationConfig(t *testing.T) {
	const day = 24 * time.Hour
	for name, tc := range map[string]struct {
		value, days, mode string
		enforced          bool
		purge             time.Duration
		fails             bool
	}{
		"smtp by default":            {"", "", email.ModeSMTP, true, 30 * day, false},
		"no mail server":             {"auto", "", email.ModeDisabled, false, 0, false},
		"logged mail has no link":    {"", "", email.ModeLog, false, 0, false},
		"turned off":                 {" OFF ", "", email.ModeSMTP, false, 0, false},
		"kept for ever":              {"", "0", email.ModeSMTP, true, 0, false},
		"longer":                     {"", "90", email.ModeSMTP, true, 90 * day, false},
		"shorter than the notice":    {"", "7", email.ModeSMTP, false, 0, true},
		"a typo must not enforce":    {"offf", "", email.ModeSMTP, false, 0, true},
		"a number is asked for":      {"", "month", email.ModeSMTP, false, 0, true},
		"negative is not 'for ever'": {"", "-1", email.ModeSMTP, false, 0, true},
	} {
		t.Run(name, func(t *testing.T) {
			env := map[string]string{"EMAIL_VERIFICATION": tc.value, "EMAIL_VERIFICATION_PURGE_DAYS": tc.days}
			got, err := loadEmailVerificationConfig(func(k string) string { return env[k] }, tc.mode)
			if tc.fails {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.enforced, got.Enforced)
			assert.Equal(t, tc.purge, got.PurgeAfter)
		})
	}
}

// Every route that invites, exports or mints an API token carries the guard, and
// a new export route cannot be added without deciding (#1869).
func TestConfirmedEmailGuardsInvitationsExportsAndTokens(t *testing.T) {
	src, err := os.ReadFile("main.go")
	require.NoError(t, err)
	guarded := 0
	for _, line := range strings.Split(strings.ReplaceAll(string(src), ",\n\t\t", ", "), "\n") {
		route := strings.TrimSpace(line)
		if !strings.HasPrefix(route, "protected.") && !strings.HasPrefix(route, "api.") && !strings.HasPrefix(route, "rbacUsers.") {
			continue
		}
		if !strings.Contains(route, ".Get(\"") && !strings.Contains(route, ".Post(\"") && !strings.Contains(route, ".Put(\"") {
			continue
		}
		path := strings.SplitN(route, "\"", 3)[1]
		must := path == "/auth/pat" && strings.Contains(route, ".Post(") ||
			strings.HasPrefix(path, "/organization/invitations") && strings.Contains(route, ".Post(") ||
			strings.HasSuffix(path, "/export") || strings.HasSuffix(path, "/pdf") ||
			strings.HasSuffix(path, "/report") && strings.Contains(route, ".Get(") ||
			strings.HasPrefix(path, "/reports/") && strings.HasSuffix(path, "/download")
		// Whatever adds an account, mails somebody outside, or issues a machine's
		// credential, whichever door it uses.
		outward := map[string]bool{
			`protected.Post("/users"`: true, `rbacUsers.Post(""`: true,
			`protected.Post("/vendors/:id/assessments"`: true, `protected.Post("/vendor-assessments/:id/resend"`: true,
			`protected.Put("/automation/channels"`: true, `protected.Post("/automation/channels/test"`: true,
			`protected.Post("/scanner/configs/:id/registration-token"`: true,
		}
		must = must || outward[strings.SplitN(route, ",", 2)[0]]
		if !must {
			continue
		}
		guarded++
		assert.Contains(t, route, "confirmedEmail", path)
	}
	assert.Equal(t, 19, guarded)
}
