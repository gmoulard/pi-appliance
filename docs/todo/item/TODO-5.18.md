# TODO-5.18 — Mise à jour du socle par la ligne de commande (demande de l'utilisateur du 2026-11-21) : `pia update` (dernière version du canal), `pia update list` (versions publiées), `pia update <version>` …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-7
- **Dépend de** : aucune

## Objectif

Mise à jour du socle par la ligne de commande (demande de l'utilisateur du 2026-11-21) : `pia update` (dernière version du canal), `pia update list` (versions publiées), `pia update <version>` (plus récente ou plus ancienne, avec confirmation) ; par l'API de la console (`GET api/updates/versions`, `POST api/updates/appliance` avec `{"version"}`), avancement affiché, retour à l'ancienne version en cas d'échec (5.2, 9.2) ; tests Go ; à vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : `pia update`, `pia update list` et retour à une version plus ancienne, services gardés.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
