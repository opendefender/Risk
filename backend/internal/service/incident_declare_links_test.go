// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/sqliteschema"
)

// #1878: asset_ids follow the risk_ids rule, and the reporter reads as a name.

func newIncidentDeclareDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := newIncidentRiskDB(t)
	require.NoError(t, db.Exec(`CREATE TABLE assets (id TEXT PRIMARY KEY)`).Error)
	require.NoError(t, sqliteschema.Reconcile(db, "assets", &domain.Asset{}))
	require.NoError(t, db.Exec(`CREATE TABLE users (id TEXT PRIMARY KEY)`).Error)
	require.NoError(t, sqliteschema.Reconcile(db, "users", &domain.User{}))
	return db
}

func seedOwnedAsset(t *testing.T, db *gorm.DB, tenant uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO assets (id, tenant_id, name) VALUES (?, ?, ?)`, id, tenant, "a").Error)
	return id
}

func seedUser(t *testing.T, db *gorm.DB, email, fullName string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, email, username, full_name) VALUES (?, ?, ?, ?)`,
		id, email, email, fullName).Error)
	return id
}

func TestCreateIncident_AssetIDs_Success(t *testing.T) {
	db := newIncidentDeclareDB(t)
	tenant := uuid.New()
	a, b := seedOwnedAsset(t, db, tenant), seedOwnedAsset(t, db, tenant)
	svc := NewIncidentService(db)

	inc, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{
		Title: "i", Severity: "high", AssetIDs: []string{a.String(), b.String(), a.String()},
	})
	require.NoError(t, err)

	var stored domain.Incident
	require.NoError(t, db.First(&stored, inc.ID).Error)
	require.Equal(t, domain.StringList{a.String(), b.String()}, stored.AssetIDs)
}

func TestCreateIncident_AssetIDs_NotFound_ForeignAndUnknownAlike(t *testing.T) {
	db := newIncidentDeclareDB(t)
	tenant, other := uuid.New(), uuid.New()
	own, foreign := seedOwnedAsset(t, db, tenant), seedOwnedAsset(t, db, other)
	svc := NewIncidentService(db)
	create := func(ids ...string) error {
		_, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "i", Severity: "high", AssetIDs: ids})
		return err
	}

	errForeign := create(foreign.String())
	errMixed := create(own.String(), foreign.String())
	errUnknown := create(uuid.NewString())
	for _, err := range []error{errForeign, errMixed, errUnknown} {
		require.ErrorIs(t, err, domain.ErrNotFound)
		require.Equal(t, domain.MessageFromError(errUnknown), domain.MessageFromError(err))
	}
	require.ErrorIs(t, create("not-a-uuid"), domain.ErrValidation)
	require.EqualValues(t, 0, incidentCount(t, db), "no incident is created on a refusal")
}

func TestCreateIncident_AssetIDs_Unauthorized(t *testing.T) {
	db := newIncidentDeclareDB(t)
	tenant := uuid.New()
	own := seedOwnedAsset(t, db, tenant)
	svc := NewIncidentService(db)

	for _, tenantID := range []string{"", "not-a-uuid", uuid.Nil.String()} {
		_, err := svc.CreateIncident(context.Background(), tenantID, domain.IncidentCreateRequest{Title: "i", Severity: "high", AssetIDs: []string{own.String()}})
		require.ErrorIs(t, err, domain.ErrUnauthorized, "tenant %q", tenantID)
	}
	require.EqualValues(t, 0, incidentCount(t, db))
}

func TestIncidentReporterName_Success(t *testing.T) {
	db := newIncidentDeclareDB(t)
	tenant := uuid.New()
	named := seedUser(t, db, "amina@example.test", "Amina Diallo")
	unnamed := seedUser(t, db, "paul@example.test", "")
	svc := NewIncidentService(db)

	created, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "i", Severity: "high", ReportedBy: named.String()})
	require.NoError(t, err)
	require.Equal(t, "Amina Diallo", created.ReporterName)

	_, err = svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "j", Severity: "low", ReportedBy: unnamed.String()})
	require.NoError(t, err)

	got, err := svc.GetIncident(tenant.String(), created.ID)
	require.NoError(t, err)
	require.Equal(t, "Amina Diallo", got.ReporterName)
	require.False(t, got.ReporterDeleted)

	list, _, err := svc.ListIncidents(tenant.String(), domain.IncidentQuery{})
	require.NoError(t, err)
	byTitle := map[string]domain.Incident{}
	for _, inc := range list {
		byTitle[inc.Title] = inc
	}
	require.Equal(t, "Amina Diallo", byTitle["i"].ReporterName)
	require.Equal(t, "paul@example.test", byTitle["j"].ReporterName, "no full name falls back to the email")
}

func TestIncidentReporterName_NotFound_FlaggedDeleted(t *testing.T) {
	db := newIncidentDeclareDB(t)
	tenant := uuid.New()
	svc := NewIncidentService(db)

	gone, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "i", Severity: "high", ReportedBy: uuid.NewString()})
	require.NoError(t, err)
	got, err := svc.GetIncident(tenant.String(), gone.ID)
	require.NoError(t, err)
	require.Empty(t, got.ReporterName)
	require.True(t, got.ReporterDeleted)

	// A legacy free-text reporter is neither resolved nor flagged.
	legacy, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "j", Severity: "high", ReportedBy: "demo@opendefender.io"})
	require.NoError(t, err)
	got, err = svc.GetIncident(tenant.String(), legacy.ID)
	require.NoError(t, err)
	require.Empty(t, got.ReporterName)
	require.False(t, got.ReporterDeleted)
}

func TestIncidentReporterName_Unauthorized_OtherTenantIncidentUnreadable(t *testing.T) {
	db := newIncidentDeclareDB(t)
	tenant, other := uuid.New(), uuid.New()
	reporter := seedUser(t, db, "amina@example.test", "Amina Diallo")
	svc := NewIncidentService(db)

	inc, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "i", Severity: "high", ReportedBy: reporter.String()})
	require.NoError(t, err)

	// The name is only ever resolved on an incident read under its own tenant.
	_, err = svc.GetIncident(other.String(), inc.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	list, total, err := svc.ListIncidents(other.String(), domain.IncidentQuery{})
	require.NoError(t, err)
	require.Zero(t, total)
	require.Empty(t, list)
}
