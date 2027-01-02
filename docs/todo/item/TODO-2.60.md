# TODO-2.60 — Jauge d'avancement pendant l'installation d'un service : étapes en langage courant (téléchargement des images avec la part déjà reçue, création, démarrage, vérification) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-8
- **Dépend de** : aucune

## Objectif

Jauge d'avancement pendant l'installation d'un service : étapes en langage courant (téléchargement des images avec la part déjà reçue, création, démarrage, vérification), mise à jour en direct dans la console, message clair en cas d'échec ; utile surtout sur les petits Pi où le téléchargement est long. Réalisé (spécification 6.2) : étapes séparées, téléchargement par l'API Docker avec les octets reçus, `GET api/services/<nom>/progress` relu chaque seconde par la console ; à vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : installation de Nextcloud sur un Pi 3 B+, jauge qui avance pendant le téléchargement, échec expliqué.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
