# TODO-2.88 — Préparer une carte SD : choisir la version à copier parmi les versions disponibles (spécification 4 ; demande de l'utilisateur relevée le 2026-12-02)

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-22
- **Dépend de** : TODO-2.83

## Objectif

Préparer une carte SD : choisir la version à copier parmi les versions disponibles (spécification 4 ; demande de l'utilisateur relevée le 2026-12-02). Réalisé le 2026-12-02 : liste « Version à copier » dans la carte « Préparer une carte SD » de « Mon Pi », affichée dès que deux versions ont une image ; versions du canal des mises à jour du Pi qui ont une image `*.img.xz` et son `.sha256`, la plus récente en premier et choisie par défaut ; carte trop petite pour la version choisie refusée ; version absente ou hors canal refusée par l'API (`unknown-version`). `sdcard.availableImages`, `Manager.StartVersion`, champ `images` de `GET api/sdcard`, champ `version` de `POST api/sdcard/write` ; 3 phrases en 12 langues ; tests Go (`TestAvailableImages`, `TestWriteChosenVersion`). Pas encore essayé dans Chromium ni sur un vrai Pi.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
