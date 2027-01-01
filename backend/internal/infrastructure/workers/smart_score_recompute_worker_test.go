// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package workers

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"

	"github.com/opendefender/openrisk/pkg/crq"
)

type recomputeTenants struct {
	ids []uuid.UUID
	err error
}

func (l recomputeTenants) ListTenantIDs(context.Context) ([]uuid.UUID, error) { return l.ids, l.err }

type fakeRecomputer struct {
	seen    []uuid.UUID
	failOn  uuid.UUID
	panicOn uuid.UUID
}

func (f *fakeRecomputer) Execute(_ context.Context, tenant uuid.UUID) (int, int, error) {
	f.seen = append(f.seen, tenant)
	if tenant == f.panicOn && tenant != uuid.Nil {
		panic("bad record")
	}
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

func TestSmartScoreRecomputeWorker_SurvivesAPanic(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	r := &fakeRecomputer{panicOn: a}
	w := NewSmartScoreRecomputeWorker(recomputeTenants{ids: []uuid.UUID{a, b}}, r, zerolog.Nop())
	assert.Equal(t, 2, w.Run(context.Background()), "the server stays up and the next tenant is done")
}

func TestStaticFXSource_OperatorRateSaysSo(t *testing.T) {
	since := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	table, err := StaticFXSource{XAFPerUSD: 560, Since: since}.Fetch(context.Background())
	assert.NoError(t, err)
	at, source := table.Origin(crq.CurrencyUSD)
	assert.Equal(t, crq.SourceOperator, source)
	assert.Equal(t, since, at, "not the date of the built-in table, nor of the last refresh")
	assert.Equal(t, 560.0, table.RateFor(crq.CurrencyUSD), "the operator's rate wins over the built-in one")
	_, source = table.Origin(crq.CurrencyEUR)
	assert.Equal(t, crq.SourceStatic, source)
}
