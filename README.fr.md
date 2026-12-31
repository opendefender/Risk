<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/opendefender-risk-stacked-dark.svg" />
    <img src="docs/brand/opendefender-risk-stacked-light.svg" alt="Logo OpenDefender Risk" width="300" />
  </picture>

  # OpenDefender Risk

  **La plateforme GRC au cœur open source qui relie risques, actifs, conformité, preuves et fournisseurs.**

  Ouvrez un risque pour voir comment son score a été calculé. Installez-la sur votre serveur, ou rejoignez la bêta hébergée.<br />
  COBAC, BCEAO et ANTIC Cameroun, à côté d'ISO 27001, NIST CSF, SOC 2, DORA, NIS2 et d'autres.

  [Site](https://opendefender.app/?utm_source=github&utm_medium=readme_fr) ·
  [L'installer soi-même](#démarrage-rapide-auto-hébergement) ·
  [Bêta hébergée, ouverture le 18 janvier 2027](https://risk.opendefender.app/?utm_source=github&utm_medium=readme_fr) ·
  [Discussions](https://github.com/opendefender/Risk/discussions)

  [![GitHub stars](https://img.shields.io/github/stars/opendefender/Risk?style=flat)](https://github.com/opendefender/Risk/stargazers)
  [![Licence : AGPL v3 + commerciale](https://img.shields.io/badge/license-AGPL%20v3%20%2B%20Commercial-blue.svg)](LICENSING.md)
  [![Dernière version](https://img.shields.io/github/v/release/opendefender/Risk?include_prereleases)](https://github.com/opendefender/Risk/releases)
  [![CI](https://github.com/opendefender/Risk/workflows/CI%20Pipeline/badge.svg)](https://github.com/opendefender/Risk/actions/workflows/ci.yml)

  <img src="docs/assets/crq-dashboard.png" width="860" alt="Écran de quantification financière : perte annuelle attendue par risque, en FCFA" />

  [English](README.md) · **Français**

  Fait partie de l'écosystème [OpenDefender](https://github.com/opendefender). Anciennement OpenRisk.
</div>

> Si OpenDefender Risk vous est utile, une étoile aide d'autres équipes risques à le trouver.

## De quoi s'agit-il ?

Un risque ne vit jamais seul. Il touche un actif, il dépend d'un contrôle, il vient parfois d'un fournisseur, et un jour il faut montrer à un auditeur ce qui a été fait. OpenDefender Risk garde ces liens dans une seule application web, pour les équipes risques, les RSSI, les responsables conformité et les consultants.

- **Des risques qui s'expliquent.** `0.85 × 9.5 × 3.0 = 24.2 → Critical` : probabilité × impact × criticité de l'actif. Vous pouvez le refaire à la main. Les risques que le système ouvre de lui-même (correspondance de menace, règle de vulnérabilité, automatisation) ne reçoivent pas cette formule à leur création.
- **La conformité.** Dix-huit référentiels à importer, de COBAC, BCEAO et ANTIC Cameroun à ISO 27001, SOC 2, DORA et NIS2, ou le vôtre en JSON. Le texte des contrôles est reformulé et attend une revue professionnelle (Beta).
- **Les preuves et les audits.** Chaque fichier est haché au dépôt et revérifié à chaque téléchargement, et la piste d'audit détecte les altérations.
- **Actifs, vulnérabilités, incidents, fournisseurs.** Un registre pour chacun, à côté des risques, avec des approbations et des automatisations pour la suite (fournisseurs en Beta).
- **Le risque en argent.** Une perte annuelle pour chaque risque dont vous avez saisi le montant de perte et la fréquence annuelle, conservée en XAF et affichée en huit devises (Beta).

---

## Démarrage rapide (auto-hébergement)

Il vous faut Docker avec Docker Compose, Git, et environ 2 Go de mémoire vive.

```bash
git clone https://github.com/opendefender/Risk.git
cd Risk
./install.sh
```

L'installeur vous demande l'adresse e-mail de votre compte administrateur (ou la prend dans `./install.sh --admin-email vous@exemple.fr`), génère les clés et les secrets, démarre tout, et affiche cette adresse avec un mot de passe généré. Ouvrez ensuite `http://localhost:3000` et connectez-vous. Aucun compte n'est jamais créé sous une adresse que vous n'avez pas donnée. Si vous démarrez la pile autrement sans définir `INITIAL_ADMIN_EMAIL`, le serveur ne crée aucun compte : ouvrez `/setup` et créez-le avec le jeton d'installation à usage unique que le serveur a écrit dans un fichier ([comment](docs/SELF_HOSTING.md)). Relancer l'installeur conserve votre configuration et votre compte.

Pour aller plus loin : [mises à jour et sauvegardes](docs/SELF_HOSTING.md) · [Kubernetes](docs/KUBERNETES_DEPLOYMENT.md) · [environnement de développement](docs/LOCAL_DEVELOPMENT.md). Vous préférez ne pas l'héberger ? La [bêta hébergée](https://risk.opendefender.app/?utm_source=github&utm_medium=readme_fr) ouvre le 18 janvier 2027.

---

## Ce que vous pouvez faire avec

Chaque ligne ci-dessous vient de notre [claim matrix](docs/MARKETING_CLAIM_MATRIX.md), le fichier public où chaque affirmation sur le produit est consignée avec sa preuve. La dernière colonne donne la ligne à consulter.

- **GA** : vérifié contre le code et ses tests. 28 lignes aujourd'hui.
- **Beta** : disponible, mais une partie n'est pas encore prouvée ou connaît une limite, écrite à côté. 43 lignes aujourd'hui.

« Code Enterprise Edition » veut dire que le module n'est pas open source, mais que vous pouvez l'auto-héberger gratuitement pour votre propre organisation ([Licence](#licence)). Le produit lui-même sort encore en release candidate.

### Suivre et noter les risques

| Vous pouvez | Niveau | Bon à savoir | Preuve |
|---|---|---|---|
| Tenir un registre des risques : créer, modifier, importer, suivre chaque risque dans son cycle de vie et sa chronologie | **GA** | — | C-013 |
| Noter vos risques avec une seule formule, probabilité × impact × criticité de l'actif, et des seuils fixes | **GA** | Probabilité 0–1, impact 0–10, criticité de l'actif 0,1–3. Critique à partir de 7, élevé à partir de 4, moyen à partir de 2 ([le code](backend/pkg/scoring/engine.go)). Les risques que le système ouvre de lui-même (correspondance de menace, règle de vulnérabilité, automatisation) la reçoivent aussi ; ce changement ne recalcule pas ceux qu'il avait ouverts auparavant. | C-014 |
| Ouvrir un score pour voir ses termes, les actifs liés et le calcul | Beta | Servi par un point d'API dédié ; sa présence dans les réponses de liste et de détail n'a pas été vérifiée. | C-096 |
| Voir un SmartScore (0–100, huit facteurs pondérés) à côté du score de risque | **GA** | Il ne remplace jamais le score de risque. Dépend du plan sur l'offre hébergée. | C-015 |
| Classer les risques dans vos propres catégories et choisir les poids du SmartScore | Beta | Vos propres catégories se créent par l'API seulement. Les poids ne changent que le SmartScore. Les tests en base des catégories n'ont pas été lancés lors de la dernière revue. | C-077 |
| Planifier le traitement : plans avec sous-actions et avancement | **GA** | Les sous-actions passent par l'API seulement ; aucun écran pour l'instant. | C-016 |
| Donner un coût annuel à un risque (type FAIR), calculé en XAF et affiché en huit devises | Beta | Montant par risque sur tous les plans hébergés ; tableau de bord du portefeuille et Monte-Carlo à partir de Pro. Aucun passage réel sur une pile reproductible n'est consigné, et le graphique de projection tronque les libellés de son axe ([#655](https://github.com/opendefender/Risk/issues/655)). | C-004 |
| Changer le statut ou le responsable de plusieurs risques à la fois, les exporter ou les supprimer | Beta | Testé sur le moteur et le handler ; aucun passage en navigateur n'est consigné. | C-079 |
| Définir vos propres champs, sans migration de schéma | Beta | Définitions seulement, par l'API : ces champs ne peuvent pas encore être remplis ni affichés sur un risque. | C-078 |

### Connaître vos actifs et vos vulnérabilités

| Vous pouvez | Niveau | Bon à savoir | Preuve |
|---|---|---|---|
| Inventorier les actifs, leurs dépendances et leur topologie | **GA** | — | C-025 |
| Parcourir la topologie comme une carte et l'exporter en image | Beta | Le dessin de la vue Univers et l'export PNG n'ont pas de test. | C-071 |
| Choisir les attributs consignés pour chaque catégorie d'actif | Beta | Huit catégories fixes ; on ne peut pas en ajouter. | C-070 |
| Découvrir les actifs avec dix collecteurs (AWS, Azure, Google Cloud, Kubernetes, Docker, VMware vCenter, Active Directory, Microsoft 365, GitHub, GitLab) et un agent sur site (nmap) | Beta | Code Enterprise Edition. Les collecteurs AWS et Azure n'ont aucun test, Google Cloud n'a que des tests de refus ; aucun scan contre un compte réel n'est consigné. | C-006 |
| Tenir un registre des vulnérabilités classées de P1 à P4 | **GA** | Une vulnérabilité dont l'exploitation est connue (CISA KEV) est toujours P1. | C-026 |
| Récupérer les constats de Nessus, OpenVAS, Qualys VMDR, Microsoft Defender (Endpoint et Cloud), AWS Inspector et CrowdStrike Falcon Spotlight | Beta | Seul Nessus a un test d'ingestion de bout en bout. | C-072 |
| Recevoir des constats par webhook, avec un jeton par intégration | Beta | La vérification du jeton n'a pas de test. | C-073 |
| Interroger un scanner à la demande ou selon une planification (Defender for Endpoint, Defender for Cloud, CrowdStrike, Nessus, Qualys) | Beta | Code Enterprise Edition. La planification demande `VULN_LIVEPULL_ENABLED=true`, que le fichier Compose d'auto-hébergement ne transmet pas encore ; Defender for Cloud n'a pas de test. | C-074 |
| Rattacher un constat à l'actif qu'il concerne | Beta | Seulement quand la correspondance est sûre ; les autres attendent votre revue. | C-075 |
| Écrire la règle qui transforme un constat en risque suivi : gravité, exploitation connue, actif connu | Beta | Le risque ouvert est un brouillon, lié à l'actif et noté avec sa criticité. Testé sur la règle, l'ingestion et le risque ouvert, et passé une fois sur un serveur démarré avec un constat fictif. | C-076 |

### Suivre votre conformité

| Vous pouvez | Niveau | Bon à savoir | Preuve |
|---|---|---|---|
| Travailler avec COBAC R-2016/04 et R-2024/01, BCEAO 15/2002/CM/UEMOA et ANTIC Cameroun Loi 2010/012 | Beta | Texte reformulé, pas encore relu par un professionnel ([#1469](https://github.com/opendefender/Risk/issues/1469)). | C-005 |
| Travailler avec la circulaire cybersécurité de la Commission Bancaire de l'UMOA, n°011-2026/CB/CS, en vigueur le 1er janvier 2027 | Beta | Même réserve. Les délais figurent dans le texte des contrôles ; le produit ne suit pas encore les échéances d'incident ([#1813](https://github.com/opendefender/Risk/issues/1813)), et le canevas officiel d'auto-évaluation n'est pas fourni. | C-098 |
| Importer quatorze autres référentiels, d'ISO 27001 à DORA ([liste complète](#contenu-de-conformité)) | Beta | Même réserve. | C-024 |
| Importer votre propre référentiel depuis un fichier JSON | **GA** | 2 Mio et 2000 contrôles au plus, tout ou rien. Ni CSV, ni OSCAL. | C-011 |
| Exporter un référentiel en JSON | **GA** | JSON uniquement. | C-012 |
| Voir les écarts et produire un rapport de conformité par référentiel | **GA** | — | C-021 |
| Obtenir le statut de vos contrôles internes, calculé à partir de leurs preuves et de leurs tests | Beta | Par l'API seulement : les écrans et les chiffres utilisent encore le statut posé à la main ([#1429](https://github.com/opendefender/Risk/issues/1429), [#1465](https://github.com/opendefender/Risk/issues/1465)). Ses tests en base ont été ignorés lors de la dernière revue. | C-022 |
| Consigner des exceptions par contrôle | **GA** | Par l'API seulement ; aucun écran pour l'instant. | C-023 |
| Faire compter le travail fait pour un référentiel dans un autre | Beta | La couverture obtenue est disponible par l'API ; aucun écran ne l'affiche encore. Elle ne compte que les contrôles dont la correspondance est complète et prouvée. | C-081 |

### Garder les preuves et passer les audits

| Vous pouvez | Niveau | Bon à savoir | Preuve |
|---|---|---|---|
| Tenir une bibliothèque de preuves, voir ce qui manque et ce qui va expirer | **GA** | — | C-031 |
| Se fier aux fichiers : chacun est haché au dépôt et revérifié à chaque téléchargement, et un fichier altéré n'est jamais servi | **GA** | Les fichiers déposés avant cette fonction sont servis avec la mention « non vérifié ». Une modification coordonnée du fichier et de son empreinte enregistrée n'est pas détectée. | C-010 |
| Déposer une preuve une fois et la rattacher à plusieurs contrôles | Beta | Non testé entre deux référentiels. | C-080 |
| Mener des audits de conformité qui génèrent leurs plans de remédiation | **GA** | — | C-030 |
| Montrer qui a changé quoi : une piste d'audit chaînée par hachage qui détecte les altérations, vérifiable et exportable par un administrateur | **GA** | — | C-029 |

### Gérer les incidents et les décisions en équipe

| Vous pouvez | Niveau | Bon à savoir | Preuve |
|---|---|---|---|
| Consigner les incidents, leur chronologie et leur post-mortem | **GA** | — | C-027 |
| Piloter un incident depuis une War Room : chronologie, tableau de tâches, clôture | Beta | Ni chat ni invitation de participants ([#207](https://github.com/opendefender/Risk/issues/207)). | C-028 |
| Valider les décisions par des circuits d'approbation, avec délégations | **GA** | — | C-017 |
| Inviter des membres dans des organisations, avec limites de sièges | **GA** | — | C-018 |
| Donner un rôle à chacun, et créer des jetons d'accès personnels | **GA** | — | C-019 |
| Automatiser le suivi : règles déclenchées par des événements, suivi des SLA et escalade | **GA** | Code Enterprise Edition. | C-020 |
| Essayer une règle d'automatisation sur des données réelles, sans effet, avant de l'activer | Beta | Code Enterprise Edition. | C-086 |
| Être notifié dans la console, par e-mail, dans Slack ou dans Microsoft Teams | Beta | Le fichier Compose d'auto-hébergement ne transmet pas encore les réglages d'e-mail : ajoutez-les-y pour envoyer des e-mails. Le composant qui choisit le canal n'a pas de test. Slack et Teams sont du code Enterprise Edition. | C-084 |
| Ouvrir un ticket Jira ou ServiceNow depuis un constat, à la main ou par règle | Beta | Testé contre des serveurs simulés seulement. Code Enterprise Edition. | C-085 |

### Évaluer vos fournisseurs

| Vous pouvez | Niveau | Bon à savoir | Preuve |
|---|---|---|---|
| Tenir un registre des fournisseurs, envoyer des questionnaires par lien (sans compte fournisseur), obtenir un score fournisseur de 0 à 100 et des relances, relier fournisseurs, actifs et risques | Beta | Le score fournisseur ne modifie jamais le score d'un risque. Plans hébergés Business et Enterprise, et toute installation auto-hébergée. Relances non rejouées en conditions réelles. | C-009 |

### S'appuyer sur le renseignement et l'IA

| Vous pouvez | Niveau | Bon à savoir | Preuve |
|---|---|---|---|
| Suivre une liste de menaces et écarter ce qui ne vous concerne pas | **GA** | À partir de Business sur l'offre hébergée ; toute installation auto-hébergée. | C-034 |
| Rapprocher les CVE publiques de vos actifs et enrichir vos vulnérabilités | Beta | Testé sur des données simulées ; aucun passage contre la vraie API NVD n'est consigné. Dépend du plan sur l'offre hébergée. | C-035 |
| Laisser une correspondance de menace ouvrir un risque qui garde la trace de son origine | Beta | Le nouveau risque est lié à l'actif et noté avec sa criticité. Testé sur SQLite et PostgreSQL, et passé une fois sur un serveur démarré avec une CVE fictive. | C-082 |
| Demander à l'assistant IA des plans de traitement, les risques émergents, une synthèse d'audit ou une analyse de preuves | Beta | Code Enterprise Edition ; dépend du plan sur l'offre hébergée. En auto-hébergement, ajoutez votre `ANTHROPIC_API_KEY` au fichier Compose, qui ne la transmet pas encore. Aucun passage avec un vrai modèle n'est consigné. | C-036 |
| Utiliser l'assistant sans clé d'API : des modèles de texte fixes répondent à la place de l'IA | Beta | Testé unitairement seulement ([#559](https://github.com/opendefender/Risk/issues/559)). | C-037 |

### Rendre compte et décider

| Vous pouvez | Niveau | Bon à savoir | Preuve |
|---|---|---|---|
| Obtenir une première vue de votre posture, à partir de vos propres risques et contrôles, en moins de 8 minutes | Beta | La suite d'activation complète n'a pas encore passé en une seule exécution en CI. | C-002 |
| Suivre une checklist de prise en main qui compte le travail déjà fait | Beta | L'étape `profile` ne peut pas être déduite des données existantes. | C-003 |
| Ouvrir une vue de direction sur votre situation | Beta | Testé sur le cas d'usage ; aucun passage réel n'est consigné. | C-090 |
| Suivre un score de sécurité unique sur 100 et ce qui l'a fait bouger | Beta | Distinct du score de chaque risque. Aucun passage réel n'est consigné. | C-091 |
| Voir l'évolution de vos risques dans le temps | Beta | Demande d'abord un peu d'historique. Aucun passage réel n'est consigné. | C-092 |
| Générer des rapports, les garder dans une bibliothèque et exporter le registre | Beta | L'export du registre n'a pas de test. | C-093 |
| Chercher risques, actifs, vulnérabilités, contrôles, audits, rapports et CVE depuis une seule barre (⌘K) | Beta | Les incidents, preuves, fournisseurs et plans de traitement ne sont pas couverts. | C-094 |
| Travailler en français ou en anglais | Beta | Quelques écrans, comme le rapport au conseil, ont encore du texte en français seulement. | C-089 |

### L'installer et le connecter

| Vous pouvez | Niveau | Bon à savoir | Preuve |
|---|---|---|---|
| Installer en une commande, sauvegarder et restaurer avec les scripts fournis | Beta | Vérifié par une exécution automatique sur une machine Ubuntu 24.04 neuve, pas à chaque version. | C-059 |
| Auto-héberger sans limite d'utilisateurs, de risques, d'actifs, de référentiels, de règles, de scans ni de circuits d'approbation | Beta | L'absence de plafonds repose sur des tests unitaires. Gratuit pour votre propre organisation, modules Enterprise Edition compris ([Licence](#licence)). | C-008 |
| Déployer sur Kubernetes avec le chart Helm | Beta | Testé sur un cluster kind. ARM64 n'est pas prouvé. | C-060 |
| Utiliser l'API REST, documentée en OpenAPI 3.1 | Beta | La part de l'API réelle couverte par la spécification n'a pas été mesurée. | C-083 |
| Le superviser : points de santé et métriques Prometheus | Beta | Le point de métriques n'a pas été testé lors de la dernière revue. | C-088 |

### Sécurité du produit

| Protection | Niveau | Bon à savoir | Preuve |
|---|---|---|---|
| Mots de passe hachés en Argon2id, sel aléatoire par empreinte | **GA** | — | C-038 |
| Politique de mot de passe : longueur, classes de caractères, mots de passe faibles refusés | **GA** | — | C-039 |
| Jetons d'accès signés, avec expiration | **GA** | — | C-040 |
| Authentification multifacteur (TOTP et codes de secours), verrouillée après cinq codes faux | **GA** | — | C-041 |
| Limites de débit, plus strictes à la connexion | **GA** | — | C-042 |
| En-têtes de sécurité : CSP toujours, HSTS sous TLS | **GA** | — | C-043 |
| Organisations isolées les unes des autres, avec des sondes inter-tenants qui le vérifient | Beta | Assuré par l'application ; la sécurité au niveau des lignes de PostgreSQL n'est pas en place. | C-044 |
| Requêtes sortantes vers des adresses privées et internes bloquées (garde SSRF) | **GA** | — | C-045 |
| La production refuse de démarrer sans ses secrets | **GA** | — | C-046 |
| Identifiants d'intégration chiffrés en AES-256-GCM et non renvoyés par l'API | Beta | Aucun test ne vérifie qu'une réponse d'API les omet. | C-087 |
| SBOM CycloneDX et fichier `SHA256SUMS` avec les release candidates depuis `v1.1.0-rc.7` | Beta | Rien n'a encore montré qu'une porte de dépendances en échec bloque une version. | C-007 |

---

## Avant de choisir

Ce qui manque ou n'est pas prouvé aujourd'hui :

- **L'authentification unique (SSO) se configure par l'opérateur, pas dans le produit.** Google, GitHub, Microsoft Entra et un fournisseur d'identité SAML 2.0 se règlent par variables d'environnement. SAML n'a pas encore été essayé avec un fournisseur d'identité du commerce et n'a pas de déconnexion unique. Un compte qui a un mot de passe ne peut pas passer à un fournisseur.
- **Aucun référentiel n'a été relu par un professionnel qualifié** ([#1469](https://github.com/opendefender/Risk/issues/1469)).
- **Les artefacts de version et les images conteneur ne sont pas signés** ([#795](https://github.com/opendefender/Risk/issues/795)).
- **Les signatures de preuve sont stockées mais jamais vérifiées.** La chaîne de garde est enregistrée, mais aucun écran ne l'affiche et sa ligne de matrice attend une vérification ; le coffre inviolable est prévu ([#380](https://github.com/opendefender/Risk/issues/380)).
- **Aucun chiffre de performance n'est publié.** Du code de benchmark existe ([procédure](docs/LOAD_TESTING_PROCEDURE.md)), mais aucun résultat n'a été publié avec son matériel et sa date.

---

## Contenu de conformité

> **Reformulé, en attente de validation professionnelle.** Les descriptions des contrôles sont des reformulations, pas le texte réglementaire. Faites-les relire par un professionnel qualifié avant de vous en servir dans un audit réel ([#1469](https://github.com/opendefender/Risk/issues/1469)).

Livrer un référentiel n'est pas une certification, et OpenDefender Risk n'en détient aucune.

<details>
<summary><b>Les 18 référentiels, avec édition, nombre de contrôles et portée</b></summary>

| Référentiel | Édition | Contrôles | Portée | Clé |
|---|---|---|---|---|
| COBAC (CEMAC) — contrôle interne | R-2016/04 | 45 | Obligations de contrôle interne | `cobac` |
| COBAC (CEMAC) — risque informatique | R-2024/01 | 85 | Gestion du risque informatique et sécurité des systèmes d'information ; articles 35 et 41 non couverts, leur texte n'a pas été lu | `cobac-r-2024-01` |
| BCEAO / UEMOA — systèmes de paiement | Règlement 15/2002/CM/UEMOA | 56 | Le règlement et ses textes d'application en vigueur, dont la monnaie électronique modifiée par l'Instruction n°020 (2026) | `bceao` |
| UMOA — cybersécurité | Circulaire n°011-2026/CB/CS | 107 | Articles 4 à 46 et 49. Banques, établissements de crédit, de paiement et de monnaie électronique, compagnies financières ; pas la microfinance | `umoa-cyber-2026` |
| ANTIC (Cameroun) — cybersécurité | Loi 2010/012 | 25 | Obligations des opérateurs et des autorités de certification | `antic-cm` |
| ISO/IEC 27001 | 2022 | 93 | Contrôles de l'annexe A | `iso27001-2022` |
| ISO/IEC 27005 | 2022 | 28 | Activités du processus, clauses 5 à 10 | `iso27005-2022` |
| ISO 22301 | 2019 | 32 | Clauses 4 à 10, avec les sous-clauses de 8.2 et 8.4 | `iso22301-2019` |
| ISO 31000 | 2018 | 22 | Principes, composantes du cadre, activités du processus | `iso31000-2018` |
| NIST Cybersecurity Framework | 2.0 | 22 | Catégories (6 fonctions) | `nist-csf-2.0` |
| NIST SP 800-53 | Rev. 5 | 287 | Référentiel de base MODERATE de SP 800-53B seulement (contrôles et améliorations), pas le catalogue complet | `nist-800-53-r5` |
| CIS Critical Security Controls | 8 | 18 | Niveau famille : les 18 contrôles, pas les mesures détaillées | `cis-v8` |
| SOC 2 (Trust Services Criteria) | 2017 (rév. 2022) | 51 | Common Criteria et les critères A, C, PI, P | `soc2-tsc` |
| PCI DSS | 4.0 | 12 | Niveau famille : les 12 exigences principales, pas les sous-exigences | `pci-dss-4.0` |
| HIPAA Security Rule | 45 CFR Part 164 Subpart C | 22 | Normes administratives, physiques, techniques, organisationnelles et documentaires | `hipaa-security` |
| RGPD (UE 2016/679) | 2016 | 22 | Articles opérationnels clés seulement | `gdpr-2016-679` |
| NIS2 (UE 2022/2555) | 2022 | 77 | Art. 20, 21, 23 et l'annexe du règlement d'exécution (UE) 2024/2690 | `nis2-2022-2555` |
| DORA (UE 2022/2554) | 2022 | 105 | Paragraphes visant les entités, art. 5 à 30, et art. 45 | `dora-2022-2554` |
| SOX (Sarbanes-Oxley) | 2002 | 11 | Sept sections de la loi et quatre domaines de contrôles généraux informatiques (SEC Release 33-8810) | `sox-2002` |

</details>

---

## Vérifier par vous-même

Les niveaux suivent une seule règle : une ligne `VERIFIED` de la matrice donne GA, une ligne `PARTIAL` donne Beta. Seule notre revue `product-verifier` peut poser `VERIFIED`. Une affirmation marquée `MOCKED` ou `ABSENT` dans la matrice n'apparaît jamais ici comme existante. Dernière revue complète : 17 décembre 2026 ; les lignes C-070 à C-096 ont été ajoutées le 19 décembre.

<details>
<summary><b>Code et tests derrière chaque ligne</b></summary>

| Ligne | Code et tests |
|---|---|
| C-002 | `tests/e2e/activation.spec.ts` |
| C-003 | `backend/internal/infrastructure/repository/gorm_activation_backfill_test.go` |
| C-004 | `backend/pkg/crq/` |
| C-005 | `backend/pkg/compliance/catalog_test.go` (`TestExpectedControlCounts`) |
| C-006 | `backend/internal/scanner/collectors/` |
| C-007 | [matrice](docs/MARKETING_CLAIM_MATRIX.md) |
| C-008 | `backend/pkg/entitlements/selfhosted_test.go` |
| C-009 | `backend/internal/application/tprm/` › `score_assessment_test.go`, `public_assessment_test.go` · `backend/pkg/vendorscore/vendorscore_test.go` |
| C-010 | [matrice](docs/MARKETING_CLAIM_MATRIX.md) |
| C-011 | [matrice](docs/MARKETING_CLAIM_MATRIX.md) |
| C-012 | [matrice](docs/MARKETING_CLAIM_MATRIX.md) |
| C-013 | `backend/internal/application/risk/` › `create_risk_test.go`, `import_risks_test.go` · UI `frontend/src/features/risks/` |
| C-014 | `backend/pkg/scoring/engine.go` · `backend/pkg/scoring/scorer_test.go` (`TestCalculate_Nominal_Cases`, `TestToCriticality_Thresholds`) · `backend/internal/application/risk/open_system_risk_test.go` (`TestOpenSystemRisk_Success`) |
| C-015 | `backend/pkg/scoring/smart.go` · `backend/pkg/scoring/smart_test.go` |
| C-016 | `backend/internal/application/mitigation/` › `create_plan_usecase_test.go`, `complete_subaction_usecase_test.go` |
| C-017 | `backend/internal/application/governance/` › `governance_test.go`, `approval_ownership_test.go` |
| C-018 | `backend/internal/application/membership/` › `invitations_test.go`, `seat_quota_test.go` |
| C-019 | `backend/internal/middleware/pat_roles_test.go` (`TestPATRoles_ScopedAdminTokenFailsRoleGuards`) |
| C-020 | `backend/internal/application/automation/` › `engine_test.go`, `sla_test.go` |
| C-021 | `backend/internal/application/compliance/` › `gap_analysis_test.go`, `generate_compliance_report_test.go` |
| C-022 | `backend/internal/application/controlstatus/` › `compute_test.go` · [docs/adr/0012-control-status-engine.md](docs/adr/0012-control-status-engine.md) |
| C-023 | `backend/internal/application/controlexception/control_exception_test.go` |
| C-024 | `backend/pkg/compliance/catalog_*.go` · `backend/pkg/compliance/catalog_test.go` (`TestExpectedControlCounts`) |
| C-025 | `backend/internal/application/asset/` › `create_asset_test.go`, `topology_test.go` · UI `frontend/src/features/assets/` |
| C-026 | `backend/internal/application/vulnerability/vulnerability_test.go` · `backend/pkg/vulnprio/vulnprio_test.go` |
| C-027 | `backend/internal/handler/incident_handler_test.go` (`TestIncidentE2EFlow`, `TestIncident_CrossTenant`) · `backend/internal/application/incident/postmortem_test.go` |
| C-028 | `frontend/src/features/incidents/WarRoom.tsx` |
| C-029 | `backend/internal/infrastructure/audittrail/plugin_test.go` · `backend/internal/handler/audit_trail_e2e_test.go` (`TestAuditTrail_TamperingIsDetectedThroughTheRepository`) |
| C-030 | `backend/internal/application/complianceaudit/` › `create_audit_test.go`, `generate_remediations_test.go` |
| C-031 | `backend/internal/application/evidence/` › `usecases_test.go`, `missing_test.go` · `backend/internal/infrastructure/workers/evidence_expiry_worker_test.go` |
| C-034 | `backend/internal/application/threatintel/threatintel_test.go` |
| C-035 | `backend/pkg/cti/nvd_cpe_test.go` · `backend/internal/application/vulnerability/cti_enrich_test.go` |
| C-036 | `backend/internal/application/ai/ai_test.go` |
| C-037 | `backend/pkg/ai/factory.go` · `backend/pkg/ai/template_advisor_test.go` (`TestNewAdvisor_FallsBackToTemplateWithoutKey`) |
| C-038 | `backend/internal/auth/password_hasher.go` · `backend/internal/auth/password_hasher_test.go` (`TestArgon2id_HashAndVerifyRoundTrip`, `TestArgon2id_SaltIsRandomPerHash`) |
| C-039 | `backend/pkg/pwpolicy/` · `backend/pkg/pwpolicy/pwpolicy_test.go` |
| C-040 | `backend/pkg/auth/` · `backend/pkg/auth/jwt_test.go` (`TestValidateAccessToken_Expired`, `TestValidateAccessToken_RejectsTypedTokens`) |
| C-041 | `backend/pkg/otp/`, `backend/internal/handler/auth/` · `backend/internal/handler/auth/mfa_challenge_e2e_test.go`, `backend/internal/handler/auth/mfa_regenerate_backup_codes_e2e_test.go` |
| C-042 | `backend/internal/middleware/ratelimit.go`, `backend/internal/middleware/auth_limits.go` · `backend/internal/middleware/ratelimit_test.go`, `backend/internal/middleware/auth_limits_test.go` |
| C-043 | `backend/internal/middleware/` · `backend/internal/middleware/securityheaders_test.go` (`TestSecurityHeaders_EmitsCSP`, `TestSecurityHeaders_EmitsHSTSOverTLS`) |
| C-044 | `backend/internal/security/isolation/registry.go` · `backend/internal/security/isolation/coverage_test.go` (`TestEveryParameterisedRouteHasAnIsolationDecision`), `backend/internal/security/crosstenant/suite_test.go` |
| C-045 | `backend/pkg/netguard/` · `backend/pkg/netguard/netguard_test.go` |
| C-046 | `backend/cmd/server/` · `backend/cmd/server/production_secrets_test.go` |
| C-059 | `scripts/install.sh`, `scripts/backup.sh`, `scripts/restore.sh` · [`selfhost-install.yml`](.github/workflows/selfhost-install.yml) |
| C-060 | `helm/openrisk/` · [`helm-kind.yml`](.github/workflows/helm-kind.yml) |
| C-070 | `backend/internal/domain/asset_schema_test.go` (`TestAssetCategories_Complete`) |
| C-071 | `frontend/src/features/attackSurface/__tests__/` › `layerModel.test.ts`, `universeLayout.test.ts`, `topology.test.tsx` |
| C-072 | `backend/internal/application/vulnerability/` › `integrations_test.go`, `vulnerability_test.go` (`TestIngest_NessusFinding_NormalizesAndPrioritizes`) |
| C-073 | `backend/internal/handler/vuln_webhook_handler_test.go` (`TestParseWebhookFindings`) |
| C-074 | `backend/internal/vulnscan/livepull/livepull_test.go` · `backend/internal/application/vulnerability/livepull_test.go` |
| C-075 | `backend/internal/application/vulnerability/correlate_test.go` (`TestCorrelator_ConfidentMatchAttributes`) |
| C-076 | `backend/internal/domain/vuln_risk_rule_test.go` · `backend/internal/application/vulnerability/risk_auto_test.go` (`TestIngest_EnabledRule_CreatesAndLinks`) · `backend/internal/infrastructure/vulnrisk/creator_test.go` (`TestRiskCreator_Success`) |
| C-077 | `backend/internal/application/risk/` › `category_scope_test.go`, `compute_smart_score_test.go` |
| C-078 | `backend/internal/service/custom_field_service_test.go` (`TestCustomField_TenantIsolation`) |
| C-079 | `backend/internal/application/bulk/engine_hooks_test.go` · `backend/internal/handler/bulk_operation_handler_test.go` |
| C-080 | `backend/internal/application/evidence/usecases_test.go` (`TestCreate_LinksToSeveralControls`) |
| C-081 | `backend/pkg/compliance/crosswalks.go` · `backend/internal/application/compliance/inherited_coverage_test.go` |
| C-082 | `backend/internal/infrastructure/ctimatch/matcher.go` · `backend/internal/infrastructure/ctimatch/matcher_test.go` (`TestAutoRiskCreator_Success`) |
| C-083 | [docs/openapi.yaml](docs/openapi.yaml) |
| C-084 | `backend/internal/infrastructure/automation/notifier.go` · `backend/pkg/notify/chatops_test.go` |
| C-085 | `backend/pkg/ticketing/ticketing_test.go` · `backend/internal/application/vulnerability/ticketing_test.go` |
| C-086 | `backend/internal/application/automation/dryrun_test.go` (`TestDryRun_HasNoSideEffects`) |
| C-087 | `backend/pkg/crypto/aes.go` · `backend/internal/infrastructure/credrekey/rekey_test.go` |
| C-088 | `backend/cmd/server/health_wiring_test.go` · [docs/MONITORING_SETUP_GUIDE.md](docs/MONITORING_SETUP_GUIDE.md) |
| C-089 | `frontend/src/i18n/__tests__/parity.test.ts` |
| C-090 | `backend/internal/application/dashboard/executive_dashboard_test.go` |
| C-091 | `backend/internal/application/score/` › `get_score_test.go`, `history_test.go` |
| C-092 | `backend/internal/handler/trend_status_handler_test.go` |
| C-093 | `backend/internal/application/reportjob/report_job_usecases_test.go` |
| C-094 | `backend/internal/application/search/global_search_test.go` |
| C-096 | `backend/internal/application/risk/get_score_working_test.go` |
| C-098 | `backend/pkg/compliance/catalog_umoa_cyber_2026.go` · `backend/pkg/compliance/catalog_umoa_cyber_test.go` · `backend/pkg/onboarding/templates_test.go` (`TestSuggestedFrameworks_UMOACyberCircular`) |

</details>

`node scripts/ci/check-readme-paths.mjs` échoue quand cette page cite un chemin ou un nom de test qui n'existe pas. Il tourne sur chaque pull request.

---

## Architecture

Une API Go, un frontend React, PostgreSQL et Redis. Plusieurs organisations peuvent partager une même installation. Les décisions sont consignées dans [docs/adr/](docs/adr/).

<details>
<summary><b>Les composants, et où les trouver dans le code</b></summary>

Chaque composant est décrit à partir du code existant ; le dossier indiqué permet de le vérifier. Les lignes Événements et Workers sont en Beta (C-047, C-048) : tout n'a pas été vérifié lors de la dernière revue.

| Composant | Ce qui existe | Où |
|---|---|---|
| Frontend | React 19, TypeScript, Zustand, Tailwind, React Router ; un dossier par fonction | `frontend/src/features/`, `frontend/src/App.tsx` (routes) |
| API | API REST Go et Fiber v2 sous `/api/v1` ; handlers et middlewares (authentification, RBAC, portes de plan, limites de débit, en-têtes de sécurité) | `backend/internal/handler/`, `backend/internal/middleware/`, `backend/cmd/server/main.go` (racine de composition) |
| Domaine et cas d'usage | Entités sans import de framework ; un cas d'usage par fichier | `backend/internal/domain/`, `backend/internal/application/` |
| Moteurs partagés | Score de risque, SmartScore, quantification FAIR, référentiels de conformité, score fournisseur, droits par plan | `backend/pkg/scoring/`, `backend/pkg/crq/`, `backend/pkg/compliance/`, `backend/pkg/vendorscore/`, `backend/pkg/entitlements/` |
| PostgreSQL 16 | Une base, via des dépôts GORM ; migrations SQL versionnées. Les requêtes propres à un tenant filtrent sur `tenant_id` ; un registre des routes et une suite de sondes inter-tenants le vérifient | `migrations/`, `backend/internal/infrastructure/repository/`, `backend/internal/security/isolation/coverage_test.go`, `backend/internal/security/crosstenant/suite_test.go` |
| Redis | Cache, compteurs de limites de débit, canaux pub/sub | `backend/internal/infrastructure/redis/`, `backend/internal/middleware/ratelimit.go`, `backend/pkg/events/events.go` (noms des canaux) |
| Événements | Pub/sub Redis entre l'API et les workers ; une outbox transactionnelle dans PostgreSQL relayée aux navigateurs par Server-Sent Events. Aucun broker de messages externe | `backend/pkg/events/`, `backend/internal/application/realtime/outbox_relay_test.go`, [docs/adr/0010-realtime-transactional-outbox.md](docs/adr/0010-realtime-transactional-outbox.md) |
| Workers | Tâches de fond lancées dans le processus du serveur : recalcul des scores, scans, relances, expirations, rapports, relais de l'outbox, rétention | `backend/internal/infrastructure/workers/` |
| Intégrations | Collecteurs d'actifs, ticketing, recherches OSV et NVD, e-mail ; les requêtes sortantes passent par une garde SSRF | `backend/internal/scanner/collectors/`, `backend/pkg/ticketing/`, `backend/internal/infrastructure/osv/`, `backend/pkg/netguard/` |
| IA | Une interface `Advisor` : un assistant adossé à Anthropic quand `ANTHROPIC_API_KEY` est défini, un assistant déterministe sinon | `backend/pkg/ai/`, `backend/internal/application/ai/` |

La sécurité au niveau des lignes de PostgreSQL est proposée, pas implémentée
([docs/adr/0011-postgres-row-level-security.md](docs/adr/0011-postgres-row-level-security.md)).
Décisions d'architecture : [docs/adr/](docs/adr/).

</details>

---

## Feuille de route

Rien dans cette section n'est disponible aujourd'hui. Le statut par module est dans
[ROADMAP.md](ROADMAP.md) ; le travail est suivi dans les jalons GitHub :

- [v1.0 — Launch](https://github.com/opendefender/Risk/milestone/21) : apportera l'enregistrement de la revue des référentiels ([#1469](https://github.com/opendefender/Risk/issues/1469)).
- [trust-v1](https://github.com/opendefender/Risk/milestone/11) : signera les artefacts de version et les images ([#795](https://github.com/opendefender/Risk/issues/795)).
- [Release 1.4 — Evidence Fabric](https://github.com/opendefender/Risk/milestone/15) : ajoutera le coffre de preuves inviolable ([#380](https://github.com/opendefender/Risk/issues/380)).
- [Release 1.5 — Governed AI](https://github.com/opendefender/Risk/milestone/16)
- [Release 1.6 — IT-native & Ecosystem](https://github.com/opendefender/Risk/milestone/17)

Une comparaison avec d'autres éditeurs GRC sera publiée avec
[#406](https://github.com/opendefender/Risk/issues/406) ; ce README n'en contient aucune.

---

## Documentation

| Document | Objet |
|---|---|
| [docs/SELF_HOSTING.md](docs/SELF_HOSTING.md) | Installer, mettre à jour et sauvegarder une instance auto-hébergée |
| [docs/LOCAL_DEVELOPMENT.md](docs/LOCAL_DEVELOPMENT.md) | Environnement de développement |
| [docs/KUBERNETES_DEPLOYMENT.md](docs/KUBERNETES_DEPLOYMENT.md) | Déploiement Kubernetes |
| [docs/API_REFERENCE.md](docs/API_REFERENCE.md) | Référence de l'API |
| [docs/PRICING.md](docs/PRICING.md) | Plans hébergés et droits d'une installation auto-hébergée |
| [docs/MARKETING_CLAIM_MATRIX.md](docs/MARKETING_CLAIM_MATRIX.md) | Chaque affirmation publique avec sa preuve |
| [docs/adr/](docs/adr/) | Décisions d'architecture |

Ces documents sont rédigés en anglais.

---

## Licence

Le cœur est open source sous **AGPL-3.0** : vous pouvez l'auto-héberger, l'étudier, le modifier et le redistribuer. Les modules Enterprise Edition (assistant IA, automatisation, collecteurs de découverte, interrogation des scanners, ticketing, Slack et Teams, connexion OAuth2) ne sont pas open source, mais vous pouvez les auto-héberger gratuitement pour votre propre organisation.

| | Quoi | Couvre |
|---|---|---|
| 1 | Ce que l'AGPL permet à tous : utiliser, étudier, modifier, partager, vendre et héberger | Le cœur |
| 2 | Ce que vous pouvez auto-héberger gratuitement, pour votre propre organisation, sans plafond | Le cœur et les modules Enterprise Edition |
| 3 | Ce qui demande un accord commercial : revendre les modules, en transmettre des copies ou les fournir à d'autres comme service (exceptions dans `LICENSE.commercial`) | Les modules Enterprise Edition |

En auto-hébergement, les réponses d'IA rédigées par un modèle demandent votre propre compte chez le fournisseur et votre propre clé d'API ; sans clé, des gabarits intégrés répondent. [`LICENSING.md`](LICENSING.md) (en anglais) explique chaque cas.

<details>
<summary><b>Les trois licences en détail</b></summary>

OpenDefender Risk est **open-core** :

- **Community Edition** (la plateforme GRC de base) — **GNU AGPL v3.0** ([`LICENSE`](LICENSE)).
  Libre d'auto-héberger, d'étudier, de modifier et de redistribuer. La clause réseau de
  l'AGPL impose à quiconque exploite un cœur **modifié** comme service hébergé d'en
  proposer le code source à ses utilisateurs.
- **Enterprise Edition** (les modules cités plus haut) — **OpenRisk Commercial License**
  ([`LICENSE.commercial`](LICENSE.commercial)). Pas open source. Gratuite en auto-hébergement
  interne ; la revendre ou l'héberger pour des tiers demande un accord commercial.
- **Le design system** (`frontend/design-system/` et `frontend/src/shared/ds/`)
  — **Apache License 2.0** ([`frontend/design-system/LICENSE`](frontend/design-system/LICENSE)).
  Volontairement permissive : les tokens et primitives sont faits pour être copiés et
  étendus, y compris par du code commercial. L'attribution figure dans
  [`NOTICE`](frontend/design-system/NOTICE). Apache-2.0 n'accorde aucun droit de
  marque : les noms et logos OpenRisk et OpenDefender ne sont pas couverts.

Les fichiers source déclarent leur édition par leur en-tête `SPDX-License-Identifier`
(`AGPL-3.0-only`, `LicenseRef-OpenRisk-Commercial` ou `Apache-2.0`). La frontière qui
fait foi entre les trois est [`LICENSING.md`](LICENSING.md).

Licences commerciales : **licensing@opendefender.app**

</details>

---

## Contribuer et obtenir de l'aide

- Contribuer : [CONTRIBUTING.md](CONTRIBUTING.md)
- Bogues et demandes : [issues GitHub](https://github.com/opendefender/Risk/issues)
- Discussions : [discussions GitHub](https://github.com/opendefender/Risk/discussions)
- Signalement de sécurité : [SECURITY.md](SECURITY.md)
