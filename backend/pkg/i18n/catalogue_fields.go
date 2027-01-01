// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

// fieldRuleEntries word pkg/validation's HumanizeErrors, one sentence per rule.
var fieldRuleEntries = []entry{
	{"%s is required.", "{1:t} : ce champ est obligatoire.", "{1} is required."},
	{"%s must be a valid email address.", "{1:t} : saisissez une adresse e-mail valide.", "{1}: enter a valid email address."},
	{"%s must be a valid identifier.", "{1:t} : cet identifiant n'est pas valide.", "{1}: this identifier is not valid."},
	{"%s is too small (minimum %s).", "{1:t} : la valeur minimale est {2}.", "{1}: the minimum is {2}."},
	{"%s is too large (maximum %s).", "{1:t} : la valeur maximale est {2}.", "{1}: the maximum is {2}."},
	{"%s must be one of: %s.", "{1:t} : choisissez une valeur parmi {2}.", "{1}: choose one of {2}."},
	{"%s must be at least %s.", "{1:t} : la valeur minimale est {2}.", "{1}: the minimum is {2}."},
	{"%s must be at most %s.", "{1:t} : la valeur maximale est {2}.", "{1}: the maximum is {2}."},
	{"%s is invalid.", "{1:t} : cette valeur n'est pas valide.", "{1}: this value is not valid."},
	{"Some fields are invalid.", "Certains champs ne sont pas valides. Corrigez-les, puis réessayez.", "Some fields are not valid. Correct them and try again."},
}

// fieldEntries name the fields those sentences open with, as HumanizeErrors
// labels them. Kept out of termEntries: a notice must not reword a typed title.
var fieldEntries = []entry{
	{"Title", "Titre", ""},
	{"Name", "Nom", ""},
	{"Description", "Description", ""},
	{"Probability", "Probabilité", ""},
	{"Impact", "Impact", ""},
	{"Status", "Statut", ""},
	{"Tags", "Étiquettes", ""},
	{"Owner", "Responsable", ""},
	{"Owner id", "Responsable", "Owner"},
	{"Note", "Note", ""},
	{"Source", "Source", ""},
	{"Sle xaf", "Perte par incident (SLE)", "Loss per incident (SLE)"},
	{"Aro", "Occurrences par an (ARO)", "Occurrences per year (ARO)"},
	{"Downtime hours", "Heures d'interruption", ""},
	{"Hourly downtime cost xaf", "Coût horaire de l'interruption", "Hourly downtime cost"},
	{"Data loss cost xaf", "Coût de la perte de données", "Data loss cost"},
	{"Fines xaf", "Amendes", "Fines"},
	{"Other direct cost xaf", "Autres coûts directs", "Other direct costs"},
	{"Remediation cost xaf", "Coût de remédiation", "Remediation cost"},
	{"Mitigation effectiveness", "Efficacité du traitement", "Treatment effectiveness"},
	{"Category id", "Catégorie", "Category"},
	{"Comment", "Commentaire", ""},
	{"Acceptance expires at", "Date d'expiration de l'acceptation", "Acceptance expiry date"},
	{"Review interval days", "Intervalle de revue, en jours", "Review interval, in days"},
}
