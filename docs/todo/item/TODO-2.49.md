# TODO-2.49 — Portainer (Community Edition) : interface web pour voir et gérer les conteneurs Docker du Pi

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-10
- **Dépend de** : aucune

## Objectif

Portainer (Community Edition) : interface web pour voir et gérer les conteneurs Docker du Pi. Il demande le socket Docker, ce qui revient à donner tous les droits sur le Pi : accès maison seulement, réservé aux administrateurs, avec un avertissement. Vérifier l'image `arm64` et la cohabitation avec la console (un service modifié dans Portainer ne doit pas casser les mises à jour et les sauvegardes de la console). Réalisé : manifeste `marketplace/portainer/` (`portainer/portainer-ce:2.45.4`, `arm64`), accès `admins` (administrateurs, à la maison, fixe), installation confirmée, compte `admin` au mot de passe tiré au hasard, avertissement de ne pas modifier dans Portainer les services de la console (spécification 6.3, 8.2) ; à vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : Portainer installé, joignable par un administrateur à la maison seulement, mises à jour et sauvegardes de la console toujours bonnes.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
