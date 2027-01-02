# TODO-2.73 — PostgreSQL partagé entre les services : réseau Docker commun, une base et un compte (mot de passe tiré au hasard) par service qui le demande …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-11
- **Dépend de** : TODO-2.47. Réalisé le 2026-11-25 (spécification 6.4, `internal/services/database.go`) : réseau `pi-appliance-db`, base et compte `pi_<nom>`, variables `PI_DATABASE_*`, base effacée à la désinstallation, PostgreSQL gardé tant qu'un service y a sa base ; essayé sous Docker ; à vérifier sur un vrai Pi

## Objectif

PostgreSQL partagé entre les services : réseau Docker commun, une base et un compte (mot de passe tiré au hasard) par service qui le demande, réglages donnés au service par la console sans les afficher ; base toujours fermée à la maison et à internet ; sauvegardes et retour arrière qui tiennent compte des services qui en dépendent. Demande une version de la console.

## Critères d'acceptation

test Go ; sur un vrai Pi, deux services avec chacun leur base dans le même PostgreSQL, l'un ne lit pas la base de l'autre, désinstallation d'un service qui propose d'effacer sa base, restauration de sauvegarde.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
