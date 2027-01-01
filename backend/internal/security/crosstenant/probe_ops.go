// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package crosstenant

// Operations probes (#1530): automation runs, bulk operations, notifications,
// reports, evidence links, incident actions, risk acceptance and onboarding.
//
// These are the routes that act on something other than a plain entity: a
// trace held in memory, a queued job, a per-user inbox row, a link between two
// entities, a state that only exists after an approval. Every kind below is
// created through the API; none is seeded by SQL, so SQLSeeds stays empty.
//
// The live test TestCrossTenant_Automation_Bulk_Notifications_Reports (suite_ops_test.go)
// runs exactly these rows, one subtest per route. TestCrossTenant leaves them
// out, so the Bearer suite runs each once; TestCrossTenant_CookieSession and
// TestCrossTenant_TwoTenantPrincipal run them too (#1601).

const (
	// KindDryRun is a finished dry-run trace of a rule; the id is minted by the
	// server, held in memory and tenant-keyed.
	KindDryRun Kind = "dryrun"
	// KindExecution is one recorded run of a rule, the thing replay re-runs.
	KindExecution Kind = "execution"
	// KindBulkOp is a finished bulk job (an export over a filter that matches no
	// risk, so nothing is read or written by its worker).
	KindBulkOp Kind = "bulkop"
	// KindNotification is one unread in-app notification of the tenant's root.
	KindNotification Kind = "notification"
	// KindEvidenceLink is an evidence item linked to a control; KindControlLink
	// is that control. They are always seeded together.
	KindEvidenceLink Kind = "evidencelink"
	KindControlLink  Kind = "controllink"
	// KindIncidentAction is an action of an incident (integer id, global
	// sequence).
	KindIncidentAction Kind = "incidentaction"
	// KindAcceptedRisk is a risk in residual_accepted with an unspent governance
	// approval behind it, so that a renewal can succeed for its owner.
	KindAcceptedRisk Kind = "acceptedrisk"
	// KindTreatedRisk is a risk in treatment, in a tenant with a second
	// administrator to approve: its acceptance can be requested (#1985).
	KindTreatedRisk Kind = "treatedrisk"
	// KindClosableRisk is an untreated risk owned by the tenant's root, in a
	// tenant with a CISO: its closure can be requested (#1965).
	KindClosableRisk Kind = "closablerisk"
	// KindClosureRequest is the CISO's pending request to close that risk, which
	// the root may approve. They are always seeded together.
	KindClosureRequest Kind = "closurerequest"
	// KindOnboarding is the tenant's own onboarding state (virtual: it is
	// created by the first read, and nothing is seeded).
	KindOnboarding Kind = "onboarding"
)

func init() {
	for k, v := range map[Kind]KindSpec{
		KindDryRun:         {ReadPath: "/api/v1/automation/dry-runs/{dryrun}"},
		KindExecution:      {ReadPath: "/api/v1/automation/rules/{rule}/executions"},
		KindBulkOp:         {ReadPath: "/api/v1/bulk-operations/{bulkop}"},
		KindNotification:   {ReadPath: "/api/v1/notifications"},
		KindEvidenceLink:   {ReadPath: "/api/v1/evidence/{evidencelink}"},
		KindControlLink:    {ReadPath: "/api/v1/evidence/{evidencelink}"},
		KindIncidentAction: {ReadPath: "/api/v1/incidents/{incident}/actions", IntID: true},
		KindAcceptedRisk:   {ReadPath: "/api/v1/risks/{acceptedrisk}"},
		KindTreatedRisk:    {ReadPath: "/api/v1/risks/{treatedrisk}/acceptance"},
		KindClosableRisk:   {ReadPath: "/api/v1/risks/{closablerisk}/closure"},
		KindClosureRequest: {ReadPath: "/api/v1/risks/{closablerisk}/closure"},
		KindOnboarding:     {ReadPath: "/api/v1/onboarding/state"},
	} {
		Kinds[k] = v
	}
}

// opsProbes are the rows of this group. allProbes appends them, so the ratchet
// counts them.
var opsProbes = []Probe{
	get("/api/v1/automation/dry-runs/:id", KindDryRun),
	post("/api/v1/automation/executions/:id/replay", `{}`, KindExecution),
	allow(post("/api/v1/automation/rules", `{"name":"xt-attacker","trigger":"manual","actions":[{"type":"assign_owner","target":"{{user}}"}]}`, KindUser),
		"saving a rule is inert: the answer is 201 for a foreign and a random target, and no object of the other tenant is read or written by the save", "RR-21", 201),

	// The filter matches no risk, so the job reads and writes nothing: the foreign
	// mitigation_id is the only thing under test.
	post("/api/v1/bulk-operations", `{"operation_type":"assign_mitigation","mitigation_id":"{{mitigation}}","filter_query":{"status":"xt-no-such-status"}}`, KindMitigation),
	get("/api/v1/bulk-operations/:id", KindBulkOp),
	post("/api/v1/risks/bulk", `{"type":"add_tags","risk_ids":["{{risk}}"],"tags":["attacker"]}`, KindRisk),
	get("/api/v1/risks/:id/acceptance", KindRisk),
	post("/api/v1/risks/:id/acceptance", `{"reason":"attacker","months":1}`, KindTreatedRisk),
	post("/api/v1/risks/:id/acceptance/renew", `{}`, KindAcceptedRisk),

	allow(del("/api/v1/notifications/:notificationId", KindNotification),
		"a notification is addressed by id, user and tenant together and the delete reports no row count: the answer is 200 for a foreign and a random id, and nothing is deleted", "RR-20", 200),
	allow(patch("/api/v1/notifications/:notificationId/read", ``, KindNotification),
		"a notification is addressed by id, user and tenant together and the update reports no row count: the answer is 200 for a foreign and a random id, and nothing is changed", "RR-20", 200),

	post("/api/v1/reports", `{"type":"executive_summary","format":"pdf","supersedes":"{{report}}"}`, KindReport),
	allow(post("/api/v1/reports/jobs", `{"kind":"compliance_framework","params":{"framework_id":"{{framework}}"}}`, KindFramework),
		"a generation failure is a 201 with a failed job (\"framework not found\"), identical for a foreign and a random framework id; the test also requires the job to be failed, so no document of the other tenant is produced", "RR-22", 201),

	del("/api/v1/evidence/:evidenceId/links/:controlId", KindEvidenceLink, KindControlLink),
	put("/api/v1/incidents/:id/actions/:actionId", `{"status":"done"}`, KindIncident, KindIncidentAction),
	allow(put("/api/v1/onboarding/steps/:step", `{"answers":{"goal":"xt"}}`, "=goal", KindOnboarding),
		"the step is a literal and the state is the caller's own (tenant and user from the session): there is no foreign id to name, so the answer is 200 and the other tenant's onboarding state is verified unchanged", "RR-23", 200),
}
