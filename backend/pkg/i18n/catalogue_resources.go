// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

import "strings"

// notFound lists the resources of domain.NewNotFoundError: the name the code
// passes, then its French and English subject.
var notFound = [][3]string{
	{"admin_audit_event", "Événement d'audit", "Audit event"},
	{"agent", "Agent", "Agent"},
	{"approval request", "Demande d'approbation", "Approval request"},
	{"asset", "Actif", "Asset"},
	{"asset dependency", "Dépendance entre actifs", "Asset dependency"},
	{"audit", "Audit", "Audit"},
	{"automation execution", "Exécution d'automatisation", "Automation run"},
	{"automation rule", "Règle d'automatisation", "Automation rule"},
	{"avatar", "Photo de profil", "Profile picture"},
	{"board_report", "Rapport du conseil", "Board report"},
	{"category", "Catégorie", "Category"},
	{"compliance control", "Contrôle", "Control"},
	{"compliance framework", "Référentiel", "Framework"},
	{"config", "Configuration", "Configuration"},
	{"control", "Contrôle", "Control"},
	{"control crosswalk", "Correspondance entre contrôles", "Control mapping"},
	{"delegation", "Délégation", "Delegation"},
	{"evidence", "Preuve", "Evidence"},
	{"framework", "Référentiel", "Framework"},
	{"host inventory", "Inventaire de la machine", "Host inventory"},
	{"incident", "Incident", "Incident"},
	{"invitation", "Invitation", "Invitation"},
	{"logo", "Logo", "Logo"},
	{"member", "Membre", "Member"},
	{"MFA secret", "Configuration de la double authentification", "Two-factor setup"},
	{"mitigation", "Mesure d'atténuation", "Mitigation"},
	{"online agent", "Agent en ligne", "Online agent"},
	{"organization", "Organisation", "Organisation"},
	{"plan", "Plan", "Plan"},
	{"post-mortem", "Post-mortem", "Post-mortem"},
	{"posture", "Posture", "Posture"},
	{"questionnaire", "Questionnaire", "Questionnaire"},
	{"questionnaire template", "Modèle de questionnaire", "Questionnaire template"},
	{"record", "Élément", "Record"},
	{"remediation plan", "Plan de remédiation", "Remediation plan"},
	{"report", "Rapport", "Report"},
	{"report job", "Génération du rapport", "Report job"},
	{"requirement", "Exigence", "Requirement"},
	{"risk", "Risque", "Risk"},
	{"risk category", "Catégorie de risque", "Risk category"},
	{"risk control mapping", "Lien entre risque et contrôle", "Link between risk and control"},
	{"saved view", "Vue enregistrée", "Saved view"},
	{"scan config", "Configuration de scan", "Scan configuration"},
	{"scan job", "Scan", "Scan"},
	{"scan preview", "Aperçu du scan", "Scan preview"},
	{"sla tracker", "Suivi du délai", "SLA tracker"},
	{"source asset", "Actif de départ", "Source asset"},
	{"target asset", "Actif d'arrivée", "Target asset"},
	{"threat", "Menace", "Threat"},
	{"threat dismissal", "Menace écartée", "Dismissed threat"},
	{"user", "Utilisateur", "User"},
	{"vendor", "Fournisseur", "Vendor"},
	{"vendor assessment", "Questionnaire envoyé", "Vendor questionnaire"},
	{"vendor link", "Lien avec le fournisseur", "Vendor link"},
	{"vulnerability", "Vulnérabilité", "Vulnerability"},
	{"vulnerability integration", "Intégration de vulnérabilités", "Vulnerability integration"},
	{"workflow", "Circuit d'approbation", "Approval workflow"},
}

// conflicts lists the resources of domain.NewConflictError.
var conflicts = [][3]string{
	{"account", "Un compte existe déjà.", "An account already exists."},
	{"approval workflow", "Un circuit d'approbation identique existe déjà.", "This approval workflow already exists."},
	{"asset dependency", "Cette dépendance entre actifs existe déjà.", "This asset dependency already exists."},
	{"catalog import", "Ce catalogue est déjà importé.", "This catalogue is already imported."},
	{"control", "Ce contrôle existe déjà.", "This control already exists."},
	{"control mapping", "Ces deux contrôles sont déjà reliés.", "These two controls are already mapped."},
	{"email", "Cette adresse e-mail est déjà utilisée.", "This email address is already in use."},
	{"framework", "Ce référentiel existe déjà.", "This framework already exists."},
	{"invitation", "Une invitation est déjà en attente.", "An invitation is already pending."},
	{"member", "Ce membre existe déjà.", "This member already exists."},
	{"MFA", "La double authentification est déjà activée.", "Two-factor authentication is already on."},
	{"provider identity", "Cette identité est déjà liée à un compte.", "This identity is already linked to an account."},
	{"risk category", "Une catégorie porte déjà ce nom.", "A category already has this name."},
	{"risk control mapping", "Ce contrôle est déjà lié au risque.", "This control is already linked to the risk."},
	{"saved view", "Une vue enregistrée porte déjà ce nom.", "A saved view already has this name."},
	{"scan", "Un scan est déjà en cours.", "A scan is already running."},
	{"scan job", "Un scan est déjà en cours.", "A scan is already running."},
	{"ticket", "Un ticket existe déjà.", "A ticket already exists."},
	{"user", "Cet utilisateur existe déjà.", "This user already exists."},
	{"username", "Ce nom d'utilisateur est déjà pris.", "This username is already taken."},
}

func resourceEntries() []entry {
	out := make([]entry, 0, len(notFound)+len(conflicts)+1)
	for _, r := range notFound {
		out = append(out, entry{
			src: r[0] + " not found",
			fr:  r[1] + " introuvable. Actualisez la page, puis réessayez.",
			en:  r[2] + " not found. Reload the page and try again.",
		})
		if capital := strings.ToUpper(r[0][:1]) + r[0][1:]; capital != r[0] {
			out = append(out, entry{capital + " not found", out[len(out)-1].fr, out[len(out)-1].en})
		}
	}
	for _, c := range conflicts {
		out = append(out, entry{
			src: c[0] + " already exists",
			fr:  c[1] + " Ouvrez l'élément existant ou changez votre saisie.",
			en:  c[2] + " Open the existing one or change what you entered.",
		})
	}
	return out
}
