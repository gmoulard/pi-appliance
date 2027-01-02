# TODO-2.68 — Application de gestion de fichiers FileBrowser Quantum dans la marketplace (demande de l'utilisateur du 2026-11-23 ; choix de l'utilisateur : la branche maintenue de File Browser) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-10
- **Dépend de** : aucune

## Objectif

Application de gestion de fichiers FileBrowser Quantum dans la marketplace (demande de l'utilisateur du 2026-11-23 ; choix de l'utilisateur : la branche maintenue de File Browser, archivé depuis le 2026-09-01 sans correctifs de sécurité). Réalisé : manifeste `marketplace/filebrowser/` (image `gtstef/filebrowser:2.0.2-stable-slim`, `arm64`), compte `admin` créé avec un mot de passe tiré au hasard sur le Pi, interface en français, pas d'inscription libre, fichiers et base dans un seul volume (donc dans les sauvegardes), accès par défaut « utilisateurs connectés », étiquette `fichiers` ; essayé dans Docker (connexion, envoi d'un fichier, redémarrage) ; ouvert aussi depuis internet à `https://<adresse>/<nom>/` (décision de l'utilisateur du 2026-11-23, TODO-3.17) : chemin de base `/<nom>/` dans sa configuration, pour ses deux adresses, chemin gardé par Traefik, mise à jour nécessaire pour un FileBrowser installé avant ; essayé dans Chromium derrière Traefik (connexion, fichier de 40 Mo envoyé et téléchargé, flux d'événements, lien de partage, mise à jour).

## Critères d'acceptation

FileBrowser Quantum installé depuis la marketplace sur un vrai Pi, ouvert à `https://fichiers-<nom>.local`, puis depuis un téléphone en 5G à `https://<adresse internet du Pi>/<nom>/` (par exemple `https://vdl.moulard.org/fichiers/`, accès « Personnes connectées », console ouverte sur internet : connexion de la console puis de FileBrowser), un FileBrowser installé avant mis à jour pour y arriver, connexion avec le mot de passe affiché par la console, envoi et téléchargement d'un fichier depuis un téléphone, fichiers retrouvés après une mise à jour et une restauration de sauvegarde.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
