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

// publishTimeout bounds the wait on a slow Redis: the caller's request is
// still open.
const publishTimeout = 3 * time.Second

// AssetsDeleted publishes one event for the whole batch. The deletion is
// already committed, so a failure is logged and not returned.
func (p *AssetEventPublisher) AssetsDeleted(ctx context.Context, tenantID uuid.UUID, assetIDs []uuid.UUID) {
	if len(assetIDs) == 0 {
		return
	}
	// The client may hang up as soon as the deletion is done; the risks still
	// have to be rescored.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), publishTimeout)
	defer cancel()

	ids := make([]string, len(assetIDs))
	for i, id := range assetIDs {
		ids[i] = id.String()
	}
	if err := p.bus.Publish(ctx, events.AssetDeleted, events.AssetDeletedEvent{
		AssetIDs: ids, TenantID: tenantID.String(), DeletedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		p.logger.Error().
			Err(err).
			Strs("asset_ids", ids).
			Str("tenant_id", tenantID.String()).
			Msg("assets deleted, but their risks could not be queued for rescoring")
	}
}
