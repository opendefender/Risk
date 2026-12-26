// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
	pkgscoring "github.com/opendefender/openrisk/pkg/scoring"
)

// OpenSystemRiskUseCase opens a risk the product proposes by itself (threat
// match, vulnerability rule, automation). The caller decides the terms and the
// state; score, band, level and asset link are decided here, the same way as
// for a risk a person creates (#1748).
type OpenSystemRiskUseCase struct {
	assets RiskAssetStore
	engine pkgscoring.Engine
}

// NewOpenSystemRiskUseCase creates an OpenSystemRiskUseCase.
func NewOpenSystemRiskUseCase(assets RiskAssetStore, engine pkgscoring.Engine) *OpenSystemRiskUseCase {
	return &OpenSystemRiskUseCase{assets: assets, engine: engine}
}

// Execute scores r and writes it for tenantID, linked to assetID when given.
// An asset the tenant does not have (foreign, deleted or unknown) returns
// domain.ErrNotFound and nothing is written.
func (uc *OpenSystemRiskUseCase) Execute(ctx context.Context, tenantID uuid.UUID, r *domain.Risk, assetID *uuid.UUID) error {
	if tenantID == uuid.Nil {
		return domain.NewForbiddenError("no tenant in context")
	}
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	r.TenantID, r.OrganizationID = tenantID, tenantID
	// The link comes from assetID alone, once it has been resolved.
	r.AssetID, r.Assets = nil, nil
	// risks.impact is numeric(5,1): score the value the row will hold.
	r.Impact = math.Round(r.Impact*10) / 10

	if assetID != nil {
		found, err := uc.assets.FindByIDs(ctx, tenantID, []uuid.UUID{*assetID})
		if err != nil {
			return domain.NewInternalError(fmt.Sprintf("failed to resolve the asset: %v", err))
		}
		if len(found) == 0 {
			return domain.NewNotFoundError("asset", *assetID)
		}
		id := found[0].ID
		r.AssetID, r.Assets = &id, found
	}

	if err := applyScore(uc.engine, r); err != nil {
		return err
	}
	r.Level = strings.ToUpper(string(r.Criticality))

	if err := uc.assets.SaveWithAssets(ctx, r, r.Assets, true); err != nil {
		return domain.NewInternalError(fmt.Sprintf("failed to create risk: %v", err))
	}
	return nil
}
