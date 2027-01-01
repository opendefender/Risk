// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/opendefender/openrisk/internal/domain"
)

// #1976: a POST below a record changes it. Reading it as a creation journalled
// "created the risk" each time a control was linked.
func TestActionFor_PostBelowARecordIsAnUpdate(t *testing.T) {
	for _, tc := range []struct {
		name, method, verb, id string
		want                   domain.AuditAction
	}{
		{"collection", "POST", "", "", domain.AuditActionCreate},
		{"sub-resource", "POST", "control-mappings", "r1", domain.AuditActionUpdate},
		{"sub-resource delete", "DELETE", "", "m1", domain.AuditActionDelete},
		{"named verb", "POST", "approve", "r1", domain.AuditActionApprove},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, actionFor(tc.method, tc.verb, tc.id))
		})
	}
}
