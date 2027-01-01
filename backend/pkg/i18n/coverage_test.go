// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n_test

import (
	"go/ast"
	"go/token"
	"regexp"
	"slices"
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
	// The constructors: their callers are checked with the resource they name.
	"internal/domain/errors.go",
	// Checks of the built-in activation catalogue, run at start-up.
	"internal/domain/activation.go",
}

// shownAsIs are the files whose errors.New and fmt.Errorf texts a handler hands
// to a person through err.Error().
var shownAsIs = []string{
	"internal/application/auth/change_password.go",
	"internal/application/auth/mfa_limits.go",
	"internal/application/auth/mfa_usecase.go",
	"internal/application/auth/password_reset.go",
	"internal/application/auth/regenerate_backup_codes.go",
	"internal/application/auth/register.go",
	"internal/application/billing/service.go",
	"internal/application/mitigation/auto_complete_subaction_usecase.go",
	"internal/application/mitigation/complete_subaction_usecase.go",
	"internal/application/mitigation/reorder_subactions_usecase.go",
	"internal/application/mitigation/revert_subaction_usecase.go",
	"internal/application/mitigation/update_plan_usecase.go",
	"internal/application/mitigation/validate_plan_usecase.go",
	"internal/application/orgdeletion/service.go",
	"internal/domain/marketplace.go",
	"internal/domain/org_deletion.go",
	"internal/domain/permission.go",
	"internal/domain/timeframe/window.go",
	"internal/handler/evidence_handler.go",
	"internal/handler/mitigation_handler.go",
	"internal/handler/risk_handler.go",
	"internal/handler/user_handler.go",
	"internal/infrastructure/repository/gorm_asset_dependency_repository.go",
	"internal/infrastructure/repository/gorm_risk_asset_store.go",
	"internal/infrastructure/repository/gorm_risk_repository.go",
	"internal/infrastructure/repository/mitigation_subaction_repository.go",
	"internal/service/custom_field_service.go",
	"internal/service/marketplace_service.go",
	"internal/service/migration_service.go",
	"internal/service/organization_service.go",
	"internal/service/permission_service.go",
	"internal/service/role_service.go",
	"internal/service/score_engine_service.go",
	"internal/service/tenant_service.go",
	"internal/service/user_service.go",
}

// internalOnly are texts of those files that only a log reads.
var internalOnly = map[string]bool{
	"auth.RegenerateBackupCodes: no TOTP key configured": true,
	"mfa code mismatch": true,
	"org purge: organisation locked out, erasure deferred to a later sweep": true,
	"org purge: request withdrawn, nothing erased":                          true,
}

// machineValues are compared by the client or name a field: never prose.
var machineValues = regexp.MustCompile(`^[a-z0-9_]*$|^%[sv]$|^\{[^}]*\}$`)

var letters = regexp.MustCompile(`\p{L}{2}`)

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

// TestCatalogue_HasEveryAPIMessage fails when a message written in one of these
// forms has no French and English wording: the "error" and "message" keys of a
// response, the domain error constructors and conflict(), serverError, the
// Message and DeliveryDetail struct fields, and errors.New or fmt.Errorf in the
// shownAsIs files. It does not follow err.Error() from anywhere else: a new file
// whose errors reach a person that way has to be added to shownAsIs.
func TestCatalogue_HasEveryAPIMessage(t *testing.T) {
	checked := 0
	eachSource(t, func(path string, fset *token.FileSet, file *ast.File) {
		if !strings.HasPrefix(path, "internal/") || strings.HasPrefix(path, "internal/security/") || hasPrefix(path, uncatalogued) {
			return
		}
		check := func(e ast.Expr, suffix string) {
			msg, ok := text(e)
			// A format that holds only values (a history line) has no words of
			// its own to translate.
			if !ok || machineValues.MatchString(msg) || !letters.MatchString(verbs.ReplaceAllString(msg, "")) {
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
				switch k := x.Key.(type) {
				case *ast.BasicLit:
					if k.Value == `"error"` || k.Value == `"message"` {
						check(x.Value, "")
					}
				case *ast.Ident:
					if k.Name == "Message" || k.Name == "DeliveryDetail" {
						check(x.Value, "")
					}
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
				case (name == "NewValidationError" || name == "NewGoneError" || name == "NewPayloadTooLargeError" || name == "NewRateLimitError" || name == "NewValidationErrorWithFields" || name == "conflict") && len(x.Args) > 0:
					check(x.Args[0], "")
				case name == "NewNotFoundError" && len(x.Args) > 0:
					check(x.Args[0], " not found")
				case name == "NewConflictError" && len(x.Args) > 0:
					check(x.Args[0], " already exists")
				case (name == "New" || name == "Errorf") && slices.Contains(shownAsIs, path) && len(x.Args) > 0:
					if msg, ok := text(x.Args[0]); ok && !strings.Contains(msg, "%w") && !internalOnly[msg] {
						check(x.Args[0], "")
					}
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
