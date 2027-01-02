# TODO-2.72 — Publier un « Docker Compose libre » sous un chemin de l'adresse internet du Pi (`https://<adresse>/<nom>/`) : case à cocher par laquelle l'administrateur dit que son service marche sous ce chemin …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-8
- **Dépend de** : TODO-2.45. Réalisé le 2026-11-25 (spécification 6.4, `internal/services/hosting.go`) : case dans le panneau « Hébergement », API `PUT api/services/<nom>/subpath` ; à vérifier sur un vrai Pi

## Objectif

Publier un « Docker Compose libre » sous un chemin de l'adresse internet du Pi (`https://<adresse>/<nom>/`) : case à cocher par laquelle l'administrateur dit que son service marche sous ce chemin (aujourd'hui exclu, `pathApps` de `internal/services/internet.go`) ; Traefik garde le chemin, comme pour les applications « base ». Demande une version de la console.

## Critères d'acceptation

test Go ; sur un vrai Pi, Docker Compose libre coché publié et ouvert depuis internet sous `/<nom>/`, non coché toujours refusé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
