# TODO-4.12 — Restauration de l'appliance entière sur une nouvelle carte SD depuis l'assistant de premier démarrage (9.1) : choisir le disque, saisir le mot de passe en vigueur à la date de la sauvegarde …

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-15
- **Dépend de** : TODO-4.3

## Objectif

Restauration de l'appliance entière sur une nouvelle carte SD depuis l'assistant de premier démarrage (9.1) : choisir le disque, saisir le mot de passe en vigueur à la date de la sauvegarde, remettre `config.enc` puis chaque service. Fait : `backup.Manager.RestoreAppliance`, testée avec de vraies archives ; « Remettre une sauvegarde » sur l'écran de création du compte (`internal/console/restore.go`, API `api/setup/restore` sans compte, maison seulement, tant qu'aucun compte n'existe) : disque ext4 monté sans formatage, sauvegardes de toutes les appliances du disque (autre nom de Pi), mot de passe vérifié avant (limites de la connexion), création de compte refusée pendant la restauration, console redémarrée à la fin (sortie 75, systemd), connexion proposée ; tests Go et écran essayé dans Chromium avec une console simulée (fin réussie, échec, arabe). Tranché le 2026-11-26 : après une restauration, le Pi reprend le nom du Pi sauvegardé (même dossier de sauvegardes, même `<nom>.local`) ; restauration depuis un disque USB seulement (pas de stockage en ligne ni de proche pour l'instant). Vérifié le 2026-11-26 : le code ne le faisait qu'à moitié (le fichier du nom revenait avec la configuration, mais le nom d'hôte, `<nom>.local` et le dossier des sauvegardes suivantes ne changeaient qu'au redémarrage du Pi) ; corrigé : nom du dossier de la sauvegarde appliqué par `network.sh name` à la fin d'une restauration réussie, avant le redémarrage de la console, donné dans la réponse, et l'écran ouvre la nouvelle adresse `<nom>.local` ; textes en 12 langues ; test Go. Reste : essai sur un vrai Pi (montage par `backup-disk.sh use`, nouveau nom, redémarrage par systemd, Traefik et services revenus).

## Critères d'acceptation

Pi entier remis sur une nouvelle carte SD depuis l'assistant, comptes, réglages et services revenus.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
