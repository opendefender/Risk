// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"strings"
	"testing"
)

func corrigendumAct() act {
	return act{articles: map[int]article{
		1: {title: "Un", body: []string{"1. Un test ancien.", "2. Des tests anciens."}},
		2: {title: "Deux", body: []string{"1. Un test ancien."}},
	}}
}

func TestApplyCorrigenda_ScopedToItsArticles(t *testing.T) {
	a := corrigendumAct()
	if err := applyCorrigenda(a, []corrigendum{{Ref: "JO", Old: "test ancien", New: "test corrigé", Arts: []int{2}}}); err != nil {
		t.Fatal(err)
	}
	if got := a.articles[2].body[0]; got != "1. Un test corrigé." {
		t.Errorf("article 2 = %q", got)
	}
	if got := a.articles[1].body[0]; got != "1. Un test ancien." {
		t.Errorf("article 1 must not change, got %q", got)
	}
}

func TestApplyCorrigenda_WholeAct(t *testing.T) {
	a := corrigendumAct()
	if err := applyCorrigenda(a, []corrigendum{{Ref: "JO", Old: "test ancien", New: "test corrigé"}}); err != nil {
		t.Fatal(err)
	}
	for n, ar := range a.articles {
		if strings.Contains(ar.body[0], "test ancien") {
			t.Errorf("article %d not corrected: %q", n, ar.body[0])
		}
	}
}

func TestApplyCorrigenda_NoMatchIsAnError(t *testing.T) {
	err := applyCorrigenda(corrigendumAct(), []corrigendum{{Ref: "JO L 1", Old: "absent", New: "x"}})
	if err == nil || !strings.Contains(err.Error(), "JO L 1") {
		t.Fatalf("want an error naming the corrigendum, got %v", err)
	}
}
