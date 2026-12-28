// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

// COBAC (CEMAC) — Gestion du risque informatique.
//
// Contrôles dérivés du Règlement COBAC R-2024/01, adopté à Libreville le 13 décembre
// 2024 (42 articles). Il s'ajoute au Règlement COBAC R-2016/04 (art. 1er), modélisé à part
// sous la clé "cobac". À ne pas confondre avec le Règlement COBAC EMF R-2024/01 ni avec le
// Règlement n° 01/24/CEMAC/UMAC/COBAC.
//
// Un contrôle porte une obligation vérifiable, reformulée pour ce produit ; la
// SourceReference cite l'article. Le texte a été lu sur une reproduction non officielle,
// article par article. Les articles 35 et 41 n'y figurent pas : ils ne sont pas modélisés,
// et rien n'est écrit de mémoire à leur sujet (TestCOBAC2024_CitesOnlyArticlesRead).
// Détail article par article : docs/compliance/reviews/cobac-r-2024-01-2026-12-28.md.
//
// Review status: see Catalog.Review in the register call below. This header makes no review claim.

func init() {
	register(Catalog{
		Key:     "cobac-r-2024-01",
		Name:    "COBAC (CEMAC) — Risque informatique",
		Version: "R-2024/01",
		Description: "Articles 35 et 41 non couverts ; rédigé d'après une reproduction non officielle du texte. " +
			"Exigences minimales de gestion du risque informatique et de sécurité des systèmes d'information pour les établissements assujettis à la COBAC (Règlement COBAC R-2024/01). " +
			"S'ajoute aux Règlements COBAC R-2016/04 et COBAC EMF R-2017/06. L'article 2 allège certaines exigences pour les établissements de microfinance selon leur catégorie et leur taille.",
		Available: true,
		Review:    Review{Status: ReviewUnreviewed},
		Controls:  cobac2024Controls,
	})
}

const cobac2024 = "Règlement COBAC R-2024/01, art. "

var cobac2024Controls = []CatalogControl{
	// --- Réseaux de microfinance ---
	{"COBAC-R24-2.1", "Dispositif des établissements affiliés assuré par l'organe faîtier", "Organiser et mettre en œuvre, en tant qu'organe faîtier, le dispositif de gestion du risque informatique des établissements affiliés. Sans objet hors réseau d'établissements de microfinance de première catégorie.", cobac2024 + "2"},

	// --- Gouvernance : organe délibérant ---
	{"COBAC-R24-4.1", "Revue annuelle de la stratégie et des politiques de risque informatique", "Faire revoir par l'organe délibérant, au moins une fois par an et par délibération spéciale, la stratégie et les politiques significatives de gestion du risque informatique.", cobac2024 + "4"},
	{"COBAC-R24-4.2", "Appétence au risque informatique validée et suivie", "Faire valider par l'organe délibérant l'appétence ou la tolérance au risque informatique, et lui faire surveiller les indicateurs associés.", cobac2024 + "4"},
	{"COBAC-R24-4.3", "Schéma directeur approuvé par l'organe délibérant", "Soumettre à l'approbation de l'organe délibérant le schéma directeur des systèmes d'information ou le document qui en tient lieu.", cobac2024 + "4"},
	{"COBAC-R24-4.4", "Compétence des administrateurs en risque informatique", "Compter au sein de l'organe délibérant au moins un administrateur ayant une compétence ou une expérience en gestion du risque informatique, et assurer la formation de ses membres dans ce domaine.", cobac2024 + "4"},
	{"COBAC-R24-4.5", "Appui d'un comité spécialisé", "Faire assister l'organe délibérant, pour la surveillance du risque informatique, par un comité spécialisé, notamment le comité des risques lorsqu'il existe.", cobac2024 + "4"},
	{"COBAC-R24-4.6", "Dispositif de gestion du risque informatique surveillé par l'organe délibérant", "S'assurer, au niveau de l'organe délibérant, que l'organe exécutif met en place un dispositif de gestion du risque informatique, et veiller à la bonne gestion de ce risque.", cobac2024 + "4"},

	// --- Gouvernance : organe exécutif ---
	{"COBAC-R24-5.1", "Responsabilité de l'organe exécutif", "Placer sous la responsabilité de l'organe exécutif le bon fonctionnement et la sécurité des systèmes d'information, ainsi que la gestion du risque informatique.", cobac2024 + "5"},
	{"COBAC-R24-6.1", "Rôles et responsabilités établis et communiqués", "Définir clairement les rôles et responsabilités liés à l'exploitation des systèmes d'information, à leur sécurité et à la gestion du risque informatique, et les faire connaître au personnel.", cobac2024 + "6"},
	{"COBAC-R24-6.2", "Compétences et ressources des équipes informatiques et de risque", "Veiller à ce que les personnes chargées des systèmes d'information, de leur sécurité et du risque informatique aient les compétences, entretenues par une formation continue, et les ressources nécessaires.", cobac2024 + "6"},
	{"COBAC-R24-7.1", "Indépendance de la gestion du risque informatique", "Sous la surveillance de l'organe délibérant, rendre les personnes chargées de la gestion du risque informatique indépendantes des responsables opérationnels des systèmes d'information et de leur sécurité, et les rattacher à un responsable d'une fonction de contrôle permanent de deuxième échelon.", cobac2024 + "7"},
	{"COBAC-R24-8.1", "Contenu du schéma directeur des systèmes d'information", "Faire définir par l'organe exécutif un schéma directeur, ou un document en tenant lieu, qui décrit les évolutions stratégiques à court et moyen terme des fonctionnalités et de l'architecture du système d'information et de ses mesures de sécurité, répond aux besoins de développement des activités et de maintien ou d'amélioration des capacités techniques, tient compte de la dépendance aux fournisseurs informatiques, et comporte des objectifs mesurables et une feuille de route.", cobac2024 + "8"},
	{"COBAC-R24-8.2", "Dépenses de sécurité identifiées dans le budget", "Établir le budget du système d'information à partir du schéma directeur et y faire apparaître distinctement les dépenses de sécurité informatique.", cobac2024 + "8"},
	{"COBAC-R24-8.3", "Évaluation annuelle du schéma directeur", "Évaluer chaque année le schéma directeur et, le cas échéant, le réviser, sur la base des risques significatifs du système d'information et des travaux du comité spécialisé, qui dresse notamment un état des lieux de sa mise en œuvre.", cobac2024 + "8"},
	{"COBAC-R24-9.1", "Qualification des prestations informatiques externalisées", "Apprécier si les prestations de services informatiques auxquelles l'établissement recourt remplissent les conditions des activités ou prestations essentielles ou opérationnelles externalisées au sens des règlements COBAC R-2016/04 (art. 63) et COBAC EMF R-2017/06 (art. 69) et, le cas échéant, leur appliquer les règles d'externalisation de ces règlements.", cobac2024 + "9"},

	// --- Gestion du risque informatique ---
	{"COBAC-R24-11.1", "Risque informatique dans la culture de contrôle interne", "Faire en sorte que l'organe délibérant et l'organe exécutif assurent la prise en compte du risque informatique dans la diffusion de la culture de contrôle interne et donnent les orientations à suivre pour une bonne gestion de ce risque, et que chaque membre du personnel comprenne son rôle dans le dispositif de gestion du risque informatique et y soit totalement impliqué.", cobac2024 + "11"},
	{"COBAC-R24-12.1", "Politique de gestion du risque informatique", "Mettre en œuvre un processus de gestion du risque informatique, encadré par une politique validée par l'organe exécutif et approuvée par l'organe délibérant, cohérente avec l'appétence ou la tolérance au risque informatique, les principaux objectifs de gestion de ces risques et les seuils de tolérance appliqués.", cobac2024 + "12"},
	{"COBAC-R24-12.2", "Évaluation, traitement et surveillance des risques informatiques", "Prévoir dans la politique l'évaluation des risques informatiques (identification et analyse), leur traitement par des mesures d'atténuation qui protègent la confidentialité, l'intégrité et la disponibilité des actifs informatiques et informationnels, ainsi que leur surveillance, leur examen et leur rapport, pour identifier et communiquer rapidement leurs changements.", cobac2024 + "12"},
	{"COBAC-R24-13.1", "Cartographie des risques informatiques", "Identifier les facteurs de risque informatique en tenant compte de l'ensemble des activités et processus et de leur niveau d'importance, en établir la cartographie, la tenir à jour selon l'évolution des activités, des processus et des menaces, et l'intégrer à la cartographie globale des risques.", cobac2024 + "13"},
	{"COBAC-R24-14.1", "Évaluation annuelle du risque informatique", "Évaluer chaque année le risque informatique, notamment pour apprécier l'efficacité du dispositif de contrôle qui le limite, apprécier les conséquences qu'auraient les facteurs de risque s'ils n'étaient pas correctement prévenus, puis adapter les mesures de réduction et les contrôles pour rester dans les limites de l'appétence ou de la tolérance au risque informatique.", cobac2024 + "14"},
	{"COBAC-R24-14.2", "Résultats de l'évaluation transmis à la COBAC", "Inclure les résultats de l'évaluation annuelle du risque informatique dans le rapport sur le contrôle interne adressé au Secrétariat Général de la COBAC.", cobac2024 + "14"},
	{"COBAC-R24-15.1", "Tableau de bord des indicateurs de risque informatique", "Mettre en place un processus d'évaluation et de suivi de l'évolution des risques, et définir à cette fin des indicateurs repris dans un tableau de bord suivi par l'organe exécutif et présenté chaque semestre à l'organe délibérant.", cobac2024 + "15"},
	{"COBAC-R24-15.2", "Dépassements de limites signalés au conseil d'administration", "Présenter au conseil d'administration un rapport sur les dépassements des limites d'appétence ou de tolérance au risque, ainsi que sur les risques importants.", cobac2024 + "15"},
	{"COBAC-R24-16.1", "Données disponibles dans l'État du siège", "Garantir que toutes les données de l'établissement sont disponibles sur le territoire de l'État de son siège principal dans la CEMAC, quelles que soient les dispositions de ses plans de secours et de continuité.", cobac2024 + "16"},
	{"COBAC-R24-16.2", "Dossiers physiques et archives conservés dans l'État du siège", "Conserver, accessibles et exploitables en permanence sur le territoire de l'État du siège social dans la CEMAC, les dossiers physiques, procédures, archives et documents de l'établissement.", cobac2024 + "16"},

	// --- Contrôle permanent et périodique ---
	{"COBAC-R24-17.1", "Contrôle permanent du risque informatique à deux échelons", "Organiser le contrôle permanent du risque informatique en deux échelons : les équipes informatiques et de sécurité et leur hiérarchie, puis les fonctions de contrôle interne, de conformité et de gestion des risques, dotées de l'expertise et des ressources suffisantes.", cobac2024 + "17"},
	{"COBAC-R24-17.2", "Audit interne du risque informatique", "Doter l'audit interne d'équipes suffisantes et compétentes en risque informatique, et inclure ce risque dans ses revues.", cobac2024 + "17"},
	{"COBAC-R24-17.3", "Accord préalable pour un contrôle assuré par le groupe ou le réseau", "Obtenir l'accord du Secrétaire Général de la COBAC avant de confier à la maison mère, à une autre entité du groupe ou à l'organe faîtier le contrôle des opérations, la conformité ou la gestion des risques. Sans objet hors groupe bancaire ou réseau de première catégorie.", cobac2024 + "17"},
	{"COBAC-R24-18.1", "Procédures informatiques assorties de contrôles", "Encadrer par des procédures les opérations informatiques, pour la gestion de la production comme pour la sécurité, notamment sur les bases de données, les terminaux de paiement, les logiciels de base et les équipements de télécommunication, assortir leurs règles de contrôles et veiller à ce que ces contrôles répondent efficacement à la gestion du risque informatique.", cobac2024 + "18"},
	{"COBAC-R24-18.2", "Mêmes conditions pour les prestations externalisées", "S'assurer que les prestations informatiques externalisées sont soumises aux mêmes exigences de procédures et de contrôles que les opérations internes.", cobac2024 + "18"},

	// --- Politique de sécurité et sécurité physique ---
	{"COBAC-R24-19.1", "Politique de sécurité des systèmes d'information", "Adopter une politique de sécurité, approuvée par l'organe délibérant, qui protège la confidentialité, l'intégrité et la disponibilité de tout le système d'information, ainsi que la traçabilité des actions.", cobac2024 + "19"},
	{"COBAC-R24-19.2", "Procédures d'application de la politique de sécurité", "Décliner la politique de sécurité en procédures opérationnelles de protection, de détection des opérations non autorisées, de réponse aux attaques, de rétablissement et de gestion des droits d'accès.", cobac2024 + "19"},
	{"COBAC-R24-20.1", "Protection des locaux contre les accidents et les risques environnementaux", "Protéger les locaux de l'établissement contre les accidents et les risques liés à l'environnement.", cobac2024 + "20"},
	{"COBAC-R24-20.2", "Protection contre l'intrusion et filtrage des accès aux locaux", "Protéger les installations et les locaux contre les intrusions et tentatives d'intrusion, notamment ceux de l'exploitation informatique, n'y autoriser que les personnes ayant un besoin reconnu d'y accéder, selon la sensibilité des activités, et mettre à jour ces droits régulièrement.", cobac2024 + "20"},
	{"COBAC-R24-20.3", "Conditions physiques des salles de serveurs", "Maintenir des conditions physiques optimales dans la salle des serveurs, et appliquer les mêmes exigences aux sites de réplication et, le cas échéant, de sauvegarde.", cobac2024 + "20"},

	// --- Actifs informatiques ---
	{"COBAC-R24-21.1", "Inventaire des actifs informatiques", "Tenir l'inventaire des actifs informatiques, notamment les équipements des systèmes et réseaux, les applications et les équipements de sauvegarde et d'impression, et relier les actifs matériels aux applications et données qui les utilisent.", cobac2024 + "21"},
	{"COBAC-R24-21.2", "Matériels et logiciels à jour et sous support", "Mettre à jour les actifs informatiques afin qu'ils soient fonctionnels en permanence, et veiller à ne pas laisser les matériels et logiciels dans des versions que leur éditeur ne prend plus en charge.", cobac2024 + "21"},
	{"COBAC-R24-21.3", "Classification des actifs par sensibilité", "Classer les actifs informatiques selon leur sensibilité et leurs dépendances, et adapter leurs mesures de sécurité logique et physique à ce niveau.", cobac2024 + "21"},
	{"COBAC-R24-21.4", "Politique de cycle de vie des actifs", "Définir une politique de gestion du cycle de vie des actifs qui prévoit notamment les correctifs, ainsi que l'évaluation et le traitement des risques d'obsolescence.", cobac2024 + "21"},

	// --- Sécurité logique ---
	{"COBAC-R24-22.1", "Cycle de vie des droits d'accès", "Gérer l'attribution, la vérification et le retrait des droits d'accès aux matériels, réseaux et logiciels, et les mettre à jour à chaque arrivée, changement de fonction ou départ.", cobac2024 + "22"},
	{"COBAC-R24-22.2", "Moindre privilège et séparation des fonctions", "N'accorder que les droits strictement nécessaires à chaque fonction, éviter les cumuls qui permettraient de contourner les contrôles et limiter le nombre de comptes d'administration à hauts privilèges.", cobac2024 + "22"},
	{"COBAC-R24-22.3", "Comptes génériques et à hauts privilèges", "Restreindre les comptes génériques à ce qu'exige l'administration du système, et surveiller de façon renforcée ces comptes et ceux à hauts privilèges.", cobac2024 + "22"},
	{"COBAC-R24-23.1", "Protection des mots de passe", "Appliquer aux mots de passe des utilisateurs des mesures de protection et des règles de gestion assez complexes pour protéger les accès.", cobac2024 + "23"},
	{"COBAC-R24-23.2", "Accès renforcé aux environnements sensibles", "Appliquer aux droits d'accès aux environnements systèmes, réseaux et logiciels les plus sensibles des règles renforcées de complexité et de mise à jour, ou des solutions d'authentification forte.", cobac2024 + "23"},
	{"COBAC-R24-23.3", "Accès à distance", "Soumettre les accès à distance des employés et des prestataires à une authentification renforcée et à un filtrage.", cobac2024 + "23"},
	{"COBAC-R24-24.1", "Cloisonnement des environnements et des réseaux", "Cloisonner les environnements de développement, de test et de production, ainsi que les réseaux.", cobac2024 + "24"},
	{"COBAC-R24-24.2", "Isolation des éléments ouverts sur l'extérieur", "Isoler de l'extérieur les systèmes et réseaux qui communiquent hors de l'établissement, par le filtrage et l'authentification des flux.", cobac2024 + "24"},
	{"COBAC-R24-25.1", "Protection des données sensibles échangées et stockées", "Sur la base de la classification des actifs informatiques, protéger de façon renforcée, par exemple par chiffrement ou offuscation, les données les plus sensibles lors de leur échange et de leur stockage, ainsi que les rapports réglementaires transmis par messagerie électronique.", cobac2024 + "25"},

	// --- Prévention et gestion des incidents ---
	{"COBAC-R24-26.1", "Détection des attaques et des comportements anormaux", "Disposer de mesures de détection des attaques et des comportements anormaux, en exploitant les traces des applications, des systèmes et des réseaux.", cobac2024 + "26"},
	{"COBAC-R24-26.2", "Suivi des accès externes", "Suivre les accès externes au système d'information.", cobac2024 + "26"},
	{"COBAC-R24-27.1", "Détection, résolution et analyse des incidents", "Détecter rapidement les incidents qui affectent le fonctionnement normal du système d'information, les résoudre dans les meilleurs délais, en analyser les causes ou les problèmes sous-jacents et y remédier pour éviter de nouveaux incidents.", cobac2024 + "27"},
	{"COBAC-R24-27.2", "Incidents récurrents ou à fort impact", "Se doter d'un processus de gestion des incidents récurrents ou à fort impact, avec un post mortem, afin d'en empêcher la répétition.", cobac2024 + "27"},
	{"COBAC-R24-28.1", "Capacité de réponse aux attaques", "Développer la capacité à contenir une attaque, puis à éliminer les éléments corrompus avant de remettre le service en fonctionnement normal.", cobac2024 + "28"},
	{"COBAC-R24-28.2", "Scénarios d'atteinte aux actifs informatiques", "Élaborer des scénarios d'atteinte à la confidentialité, à l'intégrité et à la disponibilité des actifs informatiques pour préparer l'intervention.", cobac2024 + "28"},
	{"COBAC-R24-28.3", "Gestion de crise testée chaque année", "Concevoir et préparer les modes de gestion de crise nécessaires à la réponse aux attaques et au rétablissement des services, et les tester au moins une fois par an et aussi souvent que nécessaire pour qu'ils restent opérationnels.", cobac2024 + "28"},
	{"COBAC-R24-29.1", "Tests de vulnérabilité et d'intrusion annuels", "Réaliser au moins une fois par an des tests de vulnérabilité et d'intrusion portant sur les activités essentielles ou les éléments sensibles, par une équipe interne spécialisée ou une société à l'expertise reconnue.", cobac2024 + "29"},
	{"COBAC-R24-29.2", "Synthèse des tests à l'organe délibérant", "Présenter à l'organe délibérant une synthèse circonstanciée des tests, qui décrit les références de l'entreprise qui les a réalisés, leur nature, les éléments ciblés, le mode opératoire, les principales constatations et les mesures à mettre en œuvre, et lui rendre compte de la correction rapide des déficiences relevées.", cobac2024 + "29"},
	{"COBAC-R24-29.3", "Résultats des tests transmis à la COBAC", "Inclure les principaux résultats des tests et les mesures correctrices dans le rapport sur le contrôle interne communiqué au Secrétariat Général de la COBAC.", cobac2024 + "29"},
	{"COBAC-R24-30.1", "Déclaration sans délai des incidents significatifs", "Informer la COBAC sans délai, par un moyen laissant une trace écrite, de tout incident informatique significatif susceptible d'affecter la sécurité des systèmes d'information ou des solutions techniques des services de paiement.", cobac2024 + "30"},
	{"COBAC-R24-30.2", "Critères d'incident significatif", "Qualifier de significatif tout incident susceptible d'affecter les fonctions critiques, au moins 10 % des clients ou contreparties ou au moins 10 % des opérations, de causer une indisponibilité de plus de 24 h de tout ou partie du système d'information, une perte ou une fuite de données sensibles ou classifiées, une perte ou un gain d'un montant brut de plus de 0,5 % des fonds propres de base (sans pouvoir être inférieur à 5 millions de FCFA), ou une fuite d'informations dans le public susceptible de porter atteinte à la réputation. Le Président de la COBAC peut ajuster cette liste par instruction.", cobac2024 + "30"},
	{"COBAC-R24-30.3", "Rapport intermédiaire à une semaine", "Mettre à jour la déclaration d'un incident significatif par un rapport intermédiaire, une semaine après cette déclaration.", cobac2024 + "30"},
	{"COBAC-R24-30.4", "Rapport de synthèse à un mois", "Mettre à jour les informations déclarées à la COBAC sur l'incident significatif par un rapport de synthèse, après un mois.", cobac2024 + "30"},

	// --- Exploitation ---
	{"COBAC-R24-31.1", "Capacité et support des équipements informatiques", "Disposer d'équipements matériels de qualité et de capacité adéquates pour les besoins fonctionnels et les usages des utilisateurs, adapter leurs capacités à l'évolution des besoins, prévenir leur obsolescence et bénéficier du support de leurs fournisseurs en cas d'anomalie ou de panne.", cobac2024 + "31"},
	{"COBAC-R24-31.2", "Effectif et compétence des administrateurs", "Disposer de collaborateurs formés, compétents et en nombre suffisant pour administrer les systèmes, les réseaux et les bases de données.", cobac2024 + "31"},
	{"COBAC-R24-32.1", "Indicateurs de qualité de service", "Maintenir un haut niveau de qualité de fonctionnement du système d'information, en s'appuyant sur des indicateurs de qualité du service fourni aux utilisateurs.", cobac2024 + "32"},
	{"COBAC-R24-32.2", "Niveaux de service des prestataires", "Fixer les niveaux de service attendus dans des contrats signés avec les prestataires informatiques, et les suivre régulièrement.", cobac2024 + "32"},
	{"COBAC-R24-33.1", "Alimentation électrique et réseaux des sites de production", "Prendre des mesures renforcées pour garantir l'alimentation électrique et l'accès aux réseaux de communication des sites de production informatique.", cobac2024 + "33"},
	{"COBAC-R24-33.2", "Surveillance des sites de production", "Surveiller en permanence les sites de production informatique et les équiper de dispositifs en état de marche et testés régulièrement : surveillance de la température, détection et extinction d'incendie, contrôle d'accès et vidéosurveillance.", cobac2024 + "33"},
	{"COBAC-R24-33.3", "Entretien des sites de production", "Entretenir les sites de production informatique, les protéger de la poussière et éviter leur encombrement par des matières inflammables.", cobac2024 + "33"},

	// --- Plan de secours informatique ---
	{"COBAC-R24-34.1", "Plan de secours informatique", "Prévoir dans le plan de continuité des activités un plan de secours informatique qui réponde aux besoins des utilisateurs pour les activités critiques, y compris dans des situations extrêmes mais plausibles et des scénarios de cyberattaque.", cobac2024 + "34"},
	{"COBAC-R24-34.2", "Durée d'interruption et perte de données admissibles", "Récapituler dans le plan de secours, pour chaque activité critique, notamment la durée d'interruption et la perte de données maximales admissibles, et fixer les objectifs de redémarrage et les fréquences de sauvegarde correspondants.", cobac2024 + "34"},
	{"COBAC-R24-34.3", "Moyens de secours par application et équipement", "Indiquer dans le plan de secours informatique les moyens mis en œuvre pour respecter les besoins de continuité des utilisateurs, pour chaque application et équipement matériel servant aux activités critiques.", cobac2024 + "34"},
	{"COBAC-R24-34.4", "Sauvegardes conservées hors du site de production", "Conserver les données sauvegardées sur bande ou sur disque dans un site distinct de celui de production.", cobac2024 + "34"},
	{"COBAC-R24-36.1", "Test annuel du plan de secours informatique", "Tester le plan de secours informatique au moins une fois par an et utiliser les résultats pour améliorer les processus.", cobac2024 + "36"},
	{"COBAC-R24-36.2", "Bascule réelle et retour sur le site principal", "Basculer lors du test la production des activités critiques sur le secours, l'exploiter pendant une période assez longue et représentative, puis revenir au site ou matériel principal sans dégradation ni perte de données.", cobac2024 + "36"},
	{"COBAC-R24-36.3", "Résultats du test de secours transmis à la COBAC", "Inclure les résultats des tests du plan de secours dans le rapport sur le contrôle interne transmis au Secrétariat Général de la COBAC.", cobac2024 + "36"},
	{"COBAC-R24-36.4", "Sécurité du site de repli", "Sécuriser le site de repli au même titre que le site principal.", cobac2024 + "36"},

	// --- Projets et changements ---
	{"COBAC-R24-37.1", "Approbation et conduite des projets informatiques", "Soumettre les projets informatiques à un processus d'approbation et à une méthode de conduite couvrant le recueil des besoins, le choix des solutions, les tests fonctionnels et techniques avant mise en service et le suivi des risques d'exécution.", cobac2024 + "37"},
	{"COBAC-R24-37.2", "Ressources des projets informatiques", "Disposer des ressources humaines et financières suffisantes pour réaliser les projets informatiques.", cobac2024 + "37"},
	{"COBAC-R24-38.1", "Procédures de gestion des changements", "Encadrer les changements informatiques par des procédures qui limitent le risque de perturbation, imposent des tests avant la mise en production et prévoient le retour arrière et la restauration des données.", cobac2024 + "38"},
	{"COBAC-R24-38.2", "Environnements distincts de développement, recette et production", "Disposer d'environnements distincts pour le développement, la recette et la production.", cobac2024 + "38"},

	// --- Qualité des données ---
	{"COBAC-R24-39.1", "Classification des données et protection contre la fuite", "Classer les données du système d'information par niveau de sensibilité et mettre en œuvre des dispositifs contre leur fuite.", cobac2024 + "39"},
	{"COBAC-R24-39.2", "Contrôles de cohérence des données", "Veiller à la qualité et à l'intégrité des données, et faire réaliser par les fonctions de contrôle des vérifications régulières et approfondies de leur cohérence.", cobac2024 + "39"},
	{"COBAC-R24-40.1", "Exactitude des données et des calculs", "S'assurer que les données saisies et leurs transformations par le système d'information n'introduisent pas d'erreurs.", cobac2024 + "40"},
	{"COBAC-R24-40.2", "Normalisation et dictionnaire de données", "Normaliser les données, côté métiers comme côté informatique, et tenir un dictionnaire qui fixe leur définition et leur syntaxe pour toutes les entités utilisatrices.", cobac2024 + "40"},
}
