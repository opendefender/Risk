// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/audittrail"
)

type countingObserver struct{ n int }

func (o *countingObserver) ObserveMutation(*fiber.Ctx, *domain.AuditEvent) { o.n++ }

// #1428 — a use case that journals in the same transaction as its write marks the
// request's collector; the middleware then appends nothing and notifies nobody,
// so the trail keeps exactly one entry per mutating request.
func TestAuditMutations_JournaledRequestIsNotJournaledTwice(t *testing.T) {
	run := func(markJournaled bool) (entries, observed int) {
		sink := &recordingAppender{}
		obs := &countingObserver{}
		app := fiber.New()
		app.Use(func(c *fiber.Ctx) error {
			SetContext(c, &RequestContext{UserID: uuid.New(), OrganizationID: uuid.New()})
			return c.Next()
		})
		app.Use(AuditMutations(sink, obs))
		app.Post("/api/v1/things", func(c *fiber.Ctx) error {
			if markJournaled {
				col, ok := audittrail.CollectorFromContext(c.UserContext())
				require.True(t, ok, "the middleware installs a collector on a mutating request")
				col.MarkJournaled()
			}
			return c.SendStatus(fiber.StatusCreated)
		})
		resp, err := app.Test(httptest.NewRequest(fiber.MethodPost, "/api/v1/things", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusCreated, resp.StatusCode)
		return len(sink.got), obs.n
	}

	entries, observed := run(false)
	assert.Equal(t, 1, entries, "an ordinary mutation is still journaled once")
	assert.Equal(t, 1, observed)

	entries, observed = run(true)
	assert.Equal(t, 0, entries, "a journaled request gets no second entry")
	assert.Equal(t, 0, observed)
}

type lastObserver struct{ got []*domain.AuditEvent }

func (o *lastObserver) ObserveMutation(_ *fiber.Ctx, ev *domain.AuditEvent) {
	o.got = append(o.got, ev)
}

// #1516 — a use case that hands over the entry it sealed keeps the observers
// informed: they are told once, about that entry, and nothing is appended.
func TestAuditMutations_JournaledWithEvent_NotifiesObserversOnce(t *testing.T) {
	sink := &recordingAppender{}
	obs := &lastObserver{}
	sealed := &domain.AuditEvent{ID: uuid.New()}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		SetContext(c, &RequestContext{UserID: uuid.New(), OrganizationID: uuid.New()})
		return c.Next()
	})
	app.Use(AuditMutations(sink, obs))
	app.Post("/api/v1/things", func(c *fiber.Ctx) error {
		col, ok := audittrail.CollectorFromContext(c.UserContext())
		require.True(t, ok)
		col.MarkJournaledWith(sealed)
		return c.SendStatus(fiber.StatusOK)
	})
	resp, err := app.Test(httptest.NewRequest(fiber.MethodPost, "/api/v1/things", nil))
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	assert.Empty(t, sink.got)
	require.Len(t, obs.got, 1)
	assert.Equal(t, sealed.ID, obs.got[0].ID)
}

// A bulk verb with no id names its parent collection as the entity, so the
// framework import is journaled as a framework, like POST /compliance/frameworks.
func TestAuditMutations_ImportRouteUsesParentEntityType(t *testing.T) {
	for path, want := range map[string]string{
		"/api/v1/compliance/frameworks":        "framework",
		"/api/v1/compliance/frameworks/import": "framework",
		"/api/v1/risks/import":                 "risk",
		"/api/v1/assets/import":                "asset",
	} {
		sink := &recordingAppender{}
		app := fiber.New()
		app.Use(func(c *fiber.Ctx) error {
			SetContext(c, &RequestContext{UserID: uuid.New(), OrganizationID: uuid.New()})
			return c.Next()
		})
		app.Use(AuditMutations(sink))
		app.Post(path, func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusCreated) })
		resp, err := app.Test(httptest.NewRequest(fiber.MethodPost, path, nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusCreated, resp.StatusCode)
		require.Len(t, sink.got, 1, path)
		assert.Equal(t, want, sink.got[0].EntityType, path)
	}
}

// The id is read from the URL as typed. An uppercase one must still name the
// record, and still receive the notes about it (#1976).
func TestAuditMutations_UppercaseIDIsTheSameRecord(t *testing.T) {
	sink, id := &recordingAppender{}, uuid.New()
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		SetContext(c, &RequestContext{UserID: uuid.New(), OrganizationID: uuid.New()})
		return c.Next()
	})
	app.Use(AuditMutations(sink))
	app.Patch("/api/v1/risks/:id", func(c *fiber.Ctx) error {
		col, _ := audittrail.CollectorFromContext(c.UserContext())
		col.Annotate(audittrail.Note{EntityID: id.String(), Name: "Panne", Field: "asset_ids"})
		return c.SendStatus(fiber.StatusOK)
	})
	_, err := app.Test(httptest.NewRequest(fiber.MethodPatch, "/api/v1/risks/"+strings.ToUpper(id.String()), nil))
	require.NoError(t, err)
	require.Len(t, sink.got, 1)
	assert.Equal(t, id.String(), sink.got[0].EntityID)
	assert.Equal(t, domain.StringList{"asset_ids"}, sink.got[0].ChangedFields)
}
