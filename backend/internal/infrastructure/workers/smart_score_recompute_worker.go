// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package workers

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// SmartScoreRecomputer brings one tenant's stored smart scores to the current
// version of the model.
type SmartScoreRecomputer interface {
	Execute(ctx context.Context, tenantID uuid.UUID) (done, failed int, err error)
}

// SmartScoreRecomputeWorker runs once per boot: after a release that changes the
// SmartScore model it recomputes every stored score, tenant by tenant. With
// nothing outdated it costs one indexed query per tenant.
type SmartScoreRecomputeWorker struct {
	tenants    TenantIDLister
	recomputer SmartScoreRecomputer
	logger     zerolog.Logger
}

func NewSmartScoreRecomputeWorker(tenants TenantIDLister, recomputer SmartScoreRecomputer, logger zerolog.Logger) *SmartScoreRecomputeWorker {
	return &SmartScoreRecomputeWorker{tenants: tenants, recomputer: recomputer, logger: logger}
}

// Run recomputes every tenant once. One tenant failing never stops the others.
func (w *SmartScoreRecomputeWorker) Run(ctx context.Context) int {
	ids, err := w.tenants.ListTenantIDs(ctx)
	if err != nil {
		w.logger.Warn().Err(err).Msg("smart score recompute: could not list tenants")
		return 0
	}
	total := 0
	for _, id := range ids {
		if ctx.Err() != nil {
			return total
		}
		done, failed, err := w.recompute(ctx, id)
		total += done
		if err != nil || failed > 0 {
			w.logger.Warn().Err(err).Int("failed", failed).Str("tenant_id", id.String()).
				Msg("smart score recompute: some scores keep the previous model")
		}
		if done > 0 {
			w.logger.Info().Int("recomputed", done).Str("tenant_id", id.String()).
				Msg("smart score recompute: scores brought to the current model")
		}
	}
	return total
}

// recompute turns a panic into that tenant's error: this runs in the server
// process, at every boot, so one bad record must not take the others down.
func (w *SmartScoreRecomputeWorker) recompute(ctx context.Context, id uuid.UUID) (done, failed int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return w.recomputer.Execute(ctx, id)
}
