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
)

// #1933: links can be changed from the incident sheet, every id is the
// tenant's, each change is in the timeline, and the incidents of a risk, an
// asset or a control can be listed.

func newIncidentLinksDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := newIncidentDeclareDB(t)
	require.NoError(t, db.Exec(`CREATE TABLE controls (id TEXT PRIMARY KEY, tenant_id TEXT, name TEXT, deleted_at DATETIME)`).Error)
	return db
}

func seedNamedRisk(t *testing.T, db *gorm.DB, tenant uuid.UUID, title string) uuid.UUID {
	t.Helper()
	r := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: title}
	require.NoError(t, db.Create(r).Error)
	return r.ID
}

func seedNamedAsset(t *testing.T, db *gorm.DB, tenant uuid.UUID, name string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO assets (id, tenant_id, name) VALUES (?, ?, ?)`, id, tenant, name).Error)
	return id
}

func seedControl(t *testing.T, db *gorm.DB, tenant uuid.UUID, name string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO controls (id, tenant_id, name) VALUES (?, ?, ?)`, id, tenant, name).Error)
	return id
}

func ids(list ...uuid.UUID) *[]string {
	out := make([]string, 0, len(list))
	for _, id := range list {
		out = append(out, id.String())
	}
	return &out
}

func timelineMessages(t *testing.T, db *gorm.DB, incidentID uint) []string {
	t.Helper()
	var rows []domain.IncidentTimeline
	require.NoError(t, db.Where("incident_id = ? AND event_type = ?", incidentID, "link_change").Order("id").Find(&rows).Error)
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Message)
	}
	return out
}

func TestUpdateIncidentLinks_Success(t *testing.T) {
	db := newIncidentLinksDB(t)
	tenant := uuid.New()
	risk := seedNamedRisk(t, db, tenant, "Fraude au virement")
	asset := seedNamedAsset(t, db, tenant, "srv-facturation")
	control := seedControl(t, db, tenant, "Revue des accès")
	svc := NewIncidentService(db)
	actor := uuid.NewString()

	inc, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "i", Severity: "high"})
	require.NoError(t, err)

	got, err := svc.UpdateIncidentLinks(tenant.String(), inc.ID, domain.IncidentLinksUpdateRequest{
		RiskIDs: ids(risk), AssetIDs: ids(asset), ControlIDs: ids(control),
	}, actor)
	require.NoError(t, err)
	require.Equal(t, domain.StringList{risk.String()}, got.RiskIDs)
	require.Equal(t, domain.StringList{control.String()}, got.ControlIDs)
	require.NotNil(t, got.Links)
	require.Equal(t, []domain.IncidentLink{{ID: risk.String(), Label: "Fraude au virement"}}, got.Links.Risks)
	require.Equal(t, []domain.IncidentLink{{ID: asset.String(), Label: "srv-facturation"}}, got.Links.Assets)
	require.Equal(t, []domain.IncidentLink{{ID: control.String(), Label: "Revue des accès"}}, got.Links.Controls)
	require.Equal(t, []string{
		"Linked risk: Fraude au virement",
		"Linked asset: srv-facturation",
		"Linked control: Revue des accès",
	}, timelineMessages(t, db, inc.ID))

	var actors []string
	require.NoError(t, db.Model(&domain.IncidentTimeline{}).Where("event_type = ?", "link_change").Pluck("created_by", &actors).Error)
	for _, a := range actors {
		require.Equal(t, actor, a, "the timeline says who changed the link")
	}

	// A list left out stays; an empty list removes that kind only.
	got, err = svc.UpdateIncidentLinks(tenant.String(), inc.ID, domain.IncidentLinksUpdateRequest{AssetIDs: &[]string{}}, actor)
	require.NoError(t, err)
	require.Empty(t, got.AssetIDs)
	require.Equal(t, domain.StringList{risk.String()}, got.RiskIDs)
	require.Equal(t, "Unlinked asset: srv-facturation", timelineMessages(t, db, inc.ID)[3])

	// The sheets of the risk, the asset and the control find it.
	list, total, err := svc.ListIncidents(tenant.String(), domain.IncidentQuery{LinkedRiskID: risk.String()})
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Equal(t, inc.ID, list[0].ID)
	_, total, err = svc.ListIncidents(tenant.String(), domain.IncidentQuery{LinkedControlID: control.String()})
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	_, total, err = svc.ListIncidents(tenant.String(), domain.IncidentQuery{LinkedAssetID: asset.String()})
	require.NoError(t, err)
	require.Zero(t, total, "unlinked asset no longer lists it")
}

func TestUpdateIncidentLinks_NotFound(t *testing.T) {
	db := newIncidentLinksDB(t)
	tenant, other := uuid.New(), uuid.New()
	own := seedNamedRisk(t, db, tenant, "own")
	foreignRisk := seedNamedRisk(t, db, other, "foreign")
	foreignControl := seedControl(t, db, other, "foreign control")
	svc := NewIncidentService(db)

	inc, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "i", Severity: "high", RiskIDs: []string{own.String()}})
	require.NoError(t, err)
	foreignInc, err := svc.CreateIncident(context.Background(), other.String(), domain.IncidentCreateRequest{Title: "theirs", Severity: "high"})
	require.NoError(t, err)

	update := func(incID uint, req domain.IncidentLinksUpdateRequest) error {
		_, err := svc.UpdateIncidentLinks(tenant.String(), incID, req, "u")
		return err
	}
	errUnknown := update(inc.ID, domain.IncidentLinksUpdateRequest{RiskIDs: ids(uuid.New())})
	errForeign := update(inc.ID, domain.IncidentLinksUpdateRequest{RiskIDs: ids(own, foreignRisk)})
	errForeignControl := update(inc.ID, domain.IncidentLinksUpdateRequest{ControlIDs: ids(foreignControl)})
	for _, e := range []error{errUnknown, errForeign} {
		require.ErrorIs(t, e, domain.ErrNotFound)
		require.Equal(t, domain.MessageFromError(errUnknown), domain.MessageFromError(e))
	}
	require.ErrorIs(t, errForeignControl, domain.ErrNotFound)

	// Another tenant's incident reads as missing.
	require.ErrorIs(t, update(foreignInc.ID, domain.IncidentLinksUpdateRequest{RiskIDs: ids(own)}), domain.ErrNotFound)
	require.ErrorIs(t, update(9999, domain.IncidentLinksUpdateRequest{RiskIDs: ids(own)}), domain.ErrNotFound)

	// Nothing changed, nothing recorded.
	var stored domain.Incident
	require.NoError(t, db.First(&stored, inc.ID).Error)
	require.Equal(t, domain.StringList{own.String()}, stored.RiskIDs)
	require.Empty(t, timelineMessages(t, db, inc.ID))

	// A malformed id or an empty body is a validation error.
	require.ErrorIs(t, update(inc.ID, domain.IncidentLinksUpdateRequest{AssetIDs: &[]string{"x"}}), domain.ErrValidation)
	require.ErrorIs(t, update(inc.ID, domain.IncidentLinksUpdateRequest{}), domain.ErrValidation)
}

func TestUpdateIncidentLinks_Unauthorized(t *testing.T) {
	db := newIncidentLinksDB(t)
	tenant := uuid.New()
	own := seedNamedRisk(t, db, tenant, "own")
	svc := NewIncidentService(db)
	inc, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "i", Severity: "high"})
	require.NoError(t, err)

	for _, tenantID := range []string{"", "not-a-uuid", uuid.Nil.String()} {
		_, err := svc.UpdateIncidentLinks(tenantID, inc.ID, domain.IncidentLinksUpdateRequest{RiskIDs: ids(own)}, "u")
		require.ErrorIs(t, err, domain.ErrUnauthorized, "tenant %q", tenantID)
	}
}

// A linked record deleted since stays listed on the sheet, flagged, instead of
// vanishing or failing the read.
func TestGetIncidentDetail_DeletedLinkFlagged(t *testing.T) {
	db := newIncidentLinksDB(t)
	tenant := uuid.New()
	control := seedControl(t, db, tenant, "Revue des accès")
	svc := NewIncidentService(db)
	inc, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "i", Severity: "high"})
	require.NoError(t, err)
	_, err = svc.UpdateIncidentLinks(tenant.String(), inc.ID, domain.IncidentLinksUpdateRequest{ControlIDs: ids(control)}, "u")
	require.NoError(t, err)
	require.NoError(t, db.Exec(`UPDATE controls SET deleted_at = CURRENT_TIMESTAMP WHERE id = ?`, control).Error)

	got, err := svc.GetIncidentDetail(tenant.String(), inc.ID)
	require.NoError(t, err)
	require.Equal(t, []domain.IncidentLink{{ID: control.String(), Deleted: true}}, got.Links.Controls)
}

func TestUpdateIncidentLinks_TooManyIDs(t *testing.T) {
	db := newIncidentLinksDB(t)
	tenant := uuid.New()
	svc := NewIncidentService(db)
	inc, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "i", Severity: "high"})
	require.NoError(t, err)
	many := make([]string, MaxIncidentLinks+1)
	for i := range many {
		many[i] = uuid.NewString()
	}
	_, err = svc.UpdateIncidentLinks(tenant.String(), inc.ID, domain.IncidentLinksUpdateRequest{RiskIDs: &many}, "u")
	require.ErrorIs(t, err, domain.ErrValidation)
}

// An id stored before the tenant checks existed, here another tenant's risk,
// never shows that tenant's name: it reads as a deleted record.
func TestGetIncidentDetail_ForeignLegacyIDNeverNamed(t *testing.T) {
	db := newIncidentLinksDB(t)
	tenant, other := uuid.New(), uuid.New()
	foreign := seedNamedRisk(t, db, other, "Secret de l'autre tenant")
	svc := NewIncidentService(db)
	inc, err := svc.CreateIncident(context.Background(), tenant.String(), domain.IncidentCreateRequest{Title: "i", Severity: "high"})
	require.NoError(t, err)
	require.NoError(t, db.Model(&domain.Incident{}).Where("id = ?", inc.ID).
		Update("risk_ids", domain.StringList{foreign.String()}).Error)

	got, err := svc.GetIncidentDetail(tenant.String(), inc.ID)
	require.NoError(t, err)
	require.Equal(t, []domain.IncidentLink{{ID: foreign.String(), Deleted: true}}, got.Links.Risks)
}
