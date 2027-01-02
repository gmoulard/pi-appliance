# TODO-4.3 — Sauvegardes, première étape (9.1, `internal/backup`, `backup-disk.sh`) : configuration et volumes des services (service arrêté le temps de la copie), chaque nuit et à la demande, rotation 7/4/6 …

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-15
- **Dépend de** : aucune

## Objectif

Sauvegardes, première étape (9.1, `internal/backup`, `backup-disk.sh`) : configuration et volumes des services (service arrêté le temps de la copie), chaque nuit et à la demande, rotation 7/4/6, disque USB autre que celui des données (formatage ext4 avec accord), chiffrement AES-256-GCM avec une clé protégée par le mot de passe administrateur, restauration d'un service à une date choisie (copie de l'état actuel avant), API et écran « Sauvegardes » ; à vérifier sur un vrai Pi. La suite : TODO-4.10 à 4.14.

## Critères d'acceptation

essai réussi sur un vrai Pi : sauvegarde de la nuit sur un disque USB, restauration d'un service à une date choisie, disque débranché pendant une sauvegarde.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Même défaut que TODO-2.26 au formatage du disque de sauvegarde (`lsblk` sans `-l` dans `backup-disk.sh`) : corrigé le 2026-12-04 (`first_partition`, test), à vérifier sur un vrai Pi.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
