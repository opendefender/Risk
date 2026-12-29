// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/application/setup"
	"github.com/opendefender/openrisk/internal/auth"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/database"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/infrastructure/setuptoken"
)

// There is no default administrator address (#1917). The first administrator is
// created under INITIAL_ADMIN_EMAIL, or by whoever holds the setup token. The two
// addresses below are only the ones earlier releases seeded; existing databases
// still hold an administrator under them, so the retired-password check looks
// them up. Nothing seeds or signs in with them any more.
const (
	// legacyAdminEmailIO was seeded before the move to opendefender.app (#1913).
	legacyAdminEmailIO = "admin@opendefender.io"
	// legacyAdminEmailApp was seeded from #1913 to #1917.
	legacyAdminEmailApp = "admin@opendefender.app"
)

// defaultInitialAdminPasswordFile is where a generated first password is
// written when INITIAL_ADMIN_PASSWORD_FILE is unset. Relative to the working
// directory, so /app/secrets in the container, which the dev compose file
// mounts as a volume.
const defaultInitialAdminPasswordFile = "secrets/initial_admin_password"

// retiredDefaultAdminPassword is the value seeded before #485 whenever
// INITIAL_ADMIN_PASSWORD was unset, in every environment but APP_ENV=production.
// It has been public in this repository since 2025. It stays here only so a
// boot can tell an operator their administrator still uses it.
const retiredDefaultAdminPassword = "admin123"

// generatedPasswordLength and generatedPasswordAlphabet give about 190 bits of
// entropy, with no character a shell or a YAML file would reinterpret.
const (
	generatedPasswordLength   = 32
	generatedPasswordAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
)

// passwordHasher is the subset of auth.Argon2idPasswordHasher the seed needs.
type passwordHasher interface {
	Hash(password string) (string, error)
	Verify(hashedPassword, plainPassword string) bool
}

// SeedAdminUser prepares the first administrator when the database holds no
// user at all, and warns when an existing one still uses the retired default.
// Called once at boot from main.go.
//
// With INITIAL_ADMIN_EMAIL set, the administrator is created under that address.
// The password comes from INITIAL_ADMIN_PASSWORD; without it, a random one is
// generated and written to INITIAL_ADMIN_PASSWORD_FILE with mode 0600. It is
// never logged: only the file path is. Without INITIAL_ADMIN_EMAIL, nothing is
// created: a one-time setup token is written to SETUP_TOKEN_FILE and the
// operator creates the account on the /setup page (#1917).
//
// A boot that cannot write the password or token file, or that is given an
// address it cannot use, stops: an administrator nobody can reach is no use.
func SeedAdminUser() {
	hasher := auth.NewConfiguredArgon2idPasswordHasher()
	seeded, err := seedInitialAdmin(database.DB, hasher, os.Getenv)
	if err != nil {
		var fileErr *passwordFileError
		var refusal *bootRefusal
		var tokenErr *setuptoken.WriteError
		if errors.As(err, &fileErr) || errors.As(err, &refusal) || errors.As(err, &tokenErr) {
			log.Fatalf("FATAL: %v", err)
		}
		log.Printf("initial admin not seeded: %v", err)
		return
	}
	if seeded != nil {
		switch {
		case seeded.SetupTokenFile != "":
			verb := "written (if several replicas booted at once, the file is authoritative)"
			if seeded.SetupTokenReused {
				verb = "kept from an earlier boot"
			}
			log.Printf("No administrator exists yet. Open %s/setup and create it with the one-time setup token, %s in %s (mode 0600). The token is never logged.",
				setupBaseURL(os.Getenv), verb, seeded.SetupTokenFile)
		case seeded.PasswordFile != "":
			log.Printf("Initial admin %s created. Its generated password is in %s (mode 0600): read it, sign in, change it, then delete the file.",
				seeded.Email, seeded.PasswordFile)
		default:
			log.Printf("Initial admin %s created with the password from INITIAL_ADMIN_PASSWORD.", seeded.Email)
		}
		return
	}
	warnIfRetiredDefaultPassword(database.DB, hasher, os.Getenv)
}

// setupBaseURL is where the app is served: APP_BASE_URL, with the dev default
// main.go uses when it is unset.
func setupBaseURL(getenv func(string) string) string {
	base := strings.TrimRight(strings.TrimSpace(getenv("APP_BASE_URL")), "/")
	if base == "" {
		return "http://localhost:5173"
	}
	return base
}

// seededAdmin describes what the first boot did.
type seededAdmin struct {
	UserID uuid.UUID
	Email  string
	// PasswordFile is the file holding a generated password, or "" when the
	// operator supplied INITIAL_ADMIN_PASSWORD.
	PasswordFile string
	// SetupTokenFile is set, and UserID is nil, when no account was created
	// because INITIAL_ADMIN_EMAIL is unset: the file holds the setup token.
	SetupTokenFile string
	// SetupTokenReused is true when that file was already there and valid.
	SetupTokenReused bool
}

// passwordFileError marks the failure that must stop the boot.
type passwordFileError struct {
	path string
	err  error
}

func (e *passwordFileError) Error() string {
	return fmt.Sprintf("cannot write the generated initial admin password to %s: %v. Set INITIAL_ADMIN_PASSWORD, or point INITIAL_ADMIN_PASSWORD_FILE at a writable path", e.path, e.err)
}

func (e *passwordFileError) Unwrap() error { return e.err }

// bootRefusal is a configuration the boot must not guess around.
type bootRefusal struct{ msg string }

func (e *bootRefusal) Error() string { return e.msg }

// seedInitialAdmin returns (nil, nil) when users already exist.
//
// With an empty users table it either creates the administrator under
// INITIAL_ADMIN_EMAIL or, without it, makes sure the setup token file exists.
//
// User, organisation and membership are written in one transaction, so a
// failure leaves no half-created administrator. A generated password is written
// to disk before the transaction and removed if the transaction fails: when
// several replicas boot together, only the one that created the account keeps a
// file, and that file matches the account.
//
// Setup token and replicas: the token file is created atomically and a valid one
// is reused, so replicas sharing a volume (and restarts) agree on one token.
// Replicas with private volumes each hold their own; see docs/SELF_HOSTING.md.
func seedInitialAdmin(db *gorm.DB, hasher passwordHasher, getenv func(string) string) (*seededAdmin, error) {
	var count int64
	if err := db.Model(&domain.User{}).Count(&count).Error; err != nil {
		return nil, fmt.Errorf("count users: %w", err)
	}
	tokens := setuptoken.New(getenv("SETUP_TOKEN_FILE"))
	if count > 0 {
		// A token left from an install that has since been set up (another
		// replica's private volume) is dead weight and a secret: remove it.
		_ = tokens.Consume()
		return nil, nil
	}

	rawEmail := strings.TrimSpace(getenv("INITIAL_ADMIN_EMAIL"))
	if rawEmail == "" {
		created, err := tokens.Ensure()
		if err != nil {
			return nil, err
		}
		return &seededAdmin{SetupTokenFile: tokens.Path(), SetupTokenReused: !created}, nil
	}
	email, err := setup.NormaliseAdminEmail(rawEmail)
	if err != nil {
		return nil, &bootRefusal{msg: "INITIAL_ADMIN_EMAIL is not a valid email address. Set it to the address the administrator signs in with, or unset it to create the administrator on the /setup page"}
	}

	password := getenv("INITIAL_ADMIN_PASSWORD")
	passwordFile := ""
	if password == "" {
		generated, err := generateInitialAdminPassword()
		if err != nil {
			return nil, fmt.Errorf("generate initial admin password: %w", err)
		}
		passwordFile = getenv("INITIAL_ADMIN_PASSWORD_FILE")
		if passwordFile == "" {
			passwordFile = defaultInitialAdminPasswordFile
		}
		if err := writeSecretFile(passwordFile, generated); err != nil {
			return nil, &passwordFileError{path: passwordFile, err: err}
		}
		password = generated
	}

	hash, err := hasher.Hash(password)
	if err != nil {
		removeSecretFile(passwordFile)
		return nil, fmt.Errorf("hash initial admin password: %w", err)
	}

	var adminID uuid.UUID
	err = db.Transaction(func(tx *gorm.DB) error {
		admin, _, err := repository.CreateInitialAdmin(tx, domain.InitialAdmin{
			Email:            email,
			FullName:         strings.TrimSpace(getenv("INITIAL_ADMIN_NAME")),
			PasswordHash:     hash,
			OrganizationName: strings.TrimSpace(getenv("INITIAL_ADMIN_ORG")),
		})
		if err != nil {
			return err
		}
		adminID = admin.ID
		return nil
	})
	if err != nil {
		removeSecretFile(passwordFile)
		return nil, err
	}

	return &seededAdmin{UserID: adminID, Email: email, PasswordFile: passwordFile}, nil
}

// warnIfRetiredDefaultPassword logs when the initial administrator still signs
// in with the pre-#485 default. Deployments seeded before that change, Helm
// installs included (the chart never set APP_ENV), are exposed until someone
// changes it. The password itself is never logged.
func warnIfRetiredDefaultPassword(db *gorm.DB, hasher passwordHasher, getenv func(string) string) {
	if email, exposed := adminOnRetiredDefaultPassword(db, hasher, getenv); exposed {
		log.Printf("SECURITY WARNING: %s still uses the retired default password published in this repository. Change it now: anyone who has read the source can sign in as this administrator.", email)
	}
}

// adminOnRetiredDefaultPassword returns the initial administrator that still
// verifies against the retired default password. The candidates are the two
// addresses earlier releases seeded and INITIAL_ADMIN_EMAIL when set.
func adminOnRetiredDefaultPassword(db *gorm.DB, hasher passwordHasher, getenv func(string) string) (string, bool) {
	candidates := []string{legacyAdminEmailIO, legacyAdminEmailApp}
	if configured := domain.NormaliseEmail(getenv("INITIAL_ADMIN_EMAIL")); configured != "" {
		candidates = append(candidates, configured)
	}
	var admins []domain.User
	if err := db.Select("id", "email", "password").
		Where("email IN ?", candidates).
		Find(&admins).Error; err != nil {
		return "", false
	}
	for _, admin := range admins {
		if hasher.Verify(admin.Password, retiredDefaultAdminPassword) {
			return admin.Email, true
		}
	}
	return "", false
}

// generateInitialAdminPassword draws each character uniformly from
// generatedPasswordAlphabet with crypto/rand.
func generateInitialAdminPassword() (string, error) {
	alphabetSize := big.NewInt(int64(len(generatedPasswordAlphabet)))
	out := make([]byte, generatedPasswordLength)
	for i := range out {
		n, err := rand.Int(rand.Reader, alphabetSize)
		if err != nil {
			return "", err
		}
		out[i] = generatedPasswordAlphabet[n.Int64()]
	}
	return string(out), nil
}

// writeSecretFile writes value to path with mode 0600, creating the parent
// directory with mode 0700 if needed. It goes through a temporary file and a
// rename, so the path never holds a partial value or wider permissions, even
// when a stale file from an earlier failed boot is there.
func writeSecretFile(path, value string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".initial_admin_password-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if _, err := tmp.WriteString(value + "\n"); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return err
	}
	return nil
}

func removeSecretFile(path string) {
	if path == "" {
		return
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("could not remove %s after a failed seed: %v", path, err)
	}
}
