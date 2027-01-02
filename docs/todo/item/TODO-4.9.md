# TODO-4.9 — Applications caméra (Motion, timelapse) : application « Caméra et timelapse » (`marketplace/camera`, spécification 6.3) faite le 2026-11-24 : motionEye 0.44.0 (webcams USB, détection de mouvement) …

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-16
- **Dépend de** : aucune

## Objectif

Applications caméra (Motion, timelapse) : application « Caméra et timelapse » (`marketplace/camera`, spécification 6.3) faite le 2026-11-24 : motionEye 0.44.0 (webcams USB, détection de mouvement, photos du timelapse, film assemblé dans la page) et MediaMTX 1.21.4-rpi (module caméra par libcamera) ; accès aux seules caméras ajouté par la console (`/dev` et `device_cgroup_rules` d'après `/proc/devices`, installation confirmée) ; ménage de la place (7 jours, 30 jours, place maximale, 1 Go libre) ; vidéos ni sauvegardées ni copiées avant une mise à jour (`pi-appliance.update-copy`). Essayé sous Docker sans caméra (flux de test) ; demande une nouvelle version de la console.

## Critères d'acceptation

sur un vrai Pi, un module caméra (Pi 3B+ ou Pi 4, et Pi 5 si possible) puis une webcam USB filment, visibles en direct dans le service, une vidéo enregistrée sur mouvement et un timelapse assemblé ; webcam branchée après l'installation vue après « Redémarrer » ; charge du processeur supportable sur un Pi 3B+.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
