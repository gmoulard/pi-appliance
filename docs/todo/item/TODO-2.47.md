# TODO-2.47 — MSSQL, PostgreSQL, SQLite, MongoDB, Redis : PostgreSQL retenu avec l'interface web Adminer (manifeste `marketplace/postgresql/`, accès maison seulement ; à vérifier sur un vrai Pi) ; MSSQL écarté …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-10
- **Dépend de** : aucune

## Objectif

MSSQL, PostgreSQL, SQLite, MongoDB, Redis : PostgreSQL retenu avec l'interface web Adminer (manifeste `marketplace/postgresql/`, accès maison seulement ; à vérifier sur un vrai Pi) ; MSSQL écarté (pas d'image `arm64`), SQLite (pas un serveur), MongoDB (Pi 5 seulement à partir de la version 5), Redis (cache sans interface web, à mettre dans le manifeste d'une application) : raisons en 6.3. Une base ouverte sur le réseau de la maison sans interface web attend le format de manifeste pour un service qui n'est pas un site web (accès « maison seulement » `access: home`, TODO-4.8).

## Critères d'acceptation

essai réussi sur un vrai Pi : PostgreSQL et Adminer installés, base joignable depuis la maison seulement.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
