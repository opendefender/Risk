// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package restoredrill

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// drillFixture is a restored instance in miniature: two tenants, each with
// one evidence file on disk and a three-event audit chain.
type drillFixture struct {
	db       *gorm.DB
	uploads  string
	tenants  []uuid.UUID
	evidence []domain.Evidence
	expected Counts
}

func newFixture(t *testing.T) *drillFixture {
	t.Helper()
	db, err := testdb.Open(t, sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&domain.Evidence{}, &domain.AuditEvent{}, &domain.AuditChainSeal{}))

	f := &drillFixture{db: db, uploads: t.TempDir(), expected: Counts{}}
	base := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	for i := 0; i < 2; i++ {
		tenant := uuid.New()
		f.tenants = append(f.tenants, tenant)

		body := []byte("evidence of tenant " + tenant.String())
		key := tenant.String() + "/" + uuid.NewString() + ".txt"
		require.NoError(t, os.MkdirAll(filepath.Join(f.uploads, tenant.String()), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(f.uploads, key), body, 0o600))
		sum := sha256.Sum256(body)
		ev := domain.Evidence{
			ID: uuid.New(), TenantID: tenant, Title: "policy", Type: domain.EvidenceType("document"),
			FileRef: key, Filename: "policy.txt", CollectedAt: base,
			ContentHash: hex.EncodeToString(sum[:]), HashAlgorithm: "sha256",
		}
		require.NoError(t, db.Create(&ev).Error)
		f.evidence = append(f.evidence, ev)
		f.expected.Add("evidences", tenant.String(), 1)

		prev := domain.GenesisHash
		for seq := int64(1); seq <= 3; seq++ {
			ae := domain.AuditEvent{
				TenantID: tenant, Action: domain.AuditActionUpdate, EntityType: "risk",
				EntityID: "r-1", Summary: "updated", CreatedAt: base.Add(time.Duration(seq) * time.Second),
			}
			ae.SealChain(seq, prev)
			prev = ae.Hash
			require.NoError(t, db.Create(&ae).Error)
		}
		f.expected.Add("audit_events", tenant.String(), 3)
	}
	return f
}

func (f *drillFixture) run(t *testing.T) *Result {
	t.Helper()
	res, err := Run(context.Background(), Config{DB: f.db, Expected: f.expected, UploadsDir: f.uploads})
	require.NoError(t, err)
	return res
}

func TestRestoreCheck_Success(t *testing.T) {
	f := newFixture(t)
	res := f.run(t)

	require.True(t, res.OK(), "failed check: %s", res.Failed)
	require.Equal(t, []string{CheckRows, CheckEvidence, CheckAudit}, res.Ran)
	require.Equal(t, 2, res.EvidenceChecked)
	require.Len(t, res.Audit, 2)
	md := Markdown(res)
	for _, tenant := range f.tenants {
		require.Contains(t, md, "| "+tenant.String()+" | 4 | 4 |")
	}
}

func TestRestoreCheck_MissingRowNamesTableAndTenant(t *testing.T) {
	f := newFixture(t)
	f.expected.Add("evidences", f.tenants[1].String(), 1) // the backup recorded one more row

	res := f.run(t)

	require.Equal(t, CheckRows, res.Failed)
	require.Equal(t, []string{CheckRows}, res.Ran)
	require.Equal(t, []RowMismatch{{Table: "evidences", Tenant: f.tenants[1].String(), Expected: 2, Restored: 1}}, res.Mismatches)
	require.Contains(t, Markdown(res), "| evidences | "+f.tenants[1].String()+" | 2 | 1 |")
}

func TestRestoreCheck_CorruptedEvidenceNamesIDAndHashes(t *testing.T) {
	f := newFixture(t)
	ev := f.evidence[0]
	require.NoError(t, os.WriteFile(filepath.Join(f.uploads, ev.FileRef), []byte("tampered"), 0o600))
	sum := sha256.Sum256([]byte("tampered"))

	res := f.run(t)

	require.Equal(t, CheckEvidence, res.Failed)
	require.Equal(t, []EvidenceProblem{{
		EvidenceID: ev.ID.String(), TenantID: ev.TenantID.String(), FileRef: ev.FileRef,
		Expected: ev.ContentHash, Observed: hex.EncodeToString(sum[:]),
	}}, res.EvidenceBad)
	require.Contains(t, Markdown(res), ev.ID.String())
}

func TestRestoreCheck_NotFoundEvidenceFile(t *testing.T) {
	f := newFixture(t)
	ev := f.evidence[1]
	require.NoError(t, os.Remove(filepath.Join(f.uploads, ev.FileRef)))

	res := f.run(t)

	require.Equal(t, CheckEvidence, res.Failed)
	require.Len(t, res.EvidenceBad, 1)
	require.Equal(t, "missing", res.EvidenceBad[0].Observed)
}

func TestRestoreCheck_LegacyEvidenceIsListedNotFailed(t *testing.T) {
	f := newFixture(t)
	legacy := domain.Evidence{
		ID: uuid.New(), TenantID: f.tenants[0], Title: "old", Type: domain.EvidenceType("document"),
		FileRef: f.tenants[0].String() + "/old.txt", CollectedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	}
	require.NoError(t, f.db.Create(&legacy).Error)
	f.expected.Add("evidences", f.tenants[0].String(), 1)

	res := f.run(t)

	require.True(t, res.OK(), "failed check: %s", res.Failed)
	require.Equal(t, []string{legacy.ID.String()}, res.Unhashed)
}

func TestRestoreCheck_BrokenAuditChainNamesTenant(t *testing.T) {
	f := newFixture(t)
	broken := f.tenants[0]
	require.NoError(t, f.db.Model(&domain.AuditEvent{}).
		Where("tenant_id = ? AND sequence = ?", broken, 2).
		Update("summary", "rewritten").Error)

	res := f.run(t)

	require.Equal(t, CheckAudit, res.Failed)
	require.Len(t, res.AuditBad, 1)
	require.Equal(t, broken.String(), res.AuditBad[0].TenantID)
	require.Equal(t, int64(2), res.AuditBad[0].Sequence)
	require.Contains(t, Markdown(res), "| "+broken.String()+" | 2 |")
}

func TestRestoreCheck_AuditTrailLongerThanTheVerifierFails(t *testing.T) {
	f := newFixture(t)
	res, err := Run(context.Background(), Config{DB: f.db, Expected: f.expected, UploadsDir: f.uploads, AuditLimit: 2})
	require.NoError(t, err)
	require.Equal(t, CheckAudit, res.Failed)
	require.Equal(t, "too_long", res.AuditBad[0].Kind)
}

func TestReadCounts_Success(t *testing.T) {
	in := "# table\ttenant\trows\npublic.risks\t2c0b7c8e-6a47-4f53-9b3a-0e8f2b0e6c11\t3\npublic.risks\t-\t1\n\n"
	c, err := ReadCounts(strings.NewReader(in))
	require.NoError(t, err)
	require.Equal(t, int64(3), c["public.risks"]["2c0b7c8e-6a47-4f53-9b3a-0e8f2b0e6c11"])
	require.Equal(t, int64(1), c["public.risks"][NoTenant])
	require.Equal(t, []string{"2c0b7c8e-6a47-4f53-9b3a-0e8f2b0e6c11"}, c.Tenants())
}

func TestReadCounts_RejectsMalformedLines(t *testing.T) {
	for _, in := range []string{"public.risks\t3\n", "public.risks\tt\t-1\n", "public.risks\tt\tmany\n"} {
		_, err := ReadCounts(strings.NewReader(in))
		require.Error(t, err, in)
	}
}

func TestQuoteTable_RejectsOddNames(t *testing.T) {
	q, err := quoteTable("public.risks")
	require.NoError(t, err)
	require.Equal(t, `"public"."risks"`, q)
	q, err = quoteTable(`public."user"`)
	require.NoError(t, err)
	require.Equal(t, `"public"."user"`, q)
	q, err = quoteTable(`public."odd""name.x"`)
	require.NoError(t, err)
	require.Equal(t, `"public"."odd""name.x"`, q)
	for _, bad := range []string{"", "a.b.c", ".risks", "public.", `public."open`} {
		_, err := quoteTable(bad)
		require.Error(t, err, bad)
	}
}

func TestRunCLI_MissingInputIsAnError(t *testing.T) {
	var stderr bytes.Buffer
	never := func() (*gorm.DB, error) { t.Fatal("must not connect"); return nil, nil }

	require.Equal(t, ExitError, RunCLI(context.Background(), nil, io.Discard, &stderr, never))
	require.Contains(t, stderr.String(), "--counts and --report are required")

	stderr.Reset()
	missing := filepath.Join(t.TempDir(), "row-counts.tsv")
	report := filepath.Join(t.TempDir(), "checks.md")
	require.Equal(t, ExitError, RunCLI(context.Background(), []string{"--counts", missing, "--report", report}, io.Discard, &stderr, never))
}

func TestRunCLI_WritesTheReportAndExitsOnFailure(t *testing.T) {
	f := newFixture(t)
	f.expected.Add("audit_events", f.tenants[0].String(), 5)
	dir := t.TempDir()
	countsPath := filepath.Join(dir, "row-counts.tsv")
	var tsv strings.Builder
	for _, table := range f.expected.Tables() {
		for tenant, n := range f.expected[table] {
			tsv.WriteString(table + "\t" + tenant + "\t" + strconv.FormatInt(n, 10) + "\n")
		}
	}
	require.NoError(t, os.WriteFile(countsPath, []byte(tsv.String()), 0o600))
	report := filepath.Join(dir, "checks.md")

	var stderr bytes.Buffer
	connect := func() (*gorm.DB, error) { return f.db, nil }
	code := RunCLI(context.Background(),
		[]string{"--counts", countsPath, "--uploads", f.uploads, "--report", report}, io.Discard, &stderr, connect)

	require.Equal(t, ExitCheckFailed, code)
	body, err := os.ReadFile(report)
	require.NoError(t, err)
	require.Contains(t, string(body), "| audit_events | "+f.tenants[0].String()+" | 8 | 3 |")

	var stdout bytes.Buffer
	code = RunCLI(context.Background(),
		[]string{"--counts", countsPath, "--uploads", f.uploads, "--report", "-"}, &stdout, &stderr, connect)
	require.Equal(t, ExitCheckFailed, code)
	require.Equal(t, string(body), stdout.String())
}
