// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rs/zerolog/log"
)

// Audit trails an entry can fail to reach.
const (
	AuditTrailEvents     = "audit_events"
	AuditTrailAuthLogs   = "auth_audit_logs"
	AuditSourceHTTP      = "http_middleware"
	AuditSourceGormHook  = "gorm_plugin"
	AuditSourceGovern    = "governance_usecase"
	AuditSourceSweep     = "acceptance_sweep"
	AuditSourceAuthLogin = "auth_audit_service"
)

// AuditWriteFailures counts audit entries that could not be stored (ADR 0001
// D6c, D-004). The write is best-effort by design, the user's action still
// succeeds, so without this counter a refused entry is invisible: a hole in the
// trail nobody can see (GHSA-85r4-9cw2-62cx). Labels are fixed vocabularies
// (the Audit* constants above), never a tenant, user or request value.
var AuditWriteFailures = promauto.NewCounterVec(prometheus.CounterOpts{
	Namespace: "openrisk",
	Name:      "audit_write_failures_total",
	Help:      "Audit entries that could not be written, by trail and writer.",
}, []string{"trail", "source"})

func init() {
	for _, tr := range []string{AuditTrailEvents, AuditTrailAuthLogs} {
		for _, src := range []string{AuditSourceHTTP, AuditSourceGormHook, AuditSourceGovern, AuditSourceSweep, AuditSourceAuthLogin} {
			AuditWriteFailures.WithLabelValues(tr, src).Add(0)
		}
	}
}

// RecordAuditWriteFailure logs and counts a best-effort audit write that
// failed. It is the one place the discard is made observable, so every writer
// reports the same way. The log carries the trail, the writer and the error
// text; no entry content, header value or identifier, since the entry is what
// failed and its fields are client-influenced.
func RecordAuditWriteFailure(trail, source string, err error) {
	if err == nil {
		return
	}
	AuditWriteFailures.WithLabelValues(trail, source).Inc()
	log.Error().Err(err).
		Str("event", "audit_write_failed").
		Str("trail", trail).
		Str("source", source).
		Msg("audit entry not written; the action itself was not affected")
}
