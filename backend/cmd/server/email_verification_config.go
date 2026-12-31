// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/email"
)

// emailVerificationConfig says whether sign-ups must confirm their address
// (#1869, D-181) and when an account that never does is erased.
type emailVerificationConfig struct {
	Enforced bool
	// PurgeAfter is zero when never-confirmed accounts are kept.
	PurgeAfter time.Duration
	reason     string
}

// Describe is the boot log line: no secret, no address.
func (c emailVerificationConfig) Describe() string {
	if !c.Enforced {
		return "off (" + c.reason + ")"
	}
	if c.PurgeAfter == 0 {
		return "on, never-confirmed accounts are kept"
	}
	return fmt.Sprintf("on, never-confirmed accounts nobody uses any more are erased after %d days", int(c.PurgeAfter/(24*time.Hour)))
}

// loadEmailVerificationConfig reads EMAIL_VERIFICATION (auto | off) and
// EMAIL_VERIFICATION_PURGE_DAYS.
//
// auto, the default, enforces the step only over real SMTP. The logging
// transport withholds the body, so its link can never be opened, and an install
// with no transport sends nothing: enforcing there would lock every new account
// out of inviting and exporting for good. An unknown value stops the boot: a
// typo in "off" must not silently mean the opposite.
func loadEmailVerificationConfig(getenv func(string) string, mailMode string) (emailVerificationConfig, error) {
	days := domain.UnconfirmedAccountPurgeDays
	if raw := strings.TrimSpace(getenv("EMAIL_VERIFICATION_PURGE_DAYS")); raw != "" {
		n, err := strconv.Atoi(raw)
		notice := int(domain.UnconfirmedAccountNotice / (24 * time.Hour))
		if err != nil || n < 0 || (n > 0 && n <= notice) {
			return emailVerificationConfig{}, fmt.Errorf("EMAIL_VERIFICATION_PURGE_DAYS must be 0 (never) or more than %d, got %q", notice, raw)
		}
		days = n
	}
	switch strings.ToLower(strings.TrimSpace(getenv("EMAIL_VERIFICATION"))) {
	case "", "auto":
	case "off":
		return emailVerificationConfig{reason: "EMAIL_VERIFICATION=off"}, nil
	default:
		return emailVerificationConfig{}, fmt.Errorf("EMAIL_VERIFICATION must be auto or off, got %q", getenv("EMAIL_VERIFICATION"))
	}
	if mailMode != email.ModeSMTP {
		return emailVerificationConfig{reason: "no SMTP transport"}, nil
	}
	return emailVerificationConfig{Enforced: true, PurgeAfter: time.Duration(days) * 24 * time.Hour}, nil
}
