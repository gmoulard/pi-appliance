# TODO-2.97 — DokuWiki : les comptes du Pi y existent dès l'installation (demande de l'utilisateur du 2026-12-03)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-26
- **Dépend de** : TODO-2.86. **Fait le 2026-12-03** (spécification 6.3) : greffon « Comptes du Pi » (`authpiappliance`, sur `authplain`, dans le manifeste) qui croit `Remote-User`, `Remote-Email` et `Remote-Groups` de la vérification d'accès de la console seulement quand `PI_COMPTES_DU_PI` est à `true` (posé par la console pour l'accès « Les personnes qui ont un compte sur ce Pi », rien pour « Tout le monde » et « La maison seulement », réécrit au changement d'accès, `internal/services/dokuwiki.go`) ; compte du wiki créé au premier passage, administrateur du wiki pour un administrateur du Pi ; compte `admin` du wiki par `doku.php?do=login`. Essayé sous Docker (comptes créés, en-têtes forgés ignorés sans `PI_COMPTES_DU_PI`, connexion `admin` par le formulaire) ; test Go `TestDokuWikiAccounts`. Un DokuWiki installé avant doit être mis à jour. Reste : essai sur un vrai Pi

## Objectif

DokuWiki : les comptes du Pi y existent dès l'installation (demande de l'utilisateur du 2026-12-03). Aujourd'hui seul le compte `admin` de DokuWiki est créé (`users.auth.php`) : une personne du Pi passe la connexion de la console (service « Les personnes qui ont un compte sur ce Pi ») puis doit avoir un second compte dans le wiki.

## Critères d'acceptation

essai sous Docker (en-têtes posés par un Traefik de test, refusés venant d'ailleurs) ; sur un vrai Pi, un compte du Pi ouvre le wiki déjà connecté sous son nom et peut écrire, un administrateur du Pi administre le wiki, le compte `admin` du wiki marche toujours.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
