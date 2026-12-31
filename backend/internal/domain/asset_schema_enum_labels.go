// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"encoding/json"
	"sync"
)

// EnumLabel is the display text of one enum value, per locale.
//
// The stored value of an enum attribute is a stable, unaccented, machine key
// ("developpement", "repartiteur-de-charge"). It is what asset rows hold, what
// validation accepts and what the correlator matches on, so it never changes.
// The label is what a person reads.
type EnumLabel struct {
	FR string `json:"fr"`
	EN string `json:"en"`
}

// enumValueLabels maps every shipped enum value to its display labels. A value
// shared by several attributes ("autre", "interne") has one label everywhere.
var enumValueLabels = map[string]EnumLabel{
	// environment
	"production":     {"Production", "Production"},
	"pre-production": {"Pré-production", "Pre-production"},
	"recette":        {"Recette", "Staging"},
	"developpement":  {"Développement", "Development"},
	"test":           {"Test", "Test"},
	// network zone
	"dmz":            {"DMZ", "DMZ"},
	"interne":        {"Interne", "Internal"},
	"administration": {"Administration", "Administration"},
	"industriel":     {"Industriel", "Industrial"},
	"invite":         {"Invité", "Guest"},
	"perimetre":      {"Périmètre", "Perimeter"},
	// authentication
	"aucune":       {"Aucune", "None"},
	"mot-de-passe": {"Mot de passe", "Password"},
	"sso":          {"SSO", "SSO"},
	"mfa":          {"MFA", "MFA"},
	"certificat":   {"Certificat", "Certificate"},
	// data classification
	"public":       {"Public", "Public"},
	"confidentiel": {"Confidentiel", "Confidential"},
	"secret":       {"Secret", "Secret"},
	// database engines, cloud providers
	"postgresql":    {"PostgreSQL", "PostgreSQL"},
	"mysql":         {"MySQL", "MySQL"},
	"mariadb":       {"MariaDB", "MariaDB"},
	"oracle":        {"Oracle", "Oracle"},
	"sql-server":    {"SQL Server", "SQL Server"},
	"mongodb":       {"MongoDB", "MongoDB"},
	"redis":         {"Redis", "Redis"},
	"elasticsearch": {"Elasticsearch", "Elasticsearch"},
	"autre":         {"Autre", "Other"},
	"aws":           {"AWS", "AWS"},
	"azure":         {"Azure", "Azure"},
	"gcp":           {"GCP", "GCP"},
	"ovh":           {"OVH", "OVH"},
	"scaleway":      {"Scaleway", "Scaleway"},
	"oracle-cloud":  {"Oracle Cloud", "Oracle Cloud"},
	// backup frequency
	"quotidienne":  {"Quotidienne", "Daily"},
	"hebdomadaire": {"Hebdomadaire", "Weekly"},
	"mensuelle":    {"Mensuelle", "Monthly"},
	"continue":     {"Continue", "Continuous"},
	// network device type
	"pare-feu":              {"Pare-feu", "Firewall"},
	"routeur":               {"Routeur", "Router"},
	"commutateur":           {"Commutateur", "Switch"},
	"vpn":                   {"VPN", "VPN"},
	"repartiteur-de-charge": {"Répartiteur de charge", "Load balancer"},
	"point-acces-wifi":      {"Point d'accès Wi-Fi", "Wi-Fi access point"},
	"proxy":                 {"Proxy", "Proxy"},
	"lien-operateur":        {"Lien opérateur", "Operator link"},
	// data sensitivity, categories, subjects
	"personnelles":     {"Personnelles", "Personal"},
	"sensibles":        {"Sensibles", "Sensitive"},
	"financieres":      {"Financières", "Financial"},
	"sante":            {"Santé", "Health"},
	"identification":   {"Identification", "Identification"},
	"contact":          {"Contact", "Contact"},
	"biometriques":     {"Biométriques", "Biometric"},
	"localisation":     {"Localisation", "Location"},
	"connexion":        {"Connexion", "Connection"},
	"professionnelles": {"Professionnelles", "Professional"},
	"clients":          {"Clients", "Customers"},
	"prospects":        {"Prospects", "Prospects"},
	"salaries":         {"Salariés", "Employees"},
	"candidats":        {"Candidats", "Candidates"},
	"fournisseurs":     {"Fournisseurs", "Suppliers"},
	"mineurs":          {"Mineurs", "Minors"},
	// certifications
	"iso-27001": {"ISO 27001", "ISO 27001"},
	"soc-2":     {"SOC 2", "SOC 2"},
	"pci-dss":   {"PCI DSS", "PCI DSS"},
	"hds":       {"HDS", "HDS"},
	"iso-22301": {"ISO 22301", "ISO 22301"},
	// criticality
	"faible":   {"Faible", "Low"},
	"moyenne":  {"Moyenne", "Medium"},
	"haute":    {"Haute", "High"},
	"critique": {"Critique", "Critical"},
	// legal basis
	"consentement":           {"Consentement", "Consent"},
	"contrat":                {"Contrat", "Contract"},
	"obligation-legale":      {"Obligation légale", "Legal obligation"},
	"interet-vital":          {"Intérêt vital", "Vital interest"},
	"mission-interet-public": {"Mission d'intérêt public", "Public interest task"},
	"interet-legitime":       {"Intérêt légitime", "Legitimate interest"},
	// processing role
	"responsable-de-traitement": {"Responsable de traitement", "Controller"},
	"sous-traitant":             {"Sous-traitant", "Processor"},
	"responsable-conjoint":      {"Responsable conjoint", "Joint controller"},
}

// EnumLabelFor returns the display label of an enum value. An unknown value
// (a tenant-defined one) is shown as-is in both locales.
func EnumLabelFor(value string) EnumLabel {
	if l, ok := enumValueLabels[value]; ok {
		return l
	}
	return EnumLabel{FR: value, EN: value}
}

// groupEN and helpEN give the English of the groups and helps the shipped
// schemas carry (#1989), keyed by their French. They are looked up when the
// attribute is served, for the reason EnumLabels are: schemas already stored
// gain them with no migration. A group or help the organisation wrote itself is
// not in the table and is served as written.
var groupEN = map[string]string{
	"Identité":     "Identity",
	"Exploitation": "Operations",
	"Exposition":   "Exposure",
	"Rattachement": "Ownership",
	"Sécurité":     "Security",
	"Conformité":   "Compliance",
	"Contrat":      "Contract",
}

var helpEN = map[string]string{
	"Un actif de production pèse plus lourd dans le score de risque.":                                                   "A production asset weighs more in the risk score.",
	"Sert au regroupement par zone dans la vue topologie.":                                                              "Used to group assets by zone in the topology view.",
	"Accessible depuis un réseau non maîtrisé. Utilisé par la règle vulnérabilité → risque.":                            "Reachable from a network you do not control. Used by the vulnerability → risk rule.",
	"cpe:2.3:a:apache:log4j:2.14.1 — sert à corréler les CVE à cet actif.":                                              "Example: cpe:2.3:a:apache:log4j:2.14.1. Used to match CVEs to this asset.",
	"Exemple : cpe:2.3:a:apache:log4j:2.14.1. Sert à corréler les CVE à cet actif.":                                     "Example: cpe:2.3:a:apache:log4j:2.14.1. Used to match CVEs to this asset.",
	"Le nom d'hôte de cette URL sert aussi d'empreinte de corrélation.":                                                 "The hostname in this URL is also used to recognise the asset.",
	"ARN, resource id Azure ou self-link GCP. C'est l'empreinte la plus fiable pour corréler les vulnérabilités cloud.": "ARN, Azure resource ID or GCP self-link. The most reliable way to match cloud vulnerabilities.",
	"EC2, S3, AKS, Cloud SQL…": "EC2, S3, AKS, Cloud SQL…",
	"Article 28 RGPD.":         "GDPR Article 28.",
}

// shippedLabels gives, for each key of the shipped schemas, the French label of
// each English one.
var shippedLabels = sync.OnceValue(func() map[string]map[string]string {
	out := map[string]map[string]string{}
	for _, cat := range AssetCategories {
		for _, d := range DefaultAttributes(cat) {
			if out[d.Key] == nil {
				out[d.Key] = map[string]string{}
			}
			out[d.Key][d.LabelEN] = d.Label
		}
	}
	return out
})

// servedLabelEN is the English label to serve. Renaming a shipped attribute
// changes its label and leaves our English one behind: serving that one would
// hide the organisation's own name from English readers. An attribute the
// organisation created has another key and keeps both of its labels.
func servedLabelEN(d AttributeDef) string {
	if french, shipped := shippedLabels()[d.Key][d.LabelEN]; shipped && french != d.Label {
		return ""
	}
	return d.LabelEN
}

// MarshalJSON serialises an attribute with an `enum_labels` map (value -> {fr,en})
// for enum and multi-enum attributes, so every client renders the same accented
// text without carrying its own copy of the table. The stored `enum` values are
// untouched. Labels are derived at serialisation time, which is why schemas
// already stored (shipped or customised) gain them with no data migration.
func (d AttributeDef) MarshalJSON() ([]byte, error) {
	type plain AttributeDef
	d.LabelEN = servedLabelEN(d)
	out := struct {
		plain
		EnumLabels map[string]EnumLabel `json:"enum_labels,omitempty"`
		GroupEN    string               `json:"group_en,omitempty"`
		HelpEN     string               `json:"help_en,omitempty"`
	}{plain: plain(d), GroupEN: groupEN[d.Group], HelpEN: helpEN[d.Help]}
	if len(d.Enum) > 0 {
		out.EnumLabels = make(map[string]EnumLabel, len(d.Enum))
		for _, v := range d.Enum {
			out.EnumLabels[v] = EnumLabelFor(v)
		}
	}
	return json.Marshal(out)
}
