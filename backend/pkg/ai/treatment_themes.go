// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package ai

import "strings"

// treatmentTheme is one family of risk the local template knows how to treat
// (#1863). The template used to answer every risk with the same two actions,
// "hardening, MFA, segmentation, patch management" and "logging, backups,
// response plan", so a telecom link outage got MFA. Each theme now carries the
// measures that actually move its likelihood and its impact.
type treatmentTheme struct {
	key string
	// keywords are matched against the risk's title, description and tags,
	// lower-cased and stripped of accents, on word boundaries: a plain keyword
	// is a whole word or phrase ("fire" does not match "firewall"), and one
	// ending in "*" is a word prefix ("indisponib*" covers its inflections).
	keywords []string
	labelFR  string
	labelEN  string

	likelihoodFR, likelihoodEN string
	impactFR, impactEN         string
}

var treatmentThemes = []treatmentTheme{
	{
		key: "availability",
		keywords: []string{"panne*", "coupure*", "indisponib*", "outage*", "downtime", "telecom*", "lien", "liens", "liaison*",
			"fibre*", "operateur*", "connectivit*", "bande passante", "bandwidth", "reseau*", "network*", "isp", "wan"},
		labelFR: "disponibilité d'un service ou d'une liaison",
		labelEN: "availability of a service or link",
		likelihoodFR: "Contractualiser un niveau de service (SLA) avec l'opérateur, superviser la liaison en continu " +
			"et prévoir un second lien chez un autre opérateur, sur un chemin physique distinct.",
		likelihoodEN: "Contract a service level (SLA) with the carrier, monitor the link continuously " +
			"and add a second link from another carrier over a separate physical path.",
		impactFR: "Configurer et tester la bascule automatique, documenter le mode dégradé et exercer " +
			"le plan de continuité d'activité sur ce scénario.",
		impactEN: "Configure and test automatic failover, document the degraded mode and exercise " +
			"the business continuity plan on this scenario.",
	},
	{
		key: "power",
		keywords: []string{"electri*", "panne electrique", "power outage", "power supply", "power failure", "onduleur*", "ups",
			"groupe electrogene", "generator*", "climatisation", "cooling", "datacenter*", "data center", "salle serveur",
			"salle informatique", "incendie*", "fire", "inondation*", "flood*"},
		labelFR: "infrastructure physique (énergie, salle, sinistre)",
		labelEN: "physical infrastructure (power, room, disaster)",
		likelihoodFR: "Entretenir onduleurs, groupe électrogène et climatisation selon un calendrier, " +
			"et superviser température et alimentation de la salle.",
		likelihoodEN: "Maintain UPS, generator and cooling on a schedule, " +
			"and monitor room temperature and power.",
		impactFR: "Disposer d'un site de secours ou d'un hébergement redondant, et tester la reprise " +
			"des services critiques à partir des sauvegardes.",
		impactEN: "Keep a recovery site or redundant hosting, and test restoring " +
			"critical services from backups.",
	},
	{
		key: "ransomware",
		keywords: []string{"rancongiciel*", "ransomware*", "malware*", "logiciel malveillant", "virus", "cryptolocker",
			"chiffrement malveillant"},
		labelFR: "logiciel malveillant ou rançongiciel",
		labelEN: "malware or ransomware",
		likelihoodFR: "Déployer un antivirus/EDR supervisé sur les postes et serveurs, appliquer les correctifs " +
			"de sécurité dans un délai fixé et filtrer les pièces jointes.",
		likelihoodEN: "Deploy a monitored antivirus/EDR on endpoints and servers, apply security patches " +
			"within a set delay and filter email attachments.",
		impactFR: "Tenir des sauvegardes hors ligne ou immuables, tester leur restauration et préparer " +
			"une procédure de réponse à incident.",
		impactEN: "Keep offline or immutable backups, test restoring them and prepare " +
			"an incident response procedure.",
	},
	{
		key: "access",
		keywords: []string{"acces", "access", "acces non autorise", "mot de passe", "password*", "identifiant*", "credential*",
			"compte utilisateur", "user account", "authentif*", "authentication", "phishing", "hameconnage", "privilege*",
			"rdp", "vpn", "intrusion*", "piratage", "mfa"},
		labelFR: "accès non autorisé",
		labelEN: "unauthorised access",
		likelihoodFR: "Imposer l'authentification multifacteur sur les accès distants et à privilèges, " +
			"revoir les droits périodiquement et fermer les services exposés inutiles.",
		likelihoodEN: "Require multi-factor authentication on remote and privileged access, " +
			"review rights periodically and close unneeded exposed services.",
		impactFR: "Journaliser les connexions et alerter sur les anomalies, et segmenter le réseau " +
			"pour limiter la propagation d'un compte compromis.",
		impactEN: "Log sign-ins and alert on anomalies, and segment the network " +
			"to contain a compromised account.",
	},
	{
		key: "data",
		keywords: []string{"fuite*", "leak*", "donnees personnelles", "personal data", "confidentialit*", "breach*",
			"exfiltr*", "divulgation*", "disclosure*", "vol de donnees", "data theft"},
		labelFR: "fuite ou divulgation de données",
		labelEN: "data leak or disclosure",
		likelihoodFR: "Classifier les données, restreindre leur accès au besoin d'en connaître et chiffrer " +
			"les données sensibles au repos et en transit.",
		likelihoodEN: "Classify data, restrict access on a need-to-know basis and encrypt " +
			"sensitive data at rest and in transit.",
		impactFR: "Préparer la procédure de notification (autorité, personnes concernées) et le plan de " +
			"réponse à incident, avec les délais réglementaires applicables.",
		impactEN: "Prepare the notification procedure (authority, data subjects) and the incident " +
			"response plan, with the applicable regulatory deadlines.",
	},
	{
		key: "vendor",
		keywords: []string{"fournisseur*", "prestataire*", "sous-traitan*", "vendor*", "supplier*", "third party", "third-party",
			"tiers", "infogerance", "cloud provider"},
		labelFR: "dépendance à un tiers",
		labelEN: "third-party dependency",
		likelihoodFR: "Évaluer le prestataire avant et pendant le contrat, et y inscrire des clauses de " +
			"sécurité, de niveau de service et d'audit.",
		likelihoodEN: "Assess the provider before and during the contract, and include security, " +
			"service level and audit clauses.",
		impactFR: "Prévoir une solution de repli ou un second prestataire, et un plan de sortie " +
			"réversible avec restitution des données.",
		impactEN: "Plan a fallback or a second provider, and a reversible exit plan " +
			"with data return.",
	},
	{
		key:      "fraud",
		keywords: []string{"fraude*", "fraud*", "detournement*", "embezzl*", "faux virement", "usurpation*", "impersonat*"},
		labelFR:  "fraude",
		labelEN:  "fraud",
		likelihoodFR: "Séparer les tâches sensibles, exiger une double validation des paiements et " +
			"vérifier tout changement de coordonnées bancaires par un second canal.",
		likelihoodEN: "Separate sensitive duties, require dual approval of payments and " +
			"verify any bank detail change through a second channel.",
		impactFR: "Rapprocher les comptes à fréquence fixe et définir la procédure d'alerte " +
			"et de recouvrement auprès de la banque.",
		impactEN: "Reconcile accounts on a fixed schedule and define the alert " +
			"and recovery procedure with the bank.",
	},
}

var accentFolder = strings.NewReplacer(
	"é", "e", "è", "e", "ê", "e", "ë", "e", "à", "a", "â", "a", "î", "i", "ï", "i",
	"ô", "o", "ö", "o", "û", "u", "ù", "u", "ü", "u", "ç", "c", "’", "'",
)

// matchTreatmentTheme returns the theme whose keywords appear most often in the
// risk's own words, or nil when none does. Ties go to the earlier theme.
func matchTreatmentTheme(in RiskContext) *treatmentTheme {
	text := " " + accentFolder.Replace(strings.ToLower(strings.Join(
		append([]string{in.Name, in.Description, in.AssetType}, in.Tags...), " "))) + " "
	// Punctuation becomes a space, so "rdp" matches "RDP," and "(VPN)".
	text = strings.Map(func(r rune) rune {
		if strings.ContainsRune(".,;:!?()[]{}\"«»/'", r) {
			return ' '
		}
		return r
	}, text)
	var best *treatmentTheme
	bestHits := 0
	for i := range treatmentThemes {
		hits := 0
		for _, kw := range treatmentThemes[i].keywords {
			if keywordIn(text, kw) {
				hits++
			}
		}
		if hits > bestHits {
			best, bestHits = &treatmentThemes[i], hits
		}
	}
	return best
}

// keywordIn reports whether kw occurs in text (space-padded, normalised) on word
// boundaries: as a whole word or phrase, or as a word prefix when it ends in "*".
func keywordIn(text, kw string) bool {
	if stem, ok := strings.CutSuffix(kw, "*"); ok {
		return strings.Contains(text, " "+stem)
	}
	return strings.Contains(text, " "+kw+" ")
}
