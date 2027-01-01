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

func TestSignupMails_BothLanguages(t *testing.T) {
	const link = "https://risk.example.test/verify-email?token=abc"
	day := time.Date(2027, 2, 3, 12, 0, 0, 0, time.UTC)
	cases := []struct{ locale, verify, label, welcome, notice, date string }{
		{"en", "Confirm your email address", "Confirm my address", "Welcome to OpenDefender Risk", "will be deleted", "February"},
		{"fr", "Confirmez votre adresse e-mail", "Confirmer mon adresse", "Bienvenue sur OpenDefender Risk", "va être supprimé", "février"},
	}
	for _, tc := range cases {
		t.Run(tc.locale, func(t *testing.T) {
			ctx := context.Background()
			s := &capturingSender{}
			if err := New(s).SendEmailVerification(ctx, "awa@example.test", "Awa", link, tc.locale); err != nil {
				t.Fatal(err)
			}
			if s.to != "awa@example.test" || !strings.Contains(s.subject, tc.verify) ||
				!strings.Contains(s.body, link) || !strings.Contains(s.body, tc.label) || !strings.Contains(s.body, "24") {
				t.Fatalf("verification mail: to=%q subject=%q", s.to, s.subject)
			}
			s = &capturingSender{}
			if err := New(s).SendWelcome(ctx, "awa@example.test", "Awa", tc.locale); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(s.subject, tc.welcome) {
				t.Fatalf("welcome mail: subject=%q", s.subject)
			}
			s = &capturingSender{}
			if err := New(s).SendUnconfirmedAccountNotice(ctx, "awa@example.test", "Awa", "https://risk.example.test/login", day, tc.locale); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(s.subject, tc.notice) || !strings.Contains(s.body, tc.date) || !strings.Contains(s.body, "https://risk.example.test/login") {
				t.Fatalf("notice: subject=%q body=%q", s.subject, s.body)
			}
		})
	}
}

func TestSignupMails_EscapeAndNilSafe(t *testing.T) {
	s := &capturingSender{}
	_ = New(s).SendEmailVerification(context.Background(), "a@example.test", "<script>x</script>", "https://x/verify-email", "en")
	if s.body == "" || strings.Contains(s.body, "<script>") {
		t.Fatal("the name must be escaped")
	}
	var m *Mailer
	if m.SendEmailVerification(context.Background(), "a@b.io", "A", "l", "en") != nil || m.SendWelcome(context.Background(), "a@b.io", "A", "en") != nil {
		t.Fatal("a nil mailer is a no-op")
	}
}

func TestAsync_SignupMailsAreDelivered(t *testing.T) {
	s := chanSender{got: make(chan string, 3)}
	a := NewAsync(New(s))
	ctx := context.Background()
	if a.SendEmailVerification(ctx, "1@example.test", "A", "https://x/y", "en") != nil ||
		a.SendWelcome(ctx, "2@example.test", "A", "fr") != nil ||
		a.SendUnconfirmedAccountNotice(ctx, "3@example.test", "A", "https://x/login", time.Now(), "en") != nil {
		t.Fatal("async sends never return an error")
	}
	seen := map[string]bool{}
	for i := range 3 {
		select {
		case to := <-s.got:
			seen[to] = true
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of 3 mails delivered", i)
		}
	}
	if len(seen) != 3 {
		t.Fatalf("mails went to %v", seen)
	}
}
