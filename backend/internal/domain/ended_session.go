// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"time"

	"github.com/google/uuid"
)

// EndedSession is a revoked session, with the date of one of its refresh tokens.
// An access token is minted with each, so the latest date says whether one can
// still be valid.
type EndedSession struct {
	ID       uuid.UUID
	IssuedAt time.Time
}
