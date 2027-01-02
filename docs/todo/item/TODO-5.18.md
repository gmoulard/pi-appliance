# TODO-5.18 — Mise à jour du socle par la ligne de commande (demande de l'utilisateur du 2026-11-21) : `pia update` (dernière version du canal), `pia update list` (versions publiées), `pia update <version>` …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-7
- **Dépend de** : aucune

## Objectif

Mise à jour du socle par la ligne de commande (demande de l'utilisateur du 2026-11-21) : `pia update` (dernière version du canal), `pia update list` (versions publiées), `pia update <version>` (plus récente ou plus ancienne, avec confirmation) ; par l'API de la console (`GET api/updates/versions`, `POST api/updates/appliance` avec `{"version"}`), avancement affiché, retour à l'ancienne version en cas d'échec (5.2, 9.2) ; tests Go ; à vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : `pia update`, `pia update list` et retour à une version plus ancienne, services gardés.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
