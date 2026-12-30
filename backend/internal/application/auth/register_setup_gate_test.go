// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/registrationdb"
)

type fakeGate struct {
	pending bool
	err     error
}

func (g fakeGate) NeedsSetup(context.Context) (bool, error) { return g.pending, g.err }

// #1917: on an unclaimed install a stranger must not register: users would stop
// being empty, /setup would close for good and the stranger would own the first tenant.
func TestRegister_SetupPending(t *testing.T) {
	db, _ := registrationdb.Open(t, true)
	uc := realRegisterUseCase(db, true).WithSetupGate(fakeGate{pending: true})

	out, err := uc.Execute(context.Background(), validInput())

	require.Error(t, err)
	assert.Nil(t, out)
	var ae *domain.AppError
	require.ErrorAs(t, err, &ae)
	assert.Equal(t, 403, ae.Code)
	assert.Equal(t, ReasonSetupPending, ae.Reason)
	assert.ErrorIs(t, err, domain.ErrForbidden)
	var n int64
	require.NoError(t, db.Model(&domain.User{}).Count(&n).Error)
	assert.Zero(t, n, "nothing is written")
}

func TestRegister_SetupGate_OpenOnceSetupIsDone(t *testing.T) {
	db, _ := registrationdb.Open(t, true)
	_, err := realRegisterUseCase(db, true).WithSetupGate(fakeGate{pending: false}).Execute(context.Background(), validInput())
	require.NoError(t, err)
}

func TestRegister_SetupGate_FailsClosedWhenItCannotTell(t *testing.T) {
	db, _ := registrationdb.Open(t, true)
	_, err := realRegisterUseCase(db, true).WithSetupGate(fakeGate{err: errors.New("db down")}).Execute(context.Background(), validInput())
	require.Error(t, err)
	var n int64
	require.NoError(t, db.Model(&domain.User{}).Count(&n).Error)
	assert.Zero(t, n)
}
