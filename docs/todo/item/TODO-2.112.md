# TODO-2.112 — Toute la gestion des disques USB dans la carte « Disque USB » de « Mon Pi » (demandes de l'utilisateur du 2026-12-11, pi-issy2 en 0.5.18) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-27
- **Dépend de** : TODO-2.110

## Objectif

Toute la gestion des disques USB dans la carte « Disque USB » de « Mon Pi » (demandes de l'utilisateur du 2026-12-11, pi-issy2 en 0.5.18 : la carte « Sauvegardes » proposait d'effacer un disque FAT de 1 To au lieu de simplement le monter ; puis « toute la gestion des disques USB doit être ici, la liste de tous les disques USB, et dessous chaque disque un bouton pour les actions possibles »). **Fait le 2026-12-11** (spécification 4 et 9.1 ; `app.js`, `index.html`, `styles.css`, 12 langues) : la carte liste tous les disques USB ; sous chacun, ce qu'il porte et un bouton par action : « Y placer » / « Y déplacer les données des services », « Y faire les sauvegardes », « En faire le disque d'échange », « Remettre les données sur la carte SD », « Retirer le disque », « Ne plus utiliser ce disque » ; « Copies de dossiers » au bas de la carte ; plus de carte « Disque d'échange » ni de liste de disques dans « Sauvegardes ». Disque des sauvegardes en **FAT32** gardé tel quel aussi (`backup-disk.sh`, comme l'exFAT de TODO-2.110 ; test `system/tests/backup-disk-test.sh`), proposé aussi par « Remettre une sauvegarde » ; limite : en FAT32, une archive de plus de 4 Go ne tient pas. Essayé dans le navigateur avec une console de faux disques (données, FAT de 1 To, clé NTFS : sauvegardes puis disque d'échange). Reste : une version, puis l'essai sur pi-issy2.

## Critères d'acceptation

sur pi-issy2, la carte « Disque USB » montre le disque des données et le disque FAT de 1 To, chacun avec ses boutons ; « Y faire les sauvegardes » sur le disque FAT le monte sans rien effacer (fichiers présents gardés) ; une sauvegarde de la nuit y est faite ; le disque est remonté après un redémarrage du Pi.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
