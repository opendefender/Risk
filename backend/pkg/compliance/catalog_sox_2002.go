// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

// SOX — the Sarbanes-Oxley Act of 2002. From a GRC/IT perspective, SOX compliance
// centers on internal control over financial reporting (ICFR) — the key statutory
// sections (301, 302, 404, 409, 802, 806, 906) plus the IT general controls named
// by the PCAOB auditing standard for ICFR, AS 2201 (paragraph .B29: program
// changes, access to programs, computer operations). The Act itself names no IT
// control. Descriptions are original summaries, not legal text. Checked on
// 2026-12-28, see docs/compliance/reviews/all-catalogues-2026-12-28.md (#1893).
//
// Review status: see Catalog.Review in the register call below. This header makes no review claim.

func init() {
	register(Catalog{
		Key:         "sox-2002",
		Name:        "SOX (Sarbanes-Oxley)",
		Version:     "2002",
		Description: "Sarbanes-Oxley Act — internal control over financial reporting: the key statutory sections and the IT general controls (program changes, access to programs, computer operations) named by PCAOB AS 2201.",
		Available:   true,
		Review:      Review{Status: ReviewUnreviewed},
		Controls:    sox2002Controls,
	})
}

const (
	soxSecSource  = "Sarbanes-Oxley Act of 2002, Section "
	soxITGCSource = "PCAOB AS 2201, Appendix B, paragraph .B29"
)

var sox2002Controls = []CatalogControl{
	// Key statutory sections
	{"SOX-301", "Audit Committee Complaint Procedures", "The audit committee establishes procedures to receive, retain and treat complaints about accounting, internal accounting controls or auditing matters, including confidential, anonymous submissions by employees.", soxSecSource + "301"},
	{"SOX-302", "Corporate Responsibility for Financial Reports", "Principal officers certify each periodic report — its accuracy, the effectiveness of disclosure controls, and disclosure of deficiencies and fraud to auditors and the audit committee.", soxSecSource + "302"},
	{"SOX-404", "Management Assessment of Internal Controls", "Management states its responsibility for internal control over financial reporting and assesses its effectiveness in each annual report; the external auditor attests to that assessment unless the issuer is exempt under section 404(c).", soxSecSource + "404"},
	{"SOX-409", "Real Time Issuer Disclosures", "Disclose to the public, on a rapid and current basis, material changes in financial condition or operations.", soxSecSource + "409"},
	{"SOX-802", "Criminal Penalties for Altering Documents", "Records are not altered, destroyed or falsified to obstruct a federal investigation or bankruptcy case, and accountants who audit an issuer keep their audit and review workpapers for at least five years.", soxSecSource + "802"},
	{"SOX-806", "Protection for Whistleblowers", "Employees of publicly traded companies who lawfully report or help investigate suspected fraud are protected from discharge, demotion, suspension, threats, harassment or other retaliation.", soxSecSource + "806"},
	{"SOX-906", "Corporate Responsibility for Financial Reports (Certification)", "The chief executive and chief financial officers certify in writing that each periodic report with financial statements complies with sections 13(a) or 15(d) of the Securities Exchange Act of 1934 and fairly presents the financial condition and results of the issuer.", soxSecSource + "906"},

	// IT general controls. ITGC-PD (program development) was retired in 2.0.0: no
	// text we can cite names it. The code is never reused.
	{"ITGC-AC", "Access to Programs", "Restrict access to the programs that support financial reporting to authorized users, through provisioning, periodic review and privileged-access controls.", soxITGCSource},
	{"ITGC-CM", "Program Changes", "Authorize, test, approve and migrate changes to financially-relevant systems through a controlled change management process that separates development from production.", soxITGCSource},
	{"ITGC-OP", "Computer Operations", "Control the operation of financially-relevant systems: job scheduling, backup and recovery, incident/problem management and physical/environmental protection of infrastructure.", soxITGCSource},
}
