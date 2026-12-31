// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package notification_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/application/notification"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/i18n"
)

// The recipient's language is looked up once per notice, inside the notice's
// tenant, and not at all when the producer already has it.
func TestNotifyInApp_ResolvesTheLanguageOnce(t *testing.T) {
	store := &memRepo{}
	tenant, user := uuid.New(), uuid.New()
	calls := 0
	uc := notification.NewUseCase(store).WithRecipientLanguage(func(gotTenant, gotUser uuid.UUID) i18n.Lang {
		calls++
		assert.Equal(t, tenant, gotTenant)
		assert.Equal(t, user, gotUser)
		return i18n.EN
	})

	require.NoError(t, uc.NotifyInApp(user, tenant, domain.NotificationTypeRiskReview, "Revue de risque requise", "x", nil, ""))
	assert.Equal(t, 1, calls)
	require.NoError(t, uc.NotifyInAppIn(i18n.FR, user, tenant, domain.NotificationTypeRiskReview, "Scan failed", "x", nil, ""))
	assert.Equal(t, 1, calls)

	require.Len(t, store.rows, 2)
	assert.Equal(t, "Risk review due", store.rows[0].Subject)
	assert.Equal(t, "Le scan a échoué", store.rows[1].Subject)
}
