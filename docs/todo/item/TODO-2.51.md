# TODO-2.51 — Action GitHub qui met à jour le catalogue publié `docs/static/pi-appliance-<MD5>.json` et son index quand c'est nécessaire : workflow « Catalogue » (`.github/workflows/catalog.yml`) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-8
- **Dépend de** : aucune

## Objectif

Action GitHub qui met à jour le catalogue publié `docs/static/pi-appliance-<MD5>.json` et son index quand c'est nécessaire : workflow « Catalogue » (`.github/workflows/catalog.yml`), à chaque push sur `main` qui touche la marketplace, commit seulement si le catalogue change (spécification 6.1). À vérifier au premier passage sur GitHub (droit d'écriture du workflow, publication du site qui suit).

## Critères d'acceptation

premier passage du workflow « Catalogue » réussi sur GitHub : commit du catalogue fait par le workflow, site republié.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
