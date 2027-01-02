# TODO-2.83 — Préparer une carte SD (spécification 4 ; demande de l'utilisateur du 2026-11-26 : « un service pour copier des images pi-appliance sur une carte SD qui est dans un des ports USB ») …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-22
- **Dépend de** : aucune

## Objectif

Préparer une carte SD (spécification 4 ; demande de l'utilisateur du 2026-11-26 : « un service pour copier des images pi-appliance sur une carte SD qui est dans un des ports USB » ; tranché le même jour : une carte « Préparer une carte SD » de « Mon Pi », pas un service de la marketplace). Réalisé (`internal/sdcard`, `internal/console/sdcard.go`, API `api/sdcard`, carte de « Mon Pi », textes dans les 12 langues ; `xz-utils` ajouté aux paquets de `install.sh`), pas encore essayé sur un vrai Pi avec une vraie carte. Tranché le 2026-11-26 : rien n'est préchargé sur la carte ; les disques USB non amovibles (SSD USB) sont admis, avec la même confirmation et les mêmes refus ; une copie perdue par un redémarrage de la console est signalée après coup ; versions proposées selon le canal des mises à jour du Pi. Fait le 2026-11-26 (voir les sous-points).

## Critères d'acceptation

sur un vrai Pi, une carte SD dans un lecteur USB est listée avec son modèle et sa taille (la carte du Pi, le disque des données, le disque des sauvegardes et un disque monté ne le sont pas, ou refusés) ; après la confirmation, la jauge avance, la relecture passe et « Vous pouvez retirer la carte » s'affiche ; la carte démarre un autre Pi (assistant du premier démarrage) ; une copie annulée laisse une carte effacée ; un lecteur débranché pendant la copie donne un échec en langage courant.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [x] Liste des disques USB (`lsblk`, transport `usb`) avec modèle et taille ; refusés avec la raison : disque du système (`/`, `/boot`, `/boot/firmware`), disque des données ou des sauvegardes choisi dans la console (UUID de `/etc/fstab`), disque monté, lecteur sans carte, carte plus petite que l'image ; le disque est ouvert avec `O_EXCL`, qui refuse aussi un disque utilisé ; tests Go.
- [~] Disques USB non amovibles (SSD USB) admis, mêmes confirmation et refus (2026-11-26) ; tests Go (`TestCards`, `TestStartRefusesSystemDisk`, `TestFixedUSBDiskAccepted`) ; à essayer sur un vrai Pi avec un SSD USB.
- [~] Copie interrompue par un redémarrage de la console signalée après coup (2026-11-26) : marque `<données>/sdcard-copy.json` écrite au début, effacée à la fin ; « La copie de la carte a été interrompue : relancez-la » en 12 langues ; test Go `TestInterruptedCopyReported` ; écran pas encore essayé dans Chromium ni sur un vrai Pi.
- [x] Image : la plus récente des versions qui ont une image `*.img.xz` et son `.sha256` (les versions « socle seulement » n'en ont pas), sur le canal des mises à jour du Pi (stable : versions stables ; bêta : préversions comprises ; 2026-11-26, tests `TestLatestImage`, `TestImageFollowsChannel`) ; taille de l'image lue dans l'index du fichier xz (deux lectures partielles), sans le télécharger.
- [x] Copie en flux, sans rien écrire sur la carte du Pi : téléchargement, empreinte SHA-256 du fichier calculée en route et comparée au `.sha256` publié, décompression par `xz -dc`, écriture directe sur le périphérique, `fsync` et vidage du cache (`BLKFLSBUF`), relecture et comparaison de l'empreinte de ce qui a été écrit ; en cas d'échec ou d'annulation, le premier mégaoctet est effacé pour qu'un Pi ne démarre pas sur une carte à moitié écrite ; tests Go (empreinte fausse refusée, relecture différente = échec, annulation, une seule copie à la fois).
- [x] Écran : liste, confirmation qui nomme la carte (modèle, taille) et dit que tout sera effacé, jauge en %, annulation, « Vous pouvez retirer la carte » ; réservé aux administrateurs, écriture depuis la maison seulement ; essai dans Chromium avec une console simulée.
- [ ] Essai sur un vrai Pi avec une vraie carte et un lecteur USB (durée, jauge, relecture, carte qui démarre un autre Pi).
- [!] Bloqué par : décision de l'utilisateur. Préréglage de la nouvelle carte (Wi-Fi de la maison, nom, langue) : pas fait, question ouverte (spécification 15).
- [!] Bloqué par : décision de l'utilisateur. Disques USB non amovibles (SSD USB pour démarrer un Pi 4 ou 5 dessus) : refusés aujourd'hui ; question ouverte (spécification 15).
- [ ] La copie n'est pas gardée si la console redémarre (mise à jour, panne) : la carte reste à moitié écrite sans message. Question ouverte (spécification 15).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
