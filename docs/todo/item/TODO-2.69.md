# TODO-2.69 — Application « WordPress vers Markdown » dans la marketplace (demande de l'utilisateur du 2026-11-23) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-9
- **Dépend de** : aucune

## Objectif

Application « WordPress vers Markdown » dans la marketplace (demande de l'utilisateur du 2026-11-23) : convertir l'export d'un site WordPress en fichiers Markdown avec leurs images par l'outil [wordpress-export-to-markdown](https://github.com/lonekorean/wordpress-export-to-markdown) (MIT). Choix de l'utilisateur : page web d'envoi en français simple, fichier `.xml` seulement (pas de lien direct avec le WordPress du Pi), accès par défaut « utilisateurs connectés ». Réalisé (spécification 6.3) : manifeste `marketplace/wordpress-markdown/` (image `node:24-alpine`, `arm64` ; outil 3.0.6 installé depuis npm au premier démarrage du conteneur, jamais dans l'image ni le dépôt), petit serveur Node.js sans dépendance et page dans les `configs` du manifeste, trois réglages (images, dossiers par année et mois, date dans le nom), avancement affiché, `.zip` fait par le serveur, messages clairs (pas un export WordPress, export abîmé, trop gros, images injoignables listées dans le `.zip`), une conversion à la fois, 40 Mo au plus, fichiers effacés peu après le téléchargement et au plus tard une heure après, rien envoyé ailleurs que les demandes d'images au site d'origine, étiquettes `documents` et `site-web`, 512 Mo demandés ; essayé sous Docker (amd64) avec un export d'essai et dans Chromium, à la racine et sous un chemin ; publié sous un chemin de l'adresse internet du Pi (liste `pathApps` de `internal/services/internet.go`, demande une version de la console).

## Critères d'acceptation

sur un vrai Pi, application installée depuis la marketplace, page ouverte à `https://markdown-<nom>.local` par une personne connectée (refusée sans connexion), export d'un vrai site WordPress (articles, pages, images) converti depuis un téléphone, `.zip` téléchargé et ouvert sur le téléphone, fichier qui n'est pas un export refusé avec un message clair, durée et mémoire relevées sur un Pi 3 B+ ou un Pi 4, fichiers effacés du Pi après le téléchargement.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
