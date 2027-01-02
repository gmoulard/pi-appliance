# TODO-2.39 — Site web : dépôt des fichiers par Nextcloud (le ZIP et le FTP ont été retirés le 2026-11-20)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-9
- **Dépend de** : TODO-2.43

## Objectif

Site web : dépôt des fichiers par Nextcloud (le ZIP et le FTP ont été retirés le 2026-11-20). Réalisé (spécification 6.3, `internal/services/nextcloud.go`) : la console crée elle-même dans Nextcloud un dossier « Site <nom> » par site, réservé aux administrateurs de Nextcloud, et le retire à la désinstallation du site ; la fiche du site dit où déposer les fichiers. À vérifier sur un vrai Pi (TODO-2.43).

## Critères d'acceptation

voir TODO-2.43.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
