// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package restoredrill

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/application/governance"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/infrastructure/tenantguard"
	"github.com/opendefender/openrisk/pkg/storage"
)

// The three checks, in the order they run. The first one that fails stops the
// run; the report still shows what ran.
const (
	CheckRows     = "rows"
	CheckEvidence = "evidence"
	CheckAudit    = "audit"
)

// DefaultAuditLimit is the most events GormAuditChainRepository.ListAll reads
// for one tenant. A longer trail would be verified only in part, so the drill
// fails it rather than call it intact.
const DefaultAuditLimit = 100000

// Config is what Run needs. DB is the restored scratch database, never the
// live one; Expected comes from the archive's row-counts.tsv.
type Config struct {
	DB         *gorm.DB
	Expected   Counts
	UploadsDir string
	AuditLimit int
}

// RowMismatch is a table and tenant whose restored row count differs from the
// count recorded with the backup.
type RowMismatch struct {
	Table    string
	Tenant   string
	Expected int64
	Restored int64
}

// EvidenceProblem is one evidence file that does not match its content_hash.
// Observed is the hash read from the restored file, or "missing" or
// "unreadable".
type EvidenceProblem struct {
	EvidenceID string
	TenantID   string
	FileRef    string
	Expected   string
	Observed   string
}

// AuditProblem is one tenant whose audit chain does not verify.
type AuditProblem struct {
	TenantID string
	Sequence int64
	Kind     string
	Detail   string
}

// TenantAudit is the verified size of one tenant's chain.
type TenantAudit struct {
	TenantID string
	Events   int64
}

// Result is what Run found. Ran lists the checks that ran, in order; Failed is
// the first one that failed, or empty.
type Result struct {
	Ran    []string
	Failed string

	Tables     int
	Expected   Counts
	Restored   Counts
	Mismatches []RowMismatch

	EvidenceChecked int
	Unhashed        []string
	EvidenceBad     []EvidenceProblem

	Audit    []TenantAudit
	AuditBad []AuditProblem
}

// OK reports whether every check ran and passed.
func (r *Result) OK() bool { return r.Failed == "" && len(r.Ran) == 3 }

// Run runs the row, evidence and audit checks, stopping at the first that
// fails. An error means a check could not run at all (database down, uploads
// directory missing); a failed check is not an error.
func Run(ctx context.Context, cfg Config) (*Result, error) {
	if cfg.DB == nil {
		return nil, errors.New("restore check: no database")
	}
	if cfg.AuditLimit <= 0 {
		cfg.AuditLimit = DefaultAuditLimit
	}
	res := &Result{Expected: cfg.Expected, Restored: Counts{}, Tables: len(cfg.Expected)}

	res.Ran = append(res.Ran, CheckRows)
	if err := checkRows(ctx, cfg, res); err != nil {
		return res, err
	}
	if len(res.Mismatches) > 0 {
		res.Failed = CheckRows
		return res, nil
	}

	tenants, err := tenantIDs(cfg.Expected)
	if err != nil {
		return res, err
	}

	res.Ran = append(res.Ran, CheckEvidence)
	if err := checkEvidence(ctx, cfg, tenants, res); err != nil {
		return res, err
	}
	if len(res.EvidenceBad) > 0 {
		res.Failed = CheckEvidence
		return res, nil
	}

	res.Ran = append(res.Ran, CheckAudit)
	if err := checkAudit(ctx, cfg, tenants, res); err != nil {
		return res, err
	}
	if len(res.AuditBad) > 0 {
		res.Failed = CheckAudit
	}
	return res, nil
}

// checkRows counts the restored rows of every table the backup recorded, per
// tenant, and compares. The query spans every tenant on purpose: the drill
// checks a whole instance restored into a scratch database.
func checkRows(ctx context.Context, cfg Config, res *Result) error {
	for _, table := range cfg.Expected.Tables() {
		ident, err := quoteTable(table)
		if err != nil {
			return err
		}
		var rows []struct {
			Tenant string
			N      int64
		}
		q := "SELECT COALESCE(CAST(tenant_id AS TEXT), '" + NoTenant + "') AS tenant, COUNT(*) AS n FROM " + ident + " GROUP BY 1"
		db := tenantguard.CrossTenant(cfg.DB.WithContext(ctx), "restore drill: per-tenant row counts of a scratch database (#1630)")
		if err := db.Raw(q).Scan(&rows).Error; err != nil {
			return fmt.Errorf("counting rows of %s: %w", table, err)
		}
		for _, r := range rows {
			res.Restored.Add(table, strings.ToLower(r.Tenant), r.N)
		}
		res.Mismatches = append(res.Mismatches, compareTable(table, cfg.Expected[table], res.Restored[table])...)
	}
	return nil
}

func compareTable(table string, expected, restored map[string]int64) []RowMismatch {
	keys := map[string]bool{}
	for k := range expected {
		keys[k] = true
	}
	for k := range restored {
		keys[k] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	var out []RowMismatch
	for _, tenant := range sorted {
		if expected[tenant] != restored[tenant] {
			out = append(out, RowMismatch{Table: table, Tenant: tenant, Expected: expected[tenant], Restored: restored[tenant]})
		}
	}
	return out
}

// quoteTable quotes a table name as pg_dump writes it after COPY: "table" or
// "schema.table", where either part may already be double-quoted ("user").
func quoteTable(name string) (string, error) {
	var parts []string
	var cur strings.Builder
	inQuotes := false
	for i := 0; i < len(name); i++ {
		ch := name[i]
		switch {
		case inQuotes && ch == '"' && i+1 < len(name) && name[i+1] == '"':
			cur.WriteByte('"')
			i++
		case ch == '"' && (inQuotes || cur.Len() == 0):
			inQuotes = !inQuotes
		case ch == '.' && !inQuotes:
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(ch)
		}
	}
	if inQuotes {
		return "", fmt.Errorf("table name %q has an unclosed quote", name)
	}
	parts = append(parts, cur.String())
	if len(parts) > 2 {
		return "", fmt.Errorf("table name %q has more than one dot", name)
	}
	for _, p := range parts {
		if p == "" {
			return "", fmt.Errorf("table name %q has an empty part", name)
		}
	}
	return pgx.Identifier(parts).Sanitize(), nil
}

func tenantIDs(c Counts) ([]uuid.UUID, error) {
	var out []uuid.UUID
	for _, s := range c.Tenants() {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, fmt.Errorf("tenant id %q in the row counts is not a uuid", s)
		}
		if id != uuid.Nil {
			out = append(out, id)
		}
	}
	return out, nil
}

// checkEvidence hashes every evidence file of every tenant, the way the
// integrity sweep selects them (#1628): live rows with a file_ref, in id order.
func checkEvidence(ctx context.Context, cfg Config, tenants []uuid.UUID, res *Result) error {
	store, err := storage.NewLocalStorage(cfg.UploadsDir)
	if err != nil {
		return fmt.Errorf("opening the restored uploads at %s: %w", cfg.UploadsDir, err)
	}
	repo := repository.NewGormEvidenceRepository(cfg.DB)
	for _, tenant := range tenants {
		after := uuid.Nil
		for {
			page, err := repo.ListFilesForIntegrity(ctx, tenant, after, 500)
			if err != nil {
				return fmt.Errorf("listing evidence files of tenant %s: %w", tenant, err)
			}
			for i := range page {
				ev := page[i]
				after = ev.ID
				if ev.TenantID != tenant || ev.FileRef == "" {
					continue
				}
				if ev.ContentHash == "" {
					res.Unhashed = append(res.Unhashed, ev.ID.String())
					continue
				}
				res.EvidenceChecked++
				observed := hashFile(ctx, store, ev.FileRef)
				if !strings.EqualFold(observed, ev.ContentHash) {
					res.EvidenceBad = append(res.EvidenceBad, EvidenceProblem{
						EvidenceID: ev.ID.String(), TenantID: tenant.String(), FileRef: ev.FileRef,
						Expected: strings.ToLower(ev.ContentHash), Observed: observed,
					})
				}
			}
			if len(page) < 500 {
				break
			}
		}
	}
	return nil
}

func hashFile(ctx context.Context, store *storage.LocalStorage, key string) string {
	rc, err := store.Open(ctx, key)
	switch {
	case errors.Is(err, storage.ErrNotFound):
		return "missing"
	case err != nil:
		return "unreadable"
	}
	defer rc.Close()
	h := sha256.New()
	if _, err := io.Copy(h, rc); err != nil {
		return "unreadable"
	}
	return hex.EncodeToString(h.Sum(nil))
}

// checkAudit verifies each tenant's audit chain with the same use case as
// GET /governance/audit-events/verify.
func checkAudit(ctx context.Context, cfg Config, tenants []uuid.UUID, res *Result) error {
	repo := repository.NewGormAuditChainRepository(cfg.DB)
	verify := governance.NewVerifyAuditChainUseCase(repo)
	for _, tenant := range tenants {
		var n int64
		if err := cfg.DB.WithContext(ctx).Table("audit_events").Where("tenant_id = ?", tenant).Count(&n).Error; err != nil {
			return fmt.Errorf("counting audit events of tenant %s: %w", tenant, err)
		}
		if n == 0 {
			continue
		}
		if n > int64(cfg.AuditLimit) {
			res.AuditBad = append(res.AuditBad, AuditProblem{
				TenantID: tenant.String(), Kind: "too_long",
				Detail: fmt.Sprintf("%d events, more than the %d the verifier reads in one pass", n, cfg.AuditLimit),
			})
			continue
		}
		rep, err := verify.Execute(ctx, tenant)
		if err != nil {
			return fmt.Errorf("verifying the audit chain of tenant %s: %w", tenant, err)
		}
		res.Audit = append(res.Audit, TenantAudit{TenantID: tenant.String(), Events: rep.TotalEvents})
		if !rep.Valid {
			p := AuditProblem{TenantID: tenant.String(), Kind: "break"}
			if len(rep.Breaks) > 0 {
				b := rep.Breaks[0]
				p.Sequence, p.Kind, p.Detail = b.Sequence, b.Kind, b.Detail
				if len(rep.Breaks) > 1 {
					p.Detail += fmt.Sprintf(" (and %d more)", len(rep.Breaks)-1)
				}
			}
			res.AuditBad = append(res.AuditBad, p)
		}
	}
	return nil
}
