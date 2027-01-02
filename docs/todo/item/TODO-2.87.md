# TODO-2.87 — Docker Compose libre : ranger ces services dans une nouvelle catégorie « Docker Custom » (demande de l'utilisateur du 2026-12-02)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-20
- **Dépend de** : TODO-2.45

## Objectif

Docker Compose libre : ranger ces services dans une nouvelle catégorie « Docker Custom » (demande de l'utilisateur du 2026-12-02). Réalisé le 2026-12-02 : catégorie « Docker Custom » et étiquette réservée `docker-custom` dans `GET api/services` (`internal/console/console.go`, `services.CustomTag`), libellé « Docker Custom » dans les filtres de la liste et sur la carte (`TAG_LABELS` d'`app.js`, non traduit), tests Go ; tranché le 2026-12-02 (réponse de l'utilisateur) : catégorie et étiquette, nom gardé tel quel dans les 12 langues ; écran pas essayé dans Chromium. Contexte : dans la liste des services de la console, un service installé depuis un fichier Docker Compose libre porte la catégorie « Docker Custom » (aujourd'hui, il n'a ni catégorie ni étiquette, spécification 5.2 « Étiquettes des services ») et peut être filtré avec elle, comme les applications du catalogue.

## Critères d'acceptation

tests Go (`GET api/services` donne la catégorie « Docker Custom » à un Docker Compose libre, pas à une application du catalogue) ; spécification 5.2 et 6.4 mises à jour ; sur un vrai Pi, un Docker Compose libre installé apparaît sous « Docker Custom », aussi après un redémarrage et une mise à jour de la console.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
