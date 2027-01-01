// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

import "strings"

// fieldRules are the sentences of pkg/validation's HumanizeErrors, after the
// field name. In the wording, {p} is the rule's limit.
var fieldRules = []entry{
	{" is required.", " : ce champ est obligatoire.", " is required."},
	{" must be a valid email address.", " : saisissez une adresse e-mail valide.", ": enter a valid email address."},
	{" must be a valid identifier.", " : cet identifiant n'est pas valide.", ": this identifier is not valid."},
	{" is too small (minimum %s).", " : la valeur minimale est {p}.", ": the minimum is {p}."},
	{" is too large (maximum %s).", " : la valeur maximale est {p}.", ": the maximum is {p}."},
	{" must be one of: %s.", " : choisissez une valeur parmi {p}.", ": choose one of {p}."},
	{" must be at least %s.", " : la valeur minimale est {p}.", ": the minimum is {p}."},
	{" must be at most %s.", " : la valeur maximale est {p}.", ": the maximum is {p}."},
	{" is invalid.", " : cette valeur n'est pas valide.", ": this value is not valid."},
}

// fieldRuleEntries pairs each known field with each rule. A pattern open on the
// field name would half translate any sentence that ends the same way, and hide
// it from the coverage test.
func fieldRuleEntries() []entry {
	out := []entry{{"Some fields are invalid.", "Certains champs ne sont pas valides. Corrigez-les, puis réessayez.", "Some fields are not valid. Correct them and try again."}}
	add := func(src, fr, en, limit string) {
		for _, r := range fieldRules {
			out = append(out, entry{src + r.src, fr + strings.ReplaceAll(r.fr, "{p}", limit), en + strings.ReplaceAll(r.en, "{p}", limit)})
		}
	}
	for _, f := range fieldEntries {
		en := f.en
		if en == "" {
			en = f.src
		}
		add(f.src, f.fr, en, "{1}")
		add(f.src+"[%d]", f.fr, en, "{2}") // one item of a list, as in tags[0]
	}
	return out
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
	{"Asset ids", "Actifs", "Assets"},
	{"Frameworks", "Référentiels", ""},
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
