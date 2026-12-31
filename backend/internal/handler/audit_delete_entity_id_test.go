// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	applicationrisk "github.com/opendefender/openrisk/internal/application/risk"
	vulnapp "github.com/opendefender/openrisk/internal/application/vulnerability"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/audittrail"
	"github.com/opendefender/openrisk/internal/infrastructure/database"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/middleware"
	"github.com/opendefender/openrisk/internal/service"
	"github.com/opendefender/openrisk/internal/testsupport/sqliteschema"
	"github.com/opendefender/openrisk/internal/testsupport/systemrisktest"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1968 — deleting one item of each register, through the real handlers,
// audit middleware, row plugin and chain: the entry names the deleted item.
// db must already carry the audit plugin.
func checkDeleteTrail(t *testing.T, db *gorm.DB) {
	t.Helper()
	tenant, other, actor := uuid.New(), uuid.New(), uuid.New()
	chain := repository.NewGormAuditChainRepository(db)
	risks := &RiskHandler{deleteRiskUseCase: applicationrisk.NewDeleteRiskUseCase(repository.NewGormRiskRepository(db))}
	incidents := NewIncidentHandler(service.NewIncidentService(db))
	prev := database.DB
	database.DB = db // DeleteMitigation reads the global handle
	t.Cleanup(func() { database.DB = prev })
	vulns := &VulnerabilityHandler{del: vulnapp.NewDeleteUseCase(repository.NewGormVulnerabilityRepository(db))}

	app := fiber.New()
	api := app.Group("/api/v1", func(c *fiber.Ctx) error {
		middleware.SetContext(c, &middleware.RequestContext{UserID: actor, OrganizationID: tenant})
		c.Locals("tenant_id", tenant.String())
		// Stamped by the server too: without a tenant on the actor, the plugin drops
		// the empty observation and the defect does not show.
		c.SetUserContext(audittrail.WithActor(c.UserContext(), audittrail.Actor{ID: &actor, TenantID: tenant}))
		return c.Next()
	}, middleware.AuditMutations(chain))
	api.Delete("/risks/:id", risks.DeleteRisk)
	api.Delete("/vulnerabilities/:id", vulns.Delete)
	api.Delete("/mitigations/:id", DeleteMitigation)
	api.Delete("/incidents/:id", incidents.DeleteIncident)
	del := func(path string) int {
		resp, err := app.Test(httptest.NewRequest(http.MethodDelete, "/api/v1"+path, nil), -1)
		require.NoError(t, err)
		defer resp.Body.Close()
		return resp.StatusCode
	}

	risk := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: "Fuite S3", Probability: 0.5, Impact: 4, Score: 2}
	risk.SetState(domain.StateDraft)
	vuln := &domain.Vulnerability{ID: uuid.New(), TenantID: tenant, Title: "OpenSSL obsolète"}
	plan := &domain.Mitigation{ID: uuid.New(), TenantID: tenant, RiskID: risk.ID, Title: "Chiffrer le bucket"}
	incident := &domain.Incident{TenantID: tenant.String(), Title: "Fuite confirmée"}
	foreign := &domain.Risk{ID: uuid.New(), TenantID: other, Title: "foreign-secret"}
	foreign.SetState(domain.StateDraft)
	require.NoError(t, db.Create(risk).Error)
	require.NoError(t, db.Create(vuln).Error)
	require.NoError(t, db.Create(plan).Error)
	require.NoError(t, db.Create(incident).Error)
	require.NoError(t, db.Create(foreign).Error)

	assert.GreaterOrEqual(t, del("/risks/"+foreign.ID.String()), 400, "another tenant's risk is refused")
	require.Less(t, del("/mitigations/"+plan.ID.String()), 300)
	require.Less(t, del("/risks/"+risk.ID.String()), 300)
	require.Less(t, del("/vulnerabilities/"+vuln.ID.String()), 300)
	require.Less(t, del(fmt.Sprintf("/incidents/%d", incident.ID)), 300)

	events, err := chain.ListAll(t.Context(), tenant, domain.AuditEventFilter{})
	require.NoError(t, err)
	var deletions []domain.AuditEvent
	for _, ev := range events {
		if ev.Action == domain.AuditActionDelete {
			deletions = append(deletions, ev)
		}
	}
	require.Len(t, deletions, 4, "one entry per deletion, none for the refused one")
	for i, want := range []struct{ kind, id, title string }{
		{"mitigation", plan.ID.String(), "Chiffrer le bucket"},
		{"risk", risk.ID.String(), "Fuite S3"},
		{"vulnerability", vuln.ID.String(), "OpenSSL obsolète"},
		{"incident", fmt.Sprint(incident.ID), "Fuite confirmée"},
	} {
		ev := deletions[i]
		assert.Equal(t, want.kind, ev.EntityType)
		assert.Equal(t, want.id, ev.EntityID)
		assert.Equal(t, want.title, ev.Before["title"])
		assert.Equal(t, "delete "+want.kind+" "+want.title, ev.Summary)
		assert.Empty(t, ev.After)
		if assert.NotNil(t, ev.ActorID, "the deletion is attributed to its author") {
			assert.Equal(t, actor, *ev.ActorID)
		}
	}
	report := domain.VerifyAuditChain(tenant, events, nil)
	assert.True(t, report.Valid, "%+v", report.Breaks)
}

func TestAuditTrail_SingleDeleteNamesTheItem(t *testing.T) {
	db := systemrisktest.SQLite(t)
	// tenant: schema statement on a private in-memory database, it reads no row.
	require.NoError(t, db.Exec("CREATE TABLE vulnerabilities (id TEXT PRIMARY KEY)").Error)
	require.NoError(t, sqliteschema.Reconcile(db, "vulnerabilities", &domain.Vulnerability{}))
	require.NoError(t, db.AutoMigrate(&domain.Incident{}, &domain.AuditEvent{}, &domain.AuditChainSeal{}))
	require.NoError(t, db.Use(audittrail.New(db)))
	checkDeleteTrail(t, db)
}

// The same path on Postgres, where a failed read inside the delete's
// transaction would abort it (#1755). Runs against a migrated database, in a
// transaction that is rolled back.
func TestAuditTrail_SingleDeleteNamesTheItem_Postgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	rollback := errors.New("rollback")
	err = db.Transaction(func(tx *gorm.DB) error {
		require.NoError(t, tx.Use(audittrail.New(tx)))
		checkDeleteTrail(t, tx)
		return rollback
	})
	require.ErrorIs(t, err, rollback)
}
