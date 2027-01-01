// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
)

const (
	// endedSessionTTL is how long an ended session is remembered: the life of an
	// access token, plus a margin for one minted while the revocation ran.
	endedSessionTTL = AccessTokenTTL + time.Minute
	// endSessionTimeout and maxEndFailures keep an unreachable Redis from holding
	// up a password reset. There is no limit on the whole: an intruder could open
	// enough sessions to outlast it.
	endSessionTimeout = 2 * time.Second
	maxEndFailures    = 3
)

// SessionBlacklist refuses the access tokens of a session. Satisfied by
// *pkg/auth.TokenBlacklistManager.
type SessionBlacklist interface {
	BlacklistSession(ctx context.Context, sessionID string, ttl time.Duration) error
}

// EndedSessions cuts the access tokens of revoked sessions (#2025).
//
// Deleting a refresh token only stops the next refresh: the access token in the
// device's hands stays valid until it expires. Every access token names its
// session (the sid claim, the refresh-token family), so recording that id is
// enough to refuse it on its next request.
type EndedSessions struct {
	blacklist SessionBlacklist
}

// NewEndedSessions builds it over the blacklist the auth middleware reads.
func NewEndedSessions(blacklist SessionBlacklist) *EndedSessions {
	return &EndedSessions{blacklist: blacklist}
}

// End refuses the access tokens of the given sessions. A nil receiver does
// nothing, for a caller wired without it.
//
// A failure is logged, not returned: the refresh tokens are already gone, and
// failing would tell the user that their password change did not happen. The
// access tokens then last until they expire. The blacklist check is fail-open on
// the same outage.
func (e *EndedSessions) End(ctx context.Context, sessions ...domain.EndedSession) {
	if e == nil || e.blacklist == nil || len(sessions) == 0 {
		return
	}
	// A session has one row per refresh, so the same id comes back many times.
	// One whose tokens are all older than an access token has nothing to cut.
	recent := map[uuid.UUID]bool{}
	for _, s := range sessions {
		if s.ID != uuid.Nil && time.Since(s.IssuedAt) < endedSessionTTL {
			recent[s.ID] = true
		}
	}
	done, failures := 0, 0
	var lastErr error
	for id := range recent {
		if err := e.endOne(ctx, id); err != nil {
			lastErr = err
			if failures++; failures == maxEndFailures {
				break
			}
			continue
		}
		failures = 0
		done++
	}
	if done < len(recent) {
		log.Printf("auth: %d of %d revoked sessions keep their access token until it expires: %v", len(recent)-done, len(recent), lastErr)
	}
}

func (e *EndedSessions) endOne(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, endSessionTimeout)
	defer cancel()
	return e.blacklist.BlacklistSession(ctx, id.String(), endedSessionTTL)
}
