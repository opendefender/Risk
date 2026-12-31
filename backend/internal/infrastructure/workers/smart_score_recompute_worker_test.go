// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package workers

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

type recomputeTenants struct {
	ids []uuid.UUID
	err error
}

func (l recomputeTenants) ListTenantIDs(context.Context) ([]uuid.UUID, error) { return l.ids, l.err }

type fakeRecomputer struct {
	seen   []uuid.UUID
	failOn uuid.UUID
}

func (f *fakeRecomputer) Execute(_ context.Context, tenant uuid.UUID) (int, int, error) {
	f.seen = append(f.seen, tenant)
	if tenant == f.failOn {
		return 0, 0, errors.New("db down")
	}
	return 2, 0, nil
}

func TestSmartScoreRecomputeWorker_Run(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	r := &fakeRecomputer{failOn: b}
	w := NewSmartScoreRecomputeWorker(recomputeTenants{ids: []uuid.UUID{a, b, c}}, r, zerolog.Nop())
	assert.Equal(t, 4, w.Run(context.Background()))
	assert.Equal(t, []uuid.UUID{a, b, c}, r.seen, "one failing tenant does not stop the others")

	assert.Zero(t, NewSmartScoreRecomputeWorker(recomputeTenants{err: errors.New("db down")}, r, zerolog.Nop()).Run(context.Background()))
}
