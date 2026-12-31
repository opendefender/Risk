// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// dashExempt lists the sources whose strings no user reads in the product, or
// that are worded elsewhere (#1980, scope OUT).
var dashExempt = []string{
	// Sourced wording of frameworks and controls (D-145).
	"pkg/compliance/",
	// Command line tools and their reports.
	"cmd/catalogsync/",
	"pkg/licensegate/",
	"pkg/vulngate/",
	// Start-up and migration output read by the operator, in the log.
	"internal/migrations/",
	"cmd/server/",
	// Test fixtures of the isolation suite.
	"internal/security/isolation/registry.go",
	// Being reworked under their own issue.
	"internal/domain/asset_schema",
	"internal/domain/incident_postmortem.go",
	"internal/domain/vuln_risk_rule.go",
	"internal/application/entity/",
	"pkg/scoring/",
}

// eachSource parses every non-test Go file of the backend. Comments are not
// parsed: only code is read.
func eachSource(t *testing.T, visit func(path string, fset *token.FileSet, file *ast.File)) {
	t.Helper()
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		visit(filepath.ToSlash(rel), fset, file)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// joinsParts says whether s uses a long dash. A string that is only the dash is
// the mark of a missing value and stays (docs/COPY_GUIDE.md).
func joinsParts(s string) bool {
	return strings.Contains(s, "—") && strings.TrimSpace(s) != "—"
}

// TestNoEmDashInUserFacingStrings fails, naming the file, on a new long dash in
// a string of the server.
func TestNoEmDashInUserFacingStrings(t *testing.T) {
	files := 0
	eachSource(t, func(path string, fset *token.FileSet, file *ast.File) {
		if hasPrefix(path, dashExempt) {
			return
		}
		files++
		// Log lines are for the operator and out of scope.
		logged := map[ast.Node]bool{}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok && isLog(call.Fun) {
				ast.Inspect(call, func(m ast.Node) bool {
					logged[m] = true
					return true
				})
			}
			return true
		})
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING || logged[lit] {
				return true
			}
			if s, err := strconv.Unquote(lit.Value); err == nil && joinsParts(s) {
				t.Errorf("%s:%d: em dash in %q. Use a full stop, a colon, a comma or · (docs/COPY_GUIDE.md)", path, fset.Position(lit.Pos()).Line, s)
			}
			return true
		})
	})
	if files < 300 {
		t.Fatalf("only %d files were read: the walk is broken", files)
	}
}

// isLoggerName matches the names a logger goes by, and nothing that only holds
// those letters (catalog, Login, Dialog).
func isLoggerName(name string) bool {
	switch strings.ToLower(name) {
	case "log", "logger", "zerolog", "zerologger", "slog", "logrus":
		return true
	}
	return false
}

// isLog recognises a call on a logger: log.Printf, s.logger.Warn().Msg(…).
func isLog(e ast.Expr) bool {
	for {
		switch x := e.(type) {
		case *ast.SelectorExpr:
			if isLoggerName(x.Sel.Name) {
				return true
			}
			e = x.X
		case *ast.CallExpr:
			e = x.Fun
		case *ast.Ident:
			return isLoggerName(x.Name)
		default:
			return false
		}
	}
}

func TestIsLoggerName(t *testing.T) {
	for _, name := range []string{"catalog", "Login", "Dialog", "catalogue"} {
		if isLoggerName(name) {
			t.Errorf("%s is not a logger", name)
		}
	}
	if !isLoggerName("Logger") || !isLoggerName("log") {
		t.Error("a logger is")
	}
}
