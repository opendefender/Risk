//go:build crosstenant

// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package crosstenant

import (
	"encoding/json"
	"testing"
)

// reportBacklog is how many reports are queued ahead of the seeded one.
const reportBacklog = 20

// TestCrossTenant_ReportSeed_BusyQueue checks that the KindReport seed returns a
// finished report while the report worker has a queue in front of it, then runs
// the two report writes that flaked behind such a queue (#1611). A seed that
// returns a queued report lets the worker write B's row between the before and
// after reads, which reads as a MUTATION by A.
func TestCrossTenant_ReportSeed_BusyQueue(t *testing.T) {
	h := newHarness(t)

	t.Run("the seed returns a finished report", func(t *testing.T) {
		h.queueReports(t)
		s := h.seedFresh(h.B, KindReport)
		if s == nil {
			t.Fatal("cannot seed a report for tenant B behind a busy queue")
		}
		if got := h.reportState(t, h.B, s[KindReport]); got != "succeeded" {
			t.Fatalf("the seed returned a report in run_state %q, want succeeded: the worker still has to write it", got)
		}
	})

	want := map[string]bool{
		"POST /api/v1/reports/:reportId/transition": true,
		"POST /api/v1/reports":                      true,
	}
	for _, p := range allProbes() {
		if !want[p.ID()] {
			continue
		}
		delete(want, p.ID())
		t.Run(p.ID(), func(t *testing.T) {
			h.queueReports(t)
			h.evaluateProbe(t, p)
		})
	}
	for id := range want {
		t.Errorf("suite defect: no probe %s, the test no longer covers it", id)
	}
}

// queueReports queues reportBacklog reports for tenant A and does not wait for
// them. The worker takes the oldest report of any tenant first, so a report
// created next waits behind them.
//
// Without a backlog a seed that does not wait could pass too, so the newest
// report must still be queued. A worker that wakes up during the batch can keep
// up with it; it then sleeps until its next tick, and another batch gets ahead.
func (h *harness) queueReports(t *testing.T) {
	t.Helper()
	const batches = 5
	state := ""
	for range batches {
		last := ""
		for range reportBacklog {
			last = h.create(h.A, "/api/v1/reports", jb(map[string]any{
				"type": "executive_summary", "format": "pdf",
			}))
			if last == "" {
				t.Fatal("suite defect: cannot queue a report for tenant A")
			}
		}
		if state = h.reportState(t, h.A, last); state == "queued" {
			return
		}
	}
	t.Fatalf("suite defect: the newest report is %q after %d batches of %d, so the queue is never busy; raise reportBacklog", state, batches, reportBacklog)
}

// reportState is the run_state p reads on its own report.
func (h *harness) reportState(t *testing.T, p *principal, id string) string {
	t.Helper()
	status, body := h.do(p, "GET", uncached("/api/v1/reports/"+id), "")
	var r struct {
		RunState string `json:"run_state"`
	}
	if err := json.Unmarshal([]byte(body), &r); status != 200 || err != nil {
		t.Fatalf("read of report %s as %s answered %d %.200s", id, p.name, status, body)
	}
	return r.RunState
}
