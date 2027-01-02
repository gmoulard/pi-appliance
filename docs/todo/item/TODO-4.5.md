# TODO-4.5 — Mises à jour proposées dans la console (9.2) : correctifs du système listés (sécurité en évidence) et installés à la demande (`updates.sh`, `internal/updates`, API `api/updates`) …

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-16
- **Dépend de** : aucune

## Objectif

Mises à jour proposées dans la console (9.2) : correctifs du système listés (sécurité en évidence) et installés à la demande (`updates.sh`, `internal/updates`, API `api/updates`), nouvelle version de pi-appliance signalée, résumé dans « Mon Pi » ; à vérifier sur un vrai Pi. Rappel par e-mail des correctifs de sécurité : fait par les alertes (TODO-4.2, 8.6).

## Critères d'acceptation

essai réussi sur un vrai Pi : correctifs du système installés depuis la console (fait : mise à jour de pi-appliance de la v0.1.1 à la v0.1.3 sur un Pi 4).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Installer la nouvelle version de pi-appliance depuis la console : archive de mise à jour publiée avec chaque version (`image/update-archive.sh`), téléchargée et vérifiée (SHA-256) par la console, installée par `updates.sh appliance` et `install.sh --update` sans arrêter les services, ancienne version remise si la nouvelle ne démarre pas (spécification 9.2). À vérifier sur un vrai Pi avec une première version publiée (étiquette `v…`).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
