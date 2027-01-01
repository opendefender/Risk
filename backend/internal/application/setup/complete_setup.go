// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// Package setup creates the first administrator of an install that booted
// without INITIAL_ADMIN_EMAIL (#1917).
package setup

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strings"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/pwpolicy"
)

// Stable codes the client switches on.
const (
	ReasonNotAvailable  = "setup_not_available"
	ReasonInvalidToken  = "invalid_setup_token"
	ReasonInvalidEmail  = "invalid_email"
	ReasonWeakPassword  = "weak_password"
	ReasonAlreadyDone   = "setup_already_done"
	ReasonInvalidFields = "invalid_fields"
)

// maxEmailLength is the RFC 5321 limit on a forward path; maxNameLength bounds
// the two free-text fields.
const (
	maxEmailLength = 254
	maxNameLength  = 200
)

// TokenStore is the one-time token. Satisfied by *setuptoken.Store.
type TokenStore interface {
	Pending() bool
	Verify(candidate string) bool
	Consume() error
}

// AdminWriter is the transactional side. Satisfied by
// *repository.GormSetupRepository. CompleteSetup returns domain.ErrConflict when
// a user exists by the time it holds its lock.
type AdminWriter interface {
	HasUsers(ctx context.Context) (bool, error)
	CompleteSetup(ctx context.Context, in domain.InitialAdmin) (*domain.User, *domain.Organization, error)
}

// PasswordHasher hashes the new administrator's password.
type PasswordHasher interface {
	Hash(password string) (string, error)
}

// PasswordAssessor is the shared password policy. Satisfied by *pwpolicy.Policy.
type PasswordAssessor interface {
	Assess(ctx context.Context, password string, userInputs []string) pwpolicy.Assessment
}

// Input is what the setup page submits.
type Input struct {
	Token            string
	FullName         string
	Email            string
	Password         string
	OrganizationName string
}

// Output carries no credential and no token.
type Output struct {
	UserID         uuid.UUID
	Email          string
	OrganizationID uuid.UUID
}

// WeakPasswordError is a validation error that carries the policy's verdict, so
// the client shows what to fix without re-implementing the policy.
type WeakPasswordError struct {
	App        *domain.AppError
	Assessment pwpolicy.Assessment
}

func (e *WeakPasswordError) Error() string { return e.App.Error() }
func (e *WeakPasswordError) Unwrap() error { return e.App }

// CompleteSetupUseCase creates the first administrator, the organisation and the
// membership in one transaction, once, for whoever holds the setup token.
type CompleteSetupUseCase struct {
	tokens   TokenStore
	writer   AdminWriter
	hasher   PasswordHasher
	assessor PasswordAssessor
}

func NewCompleteSetupUseCase(tokens TokenStore, writer AdminWriter, hasher PasswordHasher, assessor PasswordAssessor) *CompleteSetupUseCase {
	return &CompleteSetupUseCase{tokens: tokens, writer: writer, hasher: hasher, assessor: assessor}
}

func appError(sentinel error, code int, reason, message string) *domain.AppError {
	return &domain.AppError{Err: sentinel, Code: code, Reason: reason, Message: message}
}

func errNotAvailable() *domain.AppError {
	return appError(domain.ErrNotFound, http.StatusNotFound, ReasonNotAvailable, "no setup is pending")
}

// NeedsSetup reports whether the setup page is open: a token is waiting AND the
// install still has no user. It is all the status endpoint ever says.
func (uc *CompleteSetupUseCase) NeedsSetup(ctx context.Context) (bool, error) {
	if !uc.tokens.Pending() {
		return false, nil
	}
	has, err := uc.writer.HasUsers(ctx)
	if err != nil {
		return false, fmt.Errorf("setup.NeedsSetup: %w", err)
	}
	return !has, nil
}

// Execute checks, in this order, so a caller learns nothing it was not owed:
// setup is open (404 otherwise, whatever the token), the token (403), then the
// fields (400), then the transaction (409 if another setup won).
func (uc *CompleteSetupUseCase) Execute(ctx context.Context, in Input) (*Output, error) {
	open, err := uc.NeedsSetup(ctx)
	if err != nil {
		return nil, err
	}
	if !open {
		return nil, errNotAvailable()
	}
	if !uc.tokens.Verify(in.Token) {
		// The token is deleted when another setup wins. If that happened since the
		// check above, there is nothing left to verify against: the setup is over,
		// and this token was not necessarily wrong.
		if !uc.tokens.Pending() {
			return nil, errNotAvailable()
		}
		return nil, appError(domain.ErrForbidden, http.StatusForbidden, ReasonInvalidToken, "the setup token is not valid")
	}

	email, err := NormaliseAdminEmail(in.Email)
	if err != nil {
		return nil, err
	}
	fullName := strings.TrimSpace(in.FullName)
	orgName := strings.TrimSpace(in.OrganizationName)
	if fullName == "" || orgName == "" || len([]rune(fullName)) > maxNameLength || len([]rune(orgName)) > maxNameLength {
		return nil, appError(domain.ErrValidation, http.StatusBadRequest, ReasonInvalidFields, "full name and organization name are required and at most 200 characters")
	}

	assessment := uc.assessor.Assess(ctx, in.Password, []string{email, fullName, orgName})
	if !assessment.OK {
		msg := "password does not meet the policy"
		if len(assessment.Blocking) > 0 {
			msg = assessment.Blocking[0].EN
		}
		return nil, &WeakPasswordError{
			App:        appError(domain.ErrValidation, http.StatusBadRequest, ReasonWeakPassword, msg),
			Assessment: assessment,
		}
	}

	hash, err := uc.hasher.Hash(in.Password)
	if err != nil {
		return nil, fmt.Errorf("setup.CompleteSetup: hash password: %w", err)
	}

	user, org, err := uc.writer.CompleteSetup(ctx, domain.InitialAdmin{
		Email:            email,
		FullName:         fullName,
		PasswordHash:     hash,
		OrganizationName: orgName,
	})
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return nil, appError(domain.ErrConflict, http.StatusConflict, ReasonAlreadyDone, "the administrator account was already created")
		}
		return nil, fmt.Errorf("setup.CompleteSetup: %w", err)
	}

	// The account exists, so the token is already useless (NeedsSetup is false
	// from here on). Deleting the file is housekeeping: report a failure, do not
	// undo a committed account.
	if err := uc.tokens.Consume(); err != nil {
		log.Printf("setup: administrator %s created, but the setup token file could not be removed: %v", user.ID, err)
	}
	return &Output{UserID: user.ID, Email: user.Email, OrganizationID: org.ID}, nil
}

// NormaliseAdminEmail lower-cases and trims the address and refuses anything but
// a bare, dotted-domain address. Registration only checks that the field is not
// empty; the first administrator's address is where every reset link goes, so
// it is held to more. The boot seed uses the same function.
func NormaliseAdminEmail(raw string) (string, error) {
	email := domain.NormaliseEmail(raw)
	if email == "" || len(email) > maxEmailLength || strings.ContainsAny(email, " <>,;\"") {
		return "", invalidEmail()
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", invalidEmail()
	}
	at := strings.LastIndex(email, "@")
	host := email[at+1:]
	if at < 1 || !strings.Contains(host, ".") || strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") {
		return "", invalidEmail()
	}
	return email, nil
}

func invalidEmail() *domain.AppError {
	return appError(domain.ErrValidation, http.StatusBadRequest, ReasonInvalidEmail, "enter a valid email address")
}
