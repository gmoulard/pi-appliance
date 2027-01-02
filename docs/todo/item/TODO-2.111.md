# TODO-2.111 — Copies de dossiers (rsync) depuis la carte du disque USB (demande de l'utilisateur du 2026-12-11) : l'administrateur choisit deux dossiers quelconques du Pi en parcourant l'arborescence …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-27
- **Dépend de** : TODO-2.110

## Objectif

Copies de dossiers (rsync) depuis la carte du disque USB (demande de l'utilisateur du 2026-12-11) : l'administrateur choisit deux dossiers quelconques du Pi en parcourant l'arborescence (le disque d'échange et le disque des sauvegardes de TODO-2.110 compris), la copie n'ajoute que les fichiers nouveaux ou modifiés et n'efface jamais rien dans la destination ; bouton « Copier maintenant » et, si l'utilisateur le demande, une case pour la refaire chaque nuit quand le disque est branché ; fin, durée et erreur de la dernière copie affichées. Tranché le 2026-12-11 par l'utilisateur : dossiers libres, ajout seulement, bouton et nuit au choix.

## Critères d'acceptation

tests Go (dossiers refusés : `/proc`, `/sys`, `/dev`, destination dans la source) ; libellés dans les 12 langues ; sur un vrai Pi, une copie d'un dossier vers le disque d'échange, puis refaite la nuit, rien d'effacé dans la destination.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Réalisé le 2026-12-11 (spécification 4) : paquet `internal/copies` (liste dans `copies.json`, rsync sans `--delete`, `-rt --modify-window=2` vers exFAT ou FAT32, `-aH` ailleurs, destinations sous `/mnt`, `/media`, `/home`, `/srv` et les volumes des services, copie sautée si un disque USB du chemin est débranché, une copie à la fois, chaque nuit à 4 h si cochée), API `api/copies` (liste, ajout, chaque nuit, retrait, « Copier maintenant », parcours des dossiers), section « Copies de dossiers » de la carte « Disque d'échange ». Tests Go. Reste : essai sur un vrai Pi ; pas essayé dans un navigateur ; demande une version.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
