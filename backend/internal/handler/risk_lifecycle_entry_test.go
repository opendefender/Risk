// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/middleware"
)

type entryObserver struct{ got []*domain.AuditEvent }

func (o *entryObserver) ObserveMutation(_ *fiber.Ctx, ev *domain.AuditEvent) {
	o.got = append(o.got, ev)
}

// #1516 — behind the audit middleware, a transition, an acceptance and a renewal
// each leave one entry, the one written with the change, and the observers hear
// about it.
func TestRiskLifecycle_OneEntryPerRequest_ObserversNotified(t *testing.T) {
	observer := &entryObserver{}
	token := uuid.New()
	var pat bool
	h := newLifecycleHarness(t,
		func(*gorm.DB) fiber.Handler {
			return func(c *fiber.Ctx) error {
				if pat {
					c.Locals("is_pat", true)
					c.Locals("token_id", token)
				}
				return c.Next()
			}
		},
		func(db *gorm.DB) fiber.Handler {
			return middleware.AuditMutations(repository.NewGormAuditChainRepository(db), observer)
		})

	code, created := h.do(t, http.MethodPost, "/api/v1/risks", map[string]interface{}{
		"title": "Sauvegardes non chiffrées", "impact": 7.0, "probability": 0.5,
	})
	require.Equal(t, http.StatusCreated, code, "%v", created)
	h.riskID, _ = created["id"].(string)

	call := func(path, body string) domain.AuditEvent {
		t.Helper()
		requestID := uuid.NewString()
		observer.got = nil
		var before int64
		require.NoError(t, h.db.Model(&domain.AuditEvent{}).Where("tenant_id = ?", h.tenantID).Count(&before).Error)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/risks/"+h.riskID+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Request-ID", requestID)
		req.Header.Set("User-Agent", "lifecycle-test")
		resp, err := h.app.Test(req, -1)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode, path)

		var rows []domain.AuditEvent
		require.NoError(t, h.db.Where("tenant_id = ?", h.tenantID).Order("sequence ASC").Find(&rows).Error)
		require.Len(t, rows, int(before)+1, "exactly one entry for %s", path)
		last := rows[len(rows)-1]
		require.Len(t, observer.got, 1, "the observers are told about the entry")
		assert.Equal(t, last.ID, observer.got[0].ID)
		assert.Equal(t, requestID, last.RequestID)
		assert.Equal(t, "lifecycle-test", last.UserAgent)
		assert.Equal(t, domain.AuditSourceExplicit, last.Source)
		assert.Equal(t, h.riskID, last.EntityID)
		return last
	}
	ev := call("/transition", `{"to":"identified"}`)
	assert.Equal(t, domain.AuditActorUser, ev.ActorType)
	assert.Equal(t, "identified", ev.After["lifecycle_state"])

	pat = true
	ev = call("/transition", `{"to":"assessed","comment":"revue"}`)
	assert.Equal(t, domain.AuditActorServiceToken, ev.ActorType)
	assert.Equal(t, token.String(), ev.ActorLabel)
	assert.Equal(t, "revue", ev.After["comment"])
	pat = false

	require.NoError(t, h.db.Exec(`UPDATE risks SET lifecycle_state = 'in_treatment' WHERE id = ? AND tenant_id = ?`, h.riskID, h.tenantID).Error)
	h.approveResidualAcceptance(t, domain.ApprovalApproved)
	ev = call("/transition", `{"to":"residual_accepted"}`)
	assert.Equal(t, "residual_accepted", ev.After["lifecycle_state"])

	// An approval counts once: the renewal needs one decided after the acceptance.
	time.Sleep(10 * time.Millisecond)
	h.approveResidualAcceptance(t, domain.ApprovalApproved)
	ev = call("/acceptance/renew", `{}`)
	assert.Equal(t, "residual_accepted", ev.Before["lifecycle_state"])
	assert.NotEmpty(t, ev.After["acceptance_expires_at"])
}
