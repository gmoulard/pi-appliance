# TODO-2.114 — Un même disque USB pour les données des services et les sauvegardes (demande de l'utilisateur du 2026-12-14, pi-issy1 : un seul disque de 1 To, choisi pour les sauvegardes) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-27
- **Dépend de** : TODO-2.26, TODO-2.112

## Objectif

Un même disque USB pour les données des services et les sauvegardes (demande de l'utilisateur du 2026-12-14, pi-issy1 : un seul disque de 1 To, choisi pour les sauvegardes ; la carte « Stockage » n'offrait aucun bouton pour y placer les données, qui restaient sur la carte SD : « la carte SD ne doit pas avoir de données », « quand il y a un disque on doit pouvoir choisir où on stocke les données et les images docker, soit sur la carte soit sur le disque »). **Fait le 2026-12-14** (spécification 4 et 9.1) : le disque des sauvegardes, s'il est en ext4, propose « Y placer aussi les données des services » (sans formatage : sa partition est montée une seconde fois sur `/mnt/pi-appliance-data`, les sauvegardes restent dans `pi-appliance-backups`) ; le disque des données propose « Y faire aussi les sauvegardes » ; la confirmation prévient que ces sauvegardes ne protègent plus d'une panne de ce disque et conseille la sauvegarde en ligne ou chez un proche. Un disque des sauvegardes en exFAT ou FAT32 dit pourquoi il ne peut pas recevoir les données ; il n'est jamais effacé. `storage.sh` (`check_device`, `on_mount`), `backup-disk.sh` (`without_exchange_disk`), `app.js`, 12 langues, tests `storage-test.sh` et `backup-disk-test.sh`. Demande une version (socle et console).

## Critères d'acceptation

sur pi-issy1, « Y placer aussi les données des services » sur le disque des sauvegardes déplace volumes et images (`/var/lib/docker` et `/var/lib/containerd` vidés sur la carte SD) ; les services redémarrent ; la sauvegarde de la nuit suivante est faite sur le même disque ; après un redémarrage du Pi, les deux montages reviennent ; « Remettre les données sur la carte SD » laisse les sauvegardes en place.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
