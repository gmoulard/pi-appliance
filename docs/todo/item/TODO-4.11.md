# TODO-4.11 — Sauvegarde croisée avec un autre pi-appliance (9.1) : jumelage par code, espace réservé fixé par chaque administrateur, archives déjà chiffrées

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-15
- **Dépend de** : TODO-4.3

## Objectif

Sauvegarde croisée avec un autre pi-appliance (9.1) : jumelage par code, espace réservé fixé par chaque administrateur, archives déjà chiffrées. Première étape faite (`internal/backup/peer.go`, écran « Sauvegarde chez un proche ») : code d'une heure, API des proches signée par la clé de l'appliance, espace réservé vérifié, envoi et restauration ; essayée entre deux consoles de test (HTTPS local). Fait aussi (2026-12-04) : le Pi qui accueille affiche, avec le code, son adresse internet à saisir chez le proche ; le Pi jumelé affiche son Pi de destination dans le titre « Sauvegarde chez un proche » (test `TestPeerStatusAddresses`). Fait aussi : route Traefik de `/pi-appliance/api/peer/` depuis internet même console fermée (`pi-appliance-peer-internet`, tant qu'un proche est accueilli ou qu'un code court ; testée en Go). Reste : adresse du proche joignable (TODO-3.5/5.10 ou adresse personnelle), essai entre deux vrais Pi.

## Critères d'acceptation

deux Pi jumelés par code, sauvegarde de l'un chez l'autre dans l'espace réservé, restaurée.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
