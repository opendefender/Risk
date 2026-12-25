// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package main

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func TestNmapArgs_Vulnerability(t *testing.T) {
	got := nmapArgs("vulnerability", false, []string{"10.0.0.0/24"})
	want := []string{"-sV", "--script", "vuln", "-oX", "-", "--min-rate", "1000", "--max-retries", "3", "--host-timeout", "15m", "--", "10.0.0.0/24"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("vulnerability args = %v, want %v", got, want)
	}
}

func TestNmapArgs_Discovery(t *testing.T) {
	got := nmapArgs("discovery", false, []string{"10.0.0.5"})
	want := []string{"-sV", "--version-light", "-oX", "-", "--min-rate", "1000", "--max-retries", "2", "--host-timeout", "5m", "--", "10.0.0.5"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("discovery args = %v, want %v", got, want)
	}
	if slices.Contains(got, "vuln") || slices.Contains(got, "--script") {
		t.Fatalf("discovery must not run vulnerability scripts: %v", got)
	}
}

// A server older than this agent sends no scan_type, and a newer one might
// send a type this agent does not know. Both run today's vulnerability scan.
func TestNmapArgs_MissingOrUnknownTypeIsVulnerability(t *testing.T) {
	want := nmapArgs("vulnerability", false, []string{"h"})
	for _, st := range []string{"", "compliance"} {
		if got := nmapArgs(st, false, []string{"h"}); !reflect.DeepEqual(got, want) {
			t.Fatalf("scan_type %q args = %v, want %v", st, got, want)
		}
	}
}

func TestNmapArgs_RootAddsOSDetection(t *testing.T) {
	for _, st := range []string{"discovery", "vulnerability"} {
		got := nmapArgs(st, true, []string{"h"})
		if !slices.Contains(got, "-O") || got[len(got)-1] != "h" {
			t.Fatalf("%s as root: args = %v", st, got)
		}
	}
}

// GHSA-7qhf-897r-4rhq: targets come after "--" so nmap never reads one as an
// option, whatever the scan type and whether or not the agent runs as root.
func TestNmapArgs_SeparatesTargetsFromOptions(t *testing.T) {
	for _, st := range []string{"discovery", "vulnerability"} {
		for _, root := range []bool{false, true} {
			args := nmapArgs(st, root, []string{"10.0.0.0/24", "host.internal"})
			n := len(args)
			if n < 3 || args[n-3] != "--" || !reflect.DeepEqual(args[n-2:], []string{"10.0.0.0/24", "host.internal"}) {
				t.Fatalf("%s root=%v: want \"--\" then the targets last, got %q", st, root, args)
			}
			if slices.Contains(args[:n-3], "--") {
				t.Fatalf("%s root=%v: stray \"--\" among the options: %q", st, root, args)
			}
		}
	}
}

// GHSA-7qhf-897r-4rhq: a target that starts with "-" reached nmap as an option.
func TestValidateTarget(t *testing.T) {
	ok := []string{"10.0.0.5", "192.168.1.0/24", "10.0.0.1/32", "host.internal", "srv-01", "a-b.example", " 10.0.0.5 ", "1host.example", "srv-01.10-0.example"}
	for _, tgt := range ok {
		if err := validateTarget(tgt); err != nil {
			t.Errorf("expected %q to be valid, got %v", tgt, err)
		}
	}
	bad := []string{
		"", "10.0.0.0/16", "0.0.0.0/0", "10.0.0.0/23",
		"-iR1000", "-iR1", "-oNx", "-iLx", "--script=x", "-", " -iR1 ",
		"1-223.0-255.0-255.0-255", "10.0-255.0-255.0-255", "10.0.0.1-254", "10.0.0.0-1", "0-255", "4294967295", "10.0.0",
		"host.-iR1", "host-", "a..b", "a b", "not a host!", "a_b",
	}
	for _, tgt := range bad {
		if err := validateTarget(tgt); err == nil {
			t.Errorf("expected %q to be rejected", tgt)
		}
	}
}

func TestJobDispatch_DecodesScanType(t *testing.T) {
	var d jobDispatch
	if err := json.Unmarshal([]byte(`{"type":"scan.job","job_id":"j","scan_type":"discovery","targets":["h"]}`), &d); err != nil {
		t.Fatal(err)
	}
	if d.ScanType != "discovery" {
		t.Fatalf("scan_type = %q", d.ScanType)
	}
	var old jobDispatch
	_ = json.Unmarshal([]byte(`{"type":"scan.job","job_id":"j","targets":["h"]}`), &old)
	if scanTypeOf(old.ScanType) != "vulnerability" {
		t.Fatalf("dispatch without scan_type = %q", scanTypeOf(old.ScanType))
	}
}
