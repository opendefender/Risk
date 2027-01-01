# Cycle de vie d'un risque

> Ce document décrit **le seul** cycle de vie d'un risque dans OpenRisk : les états,
> ce qui autorise de passer de l'un à l'autre, et ce qui bloque quand ça bloque.
> Il fait autorité — le backend refuse toute transition qui n'y figure pas.

## Pourquoi un seul cycle de vie

Jusqu'à la migration `0045`, **deux** champs prétendaient chacun dire où en était un
risque, sans que rien ne les réconcilie :

| Champ | Vocabulaire |
|---|---|
| `status` | `open` · `in_progress` · `mitigated` · `accepted` · `closed` (+ un jeu hérité en majuscules) |
| `lifecycle_phase` | ISO 31000 : `identified` · `analyzed` · `evaluated` · `treated` · `monitored` · `closed` |

Un risque pouvait donc afficher « traité » tout en étant en phase « traitement », avec
**aucune mitigation terminée**. C'est le bug « cycle de vie flou ».

Désormais, **`lifecycle_state` est la seule source de vérité écrite**. `status` et
`lifecycle_phase` sont **dérivés** à chaque écriture (`domain.Risk.SetState`) et
conservent leurs colonnes : tous les filtres, pastilles et tableaux de bord
existants continuent de fonctionner, mais plus personne ne peut les faire diverger.

## Le graphe

```mermaid
stateDiagram-v2
    direction LR

    [*] --> DRAFT

    DRAFT --> IDENTIFIED
    IDENTIFIED --> ASSESSED
    ASSESSED --> TREATMENT_PLANNED
    TREATMENT_PLANNED --> IN_TREATMENT : ⚠️ ≥ 1 mitigation active
    TREATMENT_PLANNED --> ASSESSED : ré-évaluer

    IN_TREATMENT --> MITIGATED : ⚠️ mitigations terminées ou annulées avec motif
    IN_TREATMENT --> RESIDUAL_ACCEPTED : ⚠️ approbation Gouvernance validée
    IN_TREATMENT --> TREATMENT_PLANNED : replanifier

    MITIGATED --> CLOSED
    RESIDUAL_ACCEPTED --> CLOSED
    MITIGATED --> IN_TREATMENT : la mesure n'a pas tenu
    RESIDUAL_ACCEPTED --> IN_TREATMENT : on retraite finalement

    IDENTIFIED --> CLOSED : ⚠️ motif + deux accords
    ASSESSED --> CLOSED : ⚠️ motif + deux accords
    TREATMENT_PLANNED --> CLOSED : ⚠️ motif + deux accords
    IN_TREATMENT --> CLOSED : ⚠️ motif + deux accords

    CLOSED --> REOPENED
    REOPENED --> ASSESSED
    REOPENED --> TREATMENT_PLANNED
    REOPENED --> IN_TREATMENT
    REOPENED --> CLOSED : ⚠️ motif + deux accords
```

⚠️ = transition **gardée** : le serveur vérifie une condition avant de l'autoriser.

## Les états

| État | Signification | `status` dérivé | `lifecycle_phase` dérivée |
|---|---|---|---|
| `draft` | Saisi, pas encore versé au registre | `DRAFT` | `identified` |
| `identified` | Au registre, contexte décrit | `open` | `identified` |
| `assessed` | Probabilité × impact chiffrés | `open` | `analyzed` |
| `treatment_planned` | Une stratégie de traitement est choisie | `open` | `evaluated` |
| `in_treatment` | Le travail de mitigation est en cours | `in_progress` | `treated` |
| `residual_accepted` | Le risque résiduel est formellement accepté | `accepted` | `monitored` |
| `mitigated` | Le traitement est terminé | `mitigated` | `monitored` |
| `closed` | Résolu / sans objet | `closed` | `closed` |
| `reopened` | Revenu après clôture | `open` | `identified` |

## Les quatre gardes

Elles sont appliquées **côté serveur**, dans
`internal/application/risk/transition_state.go`. Ce n'est pas un détail : elles
étaient auparavant « appliquées » par un frontend qui proposait les boutons qu'il
voulait — c'est ainsi qu'un risque a pu devenir `MITIGATED` avec deux sous-actions
encore ouvertes.

### 1. `IN_TREATMENT` exige ≥ 1 mitigation active

Sans elle, « en traitement » est une affirmation sans rien derrière. Une mitigation
`CANCELLED` ne compte pas.

> *Ce risque n'a aucune mitigation active. Créez-en une avant de démarrer le traitement.*

### 2. `MITIGATED` exige que chaque mitigation soit terminée, ou annulée avec un motif

**Toutes** les mitigations du risque, pas seulement une :

- avec des sous-actions, une mitigation est terminée quand elles le sont toutes ;
- sans sous-action, elle est terminée quand son statut est `DONE`. Une mitigation
  « En cours » à 50 % bloque donc le passage ;
- une mitigation `CANCELLED` ne bloque plus si son annulation porte un motif
  (`cancel_reason`). Une annulation faite avant cette règle, sans motif, le demande.

Il faut au moins une mitigation terminée : un risque dont tout a été annulé n'est
pas traité.

> *La mitigation « Chiffrer les sauvegardes » n'est pas terminée (50 %).*

### 3. `RESIDUAL_ACCEPTED` exige une approbation Gouvernance validée

Accepter un risque résiduel est une décision, pas une liste déroulante. Il faut une
`ApprovalRequest` de type `risk_acceptance` portant sur ce risque et **approuvée**.
Une demande encore en attente n'est pas une approbation — le message la nomme pour
qu'on sache laquelle relancer.

La demande part de la fiche du risque, avec **Accepter le risque** : motif, durée,
mesures compensatoires et approbateur proposé. Le reste est rempli par le serveur.

- **Qui approuve.** Chaque organisation est créée avec un circuit : le responsable du
  risque, puis le RSSI. Il se modifie ou se supprime dans Gouvernance. Une organisation
  qui avait déjà un circuit pour l'acceptation garde le sien.
- **Toujours une deuxième personne.** Personne n'approuve sa propre demande. Si le
  responsable ou le RSSI fait la demande, elle vaut son accord et l'autre approuve. Sans
  RSSI, un administrateur signe à sa place. Si personne d'autre ne peut approuver, la
  demande est refusée et le message dit qui nommer.
- **La durée est obligatoire**, plafonnée par l'organisation, et commence à l'approbation.
- **Le dernier accord fait avancer le risque** vers `RESIDUAL_ACCEPTED`. Si le risque a
  changé d'étape entre-temps, l'accord est conservé et le risque ne bouge pas.
- Une seule demande à la fois par risque. Celui qui l'a faite peut la retirer.

À l'approche de l'échéance, le responsable est prévenu. À l'échéance, le risque est
rouvert pour réévaluation.

> *La demande d'approbation `a1b2c3d4` est encore en attente. Le risque résiduel ne peut être accepté qu'une fois validé par la Gouvernance.*

### 4. `CLOSED` exige un traitement terminé, ou un motif et deux accords

Un risque traité se clôture directement : `MITIGATED` avec au moins une mitigation terminée,
ou `RESIDUAL_ACCEPTED`, et dans les deux cas sans mitigation en suspens. Tout autre risque peut être clôturé plus tôt, parce que c'est un
doublon ou qu'il est sans objet, à ces conditions :

1. Le responsable du risque ou le RSSI demande la clôture et donne le motif.
2. L'autre approuve. **Le risque reste ouvert en attendant.**
3. Ce sont toujours deux personnes différentes. Si le responsable est aussi le seul
   RSSI, la demande désigne un second approbateur.
4. Sans responsable ou sans RSSI, la demande est refusée et le message dit qui nommer.

Le responsable et les rôles sont relus au moment de l'accord. Si le risque a changé
d'étape ou de responsable, la demande n'est plus valable et il faut en refaire une.

Le motif, les deux personnes, les dates et le score à la clôture restent affichés sur
le risque clôturé et sont inscrits dans la piste d'audit.

La même règle s'applique à `PATCH /risks/:id` et aux actions groupées : un statut
« Traité » ou « Clôturé » y passe les mêmes contrôles. `POST /bulk-operations` refuse ces
statuts. Une règle d'automatisation ne marque pas « Traité » un risque dont une mitigation
est encore ouverte, ou dont toutes les mitigations ont été annulées. Un risque clos se rouvre
avant tout changement de statut, y compris par action groupée.

### Une garde non vérifiable **bloque**

Si la source qui répond à une garde est indisponible, la transition est **refusée**,
pas supposée. Dans un outil de sécurité, l'échec honnête est l'échec sûr.

## L'API

### `POST /api/v1/risks/:id/transition`

```jsonc
{ "to": "in_treatment", "comment": "plan validé en comité" }
```

- `to` : l'état cible. Les majuscules du schéma (`IN_TREATMENT`) sont acceptées.
- `comment` : optionnel, ≤ 1000 caractères, versé à la piste d'audit.
- Les anciennes clés `phase` / `note` restent acceptées et sont traduites vers
  l'état correspondant (la route préexiste à ce changement).

Réponses :

| Code | Quand |
|---|---|
| `200` | Transition appliquée ; le risque complet est renvoyé |
| `400` | Arête inexistante, état inconnu, no-op, **ou garde non satisfaite** (le message *est* le blocage) |
| `404` | Risque inconnu **ou appartenant à un autre tenant** |
| `409` | Le risque a changé pendant le traitement (`code: risk_changed`) : rechargez-le et recommencez |
| `500` | Le changement n'a pas pu être enregistré : **rien n'a été modifié** |

### Accepter un risque

- `GET /api/v1/risks/:id/acceptance` : ce qui manque pour demander, qui signerait, qui
  peut être proposé, la demande en attente.
- `POST /api/v1/risks/:id/acceptance` : `{ "reason": "…", "months": 6,
  "compensating_measures": "…", "proposed_approver_id": "…" }`. `201` renvoie la demande ;
  `400` si un champ ou un approbateur manque, `409` (`acceptance_pending`) si une demande
  attend déjà.

### Clôturer un risque non traité

- `GET /api/v1/risks/:id/closure` : la clôture est-elle soumise à accord, qui manque,
  la demande en cours, ce que l'appelant peut faire. Sur un risque clôturé : la demande
  qui l'a clôturé.
- `POST /api/v1/risks/:id/closure` : `{ "reason": "Doublon", "second_approver_id": "…" }`.
  `second_approver_id` ne sert que si le responsable est aussi le seul RSSI.
- `POST /api/v1/risks/:id/closure/decide` :
  `{ "request_id": "…", "decision": "approve" | "reject" | "withdraw", "comment": "…" }`.

| Code | Quand |
|---|---|
| `400` | Motif absent, personne à nommer d'abord, ou risque qui n'a pas besoin de demande |
| `403` | L'appelant n'est ni responsable ni RSSI, ou approuve sa propre demande |
| `404` | Risque ou demande inconnus, ou d'un autre tenant |
| `409` | Demande déjà en cours (`closure_pending`), plus valable (`closure_stale`), ou risque modifié (`risk_changed`) |

### La piste d'audit

Chaque transition faite par cette route, acceptation du risque résiduel ou
reconduction (`POST /api/v1/risks/:id/acceptance/renew`) laisse **une seule** entrée dans la
piste d'audit chaînée (`GET /api/v1/governance/audit-events`) : l'acteur, l'ancien
et le nouvel état, le commentaire s'il y en a un, et pour une acceptation
l'approbateur, la demande d'approbation, la date et l'échéance.

L'entrée est écrite dans la même transaction que le risque. Si elle ne peut pas
l'être, la demande échoue : le risque reste tel quel et le responsable n'est pas
prévenu.

### `GET /api/v1/risks/:id/transitions`

Ce que rend `<LifecycleStepper>` : l'état courant, l'étape suivante naturelle, et
**toutes** les cibles atteignables — y compris celles qui sont bloquées, avec la
raison. Les options bloquées sont **renvoyées plutôt que masquées** : un utilisateur
qui ne voit pas l'étape suivante n'a aucun moyen d'apprendre ce qu'il doit faire.

```jsonc
{
  "current": "in_treatment",
  "current_label": "En traitement",
  "next": "mitigated",
  "next_label": "Traité",
  "blocked_reason": "2 sous-action(s) restante(s) sur la mitigation MIT-14",
  "step_index": 4,
  "step_count": 7,
  "options": [
    {
      "to": "mitigated",
      "label": "Traité",
      "allowed": false,
      "reason": "2 sous-action(s) restante(s) sur la mitigation MIT-14",
      "guard": "subactions_complete",
      "is_forward": true
    },
    {
      "to": "residual_accepted",
      "label": "Risque résiduel accepté",
      "allowed": false,
      "reason": "L'acceptation du risque résiduel exige une approbation Gouvernance validée. Soumettez-en une d'abord.",
      "guard": "governance_approval",
      "is_forward": true
    },
    { "to": "treatment_planned", "label": "Traitement planifié", "allowed": true, "is_forward": false }
  ]
}
```

Le champ `guard` sert à proposer **la bonne sortie** (ouvrir la mitigation, soumettre
l'approbation) au lieu d'une impasse.

## Migration des données existantes

`0045` renseigne `lifecycle_state` à partir des deux anciens champs. **Le `status`
l'emporte sur la phase** quand ils se contredisent : une résolution (« mitigated »,
« accepted », « closed ») est une affirmation plus forte qu'une phase, et c'est celle
sur laquelle les utilisateurs ont agi dans l'interface.

La migration **re-dérive ensuite** `status` et `lifecycle_phase` depuis l'état
calculé : les lignes qui se contredisaient avant cessent de se contredire après.
C'est le seul endroit où l'incohérence historique est réparée ; ensuite, `SetState`
les maintient alignés.

Le `down.sql` supprime la colonne mais **ne restaure pas** l'incohérence : ce serait
une régression, pas un retour arrière.

## Où c'est dans le code

| Quoi | Où |
|---|---|
| États, arêtes, gardes, dérivations | `backend/internal/domain/risk_state.go` |
| Application des gardes, API des transitions | `backend/internal/application/risk/transition_state.go` |
| Adaptateurs des gardes (mitigations, approbations) | `backend/cmd/server/lifecycle_wiring.go` |
| Routes | `POST /risks/:id/transition`, `GET /risks/:id/transitions` (`cmd/server/main.go`) |
| Demande d'acceptation | `backend/internal/domain/risk_acceptance_request.go`, `backend/internal/application/governance/request_acceptance.go`, `frontend/src/features/risks/AcceptRisk.tsx` |
| Clôture à deux accords | `backend/internal/application/risk/{closure_guard,request_closure,decide_closure,closure_view}.go`, `frontend/src/features/risks/ClosurePanel.tsx` |
| Tests du graphe (produit croisé complet) | `backend/internal/domain/risk_state_test.go` |
| Tests des gardes | `backend/internal/application/risk/transition_state_test.go` |
| Stepper | `frontend/src/features/risks/LifecycleStepper.tsx` |
