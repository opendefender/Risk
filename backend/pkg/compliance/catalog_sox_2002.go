// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

// SOX — the Sarbanes-Oxley Act of 2002. From a GRC/IT perspective, SOX compliance
// centers on internal control over financial reporting (ICFR) — the key statutory
// sections (301, 302, 404, 409, 802, 806, 906) plus the four IT general
// control areas named in the SEC's guidance to management, Release No. 33-8810
// (2007), section II.A.1.d. The Act itself names no IT control, and the guidance
// asks management to evaluate only those that other controls depend on. Descriptions are original
// summaries, not legal text. Checked on 2026-12-28, see
// docs/compliance/reviews/all-catalogues-2026-12-28.md (#1893).
//
// Review status: see Catalog.Review in the register call below. This header makes no review claim.

func init() {
	register(Catalog{
		Key:         "sox-2002",
		Name:        "SOX (Sarbanes-Oxley)",
		Version:     "2002",
		Description: "Sarbanes-Oxley Act — internal control over financial reporting: the key statutory sections and the IT general control areas (access to programs and data, program changes, computer operations, program development) named in the SEC's 2007 guidance to management.",
		Available:   true,
		Review:      Review{Status: ReviewUnreviewed},
		Controls:    sox2002Controls,
	})
}

const (
	soxSecSource  = "Sarbanes-Oxley Act of 2002, Section "
	soxITGCSource = "SEC Release No. 33-8810 (2007), section II.A.1.d"
)

var sox2002Controls = []CatalogControl{
	// Key statutory sections
	{"SOX-301", "Audit Committee Complaint Procedures", "The audit committee establishes procedures to receive, retain and treat complaints about accounting, internal accounting controls or auditing matters, including confidential, anonymous submissions by employees.", soxSecSource + "301"},
	{"SOX-302", "Corporate Responsibility for Financial Reports", "Principal officers certify each periodic report — its accuracy, the effectiveness of disclosure controls, and disclosure of deficiencies and fraud to auditors and the audit committee.", soxSecSource + "302"},
	{"SOX-404", "Management Assessment of Internal Controls", "Management states its responsibility for internal control over financial reporting and assesses its effectiveness in each annual report; the external auditor attests to that assessment unless the issuer is exempt under section 404(c).", soxSecSource + "404"},
	{"SOX-409", "Real Time Issuer Disclosures", "Disclose to the public, on a rapid and current basis, material changes in financial condition or operations.", soxSecSource + "409"},
	{"SOX-802", "Criminal Penalties for Altering Documents", "Records are not knowingly altered, destroyed, concealed or falsified to impede, obstruct or influence a federal investigation, the administration of any matter within a federal agency's jurisdiction, or a bankruptcy case, including in contemplation of one. Accountants who audit an issuer keep audit and review workpapers for five years from the end of the fiscal period in which the audit or review was concluded, and seven years after concluding it where SEC Rule 2-06 (17 CFR 210.2-06) applies.", soxSecSource + "802"},
	{"SOX-806", "Protection for Whistleblowers", "The company, its officers, employees, contractors, subcontractors and agents do not discharge, demote, suspend, threaten, harass or otherwise discriminate against an employee for lawfully reporting, helping investigate, or taking part in proceedings about conduct the employee reasonably believes is mail, wire, bank or securities fraud, a violation of an SEC rule, or a breach of federal law on shareholder fraud.", soxSecSource + "806"},
	{"SOX-906", "Corporate Responsibility for Financial Reports (Certification)", "The chief executive and chief financial officers certify in writing that each periodic report containing financial statements fully complies with section 13(a) or 15(d) of the Securities Exchange Act of 1934 and fairly presents, in all material respects, the financial condition and results of operations of the issuer.", soxSecSource + "906"},

	// IT general control areas
	{"ITGC-AC", "Access to Programs and Data", "Where other controls over financial reporting depend on it, management evaluates the general controls over access to programs and data. Typical evidence (our examples): provisioning, access reviews, privileged-access controls.", soxITGCSource},
	{"ITGC-CM", "Program Changes", "Where other controls over financial reporting depend on it, management evaluates the general controls over program changes. Typical evidence (our examples): authorization, testing and approval of changes, separation of development and production.", soxITGCSource},
	{"ITGC-OP", "Computer Operations", "Where other controls over financial reporting depend on it, management evaluates the general controls over computer operations. Controls that serve only operational efficiency are out of scope. Typical evidence (our examples): job scheduling, backup and recovery, incident handling.", soxITGCSource},
	{"ITGC-PD", "Program Development", "Where other controls over financial reporting depend on it, management evaluates the general controls over program development. Typical evidence (our examples): requirements sign-off, testing before release, controlled data conversion.", soxITGCSource},
}
