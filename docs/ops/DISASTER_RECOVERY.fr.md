# Déclaration de reprise après sinistre

[English version](DISASTER_RECOVERY.md)

Cette page répond à une question : si une instance OpenRisk est perdue, combien
de données peut-on perdre, et en combien de temps le service revient-il ? Elle
s'adresse au RSSI ou au responsable conformité d'un client, et à un auditeur.
Décidé en D-142 (#1631).

## Objectifs

| | Objectif | Statut |
|---|---|---|
| **RPO** (données que l'on peut perdre) | **24 heures** | Objectif. Découle de la sauvegarde nocturne. |
| **RTO** (délai de retour du service) | **8 heures** | Objectif. Pas encore mesuré (#488). |
| **Conservation des sauvegardes** | **30 jours** (les 3 archives les plus récentes sont toujours gardées) | Réglée par `BACKUP_RETENTION_DAYS` et `BACKUP_KEEP_MIN`. |

Ce sont des objectifs, pas des engagements. Ils deviennent des valeurs mesurées
quand un rapport de restauration daté existe (#488, exercice de restauration
#1630) ; ce rapport les remplace alors dans le tableau
[Dernière mesure](#dernière-mesure). Il n'y a ni SLA ni engagement de
disponibilité (D-136).

Ils couvrent la perte d'une instance entière :

- une installation auto-hébergée Docker Compose qui exécute la sauvegarde
  nocturne décrite dans [SELF_HOSTING.md](../SELF_HOSTING.md#backup--restore)
  et l'envoie hors de la machine ;
- l'instance hébergée, une fois provisionnée sur ces mêmes scripts (#1591).
  Elle n'est pas provisionnée aujourd'hui.

## D'où viennent les objectifs

**RPO 24 h.** `scripts/backup-schedule.sh install` lance `scripts/backup.sh`
chaque jour à 02:00 UTC. Une perte juste avant l'exécution suivante fait perdre
au plus les 24 heures écoulées depuis l'archive précédente. Cela ne vaut que si
la dernière archive a quitté la machine : `BACKUP_PUSH_CMD` la copie hors site,
et `backup.sh` refuse d'envoyer une archive non chiffrée
(`BACKUP_AGE_RECIPIENT`). Une installation qui garde ses archives sur la seule
machine qu'elle sauvegarde les perd avec elle.

Une exécution manquée ou en échec allonge l'écart. `scripts/backup-status.sh`
sort en erreur quand la dernière sauvegarde réussie a plus de 26 heures (une
exécution nocturne plus deux heures de marge) : une supervision peut alerter
dessus.

**RTO 8 h.** Le temps de provisionner une machine de remplacement avec Docker,
de cloner le dépôt, de déchiffrer la dernière archive hors site avec la clé
privée age, d'exécuter `scripts/restore.sh` et de vérifier que le service
répond. Personne n'a chronométré cette séquence de bout en bout. La valeur reste
un objectif tant que #488 ne l'a pas mesurée.

## Ce que contient une sauvegarde

`scripts/backup.sh` écrit une archive, chiffrée avec age quand
`BACKUP_AGE_RECIPIENT` est renseigné :

| Données | Dans l'archive sous | Contrôle à la restauration |
|---|---|---|
| Base de données : risques, contrôles, actifs, utilisateurs et réglages de chaque tenant | `database.sql` (pg_dump) | Chargée par `restore.sh` ; toute erreur l'arrête |
| Journal d'audit | Inclus dans `database.sql` : la chaîne d'audit est stockée en base | Restauré avec la base. `restore.sh` ne revérifie pas sa chaîne d'empreintes ; `restore-drill.sh` la vérifie pour chaque tenant |
| Fichiers de preuve et exports générés | `uploads.tgz` (tout `/app/uploads`) | Chaque fichier contre `uploads.sha256` |
| Secrets : clés de signature des jetons, clés MFA, des identifiants de scan et d'empreinte d'audit | `secrets/` (clés de signature) et `.env` (les autres clés et les réglages) | Recopiés tels quels |
| Lignes par tenant de chaque table qui a un `tenant_id` | `row-counts.tsv`, compté sur `database.sql` au moment de la sauvegarde | Comparé à la base restaurée par `restore-drill.sh` |

## Exercice de restauration

`scripts/restore-drill.sh <archive>` restaure une archive dans un projet Docker
Compose jetable qui lui est propre (sa base, ses volumes et son réseau, aucun port
publié), jamais dans la pile en service, et refuse de tourner sous le nom du projet
en service. Il vérifie, dans cet ordre, et s'arrête au premier échec :

1. pour chaque table qui a un `tenant_id`, les lignes par tenant correspondent à
   `row-counts.tsv` ;
2. le SHA-256 de chaque fichier de preuve correspond à son `content_hash` (les
   anciens fichiers sans empreinte sont comptés et listés) ;
3. la chaîne d'audit de chaque tenant se vérifie, avec le même code que
   `GET /governance/audit-events/verify` ;
4. chaque fichier téléversé correspond à `uploads.sha256`.

Il écrit `backups/drill-<date>.md` avec l'heure de début et de fin, le nom et la
taille de l'archive et la durée de restauration en secondes, puis supprime tout ce
qu'il a créé, en cas de succès comme d'échec. Une archive chiffrée se déchiffre
d'abord avec `age -d`, comme pour `restore.sh`. La CI le lance à chaque changement
de ces scripts (`scripts/ci/restore-drill-proof.sh`, un scénario par critère de
#1630) et garde les rapports comme artefact. Sa durée sur le petit jeu de données
de la CI n'est pas le RTO : #488 la mesure sur un volume de production.

## Procédure de restauration

Les commandes et leurs options sont dans
[SELF_HOSTING.fr.md, Sauvegarde et restauration](../SELF_HOSTING.fr.md#sauvegarde-et-restauration) ;
la planification nocturne, le chiffrement et l'envoi hors site sont détaillés
dans [SELF_HOSTING.md](../SELF_HOSTING.md#backup--restore) (en anglais). En bref, déchiffrez l'archive sur la nouvelle machine avec la clé privée
(`age -d -i openrisk-backup.key -o openrisk-backup.tar.gz openrisk-backup-<horodatage>.tar.gz.age`),
puis :

```bash
./scripts/restore.sh openrisk-backup.tar.gz
curl -fsS http://localhost:8080/api/v1/health
```

`scripts/restore.sh` écrase la base, les secrets et le `.env`, restaure les
fichiers déposés, vérifie chacun contre son SHA-256 et relance la pile. Toute
étape en échec l'arrête avec un code de sortie non nul.

## Ce qui n'est pas couvert

- **Redis.** C'est un cache, il n'est pas sauvegardé. Il contient les compteurs
  de limitation de débit et de verrouillage, les verrous et aperçus de scan, des
  résultats mis en cache et la liste des jetons d'accès révoqués à la
  déconnexion. Après une restauration, tout cela repart à vide : les compteurs
  sont remis à zéro, et un jeton révoqué peu avant la perte n'y figure plus. Un
  jeton d'accès vit 15 minutes (`backend/internal/auth/token.go`) : un jeton
  révoqué avant la perte a expiré quand une restauration de plusieurs heures se
  termine.
- **Les données écrites après la dernière archive hors site.** Jusqu'à
  24 heures, davantage si une exécution a été manquée.
- **La restauration à un instant donné.** Une restauration ramène l'instance au
  moment d'une archive, pas à une minute choisie.
- **La restauration d'un seul tenant.** Une restauration remplace l'instance
  entière, tous les tenants à la fois. Une organisation ne peut pas être
  ramenée en arrière seule.
- **Le multi-région ou la bascule sur une instance de secours.** Il y a une
  instance et aucune réplique.
- **Les installations Kubernetes et Helm.** Les scripts de sauvegarde pilotent
  la pile Docker Compose de `deploy/selfhost/`. Un déploiement Helm repose sur
  les sauvegardes de base et de volumes de l'exploitant, que cette déclaration
  ne couvre pas.
- **La perte de la clé privée age.** Les archives sont chiffrées pour elle ;
  sans elle, elles sont illisibles. Elle est gardée hors du serveur à dessein,
  et sa garde incombe à l'exploitant.
- **La conservation hors site.** L'élagage à 30 jours s'applique au dossier
  local `backups/`. Ce que garde la destination hors site, et combien de temps,
  dépend de ce stockage.
- **Les données de supervision** (Prometheus, Grafana, Loki), si elles sont
  déployées.

## Correspondance ISO 27001 et SOC 2

| Contrôle | Ce que fournit OpenRisk | Où |
|---|---|---|
| ISO 27001:2022 A.5.29, sécurité de l'information pendant une perturbation | Les archives sont chiffrées avant de quitter la machine ; un envoi en clair est refusé. La restauration revérifie l'empreinte de chaque fichier de preuve. | `scripts/backup.sh`, `scripts/restore.sh`, `deploy/selfhost/backup.env.example` |
| ISO 27001:2022 A.5.30, préparation des TIC à la continuité d'activité | Objectifs de reprise fixés (cette page). Une planification nocturne, une sonde de fraîcheur pour l'alerte, et un aller-retour sauvegarde-restauration exécuté par la CI à chaque modification de ces scripts. Reprise chronométrée : pas encore (#488). | `scripts/backup-schedule.sh`, `scripts/backup-status.sh`, `.github/workflows/selfhost-install.yml`, `scripts/ci/selfhost-backup-proof.sh` |
| SOC 2 A1.2, infrastructure de sauvegarde et de reprise | Sauvegardes nocturnes, chiffrées, conservées et envoyées hors site. | `scripts/backup.sh`, `scripts/backup-schedule.sh`, `docs/SELF_HOSTING.md` |
| SOC 2 A1.3, test du plan de reprise | Partiel : la CI restaure une sauvegarde sur une pile détruite et lance l'exercice de restauration dans une pile jetable, avec contrôle des lignes, des preuves et des chaînes d'audit. Pas encore d'exercice chronométré sur un volume de production (#488). | `scripts/ci/selfhost-backup-proof.sh`, `scripts/restore-drill.sh`, `scripts/ci/restore-drill-proof.sh` |

## Dernière mesure

| Date | Quoi | Durée | Rapport |
|---|---|---|---|
| 2026-12-17 | Aller-retour sauvegarde-restauration en CI sur une pile jetable : archive chiffrée, `down -v`, restauration, contrôle de santé. Petit jeu de données de CI. Il prouve que les scripts fonctionnent, pas le RTO. | non chronométré | [exécution 50009103738](https://github.com/opendefender/Risk/actions/runs/50009103738) (`.github/workflows/selfhost-install.yml`) |
| — | Restauration chronométrée d'une instance entière | non mesuré | #488 |

Quand #488 produira un rapport de restauration daté, son RTO et son RPO mesurés
iront dans ce tableau et remplaceront les objectifs ci-dessus.
