// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package workers

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/opendefender/openrisk/pkg/events"
)

// AssetEventPublisher implements domain.AssetDeletionNotifier: it publishes
// asset.deleted, which the ScoreWorker answers by rescoring the linked risks.
type AssetEventPublisher struct {
	bus    EventBus
	logger zerolog.Logger
}

// NewAssetEventPublisher wires the publisher.
func NewAssetEventPublisher(bus EventBus, logger zerolog.Logger) *AssetEventPublisher {
	return &AssetEventPublisher{bus: bus, logger: logger}
}

// AssetsDeleted publishes one event per asset. The deletion is already
// committed, so a failure is logged and the other assets are still announced.
func (p *AssetEventPublisher) AssetsDeleted(ctx context.Context, tenantID uuid.UUID, assetIDs []uuid.UUID) {
	// The client may hang up as soon as the deletion is done; the risks still
	// have to be rescored.
	ctx = context.WithoutCancel(ctx)
	now := time.Now().UTC().Format(time.RFC3339)
	for _, id := range assetIDs {
		if err := p.bus.Publish(ctx, events.AssetDeleted, events.AssetDeletedEvent{
			AssetID: id.String(), TenantID: tenantID.String(), DeletedAt: now,
		}); err != nil {
			p.logger.Error().
				Err(err).
				Str("asset_id", id.String()).
				Str("tenant_id", tenantID.String()).
				Msg("asset deleted, but its risks could not be queued for rescoring")
		}
	}
}
