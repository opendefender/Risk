// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
)

// sessionLedger records the sessions whose access tokens were cut.
type sessionLedger struct {
	mu    sync.Mutex
	err   error
	calls map[string]int
	ttl   time.Duration
}

func (l *sessionLedger) BlacklistSession(_ context.Context, id string, ttl time.Duration) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.calls == nil {
		l.calls = map[string]int{}
	}
	l.calls[id]++
	l.ttl = ttl
	return l.err
}

func TestEndedSessions_End(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	ledger := &sessionLedger{}
	now, old := time.Now(), time.Now().Add(-time.Hour)
	NewEndedSessions(ledger).End(context.Background(),
		domain.EndedSession{ID: a, IssuedAt: now}, domain.EndedSession{ID: a, IssuedAt: old},
		domain.EndedSession{ID: uuid.Nil, IssuedAt: now}, domain.EndedSession{ID: b, IssuedAt: now},
		domain.EndedSession{ID: uuid.New(), IssuedAt: old})

	assert.Equal(t, map[string]int{a.String(): 1, b.String(): 1}, ledger.calls, "once per session that can hold a live access token")
	assert.Greater(t, ledger.ttl, AccessTokenTTL, "the entry outlives every access token of the session")

	var unwired *EndedSessions
	assert.NotPanics(t, func() { unwired.End(context.Background(), domain.EndedSession{ID: a, IssuedAt: now}) })
}

func TestEndedSessions_GivesUpWhenRedisIsDown(t *testing.T) {
	ledger := &sessionLedger{err: errors.New("redis down")}
	var many []domain.EndedSession
	for range 50 {
		many = append(many, domain.EndedSession{ID: uuid.New(), IssuedAt: time.Now()})
	}
	NewEndedSessions(ledger).End(context.Background(), many...)
	assert.Len(t, ledger.calls, maxEndFailures)
}

// Criterion 7: with Redis down the sessions still end, and the gap is logged.
func TestRevokeAllUserTokens_BlacklistDown(t *testing.T) {
	tm, db, _ := newTokenHarness(t)
	require.NoError(t, db.Exec(`CREATE TABLE users (id TEXT PRIMARY KEY, devices_revoked_at DATETIME, deleted_at DATETIME,
		email_unconfirmed_since DATETIME, unconfirmed_seen_at DATETIME)`).Error)
	tm.SetEndedSessions(NewEndedSessions(&sessionLedger{err: errors.New("redis down")}))
	ctx, user := context.Background(), uuid.New()
	pair, err := tm.GenerateTokenPair(ctx, user, uuid.New(), nil, nil, nil, DeviceContext{})
	require.NoError(t, err)

	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	require.NoError(t, tm.RevokeAllUserTokens(ctx, user))

	assert.Equal(t, int64(0), countTokens(t, db))
	assert.Contains(t, logs.String(), "1 of 1 revoked sessions")
	assert.NotContains(t, logs.String(), pair.AccessToken)
	assert.NotContains(t, logs.String(), pair.RefreshToken)
}

// The ids come from DELETE ... RETURNING, whose behaviour on Postgres sqlite
// cannot vouch for.
func TestRevokeAllUserTokens_EndsItsSessions_Postgres(t *testing.T) {
	tm, db := newPgTokenHarness(t)
	ledger := &sessionLedger{}
	tm.SetEndedSessions(NewEndedSessions(ledger))
	tm.SetOrgSessionResolver(func(_ context.Context, _, org uuid.UUID) (*SessionClaims, error) {
		return &SessionClaims{TenantID: org}, nil
	})
	ctx, user, other := context.Background(), uuid.New(), uuid.New()
	first, err := tm.GenerateTokenPair(ctx, user, uuid.New(), nil, nil, nil, DeviceContext{})
	require.NoError(t, err)
	_, err = tm.RefreshTokenPair(ctx, first.RefreshToken, DeviceContext{})
	require.NoError(t, err)
	for _, id := range []uuid.UUID{user, other} {
		_, err = tm.GenerateTokenPair(ctx, id, uuid.New(), nil, nil, nil, DeviceContext{})
		require.NoError(t, err)
	}
	var mine []string
	require.NoError(t, db.Raw(`SELECT DISTINCT family_id::text FROM refresh_tokens WHERE user_id = ?`, user).Scan(&mine).Error)
	require.Len(t, mine, 2)

	require.NoError(t, tm.RevokeAllUserTokens(ctx, user))

	var ended []string
	for id := range ledger.calls {
		ended = append(ended, id)
	}
	assert.ElementsMatch(t, mine, ended, "the user's sessions, and nobody else's")
	assert.Equal(t, int64(1), countTokens(t, db))
}
