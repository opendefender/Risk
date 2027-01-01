// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/application/entity"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1960 — a relation query names its columns in raw SQL, and fetchRelations
// returns before running that SELECT when the count is zero. A wrong column
// therefore stays silent until a real row matches. Every query here runs
// against the migrated schema with at least one matching row.

type relationGraph struct {
	tenant       uuid.UUID
	asset, other *domain.Asset
	risk         *domain.Risk
	vuln         *domain.Vulnerability
	control      *domain.ComplianceControl
	evidence     *domain.Evidence
	incident     *domain.Incident
	mitigation   *domain.Mitigation
}

func relationAsset(t *testing.T, tx *gorm.DB, tenant uuid.UUID, name string) *domain.Asset {
	t.Helper()
	a := &domain.Asset{ID: uuid.New(), TenantID: tenant, Name: name, Type: "Server", Criticality: domain.CriticalityHigh}
	require.NoError(t, tx.Create(a).Error)
	return a
}

func relationEdge(t *testing.T, tx *gorm.DB, tenant, source, target uuid.UUID, kind domain.DependencyType) {
	t.Helper()
	require.NoError(t, tx.Create(&domain.AssetDependency{
		ID: uuid.New(), TenantID: tenant, SourceAssetID: source, TargetAssetID: target, Type: kind,
	}).Error)
}

// seedRelationGraph gives one tenant a row behind every relation query.
func seedRelationGraph(t *testing.T, tx *gorm.DB, prefix string) *relationGraph {
	t.Helper()
	now := time.Now().UTC()
	g := &relationGraph{tenant: uuid.New()}
	g.asset = relationAsset(t, tx, g.tenant, prefix+"-app")
	g.other = relationAsset(t, tx, g.tenant, prefix+"-db")
	relationEdge(t, tx, g.tenant, g.asset.ID, g.other.ID, domain.DepRunsOn)

	g.risk = &domain.Risk{
		ID: uuid.New(), TenantID: g.tenant, Name: prefix + "-risk", Title: prefix + "-risk",
		Probability: 0.5, Impact: 5, Score: 5, AssetID: &g.asset.ID, CreatedBy: uuid.New(),
	}
	g.risk.SetState(domain.StateDraft)
	require.NoError(t, tx.Create(g.risk).Error)

	g.vuln = &domain.Vulnerability{
		ID: uuid.New(), TenantID: g.tenant, CVEID: "CVE-2021-44228", Title: prefix + "-vuln",
		Severity: domain.VulnSeverityCritical, PriorityTier: "P1", Status: domain.VulnStatus("open"),
		Source: domain.VulnSourceNessus, AssetID: &g.asset.ID, RiskID: &g.risk.ID, FirstSeen: now, LastSeen: now,
	}
	require.NoError(t, tx.Create(g.vuln).Error)

	g.mitigation = &domain.Mitigation{
		ID: uuid.New(), TenantID: g.tenant, RiskID: g.risk.ID, Title: prefix + "-plan",
		Status: domain.MitigationPlanned, CreatedBy: uuid.New(),
	}
	require.NoError(t, tx.Create(g.mitigation).Error)

	framework := &domain.ComplianceFramework{ID: uuid.New(), TenantID: g.tenant, Name: prefix + "-framework", Version: "2022"}
	require.NoError(t, tx.Create(framework).Error)
	g.control = &domain.ComplianceControl{
		ID: uuid.New(), TenantID: g.tenant, FrameworkID: framework.ID, ReferenceCode: "A.5.1",
		Name: prefix + "-control", Status: domain.ControlStatusImplemented,
	}
	require.NoError(t, tx.Create(g.control).Error)
	require.NoError(t, tx.Create(&domain.RiskControlMapping{
		ID: uuid.New(), TenantID: g.tenant, RiskID: g.risk.ID, FrameworkID: framework.ID, ControlID: &g.control.ID,
	}).Error)

	g.evidence = &domain.Evidence{
		ID: uuid.New(), TenantID: g.tenant, Title: prefix + "-evidence", Type: domain.EvidenceTypeDocument,
		Review: domain.EvidenceReview("accepted"), Source: domain.EvidenceSourceManual, CollectedAt: now,
	}
	require.NoError(t, tx.Create(g.evidence).Error)
	require.NoError(t, tx.Create(&domain.EvidenceControlLink{
		TenantID: g.tenant, EvidenceID: g.evidence.ID, ControlID: g.control.ID, CreatedAt: now,
	}).Error)

	g.incident = &domain.Incident{
		TenantID: g.tenant.String(), Title: prefix + "-incident", IncidentType: "phishing",
		Severity: "high", Status: "investigating", Origin: "manual",
		RiskIDs: domain.StringList{g.risk.ID.String()}, AssetIDs: domain.StringList{g.asset.ID.String()},
	}
	require.NoError(t, tx.Create(g.incident).Error)
	return g
}

type relationCase struct {
	title string
	run   func(ctx context.Context, tenant uuid.UUID) ([]entity.RelationRow, int, error)
}

// relationCases calls every method of entity.RelationReader on g's rows, with
// the title of the one row each must return.
func relationCases(repo entity.RelationReader, g *relationGraph) map[string]relationCase {
	const limit = 25
	byID := func(title string, id uuid.UUID, q func(context.Context, uuid.UUID, uuid.UUID, int) ([]entity.RelationRow, int, error)) relationCase {
		return relationCase{title, func(ctx context.Context, tenant uuid.UUID) ([]entity.RelationRow, int, error) {
			return q(ctx, tenant, id, limit)
		}}
	}
	byIncident := func(title string, q func(context.Context, uuid.UUID, uint, int) ([]entity.RelationRow, int, error)) relationCase {
		return relationCase{title, func(ctx context.Context, tenant uuid.UUID) ([]entity.RelationRow, int, error) {
			return q(ctx, tenant, g.incident.ID, limit)
		}}
	}
	return map[string]relationCase{
		"RisksForAsset":           byID(g.risk.Name, g.asset.ID, repo.RisksForAsset),
		"VulnerabilitiesForAsset": byID(g.vuln.Title, g.asset.ID, repo.VulnerabilitiesForAsset),
		"FindingsForAsset":        byID(g.vuln.Title, g.asset.ID, repo.FindingsForAsset),
		"IncidentsForAsset":       byID(g.incident.Title, g.asset.ID, repo.IncidentsForAsset),
		"DependenciesForAsset":    byID(g.other.Name, g.asset.ID, repo.DependenciesForAsset),
		"AssetsForRisk":           byID(g.asset.Name, g.risk.ID, repo.AssetsForRisk),
		"MitigationsForRisk":      byID(g.mitigation.Title, g.risk.ID, repo.MitigationsForRisk),
		"IncidentsForRisk":        byID(g.incident.Title, g.risk.ID, repo.IncidentsForRisk),
		"ControlsForRisk":         byID(g.control.Name, g.risk.ID, repo.ControlsForRisk),
		"VulnerabilitiesForRisk":  byID(g.vuln.Title, g.risk.ID, repo.VulnerabilitiesForRisk),
		"RisksForControl":         byID(g.risk.Name, g.control.ID, repo.RisksForControl),
		"EvidenceForControl":      byID(g.evidence.Title, g.control.ID, repo.EvidenceForControl),
		"ControlsForEvidence":     byID(g.control.Name, g.evidence.ID, repo.ControlsForEvidence),
		"AssetsForVulnerability":  byID(g.asset.Name, g.vuln.ID, repo.AssetsForVulnerability),
		"RisksForVulnerability":   byID(g.risk.Name, g.vuln.ID, repo.RisksForVulnerability),
		"RisksForIncident":        byIncident(g.risk.Name, repo.RisksForIncident),
		"AssetsForIncident":       byIncident(g.asset.Name, repo.AssetsForIncident),
	}
}

func TestEntityRelations_Postgres_Success(t *testing.T) {
	testdb.InRolledBackPostgresTx(t, "asset_dependencies", func(tx *gorm.DB) {
		g := seedRelationGraph(t, tx, "pg-1960")
		port := reflect.TypeOf((*entity.RelationReader)(nil)).Elem()
		cases := relationCases(NewGormEntityRelationRepository(tx), g)
		for i := 0; i < port.NumMethod(); i++ {
			assert.Contains(t, cases, port.Method(i).Name, "a relation query has no case here")
		}

		for name := range cases {
			t.Run(name, func(t *testing.T) {
				// A nested transaction is a savepoint: one refused query must not
				// abort the outer transaction and fail the cases after it.
				err := tx.Transaction(func(sp *gorm.DB) error {
					c := relationCases(NewGormEntityRelationRepository(sp), g)[name]
					rows, total, err := c.run(context.Background(), g.tenant)
					if err != nil {
						return err
					}
					assert.Equal(t, 1, total)
					if assert.Len(t, rows, 1) {
						assert.Equal(t, c.title, rows[0].Title)
					}
					return nil
				})
				assert.NoError(t, err)
			})
		}
	})
}

// Criterion 1: an edge is listed from both of its ends, with the other asset's
// name and the edge's kind.
func TestDependenciesForAsset_Postgres_Success(t *testing.T) {
	testdb.InRolledBackPostgresTx(t, "asset_dependencies", func(tx *gorm.DB) {
		tenant := uuid.New()
		app, host, client := relationAsset(t, tx, tenant, "app"), relationAsset(t, tx, tenant, "host"), relationAsset(t, tx, tenant, "client")
		relationEdge(t, tx, tenant, app.ID, host.ID, domain.DepRunsOn)
		relationEdge(t, tx, tenant, client.ID, app.ID, domain.DepConnectsTo)

		rows, total, err := NewGormEntityRelationRepository(tx).DependenciesForAsset(context.Background(), tenant, app.ID, 25)
		require.NoError(t, err)
		assert.Equal(t, 2, total)
		assert.ElementsMatch(t, []entity.RelationRow{
			{ID: host.ID.String(), Title: "host", Subtitle: "Server", Severity: string(domain.CriticalityHigh), Label: "runs_on"},
			{ID: client.ID.String(), Title: "client", Subtitle: "Server", Severity: string(domain.CriticalityHigh), Label: "connects_to"},
		}, rows)
	})
}

// Criterion 2: no edge means an empty list, not an error.
func TestDependenciesForAsset_Postgres_NotFound(t *testing.T) {
	testdb.InRolledBackPostgresTx(t, "asset_dependencies", func(tx *gorm.DB) {
		tenant := uuid.New()
		alone := relationAsset(t, tx, tenant, "alone")
		rows, total, err := NewGormEntityRelationRepository(tx).DependenciesForAsset(context.Background(), tenant, alone.ID, 25)
		require.NoError(t, err)
		assert.Zero(t, total)
		assert.Empty(t, rows)
	})
}

// Criterion 3: an edge that names another tenant's asset is dropped, in either
// direction, and another tenant reads none of the edges.
func TestDependenciesForAsset_Postgres_Unauthorized(t *testing.T) {
	testdb.InRolledBackPostgresTx(t, "asset_dependencies", func(tx *gorm.DB) {
		ctx := context.Background()
		tenant, foreign := uuid.New(), uuid.New()
		app, host := relationAsset(t, tx, tenant, "app"), relationAsset(t, tx, tenant, "host")
		secret := relationAsset(t, tx, foreign, "secret")
		relationEdge(t, tx, tenant, app.ID, host.ID, domain.DepRunsOn)
		relationEdge(t, tx, tenant, app.ID, secret.ID, domain.DepDependsOn)
		relationEdge(t, tx, tenant, secret.ID, app.ID, domain.DepDependsOn)
		relationEdge(t, tx, foreign, app.ID, host.ID, domain.DepBacksUpTo)

		repo := NewGormEntityRelationRepository(tx)
		rows, total, err := repo.DependenciesForAsset(ctx, tenant, app.ID, 25)
		require.NoError(t, err)
		assert.Equal(t, 1, total)
		require.Len(t, rows, 1)
		assert.Equal(t, host.ID.String(), rows[0].ID)
		assert.Equal(t, "runs_on", rows[0].Label)

		rows, total, err = repo.DependenciesForAsset(ctx, foreign, app.ID, 25)
		require.NoError(t, err)
		assert.Zero(t, total)
		assert.Empty(t, rows)
	})
}
