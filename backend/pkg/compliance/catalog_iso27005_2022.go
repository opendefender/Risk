// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

// ISO/IEC 27005:2022 — Guidance on managing information security risks. Unlike
// ISO 27001, this is a process standard, not a control set: it describes the
// activities of the information security risk management process. We model it at
// the clause/activity level so a tenant can assess whether each activity of the
// process is in place. Clause numbers and titles were checked on 2026-12-28
// against the table of contents ISO publishes in its sample (#1893, #1035); the
// descriptions are our own summaries and were not checked against a licensed copy.
//
// Content 2.0.0 gives 8.4, 8.5 and 10.2 the meaning they have in the standard and
// retires 8.6, whose content is now 8.6.1 to 8.6.3. Do not reuse 8.6.
//
// Review status: see Catalog.Review in the register call below. This header makes no review claim.

func init() {
	register(Catalog{
		Key:         "iso27005-2022",
		Name:        "ISO/IEC 27005",
		Version:     "2022",
		Description: "Information security risk management — the activities of the ISO 27005 risk management process (context, assessment, treatment, operation, ISMS integration).",
		Available:   true,
		Review:      Review{Status: ReviewUnreviewed},
		Controls:    iso270052022Controls,
	})
}

const iso27005Source = "ISO/IEC 27005:2022, Clause "

var iso270052022Controls = []CatalogControl{
	// Clause 5 — Information security risk management process
	{"5", "Information Security Risk Management", "Establish and run an iterative information security risk management process aligned with the organization's ISMS, covering context establishment, assessment, treatment, acceptance, communication and monitoring.", iso27005Source + "5"},

	// Clause 6 — Context establishment
	{"6.1", "Organizational Considerations", "Establish the internal and external context, purpose and organizational considerations that frame information security risk management.", iso27005Source + "6.1"},
	{"6.2", "Identifying Basic Requirements of Interested Parties", "Identify the information security requirements and expectations of interested parties that risk management must satisfy.", iso27005Source + "6.2"},
	{"6.3", "Applying Risk Assessment", "Decide where risk assessment is applied, for the ISMS as a whole and inside processes such as projects, vulnerability handling and incident handling.", iso27005Source + "6.3"},
	{"6.4", "Establishing and Maintaining Information Security Risk Criteria", "Set and keep current the criteria for accepting risk and for carrying out risk assessments, before any assessment begins.", iso27005Source + "6.4"},
	{"6.5", "Choosing an Appropriate Method", "Pick a risk management method that fits the organization's context and gives consistent, comparable results.", iso27005Source + "6.5"},

	// Clause 7 — Information security risk assessment process
	{"7.1", "General Risk Assessment Approach", "Define the overall approach to identifying, analysing and evaluating information security risks consistently across the organization.", iso27005Source + "7.1"},
	{"7.2", "Identifying Risks", "Identify the risks associated with the loss of confidentiality, integrity and availability of information, using an event-based and/or asset-based approach.", iso27005Source + "7.2"},
	{"7.3", "Analysing Risks", "Assess the potential consequences and the likelihood of identified risks and determine the resulting level of risk.", iso27005Source + "7.3"},
	{"7.4", "Evaluating Risks", "Compare the results of risk analysis against the risk criteria to prioritize risks and decide which require treatment.", iso27005Source + "7.4"},

	// Clause 8 — Information security risk treatment process
	{"8.1", "General Risk Treatment Approach", "Define how risk treatment options are selected and how the treatment process is documented and approved.", iso27005Source + "8.1"},
	{"8.2", "Selecting Risk Treatment Options", "Select appropriate treatment options (modify, retain, avoid or share the risk) based on the risk assessment results.", iso27005Source + "8.2"},
	{"8.3", "Determining Controls", "Determine the controls necessary to implement the chosen treatment options and compare them with a reference control set such as ISO 27001 Annex A.", iso27005Source + "8.3"},
	{"8.4", "Comparing Controls with ISO/IEC 27001 Annex A", "Check the controls chosen for each risk against the Annex A list, so that no necessary control has been overlooked.", iso27005Source + "8.4"},
	{"8.5", "Producing a Statement of Applicability", "Produce a Statement of Applicability justifying the inclusion or exclusion of controls and their implementation status.", iso27005Source + "8.5"},
	{"8.6.1", "Formulation of the Risk Treatment Plan", "Formulate a risk treatment plan assigning owners, resources, priorities and timelines to the selected controls.", iso27005Source + "8.6.1"},
	{"8.6.2", "Approval by Risk Owners", "Have the risk owners approve the treatment plan, and keep a record of their approval.", iso27005Source + "8.6.2"},
	{"8.6.3", "Acceptance of the Residual Information Security Risks", "Have the risk owners decide, against the acceptance criteria, whether the risks left after treatment are accepted, and record the decision.", iso27005Source + "8.6.3"},

	// Clause 9 — Operation
	{"9.1", "Performing Information Security Risk Assessment", "Perform information security risk assessments at planned intervals and when significant changes occur, retaining documented results.", iso27005Source + "9.1"},
	{"9.2", "Performing Information Security Risk Treatment", "Implement the risk treatment plan and retain documented information on the results of risk treatment.", iso27005Source + "9.2"},

	// Clause 10 — Leveraging related ISMS processes
	{"10.1", "Context of the Organization", "Integrate risk management with the ISMS's understanding of the organization and its context.", iso27005Source + "10.1"},
	{"10.2", "Leadership and Commitment", "Management at the right level takes part in risk management decisions and provides direction and resources.", iso27005Source + "10.2"},
	{"10.3", "Communication and Consultation", "Communicate and consult with internal and external interested parties about information security risks throughout the process.", iso27005Source + "10.3"},
	{"10.4", "Documented Information", "Document the risk assessment and treatment processes and keep their results as evidence.", iso27005Source + "10.4"},
	{"10.5", "Monitoring and Review", "Continually monitor and review risks and the risk factors (value of assets, threats, vulnerabilities, likelihood, consequences) to keep the risk picture current.", iso27005Source + "10.5"},
	{"10.6", "Management Review", "Bring risk assessment results and treatment status to the management review of the ISMS.", iso27005Source + "10.6"},
	{"10.7", "Corrective Action", "Use nonconformities and corrective actions to update the risk assessment and the treatment plan when they show a gap.", iso27005Source + "10.7"},
	{"10.8", "Continual Improvement", "Improve the risk management process over time, including its criteria, method and tools.", iso27005Source + "10.8"},
}
