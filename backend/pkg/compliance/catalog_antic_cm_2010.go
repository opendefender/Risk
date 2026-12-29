// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

// ANTIC (Cameroun) — Cybersécurité et cybercriminalité.
//
// Contrôles dérivés de la Loi n°2010/012 du 21 décembre 2010 relative à la cybersécurité
// et la cybercriminalité au Cameroun, dont la régulation des activités de sécurité
// électronique est confiée à l'Agence Nationale des Technologies de l'Information et de la
// Communication (ANTIC), qui est également l'Autorité de Certification Racine.
//
// Ce catalogue retient les obligations à la charge des opérateurs de réseaux, exploitants
// de systèmes d'information, fournisseurs d'accès/de contenus et autorités de
// certification. Les descriptions sont des reformulations synthétiques rédigées pour ce
// produit ; la SourceReference cite l'article précis. Les codes d'article ont été relevés
// dans le texte fourni ; la formulation des descriptions n'est pas confirmée.
//
// Review status: see Catalog.Review in the register call below. This header makes no review claim.

func init() {
	register(Catalog{
		Key:         "antic-cm",
		Name:        "ANTIC (Cameroun) — Cybersécurité",
		Version:     "2010",
		Description: "Obligations de cybersécurité et de protection des réseaux, systèmes d'information et données personnelles au titre de la Loi n°2010/012 du 21 décembre 2010 (Cameroun).",
		Available:   true,
		Review:      Review{Status: ReviewUnreviewed},
		Controls:    anticCMControls,
	})
}

const anticCM = "Loi n°2010/012 (Cameroun), art. "

var anticCMControls = []CatalogControl{
	// --- Audit de sécurité ---
	{"ANTIC-AUDIT-1", "Audit de sécurité obligatoire", "Soumettre les réseaux de communications électroniques et les systèmes d'information des opérateurs, autorités de certification et fournisseurs de services à un audit de sécurité obligatoire.", anticCM + "13"},
	{"ANTIC-AUDIT-2", "Audit de sécurité périodique", "Faire réaliser par l'Agence un audit de sécurité et une mesure d'impact de gravité chaque année ou lorsque les circonstances l'exigent.", anticCM + "32"},

	// --- Protection des réseaux de communications électroniques ---
	{"ANTIC-RES-1", "Information des usagers sur les risques du réseau", "En tant qu'opérateur de réseaux ou fournisseur de services de communications électroniques, prendre les mesures techniques et administratives de sécurité et informer les usagers des dangers, des risques de violation de sécurité et des moyens de sécuriser leurs communications.", anticCM + "24"},
	{"ANTIC-RES-2", "Conservation des données de connexion et de trafic (10 ans)", "En tant qu'opérateur de réseaux ou fournisseur de services de communications électroniques, conserver les données de connexion et de trafic pendant une période de dix ans.", anticCM + "25"},
	{"ANTIC-RES-3", "Surveillance du trafic réseau", "En tant qu'opérateur de réseaux ou fournisseur de services de communications électroniques, installer des mécanismes de surveillance du trafic des données de ses réseaux ; ces données peuvent être accessibles lors des investigations judiciaires et leur utilisation ne doit pas porter atteinte aux libertés individuelles des usagers.", anticCM + "25"},

	// --- Protection des systèmes d'information ---
	{"ANTIC-SI-1", "Mesures techniques de sécurité des systèmes d'information", "En tant qu'exploitant de systèmes d'information, se doter de systèmes normalisés permettant d'identifier, évaluer, traiter et gérer continûment les risques, et mettre en place, avec l'approbation et le visa conforme de l'Agence, des mécanismes protégeant disponibilité, intégrité, authentification, non-répudiation, confidentialité et sécurité physique.", anticCM + "26"},
	{"ANTIC-SI-2", "Protection des plateformes contre les intrusions", "En tant qu'exploitant de systèmes d'information, protéger les plateformes des systèmes d'information contre les rayonnements, les intrusions et toute autre attaque externe, notamment par un système de détection d'intrusions.", anticCM + "26"},
	{"ANTIC-SI-3", "Information des usagers sur la sécurisation", "En tant que personne morale dont l'activité est d'offrir un accès à des systèmes d'information, informer les usagers des dangers des systèmes non sécurisés, de la nécessité d'installer un contrôle parental, des risques particuliers de violation de sécurité (notamment les virus) et de l'existence de moyens techniques de restriction d'accès, et leur proposer au moins l'un de ces moyens (système d'exploitation récent, antivirus, anti-logiciels espions, pare-feu, détection d'intrusions, mises à jour automatiques).", anticCM + "27"},
	{"ANTIC-SI-4", "Interdiction des contenus illicites et logiciels malveillants", "En tant qu'exploitant de systèmes d'information, informer les utilisateurs de l'interdiction d'utiliser le réseau pour diffuser des contenus illicites ou pour tout autre acte pouvant entamer la sécurité des réseaux ou des systèmes d'information, et de l'interdiction de concevoir des logiciels trompeurs, espions, potentiellement indésirables ou tout autre outil conduisant à un comportement frauduleux.", anticCM + "28"},
	{"ANTIC-SI-5", "Conservation des journaux des systèmes d'information (10 ans)", "En tant qu'exploitant de systèmes d'information, conserver les données de connexion et de trafic des systèmes d'information pendant dix ans et installer des mécanismes de surveillance du contrôle d'accès aux données.", anticCM + "29"},
	{"ANTIC-SI-6", "Révision périodique du dispositif de sécurité", "En tant qu'exploitant de systèmes d'information, évaluer et réviser les systèmes de sécurité et introduire, en cas de nécessité, les modifications appropriées aux pratiques, mesures et techniques de sécurité en fonction de l'évolution des technologies.", anticCM + "30"},

	// --- Fournisseurs d'accès, de services et de contenus ---
	{"ANTIC-CONT-1", "Disponibilité des contenus et filtres de protection", "En tant que fournisseur de contenus, assurer la disponibilité des contenus et des données stockées et mettre en place des filtres contre les atteintes aux données personnelles et à la vie privée des utilisateurs.", anticCM + "31"},
	{"ANTIC-ACC-1", "Information des abonnés sur la restriction d'accès", "En tant que fournisseur d'accès aux services de communications électroniques, informer les abonnés de l'existence de moyens techniques permettant de restreindre ou de sélectionner l'accès à certains services et leur proposer au moins l'un de ces moyens.", anticCM + "33"},
	{"ANTIC-ACC-2", "Responsabilité de l'hébergeur : retrait prompt des contenus illicites", "La responsabilité de l'hébergeur peut être engagée pour les contenus stockés ; elle ne l'est pas s'il n'avait pas effectivement connaissance de leur caractère illicite ou de faits et circonstances faisant apparaître ce caractère, ou si, dès le moment où il a eu connaissance des faits, il a agi promptement pour les retirer ou en rendre l'accès impossible.", anticCM + "34"},
	{"ANTIC-ACC-3", "Conservation des données d'identification des créateurs de contenu (10 ans)", "En tant que fournisseur d'accès ou hébergeur, conserver pendant dix ans les données permettant l'identification de toute personne ayant contribué à la création du contenu des services fournis.", anticCM + "35"},
	{"ANTIC-ACC-4", "Identification de l'éditeur de service (mentions légales)", "En tant qu'éditeur d'un service de communications électroniques, mettre à la disposition du public ses informations d'identification : nom ou raison sociale, adresse, téléphone, numéro d'inscription au registre du commerce et capital social le cas échéant, directeur de la publication et, le cas échéant, responsable de la rédaction, nom, adresse et téléphone du prestataire d'accès ou d'hébergement. L'éditeur non professionnel peut ne donner que le nom et l'adresse du prestataire (art. 38).", anticCM + "37 et 38"},

	// --- Protection de la vie privée ---
	{"ANTIC-VP-1", "Confidentialité des communications", "Assurer, en tant qu'opérateur ou exploitant, la confidentialité des communications acheminées ainsi que des données relatives au trafic.", anticCM + "42"},
	{"ANTIC-VP-2", "Responsabilité sur les contenus véhiculés", "En tant que fournisseur de contenus, répondre des contenus véhiculés par son système d'information, notamment lorsqu'ils portent atteinte à la dignité humaine, à l'honneur et à la vie privée.", anticCM + "43"},
	{"ANTIC-VP-3", "Interdiction d'interception sans consentement", "S'interdire d'écouter, d'intercepter, de stocker les communications et les données de trafic ou de les soumettre à toute surveillance sans le consentement des utilisateurs, sauf autorisation légale.", anticCM + "44"},
	{"ANTIC-VP-4", "Consentement préalable au stockage/accès sur l'équipement terminal", "N'accéder aux informations stockées, ou n'en stocker, dans l'équipement terminal d'une personne qu'avec son consentement préalable.", anticCM + "47"},
	{"ANTIC-VP-5", "Interdiction du spam trompeur et de l'usurpation d'identité", "S'interdire l'émission de messages de prospection dissimulant l'identité de l'émetteur ou sans adresse de désinscription valide, ainsi que l'émission de messages usurpant l'identité d'autrui.", anticCM + "48"},

	// --- Certification et signature électroniques ---
	{"ANTIC-CERT-1", "Autorisation préalable de l'activité de certification", "N'exercer l'activité de certification électronique, réservée aux autorités de certification, qu'après autorisation préalable.", anticCM + "10"},
	{"ANTIC-CERT-2", "Responsabilité et garantie financière de l'autorité de certification", "Justifier d'une garantie financière suffisante ou d'une assurance couvrant la responsabilité civile professionnelle pour le préjudice causé aux personnes s'étant fiées aux certificats qualifiés.", anticCM + "16"},
	{"ANTIC-SIG-1", "Conditions de la signature électronique avancée", "Pour qu'une signature électronique avancée ait la même valeur juridique que la signature manuscrite, s'assurer que : ses données de création sont liées exclusivement au signataire et sous son contrôle exclusif ; toute modification est facilement décelable ; elle est créée par un dispositif sécurisé ; elle repose sur un certificat qualifié.", anticCM + "17 et 18"},

	// --- Cryptographie ---
	{"ANTIC-CRYPTO-1", "Remise des conventions de déchiffrement sur réquisition", "Remettre aux officiers de police judiciaire ou agents habilités de l'Agence, sur leur demande, les conventions permettant le déchiffrement des données transformées au moyen des prestations de cryptographie fournies.", anticCM + "58"},
}
