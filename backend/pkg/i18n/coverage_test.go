// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n_test

import (
	"go/ast"
	"go/token"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/opendefender/openrisk/pkg/i18n"
)

// uncatalogued says why a source holding an API message is not held to the
// catalogue.
var uncatalogued = []string{
	// Being reworked under their own issue.
	"internal/domain/asset_schema",
	"internal/domain/vuln_risk_rule.go",
	// Programming errors of the persistence layer: no request produces them.
	"internal/infrastructure/tenantwrite/",
	"internal/infrastructure/repository/gorm_realtime_event_repository.go",
	"internal/infrastructure/repository/gorm_notice_email_outbox.go",
	"internal/domain/realtime_event.go",
	"internal/domain/evidence_custody.go",
	"internal/domain/sso_account.go",
	// Checks of the built-in activation catalogue, run at start-up.
	"internal/domain/activation.go",
}

// machineValues are compared by the client or name a field: never prose.
var machineValues = regexp.MustCompile(`^[a-z0-9_]*$|^%[sv]$|^\{[^}]*\}$`)

var verbs = regexp.MustCompile(`%[-+# 0]*[0-9]*(?:\.[0-9]+)?[sqdvf]`)

// sample fills the verbs of a source with values, as at run time.
func sample(src string) string {
	return verbs.ReplaceAllStringFunc(src, func(v string) string {
		switch v[len(v)-1] {
		case 'd':
			return "7"
		case 'q':
			return `"x"`
		}
		return "x"
	})
}

// text reads a message expression: a literal, a format, or literals joined to
// values (each value becomes %s). ok is false when it holds no literal text.
func text(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(x.Value)
		return s, err == nil
	case *ast.BinaryExpr:
		l, lok := text(x.X)
		r, rok := text(x.Y)
		if !lok {
			l = "%s"
		}
		if !rok {
			r = "%s"
		}
		return l + r, lok || rok
	case *ast.CallExpr:
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Sprintf" && len(x.Args) > 0 {
			return text(x.Args[0])
		}
	}
	return "", false
}

// TestCatalogue_HasEveryAPIMessage fails when a new message can reach the screen
// without French and English wording.
func TestCatalogue_HasEveryAPIMessage(t *testing.T) {
	checked := 0
	eachSource(t, func(path string, fset *token.FileSet, file *ast.File) {
		if !strings.HasPrefix(path, "internal/") || strings.HasPrefix(path, "internal/security/") || hasPrefix(path, uncatalogued) {
			return
		}
		check := func(e ast.Expr, suffix string) {
			msg, ok := text(e)
			if !ok || machineValues.MatchString(msg) {
				return
			}
			checked++
			if !i18n.Known(sample(msg) + suffix) {
				t.Errorf("%s:%d: no wording in pkg/i18n for %q", path, fset.Position(e.Pos()).Line, msg+suffix)
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.KeyValueExpr:
				if k, ok := x.Key.(*ast.BasicLit); ok && (k.Value == `"error"` || k.Value == `"message"`) {
					check(x.Value, "")
				}
			case *ast.CallExpr:
				name := ""
				switch f := x.Fun.(type) {
				case *ast.SelectorExpr:
					name = f.Sel.Name
				case *ast.Ident:
					name = f.Name
				}
				switch {
				case (name == "NewValidationError" || name == "NewGoneError" || name == "NewPayloadTooLargeError" || name == "NewRateLimitError" || name == "NewValidationErrorWithFields") && len(x.Args) > 0:
					check(x.Args[0], "")
				case name == "NewNotFoundError" && len(x.Args) > 0:
					check(x.Args[0], " not found")
				case name == "NewConflictError" && len(x.Args) > 0:
					check(x.Args[0], " already exists")
				case name == "serverError" && len(x.Args) > 1:
					check(x.Args[1], "")
				}
			}
			return true
		})
	})
	if checked < 700 {
		t.Fatalf("only %d messages were found: the walk is broken", checked)
	}
	t.Logf("%d messages checked", checked)
}

func hasPrefix(path string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}
