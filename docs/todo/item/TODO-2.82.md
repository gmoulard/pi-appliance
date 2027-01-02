# TODO-2.82 — Docker Compose libre : bouton « Source » dans la fiche du service, qui montre le fichier Docker Compose qui a créé le service (demande de l'utilisateur du 2026-11-26) : le fichier tel qu'installé …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-20
- **Dépend de** : TODO-2.45. Réalisé le 2026-11-26 (spécification 6.4, `internal/services/source.go`, `GET api/services/<nom>/source`, adresse notée dans `source.json`) : tests Go, écran essayé dans Chromium sans Pi. Tranché le 2026-11-26 : « Source » garde son comportement actuel (oui aux deux points posés à l'utilisateur). À vérifier sur un vrai Pi

## Objectif

Docker Compose libre : bouton « Source » dans la fiche du service, qui montre le fichier Docker Compose qui a créé le service (demande de l'utilisateur du 2026-11-26) : le fichier tel qu'installé (collé ou lu à une adresse web, adresse gardée à l'installation et montrée), le conteneur et le port ouverts ; lecture seule, avec un bouton pour le copier ; réservé à l'administrateur (le fichier peut contenir des mots de passe). Demande une version de la console.

## Critères d'acceptation

test Go de l'API (refusée à un non-administrateur) ; spécification 6.4 mise à jour ; sur un vrai Pi, « Source » d'un Docker Compose libre installé montre le fichier exact de l'installation, aussi après un redémarrage et une mise à jour de la console.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
