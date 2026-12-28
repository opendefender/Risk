// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package email

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

// fakeSMTP accepts one message and records the MAIL FROM argument and the
// From: header it received. It speaks plain SMTP, so no TLS and no AUTH.
func fakeSMTP(t *testing.T) (port int, got chan [2]string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	got = make(chan [2]string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		r := bufio.NewReader(conn)
		say := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		say("220 fake ESMTP")
		var mailFrom, header string
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			cmd := strings.TrimRight(line, "\r\n")
			upper := strings.ToUpper(cmd)
			switch {
			case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
				say("250 fake")
			case strings.HasPrefix(upper, "MAIL FROM:"):
				mailFrom = cmd[len("MAIL FROM:"):]
				say("250 ok")
			case strings.HasPrefix(upper, "RCPT TO:"):
				say("250 ok")
			case upper == "DATA":
				say("354 go")
				for {
					l, err := r.ReadString('\n')
					if err != nil {
						return
					}
					l = strings.TrimRight(l, "\r\n")
					if l == "." {
						break
					}
					if header == "" && strings.HasPrefix(l, "From: ") {
						header = strings.TrimPrefix(l, "From: ")
					}
				}
				say("250 queued")
				got <- [2]string{mailFrom, header}
			case upper == "QUIT":
				say("221 bye")
				return
			default:
				say("502 unknown")
			}
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port, got
}

func send(t *testing.T, from string) [2]string {
	t.Helper()
	port, got := fakeSMTP(t)
	tr := NewTransport(Config{Host: "127.0.0.1", Port: port, From: from, Timeout: 5 * time.Second})
	if err := tr.SendEmail(context.Background(), "someone@example.test", "Sujet", "<p>b</p>"); err != nil {
		t.Fatalf("send: %v", err)
	}
	select {
	case g := <-got:
		return g
	case <-time.After(5 * time.Second):
		t.Fatal("no message received")
	}
	return [2]string{}
}

// A display name stays out of the envelope: MAIL FROM carries the address only,
// and the From: header shows the name.
func TestTransportSendEmail_DisplayNameInHeaderOnly(t *testing.T) {
	g := send(t, "OpenDefender <noreply@opendefender.app>")
	if g[0] != "<noreply@opendefender.app>" {
		t.Errorf("MAIL FROM = %q, want <noreply@opendefender.app>", g[0])
	}
	if g[1] != `"OpenDefender" <noreply@opendefender.app>` {
		t.Errorf("From: = %q", g[1])
	}
}

// A bare address, the form every existing deployment uses, is unchanged.
func TestTransportSendEmail_BareAddressUnchanged(t *testing.T) {
	g := send(t, "noreply@opendefender.app")
	if g[0] != "<noreply@opendefender.app>" {
		t.Errorf("MAIL FROM = %q", g[0])
	}
	if g[1] != "<noreply@opendefender.app>" {
		t.Errorf("From: = %q", g[1])
	}
}

// A non-ASCII name is RFC 2047-encoded, so the header stays 7-bit.
func TestTransportSendEmail_AccentedNameEncoded(t *testing.T) {
	g := send(t, "Équipe Risque <noreply@opendefender.app>")
	if g[0] != "<noreply@opendefender.app>" {
		t.Errorf("MAIL FROM = %q", g[0])
	}
	if !strings.HasPrefix(g[1], "=?utf-8?q?") || !strings.HasSuffix(g[1], " <noreply@opendefender.app>") {
		t.Errorf("From: = %q, want an RFC 2047 encoded name", g[1])
	}
}
