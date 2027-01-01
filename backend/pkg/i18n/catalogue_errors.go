// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

// errorEntries word the refusals of use cases and services that a handler hands
// to a person as they are, and the ones raised through conflict() or a Message
// field.
var errorEntries = []entry{
	// Vendor questionnaires.
	{"this questionnaire was already submitted and can no longer be changed", "Ce questionnaire est déjà envoyé et ne peut plus être modifié.", "This questionnaire was already submitted and can no longer be changed."},
	{"this questionnaire can no longer be changed", "Ce questionnaire ne peut plus être modifié. Actualisez la page.", "This questionnaire can no longer be changed. Reload the page."},
	{"this questionnaire is %s and can no longer be revoked", "Ce questionnaire est {1:t} : il ne peut plus être retiré.", "This questionnaire is {1} and can no longer be revoked."},
	{"an archived questionnaire cannot be edited", "Un questionnaire archivé ne peut pas être modifié. Créez-en un nouveau.", "An archived questionnaire cannot be edited. Create a new one."},

	// Imports and sign-in settings.
	{"this file uses the old 1 to 5 scale for probability and impact; OpenDefender Risk expects probability between 0 and 1 and impact between 0 and 10. Download the current template and convert the values (for example probability 3/5 → 0.6, impact 4/5 → 8)", "Ce fichier utilise l'ancienne échelle de 1 à 5. La probabilité va de 0 à 1 et l'impact de 0 à 10. Téléchargez le modèle actuel et convertissez les valeurs (par exemple probabilité 3/5 → 0,6, impact 4/5 → 8).", "This file uses the old 1 to 5 scale. Probability runs from 0 to 1 and impact from 0 to 10. Download the current template and convert the values (for example probability 3/5 → 0.6, impact 4/5 → 8)."},
	{"OAUTH2_DEFAULT_ORGANIZATION: no active organisation has the slug %q", "OAUTH2_DEFAULT_ORGANIZATION : aucune organisation active n'a l'identifiant « {1} ». Corrigez ce réglage.", "OAUTH2_DEFAULT_ORGANIZATION: no active organisation has the slug \"{1}\". Correct this setting."},

	// Password and second factor.
	{"current password is incorrect", "Le mot de passe actuel est incorrect. Saisissez-le à nouveau.", "The current password is incorrect. Enter it again."},
	{"password is incorrect", "Le mot de passe est incorrect. Saisissez-le à nouveau.", "The password is incorrect. Enter it again."},
	{"this account has no local password", "Ce compte n'a pas de mot de passe ici. Connectez-vous avec votre fournisseur d'identité.", "This account has no password here. Sign in with your identity provider."},
	{"the new password must differ from the current one", "Le nouveau mot de passe doit être différent de l'actuel.", "The new password must differ from the current one."},
	{"this sign-in attempt has no codes left", "Cette tentative de connexion n'accepte plus de code. Reconnectez-vous.", "This sign-in attempt takes no more codes. Sign in again."},
	{"two-factor authentication is required for this role", "La double authentification est obligatoire pour ce rôle.", "Two-factor authentication is required for this role."},
	{"authentication code is incorrect", "Le code d'authentification est incorrect. Saisissez le code affiché maintenant.", "The authentication code is incorrect. Enter the code shown now."},
	{"invalid or expired email verification token", "Ce lien de confirmation n'est plus valide. Demandez-en un nouveau.", "This confirmation link is no longer valid. Ask for a new one."},
	{"too many confirmation emails", "Trop d'e-mails de confirmation demandés. Patientez avant de réessayer.", "Too many confirmation emails requested. Wait before trying again."},
	{"Could not check whether your email address is confirmed. Please retry.", "Nous n'avons pas pu vérifier si votre adresse e-mail est confirmée. Réessayez.", "We could not check whether your email address is confirmed. Try again."},
	{"Confirm your email address to do this. Open the link we sent you, or ask for a new one.", "Confirmez votre adresse e-mail pour continuer. Ouvrez le lien que nous vous avons envoyé ou demandez-en un nouveau.", "Confirm your email address to continue. Open the link we sent you, or ask for a new one."},
	{"too many password reset requests", "Trop de demandes de réinitialisation. Patientez avant de réessayer.", "Too many password reset requests. Wait before trying again."},
	{"invalid or expired reset token", "Ce lien de réinitialisation n'est plus valide. Demandez-en un nouveau.", "This reset link is no longer valid. Ask for a new one."},
	{"an account already exists for this email address", "Un compte existe déjà pour cette adresse e-mail. Connectez-vous ou réinitialisez votre mot de passe.", "An account already exists for this email address. Sign in or reset your password."},
	{"username is already taken", "Ce nom d'utilisateur est déjà pris. Choisissez-en un autre.", "This username is already taken. Choose another one."},

	// Billing and organisation deletion.
	{"billing: plan is not purchasable (choose pro or business)", "Ce plan ne s'achète pas en ligne. Choisissez Pro ou Business.", "This plan cannot be bought online. Choose Pro or Business."},
	{"billing: organization already has an active subscription", "Votre organisation a déjà un abonnement actif.", "Your organisation already has an active subscription."},
	{"billing: no payment provider configured for this currency", "Aucun moyen de paiement n'accepte cette devise. Contactez OpenDefender Risk.", "No payment method takes this currency. Contact OpenDefender Risk."},
	{"org deletion: confirmation name does not match the organization name", "Le nom saisi n'est pas celui de l'organisation. Recopiez-le exactement.", "The name entered is not the organisation's name. Copy it exactly."},
	{"org deletion: a deletion is already scheduled", "Une suppression est déjà programmée.", "A deletion is already scheduled."},
	{"org deletion: no active deletion request", "Aucune suppression n'est programmée.", "No deletion is scheduled."},
	{"org deletion: the purge has started and can no longer be cancelled", "La suppression des données a commencé et ne peut plus être annulée.", "The data erasure has started and can no longer be cancelled."},

	// Mitigation plans.
	{"tenant_id and sub_action_id are required", "Choisissez une sous-action, puis réessayez.", "Choose a sub-action and try again."},
	{"tenant_id, sub_action_id, and completed_by are required", "Choisissez une sous-action, puis réessayez.", "Choose a sub-action and try again."},
	{"tenant_id, sub_action_id, and reverted_by are required", "Choisissez une sous-action, puis réessayez.", "Choose a sub-action and try again."},
	{"tenant_id and plan_id are required", "Choisissez un plan de traitement, puis réessayez.", "Choose a treatment plan and try again."},
	{"tenant_id, plan_id, and reviewed_by are required", "Choisissez un plan de traitement, puis réessayez.", "Choose a treatment plan and try again."},
	{"subactions list cannot be empty", "La liste des sous-actions est vide. Ajoutez-en au moins une.", "The list of sub-actions is empty. Add at least one."},
	{"subaction is not completed, cannot revert", "Cette sous-action n'est pas terminée : il n'y a rien à annuler.", "This sub-action is not completed, so there is nothing to undo."},
	{"plan must be in REVIEW status, current: %s", "Le plan doit être en relecture pour être validé. Statut actuel : {1}.", "The plan must be in review to be validated. Current status: {1}."},
	{"dependency subaction not found", "La sous-action dont celle-ci dépend est introuvable.", "The sub-action this one depends on was not found."},
	{"dependency not completed: %s", "Terminez d'abord la sous-action « {1} ».", "Complete the sub-action \"{1}\" first."},

	// Periods.
	{"period and from/to are mutually exclusive: send one or the other", "Choisissez une période ou des dates, pas les deux.", "Choose a period or dates, not both."},
	{"unsupported period %q", "La période « {1} » n'existe pas. Choisissez-en une dans la liste.", "The period \"{1}\" does not exist. Choose one from the list."},
	{"period=custom is not a value: send from and to instead", "Pour une période personnalisée, indiquez la date de début et la date de fin.", "For a custom period, give the start date and the end date."},
	{"unsupported period %q: expected one of all, 7d, 30d, 90d, or explicit from/to", "La période « {1} » n'existe pas. Choisissez all, 7d, 30d, 90d, ou indiquez des dates.", "The period \"{1}\" does not exist. Choose all, 7d, 30d, 90d, or give dates."},
	{"from is required when to is supplied", "Indiquez aussi la date de début.", "Give the start date too."},
	{"to must be after from (the range is half-open: [from, to))", "La date de fin doit suivre la date de début.", "The end date must be after the start date."},
	{"range too long: %d days requested, maximum is %d", "La période couvre {1} jours. Le maximum est de {2}.", "The period covers {1} days. The maximum is {2}."},
	{"%q is not RFC 3339 or YYYY-MM-DD", "La date « {1} » n'est pas lisible. Utilisez le format AAAA-MM-JJ.", "The date \"{1}\" cannot be read. Use the format YYYY-MM-DD."},
	{"invalid date %q (expected YYYY-MM-DD)", "La date « {1} » n'est pas lisible. Utilisez le format AAAA-MM-JJ.", "The date \"{1}\" cannot be read. Use the format YYYY-MM-DD."},
	{"due_date must be a date (YYYY-MM-DD or RFC3339) or null", "L'échéance doit être une date au format AAAA-MM-JJ, ou rester vide.", "The due date must be a date in the format YYYY-MM-DD, or stay empty."},

	// References.
	{"invalid control id: %q", "Ce contrôle n'existe pas. Actualisez la page, puis réessayez.", "This control does not exist. Reload the page and try again."},
	{"asset_ids: %q is not a valid id", "L'actif « {1} » n'existe pas. Choisissez-en un dans la liste.", "The asset \"{1}\" does not exist. Choose one from the list."},
	{"unknown member role", "Ce rôle de membre n'existe pas. Choisissez-en un dans la liste.", "This member role does not exist. Choose one from the list."},
	{"dependency not found", "Dépendance introuvable. Actualisez la page, puis réessayez.", "Dependency not found. Reload the page and try again."},
	{"asset does not belong to the risk's tenant", "Cet actif n'appartient pas à votre organisation.", "This asset does not belong to your organisation."},
	{"risk not found (tenant isolation)", "Risque introuvable. Actualisez la page, puis réessayez.", "Risk not found. Reload the page and try again."},
	{"user not in tenant", "Cette personne n'est pas membre de l'organisation.", "This person is not a member of the organisation."},
	{"user role not found in tenant", "Cette personne n'a pas ce rôle dans l'organisation.", "This person does not hold this role in the organisation."},
	{"tenant not found with slug: %s", "Organisation introuvable : « {1} ».", "Organisation not found: \"{1}\"."},

	// Roles and permissions.
	{"invalid permission format: %s (expected resource:action:scope)", "Le droit « {1} » est mal écrit. Utilisez la forme ressource:action:portée.", "The permission \"{1}\" is badly written. Use the form resource:action:scope."},
	{"invalid resource: %s", "La ressource « {1} » n'existe pas.", "The resource \"{1}\" does not exist."},
	{"invalid action: %s", "L'action « {1} » n'existe pas.", "The action \"{1}\" does not exist."},
	{"invalid scope: %s", "La portée « {1} » n'existe pas.", "The scope \"{1}\" does not exist."},
	{"permission already exists: %s", "Ce droit existe déjà : {1}.", "This permission already exists: {1}."},
	{"permission not found: %s", "Droit introuvable : {1}.", "Permission not found: {1}."},
	{"role not found: %s", "Rôle introuvable : {1}.", "Role not found: {1}."},
	{"role '%s' not found", "Rôle introuvable : {1}.", "Role not found: {1}."},
	{"invalid role level: %d", "Le niveau de rôle {1} n'existe pas.", "The role level {1} does not exist."},
	{"tenant_id is required for non-predefined roles", "Un rôle personnalisé appartient à une organisation. Reconnectez-vous, puis réessayez.", "A custom role belongs to an organisation. Sign in again and retry."},
	{"invalid subscription tier", "Ce plan d'abonnement n'existe pas.", "This subscription plan does not exist."},

	// Custom fields.
	{"invalid field type: %s", "Le type de champ « {1} » n'existe pas.", "The field type \"{1}\" does not exist."},
	{"custom field with name '%s' already exists for scope '%s'", "Un champ « {1} » existe déjà. Choisissez un autre nom.", "A field named \"{1}\" already exists. Choose another name."},
	{"expected string value for field '%s'", "Le champ « {1} » attend du texte.", "The field \"{1}\" takes text."},
	{"field '%s' must be at least %d characters", "Le champ « {1} » demande au moins {2} caractères.", "The field \"{1}\" needs at least {2} characters."},
	{"field '%s' must be at most %d characters", "Le champ « {1} » accepte {2} caractères au plus.", "The field \"{1}\" takes {2} characters at most."},
	{"invalid number value for field '%s'", "Le champ « {1} » attend un nombre.", "The field \"{1}\" takes a number."},
	{"expected number value for field '%s'", "Le champ « {1} » attend un nombre.", "The field \"{1}\" takes a number."},
	{"field '%s' must be at least %v", "Le champ « {1} » doit valoir au moins {2}.", "The field \"{1}\" must be at least {2}."},
	{"field '%s' must be at most %v", "Le champ « {1} » doit valoir au plus {2}.", "The field \"{1}\" must be at most {2}."},
	{"invalid choice for field '%s': %s", "La valeur « {2} » n'est pas proposée pour le champ « {1} ».", "\"{2}\" is not a choice of the field \"{1}\"."},
	{"expected date string for field '%s'", "Le champ « {1} » attend une date.", "The field \"{1}\" takes a date."},
	{"expected boolean value for field '%s'", "Le champ « {1} » attend oui ou non.", "The field \"{1}\" takes yes or no."},

	// Marketplace and migration.
	{"connector must have at least one capability", "Un connecteur doit avoir au moins une capacité.", "A connector needs at least one capability."},
	{"rating must be between 0 and 5", "La note va de 0 à 5.", "The rating runs from 0 to 5."},
	{"rating must be between 1 and 5", "La note va de 1 à 5.", "The rating runs from 1 to 5."},
	{"connector not found", "Connecteur introuvable.", "Connector not found."},
	{"cannot install deprecated connector", "Ce connecteur n'est plus proposé et ne peut pas être installé.", "This connector is retired and cannot be installed."},
	{"connector already installed for this tenant", "Ce connecteur est déjà installé.", "This connector is already installed."},
	{"app not found", "Application introuvable.", "App not found."},
	{"cannot sync disabled app", "Cette application est désactivée. Activez-la avant de la synchroniser.", "This app is turned off. Turn it on before syncing it."},
	{"migration job not found", "Migration introuvable.", "Migration job not found."},
	{"migration job is not in pending state", "Cette migration a déjà démarré.", "This migration job has already started."},
	{"unsupported file type", "Ce type de fichier n'est pas accepté.", "This file type is not accepted."},
	{"invalid risk data format", "Les risques de ce fichier ne sont pas lisibles. Vérifiez le format.", "The risks in this file cannot be read. Check the format."},
	{"invalid asset data format", "Les actifs de ce fichier ne sont pas lisibles. Vérifiez le format.", "The assets in this file cannot be read. Check the format."},
	{"risk matrix thresholds are required", "Indiquez les seuils de la matrice des risques.", "Give the thresholds of the risk matrix."},
	{"risk matrix thresholds must be in ascending order", "Les seuils de la matrice doivent être croissants.", "The matrix thresholds must be in ascending order."},

	// Risk closure and treatment (#1880 and after).
	{"this draft was generated with fixed values per criticality: generate a new report, then approve it", "Ce brouillon utilise des montants fixes par criticité. Générez un nouveau rapport, puis approuvez-le.", "This draft uses fixed amounts per criticality. Generate a new report, then approve it."},
	{"cancel_reason must be 1000 characters or less", "Le motif d'annulation accepte 1000 caractères au plus. Raccourcissez-le.", "The cancellation reason takes 1000 characters at most. Shorten it."},
	{"cancel_reason contains characters that cannot be saved", "Le motif d'annulation contient des caractères non enregistrables. Saisissez-le à nouveau.", "The cancellation reason holds characters that cannot be saved. Type it again."},
	{"reason contains characters that cannot be saved", "Le motif contient des caractères non enregistrables. Saisissez-le à nouveau.", "The reason holds characters that cannot be saved. Type it again."},
	{"Every mitigation of this risk was cancelled: none was carried out.", "Tous les plans de traitement de ce risque ont été annulés : aucun n'a été réalisé.", "Every mitigation of this risk was cancelled: none was carried out."},
	{"this status cannot be verified here: use the lifecycle transition", "Ce statut se change par le cycle de vie du risque.", "Change this status through the risk lifecycle."},
	{"this status cannot be set by a bulk operation: use the lifecycle of each risk", "Ce statut ne se change pas en masse. Passez par le cycle de vie de chaque risque.", "This status cannot be set in bulk. Use the lifecycle of each risk."},
	{"decision must be approve, reject or withdraw", "Choisissez une décision : approuver, refuser ou retirer.", "Choose a decision: approve, reject or withdraw."},
	{"closure request not found", "Demande de clôture introuvable. Actualisez la page, puis réessayez.", "Closure request not found. Reload the page and try again."},
	{"unknown risk status", "Ce statut de risque n'existe pas. Choisissez-en un dans la liste.", "This risk status does not exist. Choose one from the list."},
}
