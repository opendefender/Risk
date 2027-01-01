// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package actioncenter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
)

// The route deliberately carries no RequirePermission middleware: the gating is
// finer-grained than any single permission string, because one endpoint spans
// six resources. That decision is only defensible while the role→category map
// never shows a role something its own permission preset would refuse.
//
// This test is what makes it defensible. It fails the moment someone adds a
// category to a role that cannot read it — which is exactly the mistake the
// missing middleware would otherwise let through, and it would surface as a
// list of titles the caller cannot open rather than as a denied request.
func TestRoleCategoryMapNeverExceedsTheRolesOwnPermissions(t *testing.T) {
	for role, ranks := range roleCategories {
		perms := map[domain.PermissionKey]bool{}
		for _, p := range domain.BusinessRolePermissions(role) {
			perms[p] = true
		}
		require.NotEmpty(t, perms, "role %q resolves to no permissions at all", role)

		for _, rank := range ranks {
			need, ok := categoryReadPermission[rank]
			require.True(t, ok, "category rank %d granted to %q has no declared read permission", rank, role)
			require.Truef(t, perms[need],
				"role %q is shown category %d but its preset lacks %q — the Action Center would list records the caller cannot open",
				role, rank, need)
		}
	}
}

// The map must only ever name roles that actually exist, or a typo would
// silently downgrade someone to the approvals-only default.
func TestRoleCategoryMapNamesOnlyRealRoles(t *testing.T) {
	for role := range roleCategories {
		require.Truef(t, domain.IsBusinessRole(role),
			"roleCategories names %q, which is not a business role — a typo here fails open to the default, silently", role)
	}
}

// Every rank the map hands out must be one the gather step knows how to build,
// and must be inside the documented 1..6 range the API contract publishes.
func TestRoleCategoryMapUsesDeclaredRanksOnly(t *testing.T) {
	valid := map[int]bool{
		RankOverdueMitigation: true, RankCriticalRisk: true, RankPendingApproval: true,
		RankOpenIncident: true, RankExpiringEvidence: true, RankOverdueRemediation: true,
		RankVulnerabilitySLA: true, RankVendorFollowUp: true, RankMitigationReview: true,
		RankExpiredAcceptance: true,
	}
	for role, ranks := range roleCategories {
		for _, r := range ranks {
			require.Truef(t, valid[r], "role %q is granted unknown category rank %d", role, r)
			require.Truef(t, r >= 1 && r <= 10, "rank %d for %q is outside the published 1..10 contract", r, role)
		}
	}
}

// Written out a second time on purpose: the checks above read the same map the
// use case enforces, so weakening an entry would otherwise pass unnoticed.
func TestCategoryReadPermissions(t *testing.T) {
	require.Equal(t, map[int]domain.PermissionKey{
		RankOverdueMitigation:  "mitigations:read",
		RankCriticalRisk:       "risks:read",
		RankOpenIncident:       "incidents:read",
		RankExpiringEvidence:   "compliance:evidences:read",
		RankOverdueRemediation: "compliance:remediations:read",
		RankVulnerabilitySLA:   "vulnerabilities:read",
		RankVendorFollowUp:     "vendors:read",
		RankMitigationReview:   "mitigations:read",
		RankExpiredAcceptance:  "risks:read",
	}, categoryReadPermission)
}

// An access token can be narrower than its owner: the job role alone must not
// open a category, for a named role or for an administrator.
func TestActionCenter_FollowsTheRequestPermissions(t *testing.T) {
	for _, admin := range []bool{false, true} {
		repo := newStub()
		repo.role = domain.BusinessRoleRSSI
		seedAll(repo)
		who := caller()
		who.IsAdmin = admin
		who.CanRead = func(p string) bool { return p == "risks:read" }
		res, err := newUC(repo).GetActionCenter(who, 100, 0)
		require.NoError(t, err)
		require.Equal(t, []ItemType{ItemTypeCriticalRisk}, types(res.Data), "admin=%v", admin)
		require.Equal(t, 1, res.Total)

		who.CanRead = nil
		res, err = newUC(repo).GetActionCenter(who, 100, 0)
		require.NoError(t, err)
		require.Empty(t, res.Data, "no permission list must deny")
	}
}
