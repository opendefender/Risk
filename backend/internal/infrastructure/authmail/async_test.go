// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package authmail

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

// failingSender refuses every message the way an SMTP server does, echoing the
// recipient in its reply.
type failingSender struct{}

func (failingSender) SendEmail(_ context.Context, to, _, _ string) error {
	return errors.New("550 5.1.1 <" + to + ">: mailbox unavailable")
}

// shoutingSender echoes the recipient upper-cased, as some servers do.
type shoutingSender struct{}

func (shoutingSender) SendEmail(_ context.Context, to, _, _ string) error {
	return errors.New("550 <" + strings.ToUpper(to) + "> unknown")
}

type okSender struct{}

func (okSender) SendEmail(context.Context, string, string, string) error { return nil }

// syncBuffer is a bytes.Buffer safe to write from the send goroutine.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func waitFor(t *testing.T, buf *syncBuffer) string {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if out := buf.String(); out != "" {
			return out
		}
		time.Sleep(5 * time.Millisecond)
	}
	return ""
}

// #1863: a reset link that fails to send used to be dropped without a trace.
func TestAsync_FailedResetLinkIsLoggedWithoutAddressOrToken(t *testing.T) {
	buf := &syncBuffer{}
	a := NewAsync(New(failingSender{}))
	a.log = zerolog.New(buf)

	const link = "https://app.test/reset-password?token=SECRET-TOKEN-123"
	if err := a.SendResetLink(context.Background(), "alice@bank.example", "Alice", link, "fr"); err != nil {
		t.Fatalf("the caller must still see no error, got %v", err)
	}

	out := waitFor(t, buf)
	if out == "" {
		t.Fatal("a failed reset email must be logged")
	}
	for _, want := range []string{`"level":"error"`, `"email_kind":"SendResetLink"`, `"recipient_domain":"bank.example"`, "mailbox unavailable"} {
		if !strings.Contains(out, want) {
			t.Errorf("log %s lacks %s", out, want)
		}
	}
	for _, leak := range []string{"alice@bank.example", "SECRET-TOKEN-123", "reset-password"} {
		if strings.Contains(out, leak) {
			t.Errorf("log must not contain %q: %s", leak, out)
		}
	}
}

func TestAsync_SuccessfulSendLogsNothing(t *testing.T) {
	buf := &syncBuffer{}
	a := NewAsync(New(okSender{}))
	a.log = zerolog.New(buf)

	_ = a.SendResetLink(context.Background(), "alice@bank.example", "Alice", "https://app.test/x", "en")
	time.Sleep(50 * time.Millisecond)
	if out := buf.String(); out != "" {
		t.Fatalf("a delivered email must not be logged as a failure: %s", out)
	}
}

func TestAsync_AddressIsScrubbedWhateverItsCase(t *testing.T) {
	buf := &syncBuffer{}
	a := NewAsync(New(shoutingSender{}))
	a.log = zerolog.New(buf)

	_ = a.SendResetLink(context.Background(), "alice@bank.example", "Alice", "https://app.test/x", "fr")
	out := waitFor(t, buf)
	if out == "" {
		t.Fatal("a failed reset email must be logged")
	}
	if strings.Contains(strings.ToLower(out), "alice@bank.example") {
		t.Fatalf("the address must be scrubbed in any case: %s", out)
	}
}
