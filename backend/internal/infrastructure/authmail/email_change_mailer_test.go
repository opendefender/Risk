// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package authmail

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestEmailChangeMails_BothLanguages(t *testing.T) {
	const link = "https://risk.example.test/confirm-email?token=abc"
	cases := []struct {
		locale                          string
		linkSubject, reqSubj            string
		changedSubj, linkLabel, cancels string
	}{
		{"en", "Confirm your new", "change of email address was requested", "email address of your OpenDefender Risk account was changed", "Confirm this address", "Resetting your password cancels this request"},
		{"fr", "Confirmez votre nouvelle", "changement d'adresse e-mail a été demandé", "adresse e-mail de votre compte OpenDefender Risk a été modifiée", "Confirmer cette adresse", "Réinitialiser votre mot de passe annule cette demande"},
	}
	for _, tc := range cases {
		t.Run(tc.locale, func(t *testing.T) {
			s := &capturingSender{}
			m := New(s)
			if err := m.SendEmailChangeLink(context.Background(), "new@example.test", "Awa", link, tc.locale); err != nil {
				t.Fatal(err)
			}
			if s.to != "new@example.test" || !strings.Contains(s.subject, tc.linkSubject) ||
				!strings.Contains(s.body, link) || !strings.Contains(s.body, tc.linkLabel) {
				t.Fatalf("link mail: to=%q subject=%q", s.to, s.subject)
			}

			s = &capturingSender{}
			if err := New(s).SendEmailChangeRequested(context.Background(), "old@example.test", "Awa", "n***@example.org", "https://risk.example.test/forgot-password", tc.locale); err != nil {
				t.Fatal(err)
			}
			if s.to != "old@example.test" || !strings.Contains(s.body, "https://risk.example.test/forgot-password") || !strings.Contains(s.body, tc.cancels) || !strings.Contains(s.subject, tc.reqSubj) || !strings.Contains(s.body, "n***@example.org") {
				t.Fatalf("requested mail: to=%q subject=%q", s.to, s.subject)
			}

			s = &capturingSender{}
			if err := New(s).SendEmailChanged(context.Background(), "old@example.test", "Awa", "n***@example.org", tc.locale); err != nil {
				t.Fatal(err)
			}
			if s.to != "old@example.test" || !strings.Contains(s.subject, tc.changedSubj) || !strings.Contains(s.body, "n***@example.org") {
				t.Fatalf("changed mail: to=%q subject=%q", s.to, s.subject)
			}
		})
	}
}

func TestEmailChangeMails_EscapeAndNilSafe(t *testing.T) {
	s := &capturingSender{}
	_ = New(s).SendEmailChangeRequested(context.Background(), "o@example.test", "<script>x</script>", "n***@example.org", "https://x/forgot-password", "en")
	if strings.Contains(s.body, "<script>") {
		t.Fatal("the name must be escaped")
	}
	var m *Mailer
	if err := m.SendEmailChangeLink(context.Background(), "a@b.io", "A", "l", "en"); err != nil {
		t.Fatal("a nil mailer is a no-op")
	}
}

type chanSender struct{ got chan string }

func (c chanSender) SendEmail(_ context.Context, to, _, _ string) error {
	c.got <- to
	return nil
}

func TestAsync_EmailChangeMailsAreDelivered(t *testing.T) {
	s := chanSender{got: make(chan string, 3)}
	a := NewAsync(New(s))
	ctx := context.Background()
	if a.SendEmailChangeLink(ctx, "n@example.test", "A", "https://x/y", "en") != nil ||
		a.SendEmailChangeRequested(ctx, "o@example.test", "A", "n***@example.test", "https://x/forgot-password", "fr") != nil ||
		a.SendEmailChanged(ctx, "o2@example.test", "A", "n***@example.test", "en") != nil {
		t.Fatal("async sends never return an error")
	}
	seen := map[string]bool{}
	for i := 0; i < 3; i++ {
		select {
		case to := <-s.got:
			seen[to] = true
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of 3 mails delivered", i)
		}
	}
	if !seen["n@example.test"] || !seen["o@example.test"] || !seen["o2@example.test"] {
		t.Fatalf("recipients: %v", seen)
	}
}
