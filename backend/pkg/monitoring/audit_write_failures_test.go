// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package monitoring

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func TestRecordAuditWriteFailure_LogsTheClassNotTheDriverMessage(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Logger
	log.Logger = zerolog.New(&buf)
	defer func() { log.Logger = prev }()

	c := AuditWriteFailures.WithLabelValues(AuditTrailEvents, AuditSourceHTTP)
	before := testutil.ToFloat64(c)

	pgErr := &pgconn.PgError{Code: "22021", Message: `invalid byte sequence for encoding "UTF8": 0xe9 secret-byte`}
	RecordAuditWriteFailure(AuditTrailEvents, AuditSourceHTTP, fmt.Errorf("insert: %w", pgErr))
	RecordAuditWriteFailure(AuditTrailEvents, AuditSourceHTTP, errors.New("connection reset: leaked-value"))
	RecordAuditWriteFailure(AuditTrailEvents, AuditSourceHTTP, nil)

	out := buf.String()
	if !strings.Contains(out, `"error_class":"22021"`) || !strings.Contains(out, `"error_class":"non_pg_error"`) {
		t.Fatalf("classes missing from log: %s", out)
	}
	if strings.Contains(out, "secret-byte") || strings.Contains(out, "leaked-value") {
		t.Fatalf("driver message leaked into the log: %s", out)
	}
	if got := testutil.ToFloat64(c) - before; got != 2 {
		t.Fatalf("counter moved by %v, want 2 (nil error is not a failure)", got)
	}
}
