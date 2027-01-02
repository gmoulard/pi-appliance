# TODO-5.53 — Pi saturé par les simulations d'apt de la carte « Mises à jour » (demande de l'utilisateur du 2026-12-14 : « pourquoi pia-gmoulard@pi-issy1.local est à 100 % ») (spécification 9.2)

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-30
- **Dépend de** : aucune

## Objectif

Pi saturé par les simulations d'apt de la carte « Mises à jour » (demande de l'utilisateur du 2026-12-14 : « pourquoi pia-gmoulard@pi-issy1.local est à 100 % ») (spécification 9.2). Constat sur pi-issy1 (Pi à 1 Go) : une quinzaine d'`apt-get -s full-upgrade` lancés par `updates.sh status`, mémoire et échange pleins, SSH sans réponse ; après redémarrage, l'empilement reprenait en trois minutes. Cause : chaque `GET api/updates` relançait la simulation (plus de 25 secondes sur ce Pi), la page la redemandait toutes les 5 secondes sans attendre la réponse, et au délai d'une minute la console arrêtait le seul script, pas son `apt-get`. **Fait le 2026-12-14** : la liste des paquets est gardée (`updates-packages.json`) et n'est relue que si les paquets installés ou les listes des dépôts ont changé, et jamais pendant une installation ; un seul `updates.sh status` à la fois dans la console, partagé entre les demandes ; au délai, tout le groupe de processus du script est arrêté (`network.Script`, pour tous les scripts de la console) ; la page attend la réponse avant de relire. Tests : `system/tests/updates-test.sh`, `TestScriptCancelKillsChildren`, `go vet ./... && go test ./...` passés le 2026-12-14 (Docker `golang:1.26`). Version 0.5.23. Essai sur pi-issy1 (Pi 3B+) le 2026-12-14, après la mise à jour de la 0.5.22 vers la 0.5.23 avec la console ouverte : jamais plus d'un `apt-get` à la fois pendant 4 minutes, charge de 13 à 1,2, échange stable vers 150 Mo (avant : une quinzaine d'`apt-get` en 0.5.22, échange plein). Reste : le même essai pendant une installation des correctifs du système.

## Critères d'acceptation

sur pi-issy1 avec la carte « Mises à jour » ouverte pendant une installation, jamais plus d'un `apt-get -s` à la fois, et la mémoire d'échange ne se remplit plus.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
