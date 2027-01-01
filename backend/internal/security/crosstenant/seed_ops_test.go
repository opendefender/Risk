//go:build crosstenant

// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package crosstenant

import (
	"encoding/json"
	"sync"
	"time"
)

// opsSeeders creates the kinds of probe_ops.go through the API, as the user a
// real client would be. No row is written by SQL.
func opsSeeders() map[Kind]seeder {
	linked := func(h *harness, p *principal) map[Kind]string {
		c := h.seedFresh(p, KindControl)
		if c == nil {
			return nil
		}
		e := h.create(p, "/api/v1/evidence", jb(map[string]any{
			"title": h.canary(p, KindEvidenceLink), "description": h.canary(p, KindEvidenceLink),
			"control_ids": []string{c[KindControl]},
		}))
		if e == "" {
			return nil
		}
		return map[Kind]string{
			KindEvidenceLink: e, KindControlLink: c[KindControl],
			KindControl: c[KindControl], KindFramework: c[KindFramework],
		}
	}
	return map[Kind]seeder{
		KindDryRun: func(h *harness, p *principal) map[Kind]string {
			rule := h.manualRule(p, KindDryRun)
			if rule == "" {
				return nil
			}
			id := h.create(p, "/api/v1/automation/rules/"+rule+"/dry-run", `{}`)
			return with(one(KindDryRun, id), KindRule, rule)
		},
		KindExecution: func(h *harness, p *principal) map[Kind]string {
			rule := h.manualRule(p, KindExecution)
			if rule == "" {
				return nil
			}
			id := h.create(p, "/api/v1/automation/rules/"+rule+"/run", `{"confirm":true}`)
			return with(one(KindExecution, id), KindRule, rule)
		},
		KindBulkOp: func(h *harness, p *principal) map[Kind]string {
			// An export over a filter that matches no risk: the worker reads and
			// writes nothing. It is awaited, so the row is final when B reads it.
			id := h.create(p, "/api/v1/bulk-operations", jb(map[string]any{
				"operation_type": "export", "filter_query": map[string]any{"status": "xt-no-such-status"}, "export_format": "json",
			}))
			if id == "" {
				return nil
			}
			for i := 0; i < 60; i++ {
				_, body := h.do(p, "GET", "/api/v1/bulk-operations/"+id, "")
				var op struct {
					Status string `json:"status"`
				}
				_ = json.Unmarshal([]byte(body), &op)
				if op.Status == "completed" || op.Status == "failed" {
					return one(KindBulkOp, id)
				}
				time.Sleep(250 * time.Millisecond)
			}
			h.t.Logf("seed: bulk operation %s of %s did not finish in 15s", id, p.name)
			return nil
		},
		KindNotification: func(h *harness, p *principal) map[Kind]string {
			// No route writes a notification for its own user, so one is produced
			// the way production does: a rule whose notify action targets the
			// admins, run by the root (who is the tenant's admin).
			msg := h.canary(p, KindNotification) + "-" + randHex(3)
			rule := h.create(p, "/api/v1/automation/rules", jb(map[string]any{
				"name": msg, "description": msg, "trigger": "manual",
				"actions": []map[string]any{{"type": "notify", "channels": []string{"in_app"}, "target": "admin", "message": msg}},
			}))
			if rule == "" {
				return nil
			}
			if st, body := h.do(p, "POST", "/api/v1/automation/rules/"+rule+"/run", `{"confirm":true}`); st != 200 {
				h.t.Logf("seed: run of notify rule as %s answered %d %.200s", p.name, st, body)
				return nil
			}
			st, body := h.do(p, "GET", "/api/v1/notifications", "")
			if st != 200 {
				return nil
			}
			var list struct {
				Data []struct {
					ID      string `json:"id"`
					Message string `json:"message"`
				} `json:"data"`
			}
			_ = json.Unmarshal([]byte(body), &list)
			for _, n := range list.Data {
				if n.Message == msg {
					p.learn(n.ID)
					return one(KindNotification, n.ID)
				}
			}
			h.t.Logf("seed: no notification with the canary in the list of %s", p.name)
			return nil
		},
		KindEvidenceLink: linked,
		KindControlLink:  linked,
		KindIncidentAction: func(h *harness, p *principal) map[Kind]string {
			i := h.seedFresh(p, KindIncident)
			if i == nil {
				return nil
			}
			c := h.canary(p, KindIncidentAction)
			id := h.create(p, "/api/v1/incidents/"+i[KindIncident]+"/actions", jb(map[string]any{"title": c, "description": c}))
			return with(one(KindIncidentAction, id), KindIncident, i[KindIncident])
		},
		KindClosableRisk: func(h *harness, p *principal) map[Kind]string {
			if h.cisoFor(p) == nil {
				return nil
			}
			return h.closableRisk(p)
		},
		KindClosureRequest: func(h *harness, p *principal) map[Kind]string {
			ciso := h.cisoFor(p)
			if ciso == nil {
				return nil
			}
			r := h.closableRisk(p)
			if r == nil {
				return nil
			}
			path := "/api/v1/risks/" + r[KindClosableRisk] + "/closure"
			if st, b := h.do(ciso, "POST", path, jb(map[string]any{"reason": h.canary(p, KindClosureRequest)})); st < 200 || st > 299 {
				h.t.Logf("seed: closure request as the CISO of %s answered %d %.200s", p.name, st, b)
				return nil
			}
			_, b := h.do(p, "GET", path, "")
			var view struct {
				Request *struct {
					ID string `json:"id"`
				} `json:"request"`
			}
			if err := json.Unmarshal([]byte(b), &view); err != nil || view.Request == nil {
				h.t.Logf("seed: no closure request to read for %s: %.200s", p.name, b)
				return nil
			}
			p.learn(view.Request.ID)
			return with(r, KindClosureRequest, view.Request.ID)
		},
		KindTreatedRisk: func(h *harness, p *principal) map[Kind]string {
			if h.approverFor(p) == nil {
				return nil
			}
			risk := h.riskInTreatment(p, KindTreatedRisk)
			if risk == "" {
				return nil
			}
			return map[Kind]string{KindTreatedRisk: risk, KindRisk: risk}
		},
		KindAcceptedRisk: func(h *harness, p *principal) map[Kind]string {
			return h.acceptedRisk(p)
		},
		KindOnboarding: func(h *harness, p *principal) map[Kind]string {
			return map[Kind]string{KindOnboarding: p.tenantID}
		},
	}
}

// manualRule creates a rule that only a human run starts (trigger "manual"), so
// no platform event fires it behind the test's back, and returns its id.
func (h *harness) manualRule(p *principal, kind Kind) string {
	c := h.canary(p, kind) + "-" + randHex(3)
	return h.create(p, "/api/v1/automation/rules", jb(map[string]any{
		"name": c, "description": c, "trigger": "manual",
		"actions": []map[string]any{{"type": "notify", "channels": []string{"in_app"}, "target": "admin", "message": c}},
	}))
}

var (
	approverMu sync.Mutex
	approvers  = map[*principal]*principal{}
)

// approverFor is a second admin of p's tenant, created and logged in through the
// production routes: four-eyes forbids the requester from deciding their own
// request, so an acceptance needs another person.
func (h *harness) approverFor(p *principal) *principal {
	approverMu.Lock()
	a, ok := approvers[p]
	approverMu.Unlock()
	if ok {
		return a
	}
	n := randHex(4)
	email := "xt-" + h.run + "-" + p.name + "-ap" + n + "@xt.example.com"
	status, body := h.do(p, "POST", "/api/v1/users", jb(map[string]any{
		"email": email, "username": "xtap" + n + p.name, "full_name": h.canary(p, KindAcceptedRisk),
		"password": testPassword, "role": "admin",
	}))
	if status != 201 {
		h.t.Logf("seed: POST users (approver) as %s answered %d %.200s", p.name, status, body)
		return nil
	}
	a = &principal{name: p.name, email: email, tenantID: p.tenantID, memo: map[Kind]map[Kind]string{}, ids: map[string]struct{}{}}
	a.userID = h.idOf(p, body)
	h.login(a)
	approverMu.Lock()
	approvers[p] = a
	approverMu.Unlock()
	return a
}

var cisos = map[*principal]*principal{}

// cisoFor is a member of p's tenant with the CISO profile, created and logged in
// through the production routes: closing an untreated risk takes the owner and
// the CISO, two people (#1965).
func (h *harness) cisoFor(p *principal) *principal {
	approverMu.Lock()
	defer approverMu.Unlock()
	if c, ok := cisos[p]; ok {
		return c
	}
	n := randHex(4)
	email := "xt-" + h.run + "-" + p.name + "-ci" + n + "@xt.example.com"
	status, body := h.do(p, "POST", "/api/v1/users", jb(map[string]any{
		"email": email, "username": "xtci" + n + p.name, "full_name": h.canary(p, KindClosableRisk),
		"password": testPassword, "business_role": "rssi",
	}))
	if status != 201 {
		h.t.Logf("seed: POST users (CISO) as %s answered %d %.200s", p.name, status, body)
		return nil
	}
	c := &principal{name: p.name, email: email, tenantID: p.tenantID, memo: map[Kind]map[Kind]string{}, ids: map[string]struct{}{}}
	c.userID = h.idOf(p, body)
	h.login(c)
	cisos[p] = c
	return c
}

// closableRisk is a fresh identified risk. Its creator, p, owns it.
func (h *harness) closableRisk(p *principal) map[Kind]string {
	r := h.seedFresh(p, KindRisk)
	if r == nil {
		return nil
	}
	id := r[KindRisk]
	if st, b := h.do(p, "POST", "/api/v1/risks/"+id+"/transition", `{"to":"identified"}`); st != 200 {
		h.t.Logf("seed: transition to identified as %s answered %d %.200s", p.name, st, b)
		return nil
	}
	return map[Kind]string{KindClosableRisk: id, KindRisk: id}
}

// adminAccepts has an administrator sign p's risk acceptances. Every
// organization is created with a workflow for them (#1985), owner then CISO,
// which the seeds replace: their risks have no owner.
func (h *harness) adminAccepts(p *principal, kind Kind) {
	_, body := h.do(p, "GET", "/api/v1/governance/workflows", "")
	var existing []struct {
		ID          string `json:"id"`
		RequestType string `json:"request_type"`
	}
	_ = json.Unmarshal([]byte(body), &existing)
	for _, w := range existing {
		if w.RequestType != "risk_acceptance" {
			continue
		}
		if st, b := h.do(p, "PUT", "/api/v1/governance/workflows/"+w.ID, jb(map[string]any{
			"name": h.canary(p, kind), "request_type": "risk_acceptance",
			"steps": []map[string]any{{"approver_role": "admin"}},
		})); st != 200 {
			h.t.Logf("seed: risk acceptance workflow as %s answered %d %.200s", p.name, st, b)
		}
		return
	}
	h.t.Logf("seed: %s has no risk acceptance workflow", p.name)
}

// riskInTreatment walks a new risk to in_treatment, in a tenant where an
// administrator signs acceptances. Empty when a step was refused.
func (h *harness) riskInTreatment(p *principal, kind Kind) string {
	fail := func(step string, status int, body string) string {
		h.t.Logf("seed: risk in treatment, %s as %s answered %d %.200s", step, p.name, status, body)
		return ""
	}
	h.adminAccepts(p, kind)
	r := h.seedFresh(p, KindRisk)
	if r == nil {
		return ""
	}
	risk := r[KindRisk]
	for _, to := range []string{"identified", "assessed", "treatment_planned"} {
		if st, b := h.do(p, "POST", "/api/v1/risks/"+risk+"/transition", jb(map[string]any{"to": to})); st != 200 {
			return fail("transition to "+to, st, b)
		}
	}
	if st, b := h.do(p, "POST", "/api/v1/risks/"+risk+"/mitigations", jb(map[string]any{
		"title": h.canary(p, kind), "description": "x", "status": "PLANNED",
	})); st != 201 {
		return fail("create mitigation", st, b)
	}
	if st, b := h.do(p, "POST", "/api/v1/risks/"+risk+"/transition", `{"to":"in_treatment"}`); st != 200 {
		return fail("transition to in_treatment", st, b)
	}
	return risk
}

// acceptedRisk walks a risk through the production lifecycle to residual_accepted
// and leaves a second, approved and unspent governance request behind it, which
// is what POST /risks/:id/acceptance/renew needs.
func (h *harness) acceptedRisk(p *principal) map[Kind]string {
	appr := h.approverFor(p)
	if appr == nil {
		return nil
	}
	fail := func(step string, status int, body string) map[Kind]string {
		h.t.Logf("seed: accepted risk, %s as %s answered %d %.200s", step, p.name, status, body)
		return nil
	}
	risk := h.riskInTreatment(p, KindAcceptedRisk)
	if risk == "" {
		return nil
	}
	approve := func() bool {
		st, b := h.do(p, "POST", "/api/v1/governance/approvals", jb(map[string]any{
			"title": h.canary(p, KindAcceptedRisk), "entity_type": "risk_acceptance", "entity_id": risk, "request_type": "risk_acceptance",
		}))
		if st != 201 {
			fail("request approval", st, b)
			return false
		}
		id := h.idOf(p, b)
		if st, b := h.do(appr, "POST", "/api/v1/governance/approvals/"+id+"/decide", `{"decision":"approve","comment":"xt"}`); st != 200 {
			fail("decide approval", st, b)
			return false
		}
		return true
	}
	if !approve() {
		return nil
	}
	if st, b := h.do(p, "POST", "/api/v1/risks/"+risk+"/transition", `{"to":"residual_accepted"}`); st != 200 {
		return fail("transition to residual_accepted", st, b)
	}
	// The first approval is spent on the acceptance: a renewal needs a new one.
	if !approve() {
		return nil
	}
	return map[Kind]string{KindAcceptedRisk: risk, KindRisk: risk}
}
