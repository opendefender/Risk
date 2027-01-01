// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package setup

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/auth"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/infrastructure/setuptoken"
	"github.com/opendefender/openrisk/internal/testsupport/registrationdb"
	"github.com/opendefender/openrisk/pkg/pwpolicy"
)

const goodPassword = "Ancre-Vitrail7-Cobalt"

type fixture struct {
	db        *gorm.DB
	store     *setuptoken.Store
	tokenFile string
	token     string
	hasher    *auth.Argon2idPasswordHasher
	uc        *CompleteSetupUseCase
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	db, _ := registrationdb.Open(t, true)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1) // every pooled ":memory:" connection is its own database

	tokenFile := filepath.Join(t.TempDir(), "secrets", "setup_token")
	store := setuptoken.New(tokenFile)
	_, err = store.Ensure()
	require.NoError(t, err)
	raw, err := os.ReadFile(tokenFile)
	require.NoError(t, err)

	hasher := auth.NewArgon2idPasswordHasherWithParams(auth.Argon2idParams{Time: 1, Memory: 1024, Threads: 1})
	return &fixture{
		db: db, store: store, tokenFile: tokenFile, token: strings.TrimSpace(string(raw)), hasher: hasher,
		uc: NewCompleteSetupUseCase(store, repository.NewGormSetupRepository(db), hasher, pwpolicy.New()),
	}
}

func (f *fixture) input() Input {
	return Input{Token: f.token, FullName: "Awa Diop", Email: "  Awa.Diop@Acme-Corp.TEST ", Password: goodPassword, OrganizationName: "Acme Corp"}
}

func (f *fixture) users(t *testing.T) int64 {
	t.Helper()
	var n int64
	require.NoError(t, f.db.Model(&domain.User{}).Count(&n).Error)
	return n
}

func appErr(t *testing.T, err error) *domain.AppError {
	t.Helper()
	var ae *domain.AppError
	require.ErrorAs(t, err, &ae)
	return ae
}

func TestCompleteSetup_Success(t *testing.T) {
	f := newFixture(t)

	needs, err := f.uc.NeedsSetup(context.Background())
	require.NoError(t, err)
	require.True(t, needs)

	out, err := f.uc.Execute(context.Background(), f.input())
	require.NoError(t, err)
	assert.Equal(t, "awa.diop@acme-corp.test", out.Email)

	var user domain.User
	require.NoError(t, f.db.First(&user, "id = ?", out.UserID).Error)
	assert.True(t, f.hasher.Verify(user.Password, goodPassword), "the password is stored as an Argon2id hash")
	assert.Equal(t, "Awa Diop", user.FullName)
	require.NotNil(t, user.DefaultOrgID)
	assert.Equal(t, out.OrganizationID, *user.DefaultOrgID)

	var org domain.Organization
	require.NoError(t, f.db.First(&org, "id = ?", out.OrganizationID).Error)
	assert.Equal(t, "Acme Corp", org.Name)
	assert.Equal(t, "acme-corp", org.Slug)
	assert.Equal(t, user.ID, org.OwnerID)

	var member domain.OrganizationMember
	require.NoError(t, f.db.Where("organization_id = ? AND user_id = ?", org.ID, user.ID).First(&member).Error)
	assert.Equal(t, domain.RoleRoot, member.Role)

	var bindings int64
	require.NoError(t, f.db.Model(&domain.UserTenant{}).Where("user_id = ? AND tenant_id = ?", user.ID, org.ID).Count(&bindings).Error)
	assert.EqualValues(t, 1, bindings, "the RBAC mirror is written, nothing repairs it until the next boot")

	assert.NoFileExists(t, f.tokenFile, "the token file is deleted on success")
	needs, err = f.uc.NeedsSetup(context.Background())
	require.NoError(t, err)
	assert.False(t, needs)

	// The token cannot be used again.
	_, err = f.uc.Execute(context.Background(), f.input())
	require.Error(t, err)
	assert.Equal(t, 404, appErr(t, err).Code)
}

func TestCompleteSetup_NotFound(t *testing.T) {
	t.Run("users already exist", func(t *testing.T) {
		f := newFixture(t)
		require.NoError(t, f.db.Create(&domain.User{ID: uuid.New(), Email: "someone@example.test", Username: "someone"}).Error)

		_, err := f.uc.Execute(context.Background(), f.input())
		require.Error(t, err)
		ae := appErr(t, err)
		assert.ErrorIs(t, err, domain.ErrNotFound)
		assert.Equal(t, 404, ae.Code)
		assert.Equal(t, ReasonNotAvailable, ae.Reason)
		assert.EqualValues(t, 1, f.users(t))
	})

	t.Run("no setup token exists", func(t *testing.T) {
		f := newFixture(t)
		require.NoError(t, f.store.Consume())

		_, err := f.uc.Execute(context.Background(), f.input())
		require.Error(t, err)
		assert.ErrorIs(t, err, domain.ErrNotFound)
		assert.Equal(t, ReasonNotAvailable, appErr(t, err).Reason)
		assert.Zero(t, f.users(t))
	})

	t.Run("a wrong token on a closed setup still answers 404, not 403", func(t *testing.T) {
		f := newFixture(t)
		require.NoError(t, f.db.Create(&domain.User{ID: uuid.New(), Email: "someone@example.test", Username: "someone"}).Error)
		in := f.input()
		in.Token = "wrong"
		_, err := f.uc.Execute(context.Background(), in)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})
}

func TestCompleteSetup_Unauthorized(t *testing.T) {
	f := newFixture(t)
	for _, bad := range []string{"", "wrong", f.token + "x", f.token[:len(f.token)-1], strings.Repeat("A", 4096)} {
		in := f.input()
		in.Token = bad
		_, err := f.uc.Execute(context.Background(), in)
		require.Error(t, err)
		ae := appErr(t, err)
		assert.ErrorIs(t, err, domain.ErrForbidden)
		assert.Equal(t, 403, ae.Code)
		assert.Equal(t, ReasonInvalidToken, ae.Reason)
	}
	assert.Zero(t, f.users(t), "a wrong token creates nothing")
	assert.FileExists(t, f.tokenFile, "a wrong token does not spend the real one")

	// Whitespace around the pasted token is tolerated.
	in := f.input()
	in.Token = "  " + f.token + "\n"
	_, err := f.uc.Execute(context.Background(), in)
	require.NoError(t, err)
}

func TestCompleteSetup_RejectsWeakPasswordWithAssessment(t *testing.T) {
	f := newFixture(t)
	in := f.input()
	in.Password = "password123"

	_, err := f.uc.Execute(context.Background(), in)
	require.Error(t, err)
	var weak *WeakPasswordError
	require.ErrorAs(t, err, &weak)
	assert.False(t, weak.Assessment.OK)
	assert.NotEmpty(t, weak.Assessment.Blocking)
	assert.ErrorIs(t, err, domain.ErrValidation)
	assert.Equal(t, ReasonWeakPassword, weak.App.Reason)
	assert.Zero(t, f.users(t))
	assert.FileExists(t, f.tokenFile, "a refused form does not spend the token")
}

func TestCompleteSetup_RejectsPasswordBuiltFromTheIdentity(t *testing.T) {
	f := newFixture(t)
	in := f.input()
	in.Password = "Awa.Diop@Acme-Corp.TEST1"

	_, err := f.uc.Execute(context.Background(), in)
	var weak *WeakPasswordError
	assert.ErrorAs(t, err, &weak, "the identity is fed to the policy as it is for registration")
}

func TestCompleteSetup_RejectsInvalidFields(t *testing.T) {
	for name, mutate := range map[string]func(*Input){
		"empty email":       func(in *Input) { in.Email = "" },
		"no at sign":        func(in *Input) { in.Email = "awa.acme.test" },
		"display name":      func(in *Input) { in.Email = "Awa <awa@acme.test>" },
		"no dotted domain":  func(in *Input) { in.Email = "awa@localhost" },
		"two addresses":     func(in *Input) { in.Email = "a@acme.test,b@acme.test" },
		"trailing dot host": func(in *Input) { in.Email = "awa@acme." },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			in := f.input()
			mutate(&in)
			_, err := f.uc.Execute(context.Background(), in)
			require.Error(t, err)
			assert.ErrorIs(t, err, domain.ErrValidation)
			assert.Equal(t, ReasonInvalidEmail, appErr(t, err).Reason)
			assert.Zero(t, f.users(t))
		})
	}

	for name, mutate := range map[string]func(*Input){
		"no full name": func(in *Input) { in.FullName = "  " },
		"no org name":  func(in *Input) { in.OrganizationName = "" },
		"long org":     func(in *Input) { in.OrganizationName = strings.Repeat("x", 201) },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			in := f.input()
			mutate(&in)
			_, err := f.uc.Execute(context.Background(), in)
			require.Error(t, err)
			assert.ErrorIs(t, err, domain.ErrValidation)
			assert.Equal(t, ReasonInvalidFields, appErr(t, err).Reason)
		})
	}
}

func TestCompleteSetup_ConcurrentClaimOneWins(t *testing.T) {
	f := newFixture(t)

	const racers = 8
	results := make([]error, racers)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			in := f.input()
			in.Email = "racer" + string(rune('a'+i)) + "@acme-corp.test"
			<-start
			_, results[i] = f.uc.Execute(context.Background(), in)
		}(i)
	}
	close(start)
	wg.Wait()

	wins := 0
	for _, err := range results {
		if err == nil {
			wins++
			continue
		}
		code := appErr(t, err).Code
		assert.Contains(t, []int{404, 409}, code, "a loser is told the setup is done: 409 inside the race, 404 after it")
	}
	assert.Equal(t, 1, wins, "exactly one concurrent setup succeeds")
	assert.EqualValues(t, 1, f.users(t))
	assert.NoFileExists(t, f.tokenFile)
}

// consumedTokens is a token file that another setup deletes between the first
// look and the check of the token.
type consumedTokens struct{ looks int }

func (c *consumedTokens) Pending() bool {
	c.looks++
	return c.looks == 1
}
func (*consumedTokens) Verify(string) bool { return false }
func (*consumedTokens) Consume() error     { return nil }

func TestCompleteSetup_TokenConsumedBeforeTheCheckIsNotFound(t *testing.T) {
	f := newFixture(t)
	uc := NewCompleteSetupUseCase(&consumedTokens{}, repository.NewGormSetupRepository(f.db), f.hasher, pwpolicy.New())

	_, err := uc.Execute(context.Background(), f.input())
	require.Error(t, err)
	ae := appErr(t, err)
	assert.Equal(t, 404, ae.Code)
	assert.Equal(t, ReasonNotAvailable, ae.Reason)
	assert.EqualValues(t, 0, f.users(t))
}

type lostRaceWriter struct{}

func (lostRaceWriter) HasUsers(context.Context) (bool, error) { return false, nil }
func (lostRaceWriter) CompleteSetup(context.Context, domain.InitialAdmin) (*domain.User, *domain.Organization, error) {
	return nil, nil, errors.Join(errors.New("tx"), domain.ErrConflict)
}

func TestCompleteSetup_LostRaceIsConflict(t *testing.T) {
	f := newFixture(t)
	uc := NewCompleteSetupUseCase(f.store, lostRaceWriter{}, f.hasher, pwpolicy.New())

	_, err := uc.Execute(context.Background(), f.input())
	require.Error(t, err)
	ae := appErr(t, err)
	assert.ErrorIs(t, err, domain.ErrConflict)
	assert.Equal(t, 409, ae.Code)
	assert.Equal(t, ReasonAlreadyDone, ae.Reason)
	assert.FileExists(t, f.tokenFile, "the winner removes the file, not the loser")
}

func TestNeedsSetup_NoTokenMeansClosedWithoutAskingTheDatabase(t *testing.T) {
	f := newFixture(t)
	require.NoError(t, f.store.Consume())
	needs, err := f.uc.NeedsSetup(context.Background())
	require.NoError(t, err)
	assert.False(t, needs)
}
