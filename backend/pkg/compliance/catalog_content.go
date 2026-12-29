// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

import (
	"regexp"
	"strconv"
	"strings"
)

// ChangelogEntry says what one content version of a catalogue changed (ADR 0013
// D3). Added, Changed and Retired list item keys, that is ReferenceCode as
// shipped, so an upgrade report can name the items a version touched.
type ChangelogEntry struct {
	Version string
	Date    string // ISO date, e.g. "2026-11-20"
	Summary string
	Added   []string
	Changed []string
	Retired []string
	// Renumbered lists the items that kept their meaning under another code. A row
	// held from before follows its item to the new code; matching it by its old
	// code would give it another item's meaning (#1893, #1484).
	Renumbered []Renumbering
}

// Renumbering is one item that moved from a code to another. OldName is the name
// it was shipped under: it identifies a row imported before provenance existed.
type Renumbering struct {
	From, To, OldName string
}

// RenumberedSince returns the renumberings after the given content version, by old
// code. An empty version is an import older than content versions, so all apply.
func (c Catalog) RenumberedSince(version string) map[string]Renumbering {
	out := map[string]Renumbering{}
	for _, e := range c.Changelog {
		if version != "" && !versionLess(version, e.Version) {
			continue
		}
		for _, r := range e.Renumbered {
			out[r.From] = r
		}
	}
	return out
}

// versionLess compares two MAJOR.MINOR.PATCH versions number by number. A part
// that is not a number counts as 0, so an unreadable version reads as old.
func versionLess(a, b string) bool {
	pa, pb := strings.SplitN(a, ".", 3), strings.SplitN(b, ".", 3)
	for i := 0; i < 3; i++ {
		var na, nb int
		if i < len(pa) {
			na, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			nb, _ = strconv.Atoi(pb[i])
		}
		if na != nb {
			return na < nb
		}
	}
	return false
}

// contentRevision is the version and changelog of one catalogue.
type contentRevision struct {
	Version   string
	Changelog []ChangelogEntry
}

// initialContent is the first versioned revision every catalogue starts at.
func initialContent() contentRevision {
	return contentRevision{
		Version: "1.0.0",
		Changelog: []ChangelogEntry{
			{Version: "1.0.0", Date: "2026-11-20", Summary: "Initial versioned content"},
		},
	}
}

// ownWordingRewrite is the 1.0.1 revision of the three catalogues D-145 (#1479)
// moved to posture B: every listed row's description was rewritten in our own
// words, because the 1.0.0 text did not meet D-145.
func ownWordingRewrite(summary string, changed []string) contentRevision {
	rev := initialContent()
	rev.Version = "1.0.1"
	rev.Changelog = append(rev.Changelog, ChangelogEntry{
		Version: "1.0.1", Date: "2026-12-12", Summary: summary, Changed: changed,
	})
	return rev
}

var (
	iso27001OwnWordingRows = []string{
		"A.5.1", "A.5.2", "A.5.3", "A.5.4", "A.5.5", "A.5.6", "A.5.7", "A.5.8", "A.5.9", "A.5.10",
		"A.5.11", "A.5.12", "A.5.13", "A.5.14", "A.5.15", "A.5.16", "A.5.17", "A.5.18", "A.5.19",
		"A.5.20", "A.5.21", "A.5.22", "A.5.23", "A.5.24", "A.5.25", "A.5.26", "A.5.27", "A.5.28",
		"A.5.29", "A.5.30", "A.5.31", "A.5.32", "A.5.33", "A.5.34", "A.5.35", "A.5.36", "A.5.37",
		"A.6.1", "A.6.2", "A.6.3", "A.6.4", "A.6.5", "A.6.6", "A.6.7", "A.6.8", "A.7.1", "A.7.2",
		"A.7.3", "A.7.4", "A.7.5", "A.7.6", "A.7.7", "A.7.8", "A.7.9", "A.7.10", "A.7.11", "A.7.12",
		"A.7.13", "A.7.14", "A.8.1", "A.8.2", "A.8.3", "A.8.4", "A.8.5", "A.8.6", "A.8.7", "A.8.8",
		"A.8.9", "A.8.10", "A.8.11", "A.8.12", "A.8.13", "A.8.14", "A.8.15", "A.8.16", "A.8.17",
		"A.8.18", "A.8.19", "A.8.20", "A.8.21", "A.8.22", "A.8.23", "A.8.24", "A.8.25", "A.8.26",
		"A.8.27", "A.8.28", "A.8.29", "A.8.30", "A.8.31", "A.8.32", "A.8.33", "A.8.34",
	}
	soc2OwnWordingRows = []string{
		"CC1.1", "CC1.2", "CC1.3", "CC1.4", "CC1.5", "CC2.1", "CC2.2", "CC2.3", "CC3.1", "CC3.2",
		"CC3.3", "CC3.4", "CC4.1", "CC4.2", "CC5.1", "CC5.2", "CC5.3", "CC6.1", "CC6.2", "CC6.3",
		"CC6.4", "CC6.5", "CC6.6", "CC6.7", "CC6.8", "CC7.1", "CC7.2", "CC7.3", "CC7.4", "CC7.5",
		"CC8.1", "CC9.1", "CC9.2", "A1.1", "A1.2", "A1.3", "C1.1", "C1.2", "PI1.1", "PI1.2", "PI1.3",
		"PI1.4", "PI1.5", "P1.1", "P2.1", "P3.1", "P4.1", "P5.1", "P6.1", "P7.1", "P8.1",
	}
	pciDSSOwnWordingRows = []string{
		"PCI-1", "PCI-2", "PCI-3", "PCI-4", "PCI-5", "PCI-6", "PCI-7", "PCI-8", "PCI-9", "PCI-10",
		"PCI-11", "PCI-12",
	}
)

// bceaoRevision is 2.0.0 of the bceao catalogue (#1182, #1189): every row re-read
// against the official BCEAO texts, ME-5 rewritten on Instruction n°020 (in force
// 2026-11-02), SURV-1/2 moved off the repealed Instruction 127-07-08, 22 rows
// added, CARTE-4 retired (MAJOR, ADR 0013 D3).
//
// Tenants who imported bceao before 2.0.0 keep their rows as imported: re-importing
// the catalogue adds the 22 new controls and rewrites none. Every Changed row,
// ME-5 first, must be re-evaluated against its new text; CHANGELOG.md says so.
func bceaoRevision() contentRevision {
	rev := initialContent()
	rev.Version = "2.0.0"
	rev.Changelog = append(rev.Changelog, ChangelogEntry{
		Version: "2.0.0",
		Date:    "2026-12-25",
		Summary: "Re-read against the official BCEAO texts. ME-5 follows Instruction n°020 (4 M / 15 M FCFA, in force 2026-11-02); SURV-1/2 follow Instruction n°001-03-2021 (2 h, report within 3 days); 22 controls added; CARTE-4 retired (art. 141 binds merchants). Re-evaluate every changed control.",
		Added: []string{
			"BCEAO-ME-12", "BCEAO-CHQ-6", "BCEAO-CHQ-7", "BCEAO-CHQ-8", "BCEAO-CHQ-9",
			"BCEAO-CHQ-10", "BCEAO-CHQ-11", "BCEAO-VIR-3", "BCEAO-CARTE-6", "BCEAO-ME-13",
			"BCEAO-ME-14", "BCEAO-ME-15", "BCEAO-ME-16", "BCEAO-ME-17", "BCEAO-ME-18",
			"BCEAO-ME-19", "BCEAO-SP-1", "BCEAO-SP-2", "BCEAO-SP-3", "BCEAO-SP-4",
			"BCEAO-PISPI-1", "BCEAO-PISPI-2",
		},
		Changed: []string{
			"BCEAO-ME-5", "BCEAO-SURV-1", "BCEAO-SURV-2", "BCEAO-PREUVE-1", "BCEAO-PREUVE-2",
			"BCEAO-SIG-1", "BCEAO-SIG-2", "BCEAO-CERT-1", "BCEAO-KYC-1", "BCEAO-COMPTE-1",
			"BCEAO-RELEVE-1", "BCEAO-CHQ-2", "BCEAO-CHQ-3", "BCEAO-CHQ-4", "BCEAO-CHQ-5",
			"BCEAO-CARTE-2", "BCEAO-CARTE-5", "BCEAO-EFFET-1", "BCEAO-ME-1", "BCEAO-ME-2",
			"BCEAO-ME-3", "BCEAO-ME-6", "BCEAO-ME-10", "BCEAO-EREL-1",
		},
		Retired: []string{"BCEAO-CARTE-4"},
	})
	return rev
}

// cobac2024Revision is the first content of the R-2024/01 catalogue (#1892). It is
// dated on its own: the shared 2026-11-20 entry predates it.
func cobac2024Revision() contentRevision {
	return contentRevision{
		Version: "1.0.0",
		Changelog: []ChangelogEntry{
			{Version: "1.0.0", Date: "2026-12-28", Summary: "First content. Articles 35 and 41 are not covered: their text has not been read"},
		},
	}
}

// checkedAgainstSource is the revision a catalogue got from the check of all
// catalogues against their official texts (#1893, 2026-12-28).
func checkedAgainstSource(base contentRevision, e ChangelogEntry) contentRevision {
	e.Date = "2026-12-28"
	base.Version = e.Version
	base.Changelog = append(base.Changelog, e)
	return base
}

// contentRevisions holds the content version of every registered catalogue.
//
// It lives in this hand-written file, not in the catalog_*.go files, because
// three of those are generated by cmd/catalogsync ("DO NOT EDIT") and a version
// written into them would vanish at the next regeneration. register applies it
// by key. Bump a catalogue's Version here, and add its changelog entry, in the
// same change that edits its content (ADR 0013 D3: PATCH wording, MINOR items
// added, MAJOR item retired).
var contentRevisions = map[string]contentRevision{
	"antic-cm": checkedAgainstSource(initialContent(), ChangelogEntry{
		Version: "1.0.1",
		Summary: "Rows brought back to what their article says, and to whom it applies; ACC-2 is a condition of liability, not a duty",
		Changed: []string{"ANTIC-AUDIT-2", "ANTIC-RES-1", "ANTIC-RES-2", "ANTIC-RES-3", "ANTIC-SI-1", "ANTIC-SI-2", "ANTIC-SI-3", "ANTIC-SI-4", "ANTIC-SI-5", "ANTIC-SI-6", "ANTIC-CONT-1", "ANTIC-ACC-1", "ANTIC-ACC-2", "ANTIC-ACC-3", "ANTIC-ACC-4", "ANTIC-VP-2", "ANTIC-CERT-1", "ANTIC-SIG-1"},
	}),
	"bceao":           bceaoRevision(),
	"cis-v8":          initialContent(),
	"cm-loi-2024-017": initialContent(),
	"cobac": checkedAgainstSource(initialContent(), ChangelogEntry{
		Version: "1.0.1",
		Summary: "Ten rows corrected or re-cited; the internal control charter is examined every year, not only every three years",
		Changed: []string{"COBAC-GOV-1", "COBAC-GOV-2", "COBAC-AUDIT-1", "COBAC-PERM-1", "COBAC-AI-1", "COBAC-GR-1", "COBAC-EXT-1", "COBAC-SI-1", "COBAC-LIM-1", "COBAC-REP-3"},
	}),
	"cobac-r-2024-01": cobac2024Revision(),
	"dora-2022-2554": checkedAgainstSource(initialContent(), ChangelogEntry{
		Version: "1.0.1",
		Summary: "French text corrected by the Official Journal corrigenda of 25.10.2024 and 30.7.2025",
		Changed: []string{"Art.25(1)", "Art.26(1)", "Art.26(2)", "Art.26(3)", "Art.26(4)", "Art.26(6)", "Art.26(7)", "Art.26(8)", "Art.27(1)", "Art.27(3)", "Art.30(3)", "Art.45"},
	}),
	"gdpr-2016-679": checkedAgainstSource(initialContent(), ChangelogEntry{
		Version: "1.0.1",
		Summary: "Five rows brought back to what their article says",
		Changed: []string{"Art.9", "Art.17", "Art.20", "Art.22", "Art.33"},
	}),
	"hipaa-security": initialContent(),
	"iso22301-2019": checkedAgainstSource(initialContent(), ChangelogEntry{
		Version: "1.0.1",
		Summary: "Title of clause 8.4.2 aligned with the 2019 edition",
		Changed: []string{"8.4.2"},
	}),
	"iso27001-2022": ownWordingRewrite("Descriptions rewritten in our own words (D-145); seven rows now describe the 2022 control, not the 2013 one", iso27001OwnWordingRows),
	"iso27005-2022": checkedAgainstSource(initialContent(), ChangelogEntry{
		Version: "2.0.0",
		Summary: "Clause numbers aligned with the published table of contents: 6.3, 8.4, 8.5 and 10.2 change meaning, 8.6 becomes 8.6.1 to 8.6.3, missing clauses added",
		Added:   []string{"6.4", "6.5", "8.6.1", "8.6.2", "8.6.3", "10.4", "10.5", "10.6", "10.7", "10.8"},
		Changed: []string{"5", "6.3", "8.3", "8.4", "8.5", "10.2"},
		Retired: []string{"8.6"},
		Renumbered: []Renumbering{
			{From: "6.3", To: "6.4", OldName: "Applying Risk Assessment"},
			{From: "8.4", To: "8.5", OldName: "Producing a Statement of Applicability"},
			{From: "8.5", To: "8.6.1", OldName: "Risk Treatment Plan"},
			{From: "8.6", To: "8.6.3", OldName: "Residual Risk Acceptance"},
			{From: "10.2", To: "10.5", OldName: "Monitoring and Review"},
		},
	}),
	"iso31000-2018": initialContent(),
	"nis2-2022-2555": checkedAgainstSource(initialContent(), ChangelogEntry{
		Version: "1.0.1",
		Summary: "French text corrected by the Official Journal corrigendum of 24.7.2025; page footer removed from RE2690-13.3",
		Changed: []string{"Art.23(4)(e)", "RE2690-13.3"},
	}),
	"nist-800-53-r5": checkedAgainstSource(initialContent(), ChangelogEntry{
		Version: "1.0.1",
		Summary: "Raw link markup removed from the text of two controls",
		Changed: []string{"AU-2", "AU-12"},
	}),
	"nist-csf-2.0": initialContent(),
	"pci-dss-4.0": checkedAgainstSource(ownWordingRewrite("Descriptions rewritten in our own words at requirement-family level (D-145, D-057)", pciDSSOwnWordingRows), ChangelogEntry{
		Version: "1.0.2",
		Summary: "Title of requirement 4 completed",
		Changed: []string{"PCI-4"},
	}),
	"soc2-tsc": ownWordingRewrite("Descriptions rewritten in our own words (D-145); P4.1 retitled to match its criterion", soc2OwnWordingRows),
	"sox-2002": checkedAgainstSource(initialContent(), ChangelogEntry{
		Version: "1.1.0",
		Summary: "IT general controls cite SEC Release No. 33-8810 instead of a source that does not exist; section 301 added; four statutory rows corrected",
		Added:   []string{"SOX-301"},
		Changed: []string{"SOX-404", "SOX-802", "SOX-806", "SOX-906", "ITGC-AC", "ITGC-CM", "ITGC-OP", "ITGC-PD"},
	}),
	"umoa-cyber-2026": {
		Version: "1.0.0",
		Changelog: []ChangelogEntry{
			{Version: "1.0.0", Date: "2026-12-28", Summary: "Initial content: Circulaire n°011-2026/CB/CS, articles 4 to 46 and 49 (#1891)"},
		},
	},
}

var semverPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// ValidSemver reports whether v is MAJOR.MINOR.PATCH with no prefix, suffix or
// leading zeros.
func ValidSemver(v string) bool {
	return !strings.ContainsAny(v, "\n") && semverPattern.MatchString(v)
}
