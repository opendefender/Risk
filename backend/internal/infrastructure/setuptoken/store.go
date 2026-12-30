// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// Package setuptoken holds the one-time token that guards the first-administrator
// setup page (#1917).
//
// The token lives in a file with mode 0600 and nowhere else. Every check reads
// the file, so a restarted process, or another replica mounting the same volume,
// sees the same token, and deleting the file is what closes the setup. No
// method returns the token and nothing logs it.
package setuptoken

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultPath is where the token is written when SETUP_TOKEN_FILE is unset.
// Relative to the working directory: /app/secrets in the container.
const DefaultPath = "secrets/setup_token"

// tokenBytes is 256 bits, past the 128-bit floor of #1917.
const tokenBytes = 32

// maxCandidateLength bounds what Verify hashes; a real token is 43 characters.
const maxCandidateLength = 256

// WriteError is the failure that must stop the boot: with no readable token
// nobody could ever create the administrator.
type WriteError struct {
	Path string
	Err  error
}

func (e *WriteError) Error() string {
	return fmt.Sprintf("cannot write the setup token to %s: %v. Set INITIAL_ADMIN_EMAIL to create the administrator at boot, or point SETUP_TOKEN_FILE at a writable path", e.Path, e.Err)
}

func (e *WriteError) Unwrap() error { return e.Err }

// Store reads and writes the token file.
type Store struct {
	path string
}

// New returns a Store for path, or for DefaultPath when path is empty.
func New(path string) *Store {
	if strings.TrimSpace(path) == "" {
		path = DefaultPath
	}
	return &Store{path: path}
}

// Path is the file holding the token. It is safe to log.
func (s *Store) Path() string { return s.path }

// Ensure makes sure a valid token file exists, and reports whether it created
// one. A valid file of an earlier boot is reused: with several replicas on one
// volume, or a restart before anyone completed the setup, a token regenerated
// each time would leave the operator holding one nobody accepts.
//
// Creation is atomic and never overwrites a valid file: the token is written to
// a temporary 0600 file and hard-linked to the final path, which fails if the
// path exists, so replicas booting together agree on the first token written.
// Where the filesystem cannot link, it falls back to a rename.
//
// Replicas that do NOT share the volume each hold their own token. The page
// accepts a token only on the replica that wrote it; see docs/SELF_HOSTING.md.
func (s *Store) Ensure() (created bool, err error) {
	if s.usable() {
		return false, nil
	}
	// A file that exists but is unusable (malformed, or readable by others, so
	// it may have leaked) is replaced in place. Never removed first: between a
	// remove and a publish another replica could have written a good token,
	// which the remove would destroy.
	_, statErr := os.Stat(s.path)
	replace := statErr == nil
	if replace && s.usable() {
		// It appeared, valid, since the first look: another replica won.
		return false, nil
	}

	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return false, &WriteError{Path: s.path, Err: err}
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	won, err := s.publish(token, replace)
	if err != nil {
		return false, &WriteError{Path: s.path, Err: err}
	}
	if !won && !s.usable() {
		return false, &WriteError{Path: s.path, Err: errors.New("another process wrote an unusable file")}
	}
	return won, nil
}

// publish writes token to a private temporary file and puts it at s.path.
// Unless replace is set it never replaces an existing file, and returns false
// when the path was taken.
func (s *Store) publish(token string, replace bool) (bool, error) {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(dir, ".setup_token-*")
	if err != nil {
		return false, err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return false, err
	}
	if _, err := tmp.WriteString(token + "\n"); err != nil {
		_ = tmp.Close()
		return false, err
	}
	if err := tmp.Close(); err != nil {
		return false, err
	}

	if replace {
		if err := os.Rename(tmpName, s.path); err != nil {
			return false, err
		}
		return true, nil
	}
	if err := os.Link(tmpName, s.path); err != nil {
		if errors.Is(err, os.ErrExist) {
			return false, nil
		}
		// No hard links here (some volume drivers): rename, which is atomic
		// but replaces. Ensure has just seen the path empty.
		if rnErr := os.Rename(tmpName, s.path); rnErr != nil {
			return false, rnErr
		}
	}
	return true, nil
}

// Pending reports whether a valid token file exists: a setup is waiting.
func (s *Store) Pending() bool { return s.usable() }

// Verify reports whether candidate is the stored token. Both sides are hashed
// first so the comparison is over equal-length digests and runs in constant time.
func (s *Store) Verify(candidate string) bool {
	stored, ok := s.read()
	candidate = strings.TrimSpace(candidate)
	if len(candidate) > maxCandidateLength {
		candidate = candidate[:maxCandidateLength]
		ok = false
	}
	want := sha256.Sum256([]byte(stored))
	got := sha256.Sum256([]byte(candidate))
	match := subtle.ConstantTimeCompare(want[:], got[:]) == 1
	return ok && match
}

// Consume deletes the token file. A missing file is not an error.
func (s *Store) Consume() error {
	if err := os.Remove(s.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// read returns the stored token when the file holds a well-formed one.
func (s *Store) read() (string, bool) {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return "", false
	}
	token := strings.TrimSpace(string(raw))
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != tokenBytes {
		return "", false
	}
	return token, true
}

// usable is a well-formed token in a file no one but its owner can read.
func (s *Store) usable() bool {
	info, err := os.Stat(s.path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		return false
	}
	_, ok := s.read()
	return ok
}
