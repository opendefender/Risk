// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

// reminderFR is the fixed opening of the vendor reminder notice (#672), and
// reminderEN its English wording.
const (
	reminderFR = "Le questionnaire envoyé à %s (%s) est dû le %s et n'est pas encore soumis."
	reminderEN = "The questionnaire sent to {1} ({2}) is due on {3} and has not been submitted."
)

// noticeEntries are the lines the server writes in the notifications and e-mails
// sent to members.
var noticeEntries = []entry{
	// Approvals.
	{"Approval needed: %s", "Approbation demandée : {1}", ""},
	{"A request is waiting for your decision.", "Une demande attend votre décision.", ""},
	{"Title: %s", "Titre : {1}", ""},
	{"Details: %s", "Détails : {1}", ""},
	{"Workflow: %s", "Circuit : {1}", ""},
	{"Awaiting step %d (%s): %d of %d approval(s)", "Étape {1} ({2}) en attente : {3} approbation(s) sur {4}", ""},
	{"Deadline: %s. After that the request closes as expired without a decision.", "Échéance : {1}. Passé ce délai, la demande se ferme sans décision.", ""},
	{"Your request was %s: %s", "Votre demande est {1:t} : {2}", ""},
	{"Your request \"%s\" is now %s.", "Votre demande « {1} » est maintenant {2:t}.", ""},
	{"Reason given: %s", "Motif : {1}", ""},
	{"Refused by: %s", "Refusée par : {1}", ""},
	{"Nobody decided before the deadline, so it closed automatically. Nobody refused it: you can submit it again.", "Personne n'a décidé avant l'échéance : la demande s'est fermée. Personne ne l'a refusée, vous pouvez la soumettre à nouveau.", ""},
	{"Every step of the chain signed off. You can proceed.", "Toutes les étapes ont approuvé. Vous pouvez poursuivre.", "Every step approved it. You can go ahead."},

	// Scans.
	{"Scan complete, review pending", "Scan terminé, à relire", ""},
	{"%s found %d assets and %d findings. Review and import from the Scan Preview (expires in 48h).", "{1} a trouvé {2} actif(s) et {3} résultat(s). Relisez-les et importez-les depuis l'aperçu du scan (disponible 48 h).", "{1} found {2} asset(s) and {3} finding(s). Review and import from the Scan Preview (expires in 48h)."},
	{"Scan failed", "Le scan a échoué", ""},

	// SLA.
	{"SLA breached: %s", "Délai dépassé : {1}", ""},
	{"The remediation SLA for %q (%s) is overdue by %d minutes and requires immediate attention.", "Le délai de correction de « {1} » ({2:t}) est dépassé de {3} minute(s). Traitez-le maintenant.", "The fix for \"{1}\" ({2}) is {3} minute(s) past its time limit. Act on it now."},

	// Incidents.
	{"[%s] Incident declared: %s", "[{1}] Incident déclaré : {2}", ""},
	{"[%s] Incident severity %s %s: %s", "[{1}] Sévérité de l'incident {2:t} {3} : {4}", ""},
	{"Incident INC-%d changed from %s to %s.", "L'incident INC-{1} est passé de {2} à {3}.", ""},
	{"This incident is or has been CRITICAL: it cannot be closed until a post-mortem is published.", "Cet incident est ou a été CRITIQUE : il ne se ferme qu'après la publication d'un post-mortem.", ""},
	{"This incident is CRITICAL: it cannot be closed until a post-mortem is published.", "Cet incident est CRITIQUE : il ne se ferme qu'après la publication d'un post-mortem.", ""},
	{"[%s] Severity downgrade to approve: %s", "[{1}] Baisse de sévérité à approuver : {2}", ""},
	{"Lowering incident INC-%d from %s to %s was requested. Someone other than the requester must approve or refuse it on the incident sheet.", "Une baisse de l'incident INC-{1} de {2} à {3} est demandée. Une autre personne que le demandeur doit l'approuver ou la refuser sur la fiche de l'incident.", ""},
	{"Reason: %s", "Motif : {1}", ""},
	{"Opened automatically (%s).", "Ouvert automatiquement ({1}).", ""},
	{"Opened automatically (%s) by rule \"%s\".", "Ouvert automatiquement ({1}) par la règle « {2} ».", ""},
	{"Opened automatically (%s): %s.", "Ouvert automatiquement ({1}) : {2}.", ""},
	{"Opened automatically (%s) by rule \"%s\": %s.", "Ouvert automatiquement ({1}) par la règle « {2} » : {3}.", ""},

	// Automation alerts and test messages.
	{"%s This vulnerability is on the CISA Known-Exploited list. Fix it now.", "{1} Cette vulnérabilité est sur la liste CISA des failles exploitées. Corrigez-la maintenant.", ""},
	{"Opened automatically by OpenDefender Risk Security Automation.", "Ouvert automatiquement par les automatisations d'OpenDefender Risk.", ""},
	{"OpenDefender Risk channel test", "Test de canal OpenDefender Risk", ""},
	{"This is a test message sent from OpenDefender Risk → Automation → Channels. If you can read it, this channel works.", "Ceci est un message de test envoyé depuis OpenDefender Risk, Automatisation, Canaux. Si vous le lisez, ce canal fonctionne.", ""},

	// Organisation deletion (#1330), written in French by the code.
	{"Suppression d'organisation programmée", "", "Organisation deletion scheduled"},
	{"La suppression de « %s » a été programmée pour le %s (délai de grâce de %d jours). Toute personne administratrice peut l'annuler avant cette date.", "La suppression de « {1} » a été programmée pour le {2} (délai de grâce de {3} jour(s)). Toute personne administratrice peut l'annuler avant cette date.", "The deletion of \"{1}\" is scheduled for {2} ({3} day(s) of grace). Any administrator can cancel it before that date."},
	{"Suppression d'organisation annulée", "", "Organisation deletion cancelled"},
	{"La suppression programmée de votre organisation a été annulée.", "", "The scheduled deletion of your organisation was cancelled."},

	// Risk review, acceptance expiry, proposed risks.
	{"Revue de risque requise", "", "Risk review due"},
	{"Le risque « %s » est dû pour revue.", "", "The risk \"{1}\" is due for review."},
	{"Acceptation de risque à renouveler sous %d jour(s) : %s", "", "Risk acceptance to renew within {1} day(s): {2}"},
	{"L'acceptation du risque résiduel « %s » expire le %s. Passé cette date, le risque sera rouvert pour réévaluation. Pour la prolonger, soumettez une nouvelle demande d'approbation dans Gouvernance.", "", "The acceptance of the residual risk \"{1}\" expires on {2}. After that date the risk reopens to be assessed again. To extend it, submit a new approval request in Governance."},
	{"Acceptation de risque expirée : %s", "", "Risk acceptance expired: {1}"},
	{"L'acceptation du risque résiduel « %s » a expiré. Le risque est revenu à l'état « Évalué » et doit être réévalué : traitez-le ou soumettez une nouvelle acceptation.", "", "The acceptance of the residual risk \"{1}\" has expired. The risk is back to \"Assessed\": treat it or submit a new acceptance."},
	{"Risque proposé (brouillon) : %s", "", "Proposed risk (draft): {1}"},
	{"Une vulnérabilité a déclenché votre règle de création de risque. Le risque a été créé en BROUILLON et n'entrera dans le registre qu'après votre validation.", "", "A vulnerability triggered your risk creation rule. The risk was created as a DRAFT and enters the register only after you approve it."},
	{"Motif : %s", "", "Reason: {1}"},
	{"Actif concerné : %s", "", "Asset concerned: {1}"},

	// Evidence expiry.
	{"Preuve expirée : %s", "", "Evidence expired: {1}"},
	{"La preuve « %s » a expiré il y a %d jour(s). Elle ne justifie plus les contrôles auxquels elle est rattachée : ceux-ci apparaissent désormais comme non couverts. Remplacez-la ou prolongez sa validité.", "", "The evidence \"{1}\" expired {2} day(s) ago. It no longer supports its controls, which now show as not covered. Replace it or extend its validity."},
	{"Preuve expirant aujourd'hui : %s", "", "Evidence expires today: {1}"},
	{"La preuve « %s » expire aujourd'hui. Passé ce jour, les contrôles qu'elle justifie ne seront plus couverts.", "", "The evidence \"{1}\" expires today. After today, the controls it supports are no longer covered."},
	{"Preuve à renouveler sous %d jour(s) : %s", "", "Evidence to renew within {1} day(s): {2}"},
	{"La preuve « %s » expire dans %d jour(s). Renouvelez-la avant cette date pour que les contrôles qu'elle justifie restent couverts.", "", "The evidence \"{1}\" expires in {2} day(s). Renew it before then so its controls stay covered."},

	// Vendor questionnaire reminders.
	{"Relance fournisseur J-%d : %s", "", "Vendor reminder, {1} day(s) before the due date: {2}"},
	{reminderFR + " La relance n'a pas pu être envoyée par e-mail et son ancien lien ne fonctionne plus : renvoyez le questionnaire depuis la fiche du fournisseur.", "", reminderEN + " The reminder email was not sent and the old link no longer works: resend the questionnaire from the vendor's page."},
	{reminderFR + " Aucun transport e-mail n'est configuré sur ce déploiement : relancez le fournisseur vous-même. Son lien actuel fonctionne toujours.", "", reminderEN + " Email is not set up on this server: remind the vendor yourself. Their current link still works."},
	{reminderFR + " Une relance lui a été envoyée avec un nouveau lien ; le précédent ne fonctionne plus.", "", reminderEN + " A reminder was sent with a new link; the previous one no longer works."},
}

// screenEntries are sentences a screen receives inside a response. They are not
// lines of a notice, so TranslateText never matches them.
var screenEntries = []entry{
	// Invitation and questionnaire delivery, automation health and dry runs.
	{"paused", "en pause", ""},
	{"paused: %s", "en pause : {1:t}", ""},
	{"created from a template: test it with a dry run, then enable it", "créée à partir d'un modèle : testez-la avec une simulation, puis activez-la", ""},
	{"the last run failed", "la dernière exécution a échoué", ""},
	{"the last run failed: %s", "la dernière exécution a échoué : {1:t}", ""},
	{"the last run failed (%d consecutive failures)", "la dernière exécution a échoué ({1} échecs de suite)", "the last run failed ({1} failures in a row)"},
	{"the last run failed: %s (%d consecutive failures)", "la dernière exécution a échoué : {1:t} ({2} échecs de suite)", "the last run failed: {1} ({2} failures in a row)"},
	{"the last run completed with at least one failed step", "la dernière exécution s'est terminée avec au moins une étape en échec", ""},
	{"the last run completed with at least one failed step: %s", "la dernière exécution s'est terminée avec au moins une étape en échec : {1:t}", ""},
	{"the last run succeeded", "la dernière exécution a réussi", ""},
	{"enabled, but no matching event has fired yet", "activée, mais aucun événement correspondant ne s'est encore produit", ""},
	{"enabled", "activée", ""},
	{"no live record could be loaded (%s). Traced on an example subject.", "aucun élément réel n'a pu être chargé ({1}). La simulation utilise un exemple.", "no live record could be loaded ({1}), so an example subject was used"},
	{"this organisation has no matching record yet, so an example subject was used", "votre organisation n'a pas encore d'élément correspondant : la simulation utilise un exemple", ""},
	{"this server cannot read live records, so an example subject was used", "ce serveur ne lit pas les éléments réels : la simulation utilise un exemple", ""},
	{"the rule's conditions reject this subject, so no action runs", "les conditions de la règle écartent cet élément : aucune action n'est lancée", ""},
	{"an earlier step stops the chain", "une étape précédente arrête la suite", ""},
	{"no scanner is configured, so this step would be recorded as skipped", "aucun scanner n'est configuré : l'étape serait notée comme ignorée", ""},
	{"this subject is not linked to an asset, so there is nothing to re-scan", "cet élément n'est lié à aucun actif : il n'y a rien à scanner à nouveau", ""},
	{"would queue a targeted re-scan of asset %s", "un nouveau scan ciblé de l'actif {1} serait lancé", ""},
	{"a risk is already linked to this subject; the rule reuses it instead of opening a duplicate", "un risque est déjà lié à cet élément : la règle le réutilise", ""},
	{"the risk-creation capability is not wired on this deployment", "ce serveur ne peut pas créer de risque automatiquement", "this server cannot open risks automatically"},
	{"would open (or reuse) a risk titled %q", "un risque « {1} » serait ouvert (ou réutilisé)", ""},
	{"the assignment capability is not wired on this deployment", "ce serveur ne peut pas assigner automatiquement", "this server cannot assign automatically"},
	{"there is no risk to assign: add a create_risk step before this one, or this action will do nothing", "il n'y a pas de risque à assigner : ajoutez avant une étape de création de risque, sinon cette action ne fera rien", ""},
	{"this action has no target: it does not say which role or user should own the risk", "cette action n'a pas de destinataire : indiquez le rôle ou la personne responsable du risque", ""},
	{"would assign the risk to %s", "le risque serait assigné à {1}", ""},
	{"no ITSM integration is configured (Jira / ServiceNow), so this step would be recorded as skipped", "aucun outil de tickets n'est configuré (Jira, ServiceNow) : l'étape serait notée comme ignorée", "no ticketing tool is set up (Jira, ServiceNow), so this step would be recorded as skipped"},
	{"would open a ticket with %s", "un ticket serait ouvert dans {1}", ""},
	{"the notifier is not wired on this deployment", "ce serveur ne peut pas envoyer d'alerte", "this server cannot send alerts"},
	{"no channel is configured for this tenant: the alert would be composed and then delivered nowhere. Configure a channel under Automation → Channels.", "aucun canal n'est configuré : l'alerte ne serait envoyée nulle part. Ajoutez un canal dans Automatisation, Canaux.", "no channel is set up: the alert would reach nobody. Add a channel under Automation, Channels."},
	{"would alert via %s", "une alerte partirait par {1}", ""},
	{"this rule defines no SLA budget for severity %q, so the countdown would never start: set a time limit for that severity in the rule's SLA policy", "la règle ne fixe aucun délai pour la sévérité « {1} » : le compte à rebours ne démarrerait pas. Ajoutez ce délai à la règle.", ""},
	{"would start a %d-minute countdown (due %s)", "un compte à rebours de {1} minutes démarrerait (échéance {2})", ""},
	{"the resolution capability is not wired on this deployment", "ce serveur ne peut pas résoudre un risque automatiquement", "this server cannot resolve risks automatically"},
	{"there is no risk to resolve at this point in the chain", "il n'y a pas de risque à résoudre à cette étape", ""},
	{"would mark the linked risk resolved", "le risque lié serait marqué résolu", ""},
	{"no ticket was opened earlier in this chain, so there is none to close", "aucun ticket n'a été ouvert avant : il n'y a rien à fermer", ""},
	{"no ITSM integration is configured", "aucun outil de tickets n'est configuré", "no ticketing tool is set up"},
	{"would close ticket %s", "le ticket {1} serait fermé", ""},
	{"unknown action type %q: this rule cannot run as written", "type d'action « {1} » inconnu : corrigez la règle", "unknown action type \"{1}\": correct the rule"},

	// Channel test results.
	{"in-app notifications are not available on this deployment", "les notifications dans l'application ne sont pas disponibles sur ce serveur", "in-app notifications are not available on this server"},
	{"no signed-in user to notify", "aucun utilisateur connecté à prévenir", ""},
	{"the notification could not be stored", "la notification n'a pas pu être enregistrée", ""},
	{"a test notification is waiting in your bell menu", "une notification de test vous attend sous la cloche", ""},
	{"e-mail delivery is turned off for this tenant", "l'envoi d'e-mails est désactivé pour votre organisation", "email is turned off for your organisation"},
	{"no recipient: set a fallback address, or sign in with a user that has one", "aucun destinataire : renseignez une adresse de secours", "no recipient: set a fallback address"},
	{"no mail transport is configured on this deployment", "l'envoi d'e-mails n'est pas configuré sur ce serveur", "email is not set up on this server"},
	{"the mail transport refused the message", "le serveur d'envoi a refusé le message", "the mail server refused the message"},
	{"sent to %s", "envoyé à {1}", ""},
	{"no Slack webhook is configured", "aucun webhook Slack n'est configuré", ""},
	{"Slack rejected the message", "Slack a refusé le message", ""},
	{"posted to the configured Slack webhook", "message publié sur le webhook Slack", ""},
	{"no Teams webhook is configured", "aucun webhook Teams n'est configuré", ""},
	{"Teams rejected the message", "Teams a refusé le message", ""},
	{"posted to the configured Teams webhook", "message publié sur le webhook Teams", ""},
	{"no outbound webhook is configured", "aucun webhook sortant n'est configuré", ""},
	{"the endpoint did not accept the request", "l'adresse appelée n'a pas accepté la demande", ""},
	{"the endpoint accepted the request", "l'adresse appelée a accepté la demande", ""},
	{"the endpoint accepted the request (signed with X-OpenRisk-Signature)", "l'adresse appelée a accepté la demande (signée avec X-OpenRisk-Signature)", ""},
	{"the SMS gateway is not configured, or has no recipients", "la passerelle SMS n'est pas configurée ou n'a aucun destinataire", ""},
	{"the gateway accepted %d of %d recipients before failing", "la passerelle a accepté {1} destinataires sur {2} avant d'échouer", ""},
	{"the gateway accepted %d recipient(s)", "la passerelle a accepté {1} destinataire(s)", ""},
}

// termEntries are the words captured inside a sentence and translated with it
// ({n:t}).
var termEntries = []entry{
	{"approved", "approuvée", ""},
	{"rejected", "refusée", ""},
	{"expired", "expirée", ""},
	{"cancelled", "annulée", ""},
	{"pending", "en attente", ""},
	{"raised to", "relevée à", ""},
	{"lowered to", "abaissée à", ""},
	{"active", "actif", ""},
	{"deactivated", "désactivé", ""},
	{"revoked", "retiré", ""},
	{"invited", "invité", ""},
	{"completed", "terminé", ""},
	{"submitted", "envoyé", ""},
	{"critical", "critique", ""},
	{"high", "élevée", ""},
	{"medium", "moyenne", ""},
	{"low", "faible", ""},
	{"identified", "identifié", ""},
	{"assessed", "évalué", ""},
	{"treated", "traité", ""},
	{"accepted", "accepté", ""},
	{"monitored", "surveillé", ""},
	{"closed", "fermé", ""},
	{"mitigated", "atténué", ""},
	{"draft", "brouillon", ""},
	{"in_review", "en relecture", ""},
	{"published", "publié", ""},

	// Field names used in "%s is required" and "%s: …".
	{"logo", "Logo", ""},
	{"avatar", "Photo de profil", ""},
	{"base_url", "Adresse", ""},
	{"sms_gateway_url", "Adresse de la passerelle SMS", ""},
	{"slack_webhook_url", "Adresse du webhook Slack", ""},
	{"teams_webhook_url", "Adresse du webhook Teams", ""},
	{"webhook_url", "Adresse du webhook", ""},
}

// planEntries word the plan gates, written in French by pkg/entitlements.
var planEntries = []entry{
	{"La quantification financière Monte-Carlo chiffre votre exposition en XAF et justifie vos budgets sécurité auprès de la direction. Disponible à partir du plan %s.", "", "Monte Carlo quantification puts a XAF figure on your exposure and supports your security budget with management. Available from the {1} plan."},
	{"L'assistant IA GRC suggère des plans de traitement, détecte les risques émergents et rédige vos rapports d'audit. Disponible à partir du plan %s.", "", "The GRC AI assistant suggests treatment plans, spots emerging risks and drafts your audit reports. Available from the {1} plan."},
	{"L'automatisation (SOAR) enchaîne alertes, tickets et escalades SLA sans intervention manuelle. Disponible à partir du plan %s.", "", "Automation (SOAR) chains alerts, tickets and SLA escalations with no manual step. Available from the {1} plan."},
	{"Le score de risque intelligent combine 8 facteurs (exposition, vulnérabilités, menaces, valeur financière) au lieu du seul P×I. Disponible à partir du plan %s.", "", "The smart risk score combines 8 factors (exposure, vulnerabilities, threats, financial value) instead of P×I alone. Available from the {1} plan."},
	{"Le tableau de bord exécutif consolide toute votre posture (cyber score, exposition financière, KRI) en un écran pour le COMEX. Disponible à partir du plan %s.", "", "The executive dashboard puts your cyber score, financial exposure and KRIs on one screen for the executive team. Available from the {1} plan."},
	{"Le scanner d'infrastructure découvre automatiquement vos actifs et leurs vulnérabilités (cloud, réseau, conteneurs). Disponible à partir du plan %s.", "", "The infrastructure scanner finds your assets and their vulnerabilities (cloud, network, containers). Available from the {1} plan."},
	{"Le renseignement sur les menaces (CTI) enrichit vos vulnérabilités avec NVD, CISA-KEV et MITRE ATT&CK. Disponible à partir du plan %s.", "", "Threat intelligence (CTI) adds NVD, CISA KEV and MITRE ATT&CK data to your vulnerabilities. Available from the {1} plan."},
	{"La gouvernance ajoute les workflows d'approbation Maker-Checker et la piste d'audit infalsifiable. Disponible à partir du plan %s.", "", "Governance adds maker and checker approval workflows and a tamper evident audit trail. Available from the {1} plan."},
	{"Le SSO/SAML connecte OpenDefender Risk à votre annuaire d'entreprise pour une authentification centralisée. Disponible à partir du plan %s.", "", "SSO/SAML connects OpenDefender Risk to your company directory for central sign-in. Available from the {1} plan."},
	{"Le multi-organisation gère plusieurs entités sous un même compte. Disponible à partir du plan %s.", "", "Multiple organisations let you manage several entities under one account. Available from the {1} plan."},
	{"Le déploiement on-premise vous donne le contrôle total de vos données. Disponible à partir du plan %s.", "", "An on premise deployment gives you full control of your data. Available from the {1} plan."},
	{"Cette fonctionnalité est disponible à partir du plan %s.", "", "This feature is available from the {1} plan."},
	{"Vous avez utilisé les %d scans de ce mois inclus dans votre plan. Le compteur repart le 1er du mois ; passez à un plan supérieur pour scanner sans limite.", "", "You have used the {1} scans your plan includes this month. The count restarts on the 1st; upgrade to scan without a limit."},
	{"Vous avez atteint la limite de %d utilisateurs de votre plan. Passez à un plan supérieur pour en ajouter davantage.", "", "You have reached your plan's limit of {1} users. Upgrade to add more."},
	{"Vous avez atteint la limite de %d risques de votre plan. Passez à un plan supérieur pour en ajouter davantage.", "", "You have reached your plan's limit of {1} risks. Upgrade to add more."},
	{"Vous avez atteint la limite de %d actifs de votre plan. Passez à un plan supérieur pour en ajouter davantage.", "", "You have reached your plan's limit of {1} assets. Upgrade to add more."},
	{"Vous avez atteint la limite de %d intégrations de votre plan. Passez à un plan supérieur pour en ajouter davantage.", "", "You have reached your plan's limit of {1} integrations. Upgrade to add more."},
	{"Vous avez atteint la limite de %d référentiels actifs de votre plan. Passez à un plan supérieur pour en ajouter davantage.", "", "You have reached your plan's limit of {1} active frameworks. Upgrade to add more."},
	{"Vous avez atteint la limite de %d règles d'automatisation actives de votre plan. Passez à un plan supérieur pour en ajouter davantage.", "", "You have reached your plan's limit of {1} active automation rules. Upgrade to add more."},
	{"Vous avez atteint la limite de %d sources de scan de votre plan. Passez à un plan supérieur pour en ajouter davantage.", "", "You have reached your plan's limit of {1} scan sources. Upgrade to add more."},
	{"Vous avez atteint la limite de %d circuits d'approbation de votre plan. Passez à un plan supérieur pour en ajouter davantage.", "", "You have reached your plan's limit of {1} approval workflows. Upgrade to add more."},
}
