// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

// InitialAdmin is what both the boot seed and the setup page create: the first
// administrator and the organisation they own (#1917).
type InitialAdmin struct {
	// Email is already normalised and validated.
	Email string
	// FullName and OrganizationName default when empty.
	FullName         string
	PasswordHash     string
	OrganizationName string
}
