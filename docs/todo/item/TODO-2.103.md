# TODO-2.103 — Préparer une carte SD : la liste des versions n'apparaissait pas et la copie échouait avec « La carte est utilisée par le Pi » (signalé par l'utilisateur le 2026-12-05, Pi pi-issy2 en v0.4.0)

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-22
- **Dépend de** : TODO-2.88

## Objectif

Préparer une carte SD : la liste des versions n'apparaissait pas et la copie échouait avec « La carte est utilisée par le Pi » (signalé par l'utilisateur le 2026-12-05, Pi pi-issy2 en v0.4.0). Causes : la console ne lisait que les 30 dernières versions GitHub, où seule v0.2.4 a une image (v0.1.0 à v0.1.9 au-delà) ; la carte était protégée en écriture (`lsblk` RO=1, journal `open /dev/sdb: read-only file system`), et toute ouverture refusée était appelée « carte utilisée ». Réalisé le 2026-12-05 : `updates.GitHub.Pages` (5 pages de 100) pour la carte SD, tailles des images lues en parallèle ; refus `read-only` (colonne `RO` de `lsblk`) et erreur `read-only` sur `EROFS`, avec « poussez le petit verrou vers le haut » ; 2 phrases en 12 langues ; tests Go (`TestGitHubListPages`, `TestCards`, `TestReadOnlyCardReported`). Critères d'acceptation : sur un vrai Pi, la liste « Version à copier » montre v0.2.4 et les v0.1.x ; une carte au verrou baissé est grisée avec la raison ; une carte déverrouillée se copie.

## Critères d'acceptation

tests Go (liste triée, canal respecté, version inconnue refusée, copie de la version choisie) ; spécification 4 mise à jour ; textes dans les 12 langues ; sur un vrai Pi relié à internet, la liste montre les versions publiées avec une image, une version plus ancienne choisie est copiée et la carte démarre un autre Pi avec cette version.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
