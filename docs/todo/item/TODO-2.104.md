# TODO-2.104 — Carte SD pleine alors que les données sont sur le disque USB (demande de l'utilisateur du 2026-12-05, Pi pi-issy2 : carte de 8 Go à 93 %, disque de 1 To presque vide)

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-24
- **Dépend de** : version 0.5.3 installée sur pi-issy2. Critères d'acceptation : après la mise à jour de pi-issy2, `/var/lib/containerd` vide de la carte SD (environ 2,7 Go rendus), images sur le disque, services redémarrés et gardés ; un Pi qui place ses données sur un disque y place aussi les images

## Objectif

Carte SD pleine alors que les données sont sur le disque USB (demande de l'utilisateur du 2026-12-05, Pi pi-issy2 : carte de 8 Go à 93 %, disque de 1 To presque vide). Cause : depuis Docker 29, les images et les couches des conteneurs sont rangées par containerd (`/var/lib/containerd`, 2,7 Go), hors du `data-root` de Docker que `storage.sh` déplaçait seul. Réalisé (0.5.3) : chaque déplacement (vers le disque, vers un autre disque, retour sur la carte SD) emporte aussi containerd (`<disque>/containerd`, drop-in `containerd.service.d/pi-appliance-data.conf` : `--root` et `RequiresMountsFor`), et arrête containerd et la vérification de Traefik pendant la copie ; rattrapage des Pi déjà sur un disque : `storage.sh containerd`, lancé par la mise à jour 5 minutes après la vérification de la nouvelle version (`install.sh`). Tests `system/tests/storage-test.sh` passés.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
