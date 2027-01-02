# TODO-2.84 — Ne plus proposer de base du PostgreSQL partagé à un service qui n'en a pas besoin (demande de l'utilisateur du 2026-11-26/27, « cacher si inutile », tranché le 2026-11-27 ; exemple) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-11
- **Dépend de** : TODO-2.73. Fait le 2026-11-27 (spécification 6.4) : déduit sans nouvelle clé de manifeste, car le service ne reçoit sa base que par les variables `PI_DATABASE_…` de son `.env` : la console propose « Créer sa base dans PostgreSQL » seulement si son `compose.yaml` ou ses réglages avancés reprennent l'une d'elles (`services.UsesDatabase`, `uses_database` dans `GET api/services`), et `POST api/services/<nom>/database` refuse sinon ; un service qui a déjà sa base la garde et la voit toujours ; aucune application du catalogue n'en reprend. Tests Go ; essayé dans Chromium avec une console simulée (WordPress vers Markdown et un Compose libre sans ces variables : pas de choix ; un Compose libre qui reprend `${PI_DATABASE_URL}` : choix gardé). Reste : essai sur un vrai Pi

## Objectif

Ne plus proposer de base du PostgreSQL partagé à un service qui n'en a pas besoin (demande de l'utilisateur du 2026-11-26/27, « cacher si inutile », tranché le 2026-11-27 ; exemple : WordPress vers Markdown) ; les services qui en utilisent une gardent le choix. Demande une version de la console.

## Critères d'acceptation

tests Go ; spécification 6.4 mise à jour ; sur un vrai Pi, la fiche de WordPress vers Markdown ne propose plus de base, celle d'un Docker Compose libre qui reprend `${PI_DATABASE_URL}` la propose toujours et sa base marche.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
