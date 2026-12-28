// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"io"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/middleware"
	"github.com/opendefender/openrisk/internal/service"
	"github.com/opendefender/openrisk/internal/testsupport/sqliteschema"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1526 (RR-15): the five /rbac/tenants/:tenant_id handlers took the tenant from
// the session and ignored the path id, so DELETE with any id deleted the
// caller's own tenant. They now answer 404 "tenant not found", with one body,
// unless the path id is the session tenant, before any service call.

type rbacTenantFixture struct {
	db      *gorm.DB
	tenantA uuid.UUID
	tenantB uuid.UUID
	ownerA  uuid.UUID // owner and admin of tenant A
	viewerA uuid.UUID // viewer member of tenant A
	queries atomic.Int64
}

func newRBACTenantFixture(t *testing.T) *rbacTenantFixture {
	t.Helper()
	db, err := testdb.Open(t, sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	for table, model := range map[string]any{
		"tenants":      &domain.Tenant{},
		"roles":        &domain.RoleEnhanced{},
		"user_tenants": &domain.UserTenant{},
		"users":        &domain.User{},
		"risks":        &domain.Risk{},
		"mitigations":  &domain.Mitigation{},
	} {
		require.NoError(t, db.Exec(`CREATE TABLE `+table+` (id TEXT PRIMARY KEY)`).Error, table)
		require.NoError(t, sqliteschema.Reconcile(db, table, model), table)
	}

	f := &rbacTenantFixture{db: db, tenantA: uuid.New(), tenantB: uuid.New(), ownerA: uuid.New(), viewerA: uuid.New()}
	admin := domain.RoleEnhanced{ID: uuid.New(), Name: "Admin", Level: domain.RoleLevelAdmin, IsPredefined: true, IsActive: true}
	viewer := domain.RoleEnhanced{ID: uuid.New(), Name: "Viewer", Level: domain.RoleLevelViewer, IsPredefined: true, IsActive: true}
	require.NoError(t, db.Create(&admin).Error)
	require.NoError(t, db.Create(&viewer).Error)
	require.NoError(t, db.Create(&domain.Tenant{ID: f.tenantA, Name: "Org A", Slug: "org-a", OwnerID: f.ownerA, Status: "active", IsActive: true}).Error)
	require.NoError(t, db.Create(&domain.Tenant{ID: f.tenantB, Name: "Org B", Slug: "org-b", OwnerID: uuid.New(), Status: "active", IsActive: true}).Error)
	require.NoError(t, db.Create(&domain.UserTenant{UserID: f.ownerA, TenantID: f.tenantA, RoleID: admin.ID}).Error)
	require.NoError(t, db.Create(&domain.UserTenant{UserID: f.viewerA, TenantID: f.tenantA, RoleID: viewer.ID}).Error)

	// Count every statement run after setup, to prove a refused request reads nothing.
	require.NoError(t, db.Callback().Query().Before("gorm:query").Register("count_queries", func(*gorm.DB) { f.queries.Add(1) }))
	require.NoError(t, db.Callback().Create().Before("gorm:create").Register("count_creates", func(*gorm.DB) { f.queries.Add(1) }))
	require.NoError(t, db.Callback().Update().Before("gorm:update").Register("count_updates", func(*gorm.DB) { f.queries.Add(1) }))
	require.NoError(t, db.Callback().Delete().Before("gorm:delete").Register("count_deletes", func(*gorm.DB) { f.queries.Add(1) }))
	return f
}

// app mounts the five routes as main.go does, behind a stub that sets the
// identity the way middleware.Protected does: a member of tenant A with the
// given org role.
func (f *rbacTenantFixture) app(caller uuid.UUID, role string) *fiber.App {
	h := NewRBACTenantHandler(service.NewTenantService(f.db), service.NewUserService(f.db))
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("tenantID", f.tenantA)
		c.Locals("tenant_id", f.tenantA)
		c.Locals("userID", caller)
		c.Locals("org_roles", map[uuid.UUID]string{f.tenantA: role})
		return c.Next()
	})
	f.mount(app, h)
	return app
}

func (f *rbacTenantFixture) mount(app *fiber.App, h *RBACTenantHandler, pre ...fiber.Handler) {
	adminRole := middleware.RequireRole("admin")
	g := app.Group("/rbac/tenants", pre...)
	g.Get("/:tenant_id", h.GetTenant)
	g.Patch("/:tenant_id", adminRole, h.UpdateTenant)
	g.Delete("/:tenant_id", h.DeleteTenant)
	g.Get("/:tenant_id/users", adminRole, h.GetTenantUsers)
	g.Get("/:tenant_id/stats", h.GetTenantStats)
}

type tenantRoute struct{ name, method, suffix, body string }

var tenantRoutes = []tenantRoute{
	{"GetTenant", "GET", "", ""},
	{"UpdateTenant", "PATCH", "", `{"name":"renamed","slug":"renamed","is_active":true}`},
	{"DeleteTenant", "DELETE", "", ""},
	{"GetTenantUsers", "GET", "/users", ""},
	{"GetTenantStats", "GET", "/stats", ""},
}

func tenantCall(t *testing.T, app *fiber.App, r tenantRoute, id string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(r.method, "/rbac/tenants/"+id+r.suffix, nil)
	if r.body != "" {
		req = httptest.NewRequest(r.method, "/rbac/tenants/"+id+r.suffix, strings.NewReader(r.body))
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := app.Test(req, 5000)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(b)
}

// tenantRow is the stored row, read raw so soft-deleted tenants are visible.
func (f *rbacTenantFixture) tenantRow(t *testing.T, id uuid.UUID) tenantSnapshot {
	t.Helper()
	var s tenantSnapshot
	require.NoError(t, f.db.Raw(
		`SELECT name, slug, status, is_active, deleted_at IS NOT NULL AS deleted FROM tenants WHERE id = ?`, id,
	).Scan(&s).Error)
	require.NotEmpty(t, s.Slug, "tenant row exists")
	return s
}

type tenantSnapshot struct {
	Name, Slug, Status string
	IsActive, Deleted  bool
}

func TestRBACTenantPath_Success(t *testing.T) {
	for _, r := range tenantRoutes {
		t.Run(r.name, func(t *testing.T) {
			f := newRBACTenantFixture(t)
			app := f.app(f.ownerA, "admin")
			status, body := tenantCall(t, app, r, f.tenantA.String())
			require.Equal(t, fiber.StatusOK, status, body)
			switch r.name {
			case "DeleteTenant":
				require.JSONEq(t, `{"message":"tenant deleted successfully"}`, body)
				require.True(t, f.tenantRow(t, f.tenantA).Deleted, "own tenant is soft-deleted")
			case "GetTenantStats":
				require.Contains(t, body, f.tenantA.String())
			}
			require.False(t, f.tenantRow(t, f.tenantB).Deleted)
		})
	}
}

func TestRBACTenantPath_NotFound(t *testing.T) {
	for _, r := range tenantRoutes {
		t.Run(r.name, func(t *testing.T) {
			f := newRBACTenantFixture(t)
			app := f.app(f.ownerA, "admin")
			before := f.tenantRow(t, f.tenantA)
			beforeB := f.tenantRow(t, f.tenantB)
			f.queries.Store(0)

			var first string
			for _, id := range []string{f.tenantB.String(), uuid.NewString(), "not-a-uuid"} {
				status, body := tenantCall(t, app, r, id)
				require.Equal(t, fiber.StatusNotFound, status, id)
				require.JSONEq(t, `{"error":"tenant not found"}`, body)
				if first == "" {
					first = body
				}
				require.Equal(t, first, body, "foreign, random and non-UUID ids answer byte for byte alike")
			}
			require.EqualValues(t, 0, f.queries.Load(), "a refused request must not touch the database")
			require.Equal(t, before, f.tenantRow(t, f.tenantA), "caller tenant unchanged")
			require.Equal(t, beforeB, f.tenantRow(t, f.tenantB), "foreign tenant unchanged")
			require.False(t, f.tenantRow(t, f.tenantA).Deleted)
		})
	}
}

func TestRBACTenantPath_Unauthorized(t *testing.T) {
	for _, r := range tenantRoutes {
		t.Run(r.name+"/no token", func(t *testing.T) {
			f := newRBACTenantFixture(t)
			h := NewRBACTenantHandler(service.NewTenantService(f.db), service.NewUserService(f.db))
			app := fiber.New()
			f.mount(app, h, middleware.Protected(nil, nil))
			for _, id := range []string{f.tenantA.String(), f.tenantB.String(), "not-a-uuid"} {
				status, _ := tenantCall(t, app, r, id)
				require.Equal(t, fiber.StatusUnauthorized, status, id)
			}
			require.False(t, f.tenantRow(t, f.tenantA).Deleted)
		})
	}

	// Without a tenant in the session the handler fails closed, even for the
	// nil UUID in the path.
	for _, r := range tenantRoutes {
		t.Run(r.name+"/no session tenant", func(t *testing.T) {
			f := newRBACTenantFixture(t)
			h := NewRBACTenantHandler(service.NewTenantService(f.db), service.NewUserService(f.db))
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error {
				c.Locals("userID", f.ownerA)
				return c.Next()
			})
			g := app.Group("/rbac/tenants")
			g.Get("/:tenant_id", h.GetTenant)
			g.Patch("/:tenant_id", h.UpdateTenant)
			g.Delete("/:tenant_id", h.DeleteTenant)
			g.Get("/:tenant_id/users", h.GetTenantUsers)
			g.Get("/:tenant_id/stats", h.GetTenantStats)
			status, _ := tenantCall(t, app, r, uuid.Nil.String())
			require.Equal(t, fiber.StatusUnauthorized, status)
		})
	}

	// A viewer of tenant A: the admin-only routes answer 403 for any id; the
	// owner-only DELETE answers 403 for the viewer's own tenant id.
	for _, r := range tenantRoutes {
		t.Run(r.name+"/insufficient role", func(t *testing.T) {
			f := newRBACTenantFixture(t)
			app := f.app(f.viewerA, "viewer")
			status, _ := tenantCall(t, app, r, f.tenantA.String())
			switch r.name {
			case "UpdateTenant", "GetTenantUsers", "DeleteTenant":
				require.Equal(t, fiber.StatusForbidden, status)
			default:
				require.Equal(t, fiber.StatusOK, status, "any member may read their tenant")
			}
			if r.name == "UpdateTenant" || r.name == "GetTenantUsers" {
				status, _ = tenantCall(t, app, r, f.tenantB.String())
				require.Equal(t, fiber.StatusForbidden, status, "the role gate runs for any id")
			}
			require.False(t, f.tenantRow(t, f.tenantA).Deleted)
		})
	}
}
