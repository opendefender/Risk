// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package orgdeletion

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
)

var errAuditDown = errors.New("audit down")

type failingAudit struct{}

func (failingAudit) AppendTx(context.Context, *gorm.DB, *domain.AuditEvent) error {
	return errAuditDown
}

// #1869 — the due list is read before the purge starts. A request withdrawn in
// between, or an account that came back, must leave the organisation untouched.
func TestPurgeTenant_LeavesAWithdrawnRequestAlone_Postgres(t *testing.T) {
	db := migratedDB(t)
	ctx := context.Background()
	cases := []struct {
		name, reason, change string
		want                 domain.OrgDeletionStatus
		purged               bool
	}{
		{"cancelled", "closing down", `UPDATE org_deletion_requests SET status = 'canceled' WHERE requested_by = ?`, domain.DeletionCanceled, false},
		{"confirmed", domain.OrgDeletionReasonEmailUnconfirmed, `UPDATE users SET email_unconfirmed_since = NULL WHERE id = ?`, domain.DeletionCanceled, false},
		{"used and signed out", domain.OrgDeletionReasonEmailUnconfirmed, `UPDATE users SET unconfirmed_seen_at = now() WHERE id = ?`, domain.DeletionCanceled, false},
		{"still abandoned", domain.OrgDeletionReasonEmailUnconfirmed, `UPDATE users SET updated_at = now() WHERE id = ?`, domain.DeletionPending, true},
		{"asked for by its owner, who still signs in", "closing down", `UPDATE users SET last_login = now() WHERE id = ?`, domain.DeletionPending, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			org, id, since := uuid.New(), uuid.New(), time.Now().Add(-40*24*time.Hour)
			short := id.String()[:13]
			require.NoError(t, db.Create(&domain.User{ID: id, Email: short + "@example.test", Username: short, Password: "x",
				IsActive: true, DefaultOrgID: &org, EmailUnconfirmedSince: &since}).Error)
			require.NoError(t, db.Create(&domain.Organization{ID: org, Name: short, Slug: short, OwnerID: id, IsActive: true}).Error)
			require.NoError(t, db.Create(&domain.OrganizationMember{ID: uuid.New(), OrganizationID: org, UserID: id, Role: domain.RoleRoot, IsActive: true}).Error)
			req := domain.OrgDeletionRequest{ID: uuid.New(), OrganizationID: org, RequestedBy: id, Status: domain.DeletionPending,
				Reason: tc.reason, CreatedAt: time.Now().Add(-8 * 24 * time.Hour), ScheduledPurgeAt: time.Now().Add(-time.Hour)}
			require.NoError(t, db.Create(&req).Error)
			t.Cleanup(func() {
				db.Exec(`DELETE FROM org_deletion_requests WHERE organization_id = ?`, org)
				db.Exec(`DELETE FROM organization_members WHERE organization_id = ?`, org)
				db.Exec(`UPDATE users SET default_org_id = NULL WHERE id = ?`, id)
				db.Exec(`DELETE FROM organizations WHERE id = ?`, org)
				db.Exec(`DELETE FROM users WHERE id = ?`, id)
			})
			require.NoError(t, db.Exec(tc.change, id).Error)

			if tc.want == domain.DeletionCanceled && tc.reason == domain.OrgDeletionReasonEmailUnconfirmed {
				// The entry is refused: not withdrawn, and above all not erased.
				broken := NewTablePurger(db, nil, t.TempDir())
				broken.audit = failingAudit{}
				_, err := broken.PurgeTenant(ctx, req, time.Now())
				require.ErrorIs(t, err, errAuditDown)
				var pending int64
				require.NoError(t, db.Raw(`SELECT count(*) FROM org_deletion_requests d JOIN organizations o ON o.id = d.organization_id
					WHERE d.id = ? AND d.status = 'pending' AND d.locked_at IS NULL AND o.is_active`, req.ID).Scan(&pending).Error)
				require.EqualValues(t, 1, pending)
			}

			_, err := NewTablePurger(db, nil, t.TempDir()).PurgeTenant(ctx, req, time.Now())
			if tc.purged {
				require.ErrorIs(t, err, domain.ErrOrgPurgeDeferred)
			} else {
				require.ErrorIs(t, err, domain.ErrOrgPurgeWithdrawn)
			}
			var row struct {
				Status         domain.OrgDeletionStatus
				OrgActive, Mem bool
			}
			require.NoError(t, db.Raw(`SELECT d.status, o.is_active AS org_active, m.is_active AS mem
				FROM org_deletion_requests d JOIN organizations o ON o.id = d.organization_id
				JOIN organization_members m ON m.organization_id = o.id WHERE d.organization_id = ?`, org).Scan(&row).Error)
			assert.Equal(t, tc.want, row.Status)
			assert.Equal(t, !tc.purged, row.OrgActive)
			assert.Equal(t, !tc.purged, row.Mem)

			// #2018: the purge itself withdraws a deletion the system scheduled, and
			// says so in the organisation's trail. Nothing else here adds an entry.
			trail, err := repository.NewGormAuditChainRepository(db).ListAll(ctx, org, domain.AuditEventFilter{EntityType: "org_deletion_request"})
			require.NoError(t, err)
			if tc.reason != domain.OrgDeletionReasonEmailUnconfirmed || tc.purged {
				assert.Empty(t, trail)
				return
			}
			require.Len(t, trail, 1)
			assert.Nil(t, trail[0].ActorID)
			assert.Equal(t, domain.AuditJobUnconfirmedAccounts, trail[0].ActorLabel)
			assert.Equal(t, req.ID.String(), trail[0].EntityID)
			assert.Equal(t, string(domain.PurgeWithdrawnAccountActive), trail[0].After["withdrawal_cause"])
			assert.True(t, trail[0].VerifyHash())
		})
	}
}
