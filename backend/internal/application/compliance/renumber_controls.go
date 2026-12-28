// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/opendefender/openrisk/internal/domain"
	pkgcompliance "github.com/opendefender/openrisk/pkg/compliance"
)

// RenumberedControl is one held control whose code changed. From and To are equal
// when the tenant had given the row a code of its own, which is kept.
type RenumberedControl struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// planRenumbering lists the held rows that must follow their item to the code the
// standard gives it, so a corrected catalogue updates the framework in place
// instead of needing a second one (#1893). It writes nothing.
func planRenumbering(held []domain.ComplianceControl, catalog pkgcompliance.Catalog, frameworkName string) ([]domain.ControlMove, error) {
	rows := make(map[string]pkgcompliance.CatalogControl, len(catalog.Controls))
	for _, cc := range catalog.Controls {
		rows[cc.ReferenceCode] = cc
	}

	var moves []domain.ControlMove
	var unclear []string
	kept := map[string]bool{} // codes and items held by rows that do not move
	for _, c := range held {
		r, moving := catalog.RenumberedSince(c.PackVersion)[c.PackItemKey]
		if c.PackKey == "" {
			// Imported before provenance existed, or made by hand. The shipped name
			// says which item it is; the catalogue's citation under any other name
			// says it was imported and renamed, so its meaning is not certain.
			r, moving = catalog.RenumberedSince("")[c.ReferenceCode]
			moving = moving && !c.DeletedAt.Valid
			if moving && c.Name != r.OldName {
				if c.Name != rows[r.From].Name && c.SourceReference == oldCitation(r, rows[r.To]) {
					unclear = append(unclear, c.ReferenceCode)
				}
				moving = false
			}
		} else if c.PackKey != catalog.Key {
			moving = false
		}
		if moving {
			moves = append(moves, domain.ControlMove{Before: c, After: movedControl(c, r, rows[r.To], catalog)})
			continue
		}
		if !c.DeletedAt.Valid {
			kept[c.ReferenceCode] = true
		}
		if c.PackKey == catalog.Key {
			kept[c.PackItemKey] = true
		}
	}
	for _, m := range moves {
		if kept[m.After.PackItemKey] {
			unclear = append(unclear, m.After.PackItemKey)
		}
	}
	if len(unclear) > 0 {
		return nil, renumberingBlockedError(frameworkName, unclear, catalog)
	}
	return moves, nil
}

// oldCitation is the citation the item was shipped with under its old code.
func oldCitation(r pkgcompliance.Renumbering, to pkgcompliance.CatalogControl) string {
	return strings.TrimSuffix(to.SourceReference, r.To) + r.From
}

// movedControl is the row under its new code. A field the tenant edited is kept;
// one still as shipped takes the new text. Without a stored base the description
// cannot be told from an edit, so it is kept.
func movedControl(c domain.ComplianceControl, r pkgcompliance.Renumbering, to pkgcompliance.CatalogControl, catalog pkgcompliance.Catalog) domain.ComplianceControl {
	base := struct {
		Name            string `json:"name"`
		Description     string `json:"description"`
		SourceReference string `json:"source_reference"`
	}{Name: r.OldName, SourceReference: oldCitation(r, to)}
	known := c.PackBase != nil && json.Unmarshal([]byte(*c.PackBase), &base) == nil

	a := c
	if c.ReferenceCode == r.From {
		a.ReferenceCode = r.To
	}
	if c.Name == base.Name {
		a.Name = to.Name
	}
	if c.SourceReference == base.SourceReference {
		a.SourceReference = to.SourceReference
	}
	a.PackKey, a.PackItemKey, a.PackVersion = catalog.Key, r.To, catalog.ContentVersion
	if known {
		if c.Description == base.Description {
			a.Description = to.Description
		}
		pb := pkgcompliance.RequirementPackBase(to)
		a.PackBase, a.PackBaseHash = &pb.JSON, &pb.Hash
	}
	return a
}

// ReasonCatalogRenumbering is the stable code of an import refused because a held
// control cannot be renumbered without guessing (#1893).
const ReasonCatalogRenumbering = "catalog_renumbering_blocked"

func renumberingBlockedError(frameworkName string, codes []string, catalog pkgcompliance.Catalog) error {
	return &domain.AppError{
		Err: domain.ErrConflict,
		Message: "la numérotation de « " + catalog.Name + " » a été corrigée, mais le référentiel « " + frameworkName +
			" » contient des contrôles à vérifier d'abord : " + strings.Join(codes, ", ") +
			". Donnez-leur un autre code, puis relancez l'import. Rien n'a été modifié",
		Detail: "catalog " + catalog.Key + " content " + catalog.ContentVersion,
		Code:   http.StatusConflict,
		Reason: ReasonCatalogRenumbering,
	}
}
