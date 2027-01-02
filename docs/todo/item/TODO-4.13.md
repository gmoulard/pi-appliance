# TODO-4.13 — Restauration d'un fichier en parcourant une sauvegarde (9.1) : fait (`internal/backup/files.go`, bouton « Parcourir ») : liste préparée en arrière-plan, navigation …

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-15
- **Dépend de** : TODO-4.3

## Objectif

Restauration d'un fichier en parcourant une sauvegarde (9.1) : fait (`internal/backup/files.go`, bouton « Parcourir ») : liste préparée en arrière-plan, navigation, téléchargement d'un fichier ou d'un dossier (.zip), remise en place (service arrêté, remplacement confirmé) ; testé avec de vraies archives et l'écran dans Chromium. À vérifier sur un vrai Pi.

## Critères d'acceptation

un fichier choisi dans une sauvegarde rendu sans restaurer tout le service.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
