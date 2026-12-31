// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

const (
	retryFR = " Réessayez."
	retryEN = " Try again."

	reloadFR = " Actualisez la page, puis réessayez."
	reloadEN = " Reload the page and try again."

	signInFR = " Reconnectez-vous."
	signInEN = " Sign in again."

	adminFR = " Demandez à un administrateur."
	adminEN = " Ask an administrator."

	offFR = " n'est pas disponible sur ce serveur. Demandez à l'administrateur de l'activer."
	offEN = " is not available on this server. Ask the administrator to set it up."
)

// failed words an operation that did not go through.
func failed(src, fr, en string) entry { return entry{src, fr + retryFR, en + retryEN} }

// stale words a reference the server cannot use: the screen is out of date.
func stale(src, fr, en string) entry { return entry{src, fr + reloadFR, en + reloadEN} }

// session words a request whose sign-in cannot be used.
func session(src string) entry {
	return entry{src, "Votre session n'est plus valide." + signInFR, "Your session is no longer valid." + signInEN}
}

// denied words a refusal for lack of rights.
func denied(src, fr, en string) entry { return entry{src, fr + adminFR, en + adminEN} }

// off words a feature this deployment does not run.
func off(src, fr, en string) entry { return entry{src, fr + offFR, en + offEN} }

var apiEntries = []entry{
	// Sign-in, account, sessions.
	session("unauthorized"),
	session("Unauthorized"),
	session("unauthenticated"),
	session("not authenticated"),
	session("User not authenticated"),
	session("user context not found"),
	session("authentication required"),
	session("an authenticated session is required"),
	session("Token has expired"),
	session("Token has been revoked"),
	session("Invalid token"),
	session("Missing tenant_id in token"),
	session("No permissions in token"),
	session("No role in token"),
	session("Missing authorization header"),
	session("Invalid authorization header format"),
	session("Incomplete token"),
	session("Token not authenticated"),
	{"Session revoked. Please sign in again.", "Votre session a été fermée." + signInFR, "Your session was closed." + signInEN},
	{"No tenant context", "Aucune organisation n'est sélectionnée." + signInFR, "No organisation is selected." + signInEN},
	{"no tenant in context", "Aucune organisation n'est sélectionnée." + signInFR, "No organisation is selected." + signInEN},
	{"no tenant in session", "Aucune organisation n'est sélectionnée." + signInFR, "No organisation is selected." + signInEN},
	{"invalid tenant", "Aucune organisation n'est sélectionnée." + signInFR, "No organisation is selected." + signInEN},
	{"No active organization in session", "Aucune organisation n'est sélectionnée." + signInFR, "No organisation is selected." + signInEN},
	{"a session scoped to an organization is required", "Aucune organisation n'est sélectionnée." + signInFR, "No organisation is selected." + signInEN},
	{"an authenticated session scoped to an organization is required", "Aucune organisation n'est sélectionnée." + signInFR, "No organisation is selected." + signInEN},
	{"Email and password are required", "Saisissez votre e-mail et votre mot de passe.", "Enter your email and password."},
	{"email is required", "Saisissez une adresse e-mail.", "Enter an email address."},
	{"email required", "Saisissez une adresse e-mail.", "Enter an email address."},
	{"password is required", "Saisissez un mot de passe.", "Enter a password."},
	{"invalid credentials", "E-mail ou mot de passe incorrect. Vérifiez-les, puis réessayez.", "Wrong email or password. Check them and try again."},
	{"account is disabled", "Ce compte est désactivé." + adminFR, "This account is disabled." + adminEN},
	{"user has no organization", "Ce compte n'est rattaché à aucune organisation." + adminFR, "This account belongs to no organisation." + adminEN},
	{"your access to this organization has been revoked", "Votre accès à cette organisation a été retiré." + adminFR, "Your access to this organisation was removed." + adminEN},
	{"Too many failed sign-ins for this address", "Trop de connexions échouées pour cette adresse. Patientez avant de réessayer.", "Too many failed sign-ins for this address. Wait before you try again."},
	failed("Authentication failed", "La connexion n'a pas abouti.", "Sign-in did not work."),
	failed("Could not establish session", "La session n'a pas pu être ouverte.", "Your session could not be opened."),
	failed("could not establish session", "La session n'a pas pu être ouverte.", "Your session could not be opened."),
	failed("failed to issue session", "La session n'a pas pu être ouverte.", "Your session could not be opened."),
	{"Too many sign-ups for this address", "Trop d'inscriptions pour cette adresse. Patientez avant de réessayer.", "Too many sign-ups for this address. Wait before you try again."},
	{"An account already exists for this email address", "Un compte existe déjà pour cette adresse e-mail. Connectez-vous ou réinitialisez votre mot de passe.", "An account already exists for this email address. Sign in or reset your password."},
	{"This username is already taken", "Ce nom d'utilisateur est déjà pris. Choisissez-en un autre.", "This username is already taken. Choose another one."},
	failed("Registration failed", "Le compte n'a pas pu être créé.", "The account could not be created."),
	{"Registration successful. Please check your email for confirmation.", "Compte créé. Consultez votre messagerie pour le confirmer.", "Account created. Check your email to confirm it."},
	failed("Token refresh failed", "La session n'a pas pu être renouvelée.", "Your session could not be renewed."),
	{"Logged out", "Vous êtes déconnecté.", "You are signed out."},
	{"Logged out successfully", "Vous êtes déconnecté.", "You are signed out."},
	failed("Logout failed", "La déconnexion n'a pas abouti.", "Sign-out did not work."),
	{"user not found", "Utilisateur introuvable." + reloadFR, "User not found." + reloadEN},
	failed("failed to load user", "Le compte n'a pas pu être chargé.", "The account could not be loaded."),
	{"finish the administrator setup first", "Terminez d'abord la configuration du compte administrateur.", "Finish setting up the administrator account first."},
	{"full name is required", "Saisissez votre nom complet.", "Enter your full name."},
	{"company name is required", "Saisissez le nom de votre entreprise.", "Enter your company name."},
	{"invalid email address", "Cette adresse e-mail n'est pas valide. Vérifiez-la.", "This email address is not valid. Check it."},
	{"the new address is the current one", "Cette adresse est déjà celle du compte. Saisissez-en une autre.", "This is already the account's address. Enter another one."},
	{"invalid or expired email change token", "Ce lien n'est plus valide. Demandez-en un nouveau.", "This link is no longer valid. Request a new one."},
	{"too many email change requests", "Trop de demandes de changement d'adresse. Réessayez dans une heure.", "Too many email change requests. Try again in an hour."},
	off("email change is not available", "Le changement d'adresse", "Changing the address"),
	{"personal access tokens cannot change the email address", "Un jeton d'accès personnel ne peut pas changer l'adresse e-mail. Connectez-vous à l'application.", "A personal access token cannot change the email address. Sign in to the application."},
	{"personal access tokens cannot change the password", "Un jeton d'accès personnel ne peut pas changer le mot de passe. Connectez-vous à l'application.", "A personal access token cannot change the password. Sign in to the application."},
	{"personal access tokens cannot manage two-factor authentication", "Un jeton d'accès personnel ne peut pas gérer la double authentification. Connectez-vous à l'application.", "A personal access token cannot manage two-factor authentication. Sign in to the application."},
	{"personal access tokens cannot create other tokens", "Un jeton d'accès personnel ne peut pas en créer d'autres. Connectez-vous à l'application.", "A personal access token cannot create other tokens. Sign in to the application."},
	{"personal access tokens cannot manage sessions", "Un jeton d'accès personnel ne peut pas gérer les sessions. Connectez-vous à l'application.", "A personal access token cannot manage sessions. Sign in to the application."},
	{"personal access tokens cannot switch organizations", "Un jeton d'accès personnel ne peut pas changer d'organisation. Connectez-vous à l'application.", "A personal access token cannot switch organisations. Sign in to the application."},

	// Two-factor authentication and tokens.
	{"invalid TOTP code", "Code incorrect. Saisissez le code affiché par votre application d'authentification.", "Wrong code. Enter the code your authenticator app shows."},
	{"invalid MFA code", "Code incorrect. Saisissez le code affiché par votre application d'authentification.", "Wrong code. Enter the code your authenticator app shows."},
	{"code required", "Saisissez le code.", "Enter the code."},
	{"MFA activated successfully", "Double authentification activée.", "Two-factor authentication is on."},
	{"MFA disabled successfully", "Double authentification désactivée.", "Two-factor authentication is off."},
	{"MFA verified successfully", "Code accepté.", "Code accepted."},
	{"Backup code verified successfully", "Code de secours accepté.", "Backup code accepted."},
	session("invalid MFA session"),
	session("Invalid token type for MFA challenge"),
	session("Invalid token type for MFA enrollment"),
	{"no pending sign-in step", "Aucune étape de connexion n'est en attente." + signInFR, "No sign-in step is waiting." + signInEN},
	{"Too many MFA requests. Please try again later.", "Trop de tentatives. Patientez, puis réessayez.", "Too many attempts. Wait, then try again."},
	{"Too many OAuth requests. Please try again later.", "Trop de tentatives. Patientez, puis réessayez.", "Too many attempts. Wait, then try again."},
	{"MFA verification required", "Saisissez votre code de double authentification.", "Enter your two-factor code."},
	failed("Could not verify multi-factor authentication status. Please retry.", "La double authentification n'a pas pu être vérifiée.", "Two-factor authentication could not be checked."),
	{"Multi-factor authentication is required for this account. Enroll an authenticator to continue.", "La double authentification est obligatoire pour ce compte. Configurez une application d'authentification pour continuer.", "This account requires two-factor authentication. Set up an authenticator app to continue."},
	{"at least one scope is required", "Choisissez au moins une autorisation pour le jeton.", "Choose at least one permission for the token."},
	failed("failed to create token", "Le jeton n'a pas pu être créé.", "The token could not be created."),
	failed("failed to list tokens", "Les jetons n'ont pas pu être chargés.", "The tokens could not be loaded."),
	failed("failed to revoke token", "Le jeton n'a pas pu être révoqué.", "The token could not be revoked."),
	stale("invalid token id", "Ce jeton n'existe pas.", "This token does not exist."),
	stale("token not found", "Jeton introuvable.", "Token not found."),
	failed("failed to list sessions", "Les sessions n'ont pas pu être chargées.", "The sessions could not be loaded."),
	failed("failed to revoke session", "La session n'a pas pu être fermée.", "The session could not be closed."),
	failed("failed to revoke sessions", "Les sessions n'ont pas pu être fermées.", "The sessions could not be closed."),
	stale("invalid session id", "Cette session n'existe pas.", "This session does not exist."),
	stale("session not found", "Session introuvable.", "Session not found."),
	failed("failed to list organizations", "Les organisations n'ont pas pu être chargées.", "The organisations could not be loaded."),
	failed("failed to switch organization", "Le changement d'organisation n'a pas abouti.", "The organisation could not be changed."),
	stale("invalid organization id", "Cette organisation n'existe pas.", "This organisation does not exist."),
	stale("Invalid organization ID", "Cette organisation n'existe pas.", "This organisation does not exist."),
	{"token owner is not an active member of the token's organization", "Le propriétaire de ce jeton n'est plus membre actif de l'organisation. Créez un nouveau jeton.", "The owner of this token is no longer an active member of the organisation. Create a new token."},
	{"Token scopes do not grant this action", "Ce jeton n'autorise pas cette action. Créez un jeton avec l'autorisation nécessaire.", "This token does not allow this action. Create a token with the permission it needs."},
	{"Token lacks required scope", "Ce jeton n'autorise pas cette action. Créez un jeton avec l'autorisation nécessaire.", "This token does not allow this action. Create a token with the permission it needs."},
	{"Token scopes not available", "Les autorisations de ce jeton sont illisibles. Créez un nouveau jeton.", "The permissions of this token cannot be read. Create a new token."},
	off("PAT resolver not configured", "L'accès par jeton", "Access by token"),
	{"Missing API credentials", "Les identifiants d'API sont absents. Ajoutez-les à la requête.", "The API credentials are missing. Add them to the request."},
	{"Request timestamp expired", "La requête est trop ancienne. Vérifiez l'horloge, puis renvoyez-la.", "The request is too old. Check the clock and send it again."},
	{"Invalid request signature", "La signature de la requête n'est pas valide. Vérifiez la clé.", "The request signature is not valid. Check the key."},
	{"IP not whitelisted", "Cette adresse IP n'est pas autorisée." + adminFR, "This IP address is not allowed." + adminEN},

	// Invitations, members, ownership.
	{"this invitation was issued to another address", "Cette invitation a été envoyée à une autre adresse. Connectez-vous avec cette adresse.", "This invitation was sent to another address. Sign in with that address."},
	{"an account already exists for this address: sign in to accept this invitation", "Un compte existe déjà pour cette adresse : connectez-vous pour accepter l'invitation.", "An account already exists for this address: sign in to accept the invitation."},
	{"this invitation was issued to %s. Sign in as that address to accept it", "Cette invitation a été envoyée à {1}. Connectez-vous avec cette adresse pour l'accepter.", "This invitation was sent to {1}. Sign in with that address to accept it."},
	{"this provider identity already signs in to another account", "Cette identité ouvre déjà un autre compte. Utilisez ce compte ou une autre identité.", "This identity already signs in to another account. Use that account or another identity."},
	{"provider identity is incomplete", "Le fournisseur d'identité n'a pas transmis toutes les informations." + retryFR, "The identity provider did not send all the information." + retryEN},
	{"an invitation requires a role: choose a business role or administrator", "Choisissez un rôle pour l'invitation : un rôle métier ou administrateur.", "Choose a role for the invitation: a business role or administrator."},
	{"this person is already a member here, currently deactivated: reactivate them instead", "Cette personne est déjà membre, mais désactivée : réactivez-la.", "This person is already a member, currently deactivated: reactivate them."},
	{"this person is already a member of this organization", "Cette personne est déjà membre de l'organisation.", "This person is already a member of this organisation."},
	{"this invitation was already revoked", "Cette invitation est déjà annulée. Actualisez la liste.", "This invitation is already cancelled. Reload the list."},
	{"choose a password of at least 12 characters", "Choisissez un mot de passe d'au moins 12 caractères.", "Choose a password of at least 12 characters."},
	{"your full name is required", "Saisissez votre nom complet.", "Enter your full name."},
	{"access to this organization was revoked: ask an administrator to invite you again", "Votre accès à cette organisation a été retiré : demandez à un administrateur de vous réinviter.", "Your access to this organisation was removed: ask an administrator to invite you again."},
	{"this invitation has already been used", "Cette invitation a déjà été utilisée. Connectez-vous avec votre compte.", "This invitation has already been used. Sign in with your account."},
	{"this invitation was revoked", "Cette invitation a été annulée. Demandez-en une nouvelle.", "This invitation was cancelled. Ask for a new one."},
	{"this invitation has expired: ask for a new one", "Cette invitation a expiré : demandez-en une nouvelle.", "This invitation has expired: ask for a new one."},
	{"this invitation has been sent too many times: revoke it and invite again", "Cette invitation a été envoyée trop de fois : annulez-la, puis invitez à nouveau.", "This invitation was sent too many times: cancel it and invite again."},
	{"please wait before sending this invitation again", "Patientez avant de renvoyer cette invitation.", "Wait before you send this invitation again."},
	{"No email transport is configured on this server. Copy the link below and send it yourself.", "L'envoi d'e-mails n'est pas configuré sur ce serveur. Copiez le lien ci-dessous et envoyez-le vous-même.", "Email is not set up on this server. Copy the link below and send it yourself."},
	{"The invitation was created but the email could not be sent. Copy the link below and send it yourself.", "L'invitation est créée, mais l'e-mail n'est pas parti. Copiez le lien ci-dessous et envoyez-le vous-même.", "The invitation was created but the email was not sent. Copy the link below and send it yourself."},
	{"this member already has that role", "Ce membre a déjà ce rôle. Choisissez-en un autre.", "This member already has that role. Choose another one."},
	{"this is the last active administrator: promote another member first", "C'est le dernier administrateur actif : nommez d'abord un autre membre administrateur.", "This is the last active administrator: make another member an administrator first."},
	{"status must be one of: active, deactivated, revoked", "Choisissez un statut : actif, désactivé ou retiré.", "Choose a status: active, deactivated or revoked."},
	{"a membership cannot be moved back to invited", "Un membre ne peut pas revenir à l'état invité. Choisissez un autre statut.", "A member cannot go back to invited. Choose another status."},
	{"this member is already %s", "Ce membre est déjà {1:t}." + reloadFR, "This member is already {1}." + reloadEN},
	{"cannot move a %s membership to %s", "Un membre {1:t} ne peut pas passer à l'état {2:t}. Choisissez un autre statut.", "A {1} member cannot become {2}. Choose another status."},
	stale("membership not found", "Membre introuvable.", "Member not found."),
	{"entity_type must be one of: organization_member, invitation", "Type d'élément non pris en charge." + reloadFR, "This type of item is not supported." + reloadEN},
	{"OAUTH2_ALLOWED_DOMAINS is set: OAUTH2_DEFAULT_ORGANIZATION must name the organisation these accounts join, by its slug", "La connexion par domaine n'est pas configurée : l'organisation d'accueil manque." + adminFR, "Sign-in by domain is not set up: the organisation to join is missing." + adminEN},
	{"a valid email address is required", "Saisissez une adresse e-mail valide.", "Enter a valid email address."},
	{"role must be one of: admin, user", "Choisissez un rôle : administrateur ou utilisateur.", "Choose a role: administrator or user."},
	{"new_owner_id is required", "Choisissez le nouveau responsable.", "Choose the new owner."},
	{"new_owner_id must be a user id", "Choisissez le nouveau responsable dans la liste.", "Choose the new owner from the list."},
	{"this user already owns it", "Cette personne en est déjà responsable. Choisissez-en une autre.", "This person already owns it. Choose someone else."},
	{"ownership of %q cannot be transferred", "La responsabilité de cet élément ne peut pas être transférée.", "The ownership of this item cannot be transferred."},
	{"user %s is not a member of this organization", "Cette personne n'est pas membre de l'organisation. Choisissez-en une autre.", "This person is not a member of the organisation. Choose someone else."},
	{"user %s is deactivated and cannot be assigned work", "Cette personne est désactivée et ne peut pas recevoir de travail. Choisissez-en une autre.", "This person is deactivated and cannot be given work. Choose someone else."},

	// Rights.
	denied("access denied", "Vous n'avez pas accès à cet élément.", "You do not have access to this."),
	denied("forbidden", "Vous n'avez pas accès à cet élément.", "You do not have access to this."),
	denied("insufficient permissions", "Vous n'avez pas le droit de faire cette action.", "You are not allowed to do this."),
	denied("Insufficient permissions", "Vous n'avez pas le droit de faire cette action.", "You are not allowed to do this."),
	denied("Role not authorized for this operation", "Votre rôle ne permet pas cette action.", "Your role does not allow this action."),
	denied("Missing required permission: %s", "Il vous manque un droit pour cette action.", "You lack a permission for this action."),
	denied("Only admins can view audit logs", "Seuls les administrateurs peuvent consulter le journal d'audit.", "Only administrators can view the audit log."),
	denied("only admins can create roles", "Seuls les administrateurs peuvent créer des rôles.", "Only administrators can create roles."),
	denied("only admins can update roles", "Seuls les administrateurs peuvent modifier des rôles.", "Only administrators can edit roles."),
	denied("only admins can delete roles", "Seuls les administrateurs peuvent supprimer des rôles.", "Only administrators can delete roles."),
	denied("only admins can assign permissions", "Seuls les administrateurs peuvent attribuer des droits.", "Only administrators can grant permissions."),
	denied("only admins can remove permissions", "Seuls les administrateurs peuvent retirer des droits.", "Only administrators can remove permissions."),
	denied("unauthorized access to tenant", "Vous n'avez pas accès à cette organisation.", "You do not have access to this organisation."),
	denied("only tenant owner or admin can update tenant", "Seuls le propriétaire et les administrateurs peuvent modifier l'organisation.", "Only the owner and administrators can edit the organisation."),
	denied("only tenant owner can delete tenant", "Seul le propriétaire peut supprimer l'organisation.", "Only the owner can delete the organisation."),
	denied("only admins can view tenant users", "Seuls les administrateurs peuvent voir les utilisateurs.", "Only administrators can see the users."),
	denied("only admins can add users to tenant", "Seuls les administrateurs peuvent ajouter des utilisateurs.", "Only administrators can add users."),
	denied("only admins can change user roles", "Seuls les administrateurs peuvent changer les rôles.", "Only administrators can change roles."),
	denied("only admins can remove users from tenant", "Seuls les administrateurs peuvent retirer des utilisateurs.", "Only administrators can remove users."),
	{"cannot remove admin users", "Un administrateur ne peut pas être retiré. Changez d'abord son rôle.", "An administrator cannot be removed. Change their role first."},

	// Framework errors and shared failures.
	{"An internal error occurred. Please contact support with the reference below if the problem persists.", "Une erreur est survenue sur le serveur. Réessayez. Si elle persiste, transmettez la référence ci-dessous à l'assistance.", "Something failed on the server. Try again. If it happens again, give support the reference below."},
	failed("internal server error", "Le serveur n'a pas pu traiter la demande.", "The server could not handle the request."),
	failed("request failed", "La demande n'a pas abouti.", "The request did not go through."),
	{"unavailable", "Le service est momentanément indisponible." + retryFR, "The service is unavailable for now." + retryEN},
	{"Rate limit exceeded", "Trop de demandes. Patientez, puis réessayez.", "Too many requests. Wait, then try again."},
	{"Request Entity Too Large", "L'envoi est trop volumineux. Réduisez sa taille, puis réessayez.", "What you sent is too large. Make it smaller and try again."},
	{"Method Not Allowed", "Cette action n'est pas possible ici." + reloadFR, "This action is not possible here." + reloadEN},
	{"Unsupported Media Type", "Ce format n'est pas accepté.", "This format is not accepted."},
	{"Cannot %s %s", "Cette page ou cette action n'existe pas." + reloadFR, "This page or action does not exist." + reloadEN},
	{"compressed request bodies are not accepted", "Les envois compressés ne sont pas acceptés. Envoyez le contenu sans compression.", "Compressed uploads are not accepted. Send the content without compression."},
	{"validation_failed_message", "Certains champs ne sont pas valides. Corrigez-les, puis réessayez.", "Some fields are not valid. Correct them and try again."},
	{"evidence_required_message", "Ajoutez une preuve à ce contrôle avant de le déclarer en place.", "Add evidence to this control before you mark it as implemented."},
	{"invalid_period_message", "La période choisie n'est pas valide. Vérifiez les dates.", "The period is not valid. Check the dates."},
	{"Some fields are invalid.", "Certains champs ne sont pas valides. Corrigez-les, puis réessayez.", "Some fields are not valid. Correct them and try again."},
	failed("Validation failed", "La vérification a échoué.", "The check failed."),
}
