# TODO-2.26 — Disque USB : détection, formatage en ext4 avec accord, déplacement des données de Docker (volumes et images), alerte de remplissage de la carte SD dans la console (`storage.sh`, `internal/storage`) …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-5
- **Dépend de** : aucune

## Objectif

Disque USB : détection, formatage en ext4 avec accord, déplacement des données de Docker (volumes et images), alerte de remplissage de la carte SD dans la console (`storage.sh`, `internal/storage`) ; à vérifier sur un vrai Pi (copie, redémarrage de Docker et de Traefik, disque débranché au démarrage). Alerte par e-mail à 90 % (carte SD et disque USB des données) : faite par TODO-4.2 (spécification 8.6, `alerts.DiskCheck`). Fait le 2026-11-30 (spécification 4) : revenir sur la carte SD (`storage.sh sd`, API `POST api/storage/sd`, bouton « Remettre les données sur la carte SD ») et changer de disque (`storage.sh use`/`format` vers un autre disque USB quand les données sont déjà sur un disque, nouveau disque monté à part puis bascule de `/etc/fstab`), avec confirmation, place vérifiée (ce que prend Docker, plus 10 %), services arrêtés pendant la copie, retour arrière complet si la copie ou le redémarrage de Docker échoue ; l'ancienne copie n'est jamais effacée ; textes de la carte en 12 langues ; tests (`system/tests/storage-test.sh` avec de faux disques : réussites, échecs du redémarrage, place insuffisante, disque des données refusé ; tests Go `internal/storage`, `internal/console`). Reste : essai sur un vrai Pi (retour sur la carte SD, passage d'un disque à un autre, Pi éteint pendant la copie) ; pas essayé dans un navigateur ; demande une version.

## Critères d'acceptation

essai réussi sur un vrai Pi : disque USB formaté, données de Docker copiées, Docker et Traefik redémarrés, services gardés, Pi qui démarre avec le disque débranché ; restent le retour sur la carte SD, le changement de disque et l'alerte par e-mail (par le SMTP du Pi, TODO-3.16 ; service du projet retiré, TODO-3.6).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Essai sur un vrai Pi du 2026-12-04 (disque dur USB WD de 1 To en exFAT) : le formatage échouait à chaque fois, sans message précis, car `lsblk` sans `-l` rendait la partition sous la forme « └─/dev/sda1 » et `mkfs.ext4` ne la trouvait pas ; corrigé (`first_partition` dans `storage.sh`, test avec la sortie en arborescence de `lsblk`), à revérifier sur le Pi.
- [!] Ancienne copie des données après un retour sur la carte SD ou un changement de disque : gardée sur l'ancien disque (fait), ou effacée comme la carte SD est libérée après le premier déplacement ? Attend la décision de l'utilisateur.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
