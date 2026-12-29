// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/pwpolicy"
)

// An account signs in one way (#1150), so a reset must not add a password to an
// account that signs in through a provider (#1165).

func TestRequestReset_ProviderAccountGetsNoLink(t *testing.T) {
	user := activeUser("sso@opendefender.app")
	user.Password = ""
	tokens, mailer := &fakeResetTokens{}, &fakeMailer{}
	links := &fakeLinks{rows: []domain.OAuthProvider{{ID: uuid.New(), UserID: user.ID, Provider: "google"}}}
	uc := NewRequestPasswordResetUseCase(newFakeResetUsers(user), tokens, mailer).WithProviderLinks(links)

	out, err := uc.Execute(context.Background(), RequestPasswordResetInput{Email: user.Email, BaseURL: "https://app.test"})

	// Same answer as for any address: the caller learns nothing.
	require.NoError(t, err)
	require.Equal(t, &RequestPasswordResetOutput{}, out)
	require.Len(t, tokens.rows, 1, "the attempt still counts towards the hourly cap")
	require.Nil(t, tokens.rows[0].TokenHash)
}

func TestConfirmReset_RefusedOnceTheAccountHasAProvider(t *testing.T) {
	user := activeUser("sso@opendefender.app")
	user.Password = ""
	users, tokens, links := newFakeResetUsers(user), &fakeResetTokens{}, &fakeLinks{}
	ctx := context.Background()

	secret := "a-reset-secret"
	hash := domain.HashResetToken(secret)
	record := &domain.PasswordResetToken{ID: uuid.New(), UserID: &user.ID, TokenHash: &hash, ExpiresAt: time.Now().Add(time.Hour)}
	require.NoError(t, tokens.Create(ctx, record))
	links.rows = append(links.rows, domain.OAuthProvider{ID: uuid.New(), UserID: user.ID, Provider: "google"})

	uc := NewConfirmPasswordResetUseCase(users, tokens, fakeHasher{}, pwpolicy.New(), &fakeRevoker{}, &fakeMailer{}).WithProviderLinks(links)
	_, err := uc.Execute(ctx, ConfirmPasswordResetInput{Token: secret, NewPassword: "correct-horse-battery-9!"})

	require.ErrorIs(t, err, ErrInvalidResetToken)
	require.Empty(t, user.Password)
}

// An account linked before #1150 may hold a password too. Its owner must still be
// able to replace that password: the reset adds no way in.
func TestReset_AccountWithPasswordAndProviderKeepsItsReset(t *testing.T) {
	user := activeUser("dual@opendefender.app")
	user.Password = "hash-of-a-password-someone-else-knows"
	users, tokens, mailer := newFakeResetUsers(user), &fakeResetTokens{}, &fakeMailer{}
	links := &fakeLinks{rows: []domain.OAuthProvider{{ID: uuid.New(), UserID: user.ID, Provider: "google"}}}
	ctx := context.Background()

	_, err := NewRequestPasswordResetUseCase(users, tokens, mailer).WithProviderLinks(links).
		Execute(ctx, RequestPasswordResetInput{Email: user.Email, BaseURL: "https://app.test"})
	require.NoError(t, err)
	require.Len(t, tokens.rows, 1)
	require.NotNil(t, tokens.rows[0].TokenHash)

	secret := "a-reset-secret"
	hash := domain.HashResetToken(secret)
	require.NoError(t, tokens.Create(ctx, &domain.PasswordResetToken{ID: uuid.New(), UserID: &user.ID, TokenHash: &hash, ExpiresAt: time.Now().Add(time.Hour)}))
	_, err = NewConfirmPasswordResetUseCase(users, tokens, fakeHasher{}, pwpolicy.New(), &fakeRevoker{}, mailer).WithProviderLinks(links).
		Execute(ctx, ConfirmPasswordResetInput{Token: secret, NewPassword: "correct-horse-battery-9!"})
	require.NoError(t, err)
}
