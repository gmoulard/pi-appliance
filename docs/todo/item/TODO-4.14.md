# TODO-4.14 — Écran des sauvegardes complet : nombres de sauvegardes gardées et arrêt de la sauvegarde de la nuit (« Réglages des sauvegardes »), changement du mot de passe dans « Mon compte » …

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-15
- **Dépend de** : TODO-4.3

## Objectif

Écran des sauvegardes complet : nombres de sauvegardes gardées et arrêt de la sauvegarde de la nuit (« Réglages des sauvegardes »), changement du mot de passe dans « Mon compte » (`POST api/account/password`, 8.1) avec rappel que les sauvegardes déjà faites gardent l'ancien (9.1) ; le mot de passe du premier administrateur (celui de l'assistant et du fichier `reset`) protège la clé des sauvegardes et la rechiffre par `backup.Manager.Protect` ; à vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : réglages des sauvegardes changés, mot de passe changé, ancienne sauvegarde restaurée avec l'ancien mot de passe.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
