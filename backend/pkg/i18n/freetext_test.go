// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

import (
	"strings"
	"testing"
)

// typed is what a person could write in a description: each line reads like a
// server message, a field error or a single term.
const typed = "Approval from the CISO is required\n" +
	"Cannot connect to the VPN since Monday\n" +
	"high\n" +
	"Missing required permission: ask Paul\n" +
	"sent to the auditor\n" +
	"paused"

func TestTranslateText_NeverRewritesTypedLines(t *testing.T) {
	for _, l := range []Lang{FR, EN} {
		if got := TranslateText(l, typed); got != typed {
			t.Errorf("%s rewrote typed text:\n%s", l, got)
		}
	}
}

func TestTranslateText_VerbatimIsNeverMatched(t *testing.T) {
	// Lines that are exactly notice sentences, typed by a person.
	free := "Title: mine\nReason: I am away\nA request is waiting for your decision."
	body := "A request is waiting for your decision.\n\nDetails: " + Verbatim(free) + "\nWorkflow: " + Verbatim("high")

	want := map[Lang]string{
		FR: "Une demande attend votre décision.\n\nDétails : " + free + "\nCircuit : high",
		EN: "A request is waiting for your decision.\n\nDetails: " + free + "\nWorkflow: high",
	}
	for l, w := range want {
		if got := TranslateText(l, body); got != w {
			t.Errorf("%s:\n%q\nwant\n%q", l, got, w)
		}
	}
}

func TestLookup_SkipsPatternsOnLongText(t *testing.T) {
	long := strings.Repeat("a", maxMatched) + " is required"
	if got := Translate(FR, long); got != long {
		t.Error("a text over the limit was matched against the patterns")
	}
	if Translate(FR, "name is required") == "name is required" {
		t.Error("a short one still is")
	}
}

func TestVerbatimAndPlain(t *testing.T) {
	if Verbatim("") != "" {
		t.Error("nothing typed stays nothing")
	}
	got := Plain("a " + Verbatim("b\x02\x03c") + " d")
	if got != "a bc d" || strings.ContainsAny(got, "\x02\x03") {
		t.Errorf("Plain = %q", got)
	}
}
