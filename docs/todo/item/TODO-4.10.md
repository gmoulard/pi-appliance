# TODO-4.10 — Sauvegardes vers un stockage en ligne compatible S3 (9.1 ; OVH par son API S3, pas Swift) : fait (`internal/backup/online.go`, `internal/sigv4`) : mêmes archives chiffrées …

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-15
- **Dépend de** : TODO-4.3

## Objectif

Sauvegardes vers un stockage en ligne compatible S3 (9.1 ; OVH par son API S3, pas Swift) : fait (`internal/backup/online.go`, `internal/sigv4`) : mêmes archives chiffrées, destination de plus à côté du disque USB (ou seule), manifest chiffré hors de la maison (enveloppe lisible), fichiers numérotés, envoi par parties, réglage « Sauvegarde en ligne » (clés gardées sur le Pi, jamais renvoyées), essai d'écriture avant d'enregistrer ; essayé avec un faux S3 qui vérifie la signature, et l'écran dans Chromium. À essayer avec un vrai fournisseur (OVH, Scaleway…) depuis un vrai Pi.

## Critères d'acceptation

sauvegarde chiffrée envoyée vers un vrai stockage S3 et restaurée depuis un vrai Pi ; aucun nom de service lisible hors de la maison (vérifié dans les tests).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
