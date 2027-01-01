// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package workers

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/testsupport/systemrisktest"
	"github.com/opendefender/openrisk/pkg/events"
	"github.com/opendefender/openrisk/pkg/scoring"
)

type busMessage struct{ channel, payload string }

// fakeBus keeps what is published, so a test can deliver it back to the worker.
type fakeBus struct{ queue []busMessage }

func (b *fakeBus) Publish(_ context.Context, channel string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	b.queue = append(b.queue, busMessage{channel, string(data)})
	return nil
}

func (b *fakeBus) Subscribe(context.Context, ...string) *goredis.PubSub { return nil }

// drain delivers every message, and those they cause, and returns the channels seen.
func (b *fakeBus) drain(w *ScoreWorker) []string {
	var seen []string
	for len(b.queue) > 0 {
		m := b.queue[0]
		b.queue = b.queue[1:]
		seen = append(seen, m.channel)
		w.handle(context.Background(), m.channel, m.payload)
	}
	return seen
}

func seedLinkedRisk(t *testing.T, db *gorm.DB, tenant uuid.UUID, crits ...domain.AssetCriticality) (uuid.UUID, []uuid.UUID) {
	t.Helper()
	r := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: "r", Name: "r", Probability: 0.9, Impact: 7}
	var ids []uuid.UUID
	for _, c := range crits {
		a := &domain.Asset{ID: uuid.New(), TenantID: tenant, Name: "a", Type: "Server", Criticality: c}
		require.NoError(t, db.Create(a).Error)
		r.Assets = append(r.Assets, a)
		ids = append(ids, a.ID)
	}
	b, err := scoring.NewEngine().Breakdown(r.Probability, r.Impact, domain.RiskAssetCriticality(crits), nil)
	require.NoError(t, err)
	r.Score, r.Criticality = b.Score, domain.CriticalityLevel(b.Criticality)
	require.NoError(t, repository.NewGormRiskAssetStore(db).SaveWithAssets(context.Background(), r, r.Assets, true))
	return r.ID, ids
}

// BUG-012 / #2016, from the deletion to the stored score.
func TestScoreWorker_AssetDeleted_RescoresItsRisks(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		linked []domain.AssetCriticality
		before float64
		after  float64
		level  domain.CriticalityLevel
	}{
		"the only asset":   {[]domain.AssetCriticality{domain.CriticalityLow}, 3.15, 6.3, "high"},
		"one asset of two": {[]domain.AssetCriticality{domain.CriticalityLow, domain.CriticalityHigh}, 9.45, 15.75, "critical"},
		"a critical asset": {[]domain.AssetCriticality{domain.CriticalityCritical}, 18.9, 6.3, "high"},
	} {
		t.Run(name, func(t *testing.T) {
			db := systemrisktest.SQLite(t)
			repo := repository.NewGormRiskRepository(db)
			tenant, other := uuid.New(), uuid.New()
			riskID, assets := seedLinkedRisk(t, db, tenant, tc.linked...)
			foreignID, _ := seedLinkedRisk(t, db, other, domain.CriticalityLow)

			bus, sink := &fakeBus{}, &captureAppender{}
			w := (&ScoreWorker{redis: bus, engine: scoring.NewEngine(), riskRepo: repo, logger: zerolog.Nop()}).WithAudit(sink)

			before, err := repo.GetByID(ctx, riskID, tenant)
			require.NoError(t, err)
			require.InDelta(t, tc.before, before.Score, 1e-9)

			require.NoError(t, repository.NewGormAssetRepository(db).Delete(ctx, assets[0], tenant))
			NewAssetEventPublisher(bus, zerolog.Nop()).AssetsDeleted(ctx, tenant, assets[:1])
			seen := bus.drain(w)

			assert.Equal(t, []string{events.AssetDeleted, events.RiskUpdated, events.RiskScoreUpdated}, seen)
			got, err := repo.GetByID(ctx, riskID, tenant)
			require.NoError(t, err)
			assert.InDelta(t, tc.after, got.Score, 1e-9)
			assert.Equal(t, tc.level, got.Criticality)

			working, err := risk.NewGetScoreWorkingUseCase(repo, nil, scoring.NewEngine()).Execute(ctx, tenant, riskID, false)
			require.NoError(t, err)
			assert.True(t, working.Consistent, "the score detail shows no mismatch")

			require.Len(t, sink.got, 1, "the change is journaled")
			assert.Equal(t, riskID.String(), sink.got[0].EntityID)

			foreign, err := repo.GetByID(ctx, foreignID, other)
			require.NoError(t, err)
			assert.InDelta(t, 3.15, foreign.Score, 1e-9, "another tenant's risk is unchanged")
		})
	}
}

func TestScoreWorker_AssetDeleted_OtherTenantOrMalformedDoesNothing(t *testing.T) {
	db := systemrisktest.SQLite(t)
	_, assets := seedLinkedRisk(t, db, uuid.New(), domain.CriticalityLow)
	bus := &fakeBus{}
	w := &ScoreWorker{redis: bus, engine: scoring.NewEngine(), riskRepo: repository.NewGormRiskRepository(db), logger: zerolog.Nop()}

	NewAssetEventPublisher(bus, zerolog.Nop()).AssetsDeleted(context.Background(), uuid.New(), assets)
	assert.Equal(t, []string{events.AssetDeleted}, bus.drain(w))

	for _, payload := range []string{`{`, `{"asset_ids":["x"],"tenant_id":"y"}`, `{"asset_ids":["x"],"tenant_id":"` + uuid.NewString() + `"}`, `{"asset_ids":["` + uuid.NewString() + `"]}`} {
		w.handle(context.Background(), events.AssetDeleted, payload)
	}
	assert.Empty(t, bus.queue)
}

// A batch that empties a risk rescores it once, not once per asset.
func TestScoreWorker_AssetsDeletedInABatch_RescoreEachRiskOnce(t *testing.T) {
	ctx := context.Background()
	db := systemrisktest.SQLite(t)
	repo := repository.NewGormRiskRepository(db)
	tenant := uuid.New()
	riskID, assets := seedLinkedRisk(t, db, tenant, domain.CriticalityLow, domain.CriticalityLow)
	bus := &fakeBus{}
	w := &ScoreWorker{redis: bus, engine: scoring.NewEngine(), riskRepo: repo, logger: zerolog.Nop()}

	_, err := repository.NewAssetBulkStore(db).DeleteBulk(ctx, tenant, assets)
	require.NoError(t, err)
	NewAssetEventPublisher(bus, zerolog.Nop()).AssetsDeleted(ctx, tenant, assets)

	assert.Equal(t, []string{events.AssetDeleted, events.RiskUpdated, events.RiskScoreUpdated}, bus.drain(w))
	got, err := repo.GetByID(ctx, riskID, tenant)
	require.NoError(t, err)
	assert.InDelta(t, 6.3, got.Score, 1e-9)
}
