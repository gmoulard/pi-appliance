# TODO-2.105 — Dialogue de premier démarrage de Raspberry Pi OS jamais fini (demande de l'utilisateur du 2026-12-06, Pi pi-issy2) : `userconfig.service` (userconf-pi) attendait depuis 16 heures, sur l'écran du Pi …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-24
- **Dépend de** : une version publiée (`system/`)

## Objectif

Dialogue de premier démarrage de Raspberry Pi OS jamais fini (demande de l'utilisateur du 2026-12-06, Pi pi-issy2) : `userconfig.service` (userconf-pi) attendait depuis 16 heures, sur l'écran du Pi, une réponse à « Which user would you like to rename » ; la console avait créé un second compte (`pia-gmoulard`, SSH), donc le dialogue ne savait plus quel compte renommer et reposait la question à chaque démarrage ; le démarrage n'était jamais fini (cloud-init, tâche quotidienne d'apt en attente). Réparé à la main sur pi-issy2 (`systemctl disable --now userconfig.service`). Réalisé : `install.sh` désactive `userconfig.service` (dans l'image et à chaque mise à jour) et l'arrête sur un Pi en marche ; le compte `pi` reste verrouillé, tout se fait depuis la console (spécification 1.1).

## Critères d'acceptation

sur un vrai Pi mis à jour (et sur une image neuve, à sa prochaine construction), `systemctl is-enabled userconfig.service` rend `disabled`, aucun dialogue sur l'écran, `systemctl is-system-running` sans tâche en attente après le démarrage.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
