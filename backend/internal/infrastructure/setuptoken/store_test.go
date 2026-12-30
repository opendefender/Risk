// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package setuptoken

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readToken(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	return strings.TrimSpace(string(raw))
}

func TestEnsure_WritesA256BitTokenWithMode0600(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets", "setup_token")
	s := New(path)

	created, err := s.Ensure()
	require.NoError(t, err)
	assert.True(t, created)

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	dirInfo, err := os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), dirInfo.Mode().Perm())

	token := readToken(t, path)
	assert.Len(t, token, 43, "32 random bytes, base64url without padding")
	assert.True(t, s.Pending())
	assert.True(t, s.Verify(token))

	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary file is left next to the token")
}

func TestEnsure_ReusesAValidTokenAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "setup_token")
	_, err := New(path).Ensure()
	require.NoError(t, err)
	first := readToken(t, path)

	created, err := New(path).Ensure()
	require.NoError(t, err)
	assert.False(t, created)
	assert.Equal(t, first, readToken(t, path))
}

func TestEnsure_ReplacesAMalformedOrWorldReadableFile(t *testing.T) {
	for name, setup := range map[string]func(path string){
		"garbage":        func(p string) { require.NoError(t, os.WriteFile(p, []byte("hunter2\n"), 0o600)) },
		"world readable": func(p string) { require.NoError(t, os.WriteFile(p, []byte(strings.Repeat("A", 43)+"\n"), 0o644)) },
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "setup_token")
			setup(path)
			require.NoError(t, os.Chmod(path, map[string]os.FileMode{"garbage": 0o600, "world readable": 0o644}[name]))
			before := readToken(t, path)

			created, err := New(path).Ensure()
			require.NoError(t, err)
			assert.True(t, created)
			assert.NotEqual(t, before, readToken(t, path))
			info, err := os.Stat(path)
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
		})
	}
}

func TestEnsure_ConcurrentReplicasAgreeOnOneToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "setup_token")
	var wg sync.WaitGroup
	created := make([]bool, 12)
	for i := range created {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c, err := New(path).Ensure()
			assert.NoError(t, err)
			created[i] = c
		}(i)
	}
	wg.Wait()

	winners := 0
	for _, c := range created {
		if c {
			winners++
		}
	}
	assert.Equal(t, 1, winners, "one replica writes the token, the rest keep it")
	assert.True(t, New(path).Verify(readToken(t, path)))
}

func TestEnsure_UnwritablePathIsAWriteError(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600))

	_, err := New(filepath.Join(blocker, "setup_token")).Ensure()
	var we *WriteError
	require.ErrorAs(t, err, &we)
	assert.Contains(t, err.Error(), "SETUP_TOKEN_FILE")
}

func TestVerify(t *testing.T) {
	path := filepath.Join(t.TempDir(), "setup_token")
	s := New(path)

	assert.False(t, s.Verify("anything"), "no file, nothing verifies")
	assert.False(t, s.Verify(""))

	_, err := s.Ensure()
	require.NoError(t, err)
	token := readToken(t, path)

	assert.True(t, s.Verify(token))
	assert.True(t, s.Verify(" "+token+"\n"))
	assert.False(t, s.Verify(""))
	assert.False(t, s.Verify(token[:42]))
	assert.False(t, s.Verify(token+"A"))
	assert.False(t, s.Verify(strings.ToLower(token)+"!"))
	assert.False(t, s.Verify(strings.Repeat(token, 50)))
}

func TestConsume(t *testing.T) {
	path := filepath.Join(t.TempDir(), "setup_token")
	s := New(path)
	_, err := s.Ensure()
	require.NoError(t, err)
	token := readToken(t, path)

	require.NoError(t, s.Consume())
	assert.NoFileExists(t, path)
	assert.False(t, s.Pending())
	assert.False(t, s.Verify(token))
	assert.NoError(t, s.Consume(), "consuming twice is fine")
}

func TestNew_DefaultPath(t *testing.T) {
	assert.Equal(t, DefaultPath, New("  ").Path())
}
