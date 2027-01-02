# TODO-2.110 — Disque USB lisible par Windows et Mac (demande de l'utilisateur du 2026-12-11, après le disque des données arraché sur pi-issy2) : le disque des données reste en ext4 …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-26
- **Dépend de** : aucune

## Objectif

Disque USB lisible par Windows et Mac (demande de l'utilisateur du 2026-12-11, après le disque des données arraché sur pi-issy2) : le disque des données reste en ext4 (Docker ne marche pas sur FAT32 ni exFAT) ; un autre disque USB peut servir, au choix de l'utilisateur dans « Mon Pi », de **disque d'échange** (partage « disque-usb » du service Partage réseau, à déposer depuis le réseau puis à brancher sur un ordinateur) ou de **disque des sauvegardes** (TODO-4.3) en exFAT. Tranché le 2026-12-11 par l'utilisateur : format exFAT ; un disque déjà en exFAT (ou FAT32 pour le disque d'échange) est gardé tel quel, avec ses fichiers, le formatage n'est proposé que pour un autre format ; retrait par un bouton « Retirer le disque » (démonté, puis « Vous pouvez débrancher le disque ») **et** débranchement direct toléré (écritures immédiates sur le disque d'échange, démontage propre au débranchement, remonté tout seul au rebranchement).

## Critères d'acceptation

tests des scripts avec de faux disques et tests Go ; libellés dans les 12 langues ; sur un vrai Pi, un disque exFAT plein de fichiers branché, choisi comme disque d'échange, ses fichiers visibles dans `\\<nom du Pi>.local\disque-usb`, un fichier déposé lisible sur Windows après « Retirer le disque » et après un débranchement direct, disque remonté au rebranchement ; une sauvegarde de la nuit sur un disque exFAT, puis restaurée.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Réalisé le 2026-12-11 (spécification 4, 6.3, 9.1) : `exchange-disk.sh` (status, use, format en exFAT, eject, forget, plugged, unplugged), règle udev `90-pi-appliance-usb-disks.rules` (remontage au rebranchement du disque d'échange et de celui des sauvegardes, démontage s'il disparaît), montage `sync` au compte `partage`, paquets `exfatprogs` et `rsync` ; client `storage.Exchange`, API `api/exchange`, carte « Disque d'échange » de « Mon Pi » ; partage `\\<nom du Pi>.local\disque-usb` dans Partage réseau (dossier `/mnt/pi-appliance-echange` en `rslave`) ; disque des sauvegardes en exFAT gardé tel quel ou formaté au choix (ext4 ou exFAT), proposé aussi par « Remettre une sauvegarde » ; les trois disques se refusent l'un l'autre (et « Préparer une carte SD » refuse le disque d'échange). Tests : `system/tests/exchange-disk-test.sh`, tests Go (`internal/storage`, `internal/backup`, `internal/console`), 12 langues. Reste : essai sur un vrai Pi (Samba sur exFAT, propagation du montage dans le conteneur, udev) ; pas essayé dans un navigateur ; demande une version (Partage réseau n'est pas au catalogue en ligne : il change avec la console).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
