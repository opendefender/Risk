// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package audittrail

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/tenantwrite"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// widget is a minimal Auditable model used only to exercise the plugin.
type widget struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid" json:"tenant_id"`
	Name     string    `json:"name"`
	Secret   string    `json:"-"` // json:"-" must NEVER appear in a snapshot
}

func (widget) AuditEntityType() string { return "widget" }
func (widget) TableName() string       { return "widgets" }

func setup(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := testdb.Open(t, sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	// AutoMigrate from the real model rather than hand-written DDL: a hand-copied
	// CREATE TABLE silently drifts the moment a column is added to AuditEvent,
	// and the test then passes against a schema production does not have.
	if err := db.AutoMigrate(&domain.AuditEvent{}, &widget{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Use(New(db)); err != nil {
		t.Fatalf("install plugin: %v", err)
	}
	return db
}

func TestPlugin_CapturesCreateUpdateDelete(t *testing.T) {
	db := setup(t)
	tenant, actor := uuid.New(), uuid.New()
	ctx := WithActor(context.Background(), Actor{ID: &actor, TenantID: tenant, IPAddress: "10.0.0.9", UserAgent: "go-test"})

	w := &widget{ID: uuid.New(), TenantID: tenant, Name: "orig", Secret: "topsecret"}
	if err := db.WithContext(ctx).Create(w).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	w.Name = "renamed"
	if err := db.WithContext(ctx).Save(w).Error; err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := db.WithContext(ctx).Delete(w).Error; err != nil {
		t.Fatalf("delete: %v", err)
	}

	var events []domain.AuditEvent
	if err := db.Where("tenant_id = ?", tenant).Order("created_at").Find(&events).Error; err != nil {
		t.Fatalf("read events: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("expected 3 events (create/update/delete), got %d", len(events))
	}

	byAction := map[domain.AuditAction]domain.AuditEvent{}
	for _, e := range events {
		byAction[e.Action] = e
		// RULE #6: a json:"-" secret must never be journaled.
		if e.After != nil {
			if _, leaked := e.After["Secret"]; leaked {
				t.Fatalf("secret leaked into audit After: %+v", e.After)
			}
		}
		if e.ActorID == nil || *e.ActorID != actor {
			t.Fatalf("actor not attributed: %+v", e.ActorID)
		}
		if e.IPAddress != "10.0.0.9" {
			t.Fatalf("ip not captured: %q", e.IPAddress)
		}
		if e.EntityType != "widget" || e.EntityID != w.ID.String() {
			t.Fatalf("wrong entity ref: %s/%s", e.EntityType, e.EntityID)
		}
	}

	// Update must carry a before→after diff naming the changed field.
	upd, ok := byAction[domain.AuditActionUpdate]
	if !ok {
		t.Fatalf("no update event")
	}
	if upd.Before["name"] != "orig" || upd.After["name"] != "renamed" {
		t.Fatalf("before/after not captured: before=%v after=%v", upd.Before, upd.After)
	}
	found := false
	for _, f := range upd.ChangedFields {
		if f == "name" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected 'name' in changed fields, got %v", upd.ChangedFields)
	}
}

func TestPlugin_IgnoresNonAuditableAndTenantless(t *testing.T) {
	db := setup(t)
	// A widget with no tenant and no actor context → the plugin must drop it
	// (never journal a tenant-less mutation).
	w := &widget{ID: uuid.New(), Name: "orphan"}
	if err := db.Create(w).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	var count int64
	db.Model(&domain.AuditEvent{}).Count(&count)
	if count != 0 {
		t.Fatalf("expected no events for tenant-less mutation, got %d", count)
	}
}

// gauge is an Auditable model that names its own audit fields, the way Risk
// does (#486): Level is audited, Notes is not.
type gauge struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid" json:"tenant_id"`
	Level    float64   `json:"level"`
	Notes    string    `json:"notes"`
}

func (gauge) AuditEntityType() string { return "gauge" }
func (gauge) TableName() string       { return "gauges" }
func (g gauge) AuditSnapshot() map[string]interface{} {
	return map[string]interface{}{"id": g.ID.String(), "tenant_id": g.TenantID.String(), "level": g.Level}
}

func setupGauge(t *testing.T) *gorm.DB {
	t.Helper()
	db := setup(t)
	if err := db.AutoMigrate(&gauge{}); err != nil {
		t.Fatalf("migrate gauge: %v", err)
	}
	return db
}

func TestPlugin_SnapshotterJournalsOnlyItsFields(t *testing.T) {
	db := setupGauge(t)
	tenant, actor := uuid.New(), uuid.New()
	ctx := WithActor(context.Background(), Actor{ID: &actor, TenantID: tenant})

	g := &gauge{ID: uuid.New(), TenantID: tenant, Level: 0.4, Notes: "a"}
	if err := db.WithContext(ctx).Create(g).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	// Touching only an un-audited field is not an event.
	g.Notes = "b"
	if err := db.WithContext(ctx).Save(g).Error; err != nil {
		t.Fatalf("save notes: %v", err)
	}
	g.Level = 0.9
	if err := db.WithContext(ctx).Save(g).Error; err != nil {
		t.Fatalf("save level: %v", err)
	}

	var events []domain.AuditEvent
	db.Where("tenant_id = ?", tenant).Order("sequence").Find(&events)
	if len(events) != 2 {
		t.Fatalf("want create + one update (the notes-only save is not an event), got %d", len(events))
	}
	upd := events[1]
	if upd.Before["level"] != 0.4 || upd.After["level"] != 0.9 {
		t.Fatalf("before/after of the audited field not captured: %v → %v", upd.Before, upd.After)
	}
	if _, leaked := upd.After["notes"]; leaked {
		t.Fatalf("a field outside the snapshot was journalled: %v", upd.After)
	}
	if len(upd.ChangedFields) != 1 || upd.ChangedFields[0] != "level" {
		t.Fatalf("changed fields: want [level], got %v", upd.ChangedFields)
	}
	if upd.ActorType != domain.AuditActorUser {
		t.Fatalf("a person's edit must be typed %q, got %q", domain.AuditActorUser, upd.ActorType)
	}
	if !upd.VerifyHash() {
		t.Fatal("the entry must be sealed into the chain")
	}
}

// #486: a write is never an anonymous "system" row.
func TestPlugin_BackgroundWritesNameTheJob(t *testing.T) {
	db := setupGauge(t)
	tenant := uuid.New()

	named := &gauge{ID: uuid.New(), TenantID: tenant, Level: 0.1}
	if err := db.WithContext(WithJob(context.Background(), tenant, "nightly-import")).Create(named).Error; err != nil {
		t.Fatalf("create named: %v", err)
	}
	anon := &gauge{ID: uuid.New(), TenantID: tenant, Level: 0.2}
	if err := db.Create(anon).Error; err != nil {
		t.Fatalf("create anon: %v", err)
	}

	var events []domain.AuditEvent
	db.Where("tenant_id = ?", tenant).Order("sequence").Find(&events)
	if len(events) != 2 {
		t.Fatalf("want 2 events, got %d", len(events))
	}
	if events[0].ActorType != domain.AuditActorJob || events[0].ActorLabel != "nightly-import" {
		t.Fatalf("named job: got %q/%q", events[0].ActorType, events[0].ActorLabel)
	}
	if events[1].ActorType != domain.AuditActorUnattributed || events[1].ActorLabel != "" {
		t.Fatalf("a write carrying no identity must say it is unattributed, got %q/%q", events[1].ActorType, events[1].ActorLabel)
	}
}

func TestCollector_PrimaryForPrefersTheRoutedEntity(t *testing.T) {
	col := NewCollector()
	col.Add(Mutation{EntityType: "asset", EntityID: "a1", Action: domain.AuditActionCreate})
	col.Add(Mutation{EntityType: "risk", EntityID: "r1", Action: domain.AuditActionUpdate})
	if m, _ := col.PrimaryFor("r1"); m.EntityType != "risk" {
		t.Fatalf("PATCH /risks/r1 must be journalled as the risk, got %s", m.EntityType)
	}
	if m, _ := col.PrimaryFor(""); m.EntityType != "asset" {
		t.Fatalf("with no routed id the first mutation stands, got %s", m.EntityType)
	}
	col.Add(Mutation{EntityType: "approval", EntityID: "x", Explicit: true})
	if m, _ := col.PrimaryFor("r1"); !m.Explicit {
		t.Fatal("an explicit observation still carries the intent")
	}
}

// Linking an existing row through an association is an INSERT … ON CONFLICT DO
// NOTHING that inserts nothing. It must not be journalled as a creation.
func TestPlugin_NoOpUpsertIsNotACreate(t *testing.T) {
	db := setupGauge(t)
	tenant, actor := uuid.New(), uuid.New()
	ctx := WithActor(context.Background(), Actor{ID: &actor, TenantID: tenant})
	g := &gauge{ID: uuid.New(), TenantID: tenant, Level: 0.3}
	if err := db.WithContext(ctx).Create(g).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	dup := &gauge{ID: g.ID, TenantID: tenant, Level: 0.3}
	if err := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(dup).Error; err != nil {
		t.Fatalf("upsert: %v", err)
	}
	var n int64
	db.Model(&domain.AuditEvent{}).Where("tenant_id = ?", tenant).Count(&n)
	if n != 1 {
		t.Fatalf("want only the real create journalled, got %d entries", n)
	}
}

// gadget has a column the update below leaves out, so a pre-image that only
// read the selected columns shows up as a missing field.
type gadget struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid" json:"tenant_id"`
	Name     string    `json:"name"`
	Color    string    `json:"color"`
}

func (gadget) AuditEntityType() string { return "gadget" }
func (gadget) TableName() string       { return "gadgets" }

// The pre-image is read in a fresh statement. It used to inherit the
// update's Select and Omit, so a narrowed update journaled a "before" with the
// left-out columns empty, and the many2many replace behind risk ↔ asset links
// built an invalid query that aborted the whole transaction.
func TestPlugin_PreImageIgnoresTheUpdatesSelectAndOmit(t *testing.T) {
	cases := map[string]func(*gorm.DB) *gorm.DB{
		"select": func(db *gorm.DB) *gorm.DB { return db.Select("color") },
		"omit":   func(db *gorm.DB) *gorm.DB { return db.Omit("name") },
	}
	for name, narrow := range cases {
		t.Run(name, func(t *testing.T) {
			db := setup(t)
			if err := db.AutoMigrate(&gadget{}); err != nil {
				t.Fatalf("migrate: %v", err)
			}
			tenant, actor := uuid.New(), uuid.New()
			ctx := WithActor(context.Background(), Actor{ID: &actor, TenantID: tenant})

			g := &gadget{ID: uuid.New(), TenantID: tenant, Name: "orig", Color: "red"}
			if err := db.WithContext(ctx).Create(g).Error; err != nil {
				t.Fatalf("create: %v", err)
			}
			if err := narrow(db.WithContext(ctx).Model(g)).Updates(gadget{Color: "blue"}).Error; err != nil {
				t.Fatalf("update: %v", err)
			}

			var ev domain.AuditEvent
			if err := db.Where("tenant_id = ? AND action = ?", tenant, domain.AuditActionUpdate).Take(&ev).Error; err != nil {
				t.Fatalf("read update event: %v", err)
			}
			if got := ev.Before["name"]; got != "orig" {
				t.Fatalf("before.name = %v, want \"orig\": the pre-image inherited the update's column list", got)
			}
			if got := ev.Before["color"]; got != "red" {
				t.Fatalf("before.color = %v, want \"red\"", got)
			}
		})
	}
}

// The pre-image keeps the update's WHERE, and with it the tenant filter: an
// update refused because the id belongs to another tenant must not copy that
// tenant's row into the caller's trail.
func TestPlugin_PreImageNeverReadsAnotherTenantsRow(t *testing.T) {
	db := setup(t)
	if err := db.AutoMigrate(&gadget{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	caller, victim, actor := uuid.New(), uuid.New(), uuid.New()

	row := &gadget{ID: uuid.New(), TenantID: victim, Name: "victim-secret", Color: "red"}
	if err := db.WithContext(WithActor(context.Background(), Actor{ID: &actor, TenantID: victim})).Create(row).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	col := NewCollector()
	ctx := WithCollector(WithActor(context.Background(), Actor{ID: &actor, TenantID: caller}), col)
	forged := &gadget{ID: row.ID, TenantID: caller, Name: "mine", Color: "blue"}
	if err := tenantwrite.UpdateInTenant(db.WithContext(ctx), caller, forged); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("update of a foreign row: err = %v, want ErrNotFound", err)
	}
	for _, m := range col.Mutations() {
		if len(m.Before) != 0 {
			t.Fatalf("another tenant's row reached the caller's trail: before = %v", m.Before)
		}
	}
}

// A note completes the request's entry without replacing its row diff (#1976).
func TestCollector_NotesMergeIntoTheEntry(t *testing.T) {
	col := NewCollector()
	row := domain.JSONMap{"title": "Panne", "score": 8.1}
	col.Annotate(Note{EntityID: "r1", Name: "Panne", Field: "asset_ids", Before: []string{"a1"}, After: []string{}})
	col.Annotate(Note{EntityID: "other", Field: "asset_ids"})

	ev := &domain.AuditEvent{EntityID: "r1", After: row, ChangedFields: domain.StringList{"score"}}
	col.ApplyNotes(ev)
	if len(ev.ChangedFields) != 2 || ev.ChangedFields[1] != "asset_ids" || ev.After["score"] != 8.1 {
		t.Fatalf("entry = %+v", ev)
	}
	if ids, _ := ev.Before["asset_ids"].([]string); len(ids) != 1 {
		t.Fatalf("before = %+v", ev.Before)
	}
	if _, touched := row["asset_ids"]; touched {
		t.Fatal("the mutation's own snapshot was changed")
	}

	// Score unchanged: no row diff, and the entry still names the risk.
	bare := &domain.AuditEvent{EntityID: "r1"}
	col.ApplyNotes(bare)
	if bare.After["title"] != "Panne" || len(bare.ChangedFields) != 1 {
		t.Fatalf("entry = %+v", bare)
	}
}

// #1968 — repositories delete with a WHERE on an empty struct. The trail must
// name the rows that went, not the struct handed to GORM.

// relic is soft-deleted, as risks and vulnerabilities are.
type relic struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	TenantID  uuid.UUID      `gorm:"type:uuid" json:"tenant_id"`
	Name      string         `json:"name"`
	DeletedAt gorm.DeletedAt `json:"deleted_at"`
}

func (relic) AuditEntityType() string { return "relic" }
func (relic) TableName() string       { return "relics" }

func setupRelics(t *testing.T, tenant uuid.UUID, names ...string) (*gorm.DB, []*relic) {
	t.Helper()
	db := setup(t)
	if err := db.AutoMigrate(&relic{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	rows := make([]*relic, 0, len(names))
	for _, n := range names {
		r := &relic{ID: uuid.New(), TenantID: tenant, Name: n}
		if err := db.Create(r).Error; err != nil {
			t.Fatalf("create %s: %v", n, err)
		}
		rows = append(rows, r)
	}
	return db, rows
}

func TestPlugin_DeleteByWhereNamesTheDeletedRows(t *testing.T) {
	tenant := uuid.New()
	db, rows := setupRelics(t, tenant, "one", "two", "kept")
	col := NewCollector()
	ctx := WithCollector(WithActor(context.Background(), Actor{TenantID: tenant}), col)

	ids := []uuid.UUID{rows[0].ID, rows[1].ID}
	if err := db.WithContext(ctx).Where("id IN ? AND tenant_id = ?", ids, tenant).Delete(&relic{}).Error; err != nil {
		t.Fatalf("delete: %v", err)
	}

	got := map[string]Mutation{}
	for _, m := range col.Mutations() {
		got[m.EntityID] = m
	}
	if len(got) != 2 {
		t.Fatalf("want one observation per deleted row, got %+v", col.Mutations())
	}
	for _, r := range rows[:2] {
		m, ok := got[r.ID.String()]
		if !ok {
			t.Fatalf("%s is not named in the trail: %+v", r.Name, col.Mutations())
		}
		if m.Action != domain.AuditActionDelete || m.Before["name"] != r.Name || m.After != nil {
			t.Fatalf("wrong evidence for %s: %+v", r.Name, m)
		}
		if m.Summary != "delete relic "+r.Name {
			t.Fatalf("summary = %q", m.Summary)
		}
	}
}

// The id can come from the struct instead of a WHERE, or from both.
func TestPlugin_DeleteByPrimaryKeyNamesTheStoredRow(t *testing.T) {
	cases := map[string]func(*gorm.DB, *relic) *gorm.DB{
		"struct": func(db *gorm.DB, r *relic) *gorm.DB { return db.Delete(&relic{ID: r.ID}) },
		"slice":  func(db *gorm.DB, r *relic) *gorm.DB { return db.Delete(&[]relic{{ID: r.ID}}) },
		"inline": func(db *gorm.DB, r *relic) *gorm.DB { return db.Delete(&relic{}, "id = ?", r.ID) },
		"model":  func(db *gorm.DB, r *relic) *gorm.DB { return db.Model(&relic{ID: r.ID}).Delete(&relic{}) },
		"where + key": func(db *gorm.DB, r *relic) *gorm.DB {
			return db.Where("tenant_id = ?", r.TenantID).Delete(&relic{ID: r.ID})
		},
		"unscoped": func(db *gorm.DB, r *relic) *gorm.DB { return db.Unscoped().Where("id = ?", r.ID).Delete(&relic{}) },
	}
	for name, del := range cases {
		t.Run(name, func(t *testing.T) {
			tenant := uuid.New()
			db, rows := setupRelics(t, tenant, "target", "bystander")
			col := NewCollector()
			ctx := WithCollector(WithActor(context.Background(), Actor{TenantID: tenant}), col)
			if err := del(db.WithContext(ctx), rows[0]).Error; err != nil {
				t.Fatalf("delete: %v", err)
			}
			muts := col.Mutations()
			if len(muts) != 1 || muts[0].EntityID != rows[0].ID.String() || muts[0].Before["name"] != "target" {
				t.Fatalf("want the stored row alone, got %+v", muts)
			}
		})
	}
}

// A delete that matches nothing deleted nothing, and must not show the caller
// another tenant's row.
func TestPlugin_DeleteThatMatchesNoRowIsNotJournaled(t *testing.T) {
	caller, victim := uuid.New(), uuid.New()
	db, rows := setupRelics(t, victim, "victim-secret", "gone")
	if err := db.Where("id = ? AND tenant_id = ?", rows[1].ID, victim).Delete(&relic{}).Error; err != nil {
		t.Fatalf("first delete: %v", err)
	}

	cases := map[string]struct{ id, tenant uuid.UUID }{
		"unknown id":       {uuid.New(), caller},
		"another tenant's": {rows[0].ID, caller},
		"already deleted":  {rows[1].ID, victim},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			col := NewCollector()
			ctx := WithCollector(WithActor(context.Background(), Actor{TenantID: tc.tenant}), col)
			res := db.WithContext(ctx).Where("id = ? AND tenant_id = ?", tc.id, tc.tenant).Delete(&relic{})
			if res.Error != nil || res.RowsAffected != 0 {
				t.Fatalf("rows = %d, err = %v", res.RowsAffected, res.Error)
			}
			if muts := col.Mutations(); len(muts) != 0 {
				t.Fatalf("nothing was deleted, yet the trail got %+v", muts)
			}
		})
	}
}
