// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
)

func TestUpdateIncident_Success(t *testing.T) {
	f := newDowngradeFixture(t, "high")
	inc, err := f.svc.UpdateIncident(context.Background(), f.tenant, f.id, domain.IncidentUpdateRequest{Title: "renamed"}, f.asker.String())
	require.NoError(t, err)
	require.Equal(t, "renamed", inc.Title)
	require.Equal(t, "renamed", f.get(t).Title)
}

func TestUpdateIncident_NotFound(t *testing.T) {
	f := newDowngradeFixture(t, "high")
	_, err := f.svc.UpdateIncident(context.Background(), f.tenant, f.id+1, domain.IncidentUpdateRequest{Title: "x"}, f.asker.String())
	require.ErrorIs(t, err, domain.ErrNotFound)
}

// Another tenant, or none: the same answer as a missing incident, nothing written.
func TestUpdateIncident_Unauthorized(t *testing.T) {
	f := newDowngradeFixture(t, "high")
	for _, tenant := range []string{uuid.NewString(), ""} {
		_, err := f.svc.UpdateIncident(context.Background(), tenant, f.id, domain.IncidentUpdateRequest{Title: "x"}, f.asker.String())
		require.ErrorIs(t, err, domain.ErrNotFound)
	}
	require.Equal(t, "i", f.get(t).Title)
}
