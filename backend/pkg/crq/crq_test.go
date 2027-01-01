// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package crq

import "testing"

func f(v float64) *float64 { return &v }

func TestQuantify_Explicit(t *testing.T) {
	q := NewQuantifier(600)
	got := q.Quantify(f(10_000_000), f(0.5)) // SLE 10M × ARO 0.5 = 5M XAF
	if got.Basis != BasisExplicit {
		t.Fatalf("basis = %q, want explicit", got.Basis)
	}
	if got.ALE.XAF != 5_000_000 {
		t.Fatalf("ALE XAF = %v, want 5000000", got.ALE.XAF)
	}
	if got.ALE.USD != 8333.33 { // 5_000_000 / 600, rounded to 2dp
		t.Fatalf("ALE USD = %v, want 8333.33", got.ALE.USD)
	}
}

func TestQuantify_NothingEntered(t *testing.T) {
	q := NewQuantifier(600)
	for name, got := range map[string]Quantification{
		"nothing":  q.Quantify(nil, nil),
		"zero SLE": q.Quantify(f(0), f(2)),
		"no ARO":   q.Quantify(f(1_000_000), nil),
	} {
		if got.Basis != BasisNone || got.ALE.XAF != 0 || got.ALE.USD != 0 {
			t.Errorf("%s: got %+v, want no amount and basis none", name, got)
		}
	}
}

func TestNewQuantifier_Defaults(t *testing.T) {
	if q := NewQuantifier(0); q.XAFPerUSD != DefaultXAFPerUSD {
		t.Fatalf("rate = %v, want %v", q.XAFPerUSD, DefaultXAFPerUSD)
	}
}
