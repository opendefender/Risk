// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	applicationcompliance "github.com/opendefender/openrisk/internal/application/compliance"
	"github.com/opendefender/openrisk/internal/application/governance"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/audittrail"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/middleware"
)

// #1893: renumbering held controls leaves one trail entry that says which control
// moved, from what and to what, and never shows the temporary empty code.
func TestImportCatalog_RenumberingIsAudited(t *testing.T) {
	db := packSchema(t)
	require.NoError(t, db.AutoMigrate(&domain.AuditEvent{}, &domain.AuditChainSeal{}, &domain.AuditRetentionPolicy{}))
	chain := repository.NewGormAuditChainRepository(db)
	tenant, actor := uuid.New(), uuid.New()
	fw := newFramework(t, buildPackApp(db, tenant, packPerms), "ISO 27005")
	old := domain.ComplianceControl{ID: uuid.New(), TenantID: tenant, FrameworkID: fw, ReferenceCode: "10.2", Name: "Monitoring and Review",
		Description: "old text", SourceReference: "ISO/IEC 27005:2022, Clause 10.2", Status: domain.ControlStatusImplemented}
	require.NoError(t, db.Create(&old).Error)
	require.NoError(t, db.Use(audittrail.New(db).WithAppender(chain)))

	h := &ComplianceHandler{importCatalogUC: applicationcompliance.NewImportCatalogUseCase(repository.NewGormComplianceRepository(db)).
		WithAudit(governance.NewAuditRecorder(chain))}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		middleware.SetContext(c, &middleware.RequestContext{UserID: actor, OrganizationID: tenant})
		return c.Next()
	}, middleware.AuditMutations(chain))
	app.Post("/api/v1/compliance/frameworks/:frameworkId/import-catalog", h.ImportCatalog)

	code, _, out := doReq(t, app, http.MethodPost, "/api/v1/compliance/frameworks/"+fw.String()+"/import-catalog", []byte(`{"catalog_key":"iso27005-2022"}`))
	require.Equal(t, 200, code, string(out))

	var events []domain.AuditEvent
	require.NoError(t, db.Where("tenant_id = ?", tenant).Find(&events).Error)
	require.Len(t, events, 1)
	ev := events[0]
	assert.Equal(t, []string{"compliance_framework", fw.String()}, []string{ev.EntityType, ev.EntityID})
	require.NotNil(t, ev.ActorID)
	assert.Equal(t, actor, *ev.ActorID)

	control := func(m domain.JSONMap) map[string]string {
		raw, err := json.Marshal(m["controls"])
		require.NoError(t, err)
		var rows []map[string]string
		require.NoError(t, json.Unmarshal(raw, &rows))
		require.Len(t, rows, 1)
		return rows[0]
	}
	before, after := control(ev.Before), control(ev.After)
	assert.Equal(t, []string{old.ID.String(), "10.2"}, []string{before["id"], before["reference_code"]})
	assert.Equal(t, []string{old.ID.String(), "10.5"}, []string{after["id"], after["reference_code"]})

	var held domain.ComplianceControl
	require.NoError(t, db.First(&held, "id = ? AND tenant_id = ?", old.ID, tenant).Error)
	assert.Equal(t, []string{"10.5", "old text", string(domain.ControlStatusImplemented)}, []string{held.ReferenceCode, held.Description, string(held.Status)})
}
