// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package governance

import (
	"strings"
	"testing"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/i18n"
)

// What the requester typed reaches the approver as typed, in both languages,
// while the lines the server writes around it are translated.
func TestPendingBody_KeepsTypedText(t *testing.T) {
	typed := "Approval from the CISO is required\nCannot connect to the VPN since Monday\nhigh\nReason: budget"
	req := &domain.ApprovalRequest{Title: "VPN", Description: typed, WorkflowName: "high"}
	body := (&ApprovalNotifier{}).pendingBody(req)

	for lang, opening := range map[i18n.Lang]string{
		i18n.FR: "Une demande attend votre décision.",
		i18n.EN: "A request is waiting for your decision.",
	} {
		got := i18n.TranslateText(lang, body)
		if !strings.HasPrefix(got, opening) || !strings.Contains(got, typed) {
			t.Errorf("%s:\n%q", lang, got)
		}
		if strings.ContainsAny(got, "\x02\x03") {
			t.Errorf("%s: marks left in %q", lang, got)
		}
	}
}
