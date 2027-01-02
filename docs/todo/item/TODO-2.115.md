# TODO-2.115 — Disque d'échange en NTFS gardé tel quel (demande de l'utilisateur du 2026-12-15, pi-issy2 : un disque de 1 To en NTFS, `sdb1`, plein de fichiers, à utiliser comme disque d'échange sans le reformater)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-27
- **Dépend de** : TODO-2.110. **Fait le 2026-12-15** (spécification 4, guide utilisateur) : `exchange-disk.sh use` accepte `ntfs` (montage et ligne de fstab en `ntfs3`, message « retiré proprement de Windows » si le montage échoue), carte « Disque USB » (« lisible par Windows, ses fichiers sont gardés pour l'échange », « En faire le disque d'échange » sans effacer), copies `-rt` vers `ntfs3` ; tests `system/tests/exchange-disk-test.sh`, `TestNTFSWithoutOwners`. Reste : essai sur pi-issy2 (pilote `ntfs3` présent dans le noyau de Raspberry Pi OS, Samba sur NTFS)

## Objectif

Disque d'échange en NTFS gardé tel quel (demande de l'utilisateur du 2026-12-15, pi-issy2 : un disque de 1 To en NTFS, `sdb1`, plein de fichiers, à utiliser comme disque d'échange sans le reformater). Jusqu'ici, seuls l'exFAT et le FAT32 étaient gardés : tout autre format, NTFS compris, était effacé et reformaté en exFAT. Prévu : un disque NTFS est monté tel quel, avec ses fichiers, par le pilote `ntfs3` du noyau (aucun paquet en plus), avec les mêmes options que l'exFAT (compte `partage`, écritures immédiates, `nofail`, remonté au rebranchement). Un disque NTFS mal retiré de Windows (volume « sale », démarrage rapide de Windows) n'est pas monté : le message dit de le rebrancher sur Windows et de faire « Éjecter ». Copies de dossiers vers ce disque : sans propriétaires ni droits, comme pour l'exFAT. Un Mac lit le NTFS mais n'y écrit pas : la carte dit « lisible par Windows ». Pas de NTFS pour le disque des sauvegardes (pas demandé). Demande une version de la console.

## Critères d'acceptation

tests du script avec un faux disque NTFS (montage `ntfs3`, ligne de fstab) et test Go des copies ; libellé dans les 12 langues ; sur pi-issy2, le disque NTFS `sdb1` choisi comme disque d'échange sans être effacé, ses fichiers visibles dans `\\pi-issy2.local\disque-usb`, un fichier déposé lisible sur Windows après « Retirer le disque », disque remonté au rebranchement.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
