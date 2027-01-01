// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package bulk

import (
	"context"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
)

// AnnounceDeletedAssets tells the notifier which assets a batch deleted, once it
// is committed and journaled, so their linked risks are rescored (#2016).
func AnnounceDeletedAssets(n domain.AssetDeletionNotifier) AfterApply {
	return func(ctx context.Context, caller Caller, change domain.BulkChange, mutations []domain.BulkMutation) {
		if change.Action != domain.BulkActionDelete {
			return
		}
		ids := make([]uuid.UUID, len(mutations))
		for i, m := range mutations {
			ids[i] = m.ID
		}
		n.AssetsDeleted(ctx, caller.TenantID, ids)
	}
}
