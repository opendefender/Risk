// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package samlsp

import (
	"sync"
	"time"

	"github.com/crewjam/saml"
)

// replayCache remembers accepted assertions until they expire.
//
// It is the second barrier. The first is that a response must answer a request
// whose record is deleted on first use, and that record lives in the same
// process, so a replay sent to another replica finds no request there either.
// Only verified assertions reach it, so an attacker cannot make it grow.
type replayCache struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

func newReplayCache() *replayCache { return &replayCache{seen: map[string]time.Time{}} }

// Consume implements saml.AssertionReplayCache.
func (r *replayCache) Consume(id string, expiresAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	for k, exp := range r.seen {
		if now.After(exp) {
			delete(r.seen, k)
		}
	}
	if _, used := r.seen[id]; used {
		return saml.ErrAssertionReplayed
	}
	r.seen[id] = expiresAt
	return nil
}
