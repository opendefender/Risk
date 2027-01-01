// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package asset

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAsset_Success(t *testing.T) {
	repo := &MockAssetRepository{}
	uc := NewCreateAssetUseCase(repo)
	tenantID := uuid.New()

	got, err := uc.Execute(context.Background(), tenantID, CreateAssetInput{
		Name: "Production-DB-01", Type: "Database", Criticality: domain.CriticalityHigh, Owner: "IT Dept",
	})

	require.NoError(t, err)
	assert.Equal(t, "Production-DB-01", got.Name)
	assert.Equal(t, tenantID, got.TenantID)
	assert.Equal(t, domain.CriticalityHigh, got.Criticality)
}

func TestCreateAsset_DefaultsCriticalityToMedium(t *testing.T) {
	repo := &MockAssetRepository{}
	uc := NewCreateAssetUseCase(repo)

	got, err := uc.Execute(context.Background(), uuid.New(), CreateAssetInput{Name: "Laptop-42"})

	require.NoError(t, err)
	assert.Equal(t, domain.CriticalityMedium, got.Criticality)
}

func TestCreateAsset_ValidationError(t *testing.T) {
	repo := &MockAssetRepository{}
	uc := NewCreateAssetUseCase(repo)

	_, err := uc.Execute(context.Background(), uuid.New(), CreateAssetInput{Name: ""})

	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrValidation)
}

// strictSchema refuses any bag, as a category with required details does.
type strictSchema struct{}

func (strictSchema) ValidateFor(context.Context, uuid.UUID, domain.AssetCategory, map[string]any) (domain.AssetAttributes, []domain.AttributeDef, error) {
	return nil, nil, domain.NewValidationError("legal_name is required")
}

// #1976: an asset can wait for its details, but not for its category — a vendor
// is an asset of category vendor, so without it the vendor register stays empty.
func TestCreateAsset_KeepsTheCategoryWithoutDetails(t *testing.T) {
	uc := NewCreateAssetUseCase(&MockAssetRepository{}).WithAttributeValidator(strictSchema{})
	in := CreateAssetInput{Name: "Orange CI", Type: "Supplier", Category: domain.CategoryVendor}

	got, err := uc.Execute(context.Background(), uuid.New(), in)
	require.NoError(t, err)
	assert.Equal(t, domain.CategoryVendor, got.Category)

	in.Attributes = map[string]any{}
	_, err = uc.Execute(context.Background(), uuid.New(), in)
	require.Error(t, err, "a bag that was sent must satisfy the schema")
}

func TestUpdateAsset_WithoutDetailsStaysSaveable(t *testing.T) {
	stored := domain.Asset{Name: "Orange CI", Category: domain.CategoryVendor}
	repo := &MockAssetRepository{
		getByIDFunc: func(_ context.Context, id, tid uuid.UUID) (*domain.Asset, error) {
			a := stored
			a.ID, a.TenantID = id, tid
			return &a, nil
		},
	}
	uc := NewUpdateAssetUseCase(repo).WithAttributeValidator(strictSchema{})
	name, category := "Orange Côte d'Ivoire", domain.CategoryVendor
	in := UpdateAssetInput{Name: &name, Category: &category}

	got, err := uc.Execute(context.Background(), uuid.New(), uuid.New(), uuid.New(), in)
	require.NoError(t, err)
	assert.Equal(t, name, got.Asset.Name)

	stored.Attributes = domain.AssetAttributes{"country": "CI"}
	_, err = uc.Execute(context.Background(), uuid.New(), uuid.New(), uuid.New(), in)
	require.Error(t, err, "details already stored are still checked")
}
