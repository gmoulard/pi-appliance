# TODO-2.108 — Numéro de version des services de la marketplace (demande de l'utilisateur du 2026-12-07) : chaque image Docker d'un manifeste porte un numéro complet (plus de `etherpad:3`, `nextcloud:30-apache`) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-26
- **Dépend de** : aucune

## Objectif

Numéro de version des services de la marketplace (demande de l'utilisateur du 2026-12-07) : chaque image Docker d'un manifeste porte un numéro complet (plus de `etherpad:3`, `nextcloud:30-apache`, `mariadb:11.4`, `adminer:5`…), et la version est affichée dans la marketplace (fiche d'installation) et dans « Mes services » (version installée, et celle de la mise à jour quand il y en a une). Choix de l'agent, à revoir par l'utilisateur : la version est lue dans les images du fichier Compose (`marketplace.ImagesOf`), celle du service publié d'abord, sans nouvelle clé de manifeste (les consoles déjà installées refusent une clé inconnue) ; un service fait de plusieurs images les montre toutes (« Hugo : hugo std-0.165.0 · nginx 1.30.8-alpine »).

## Critères d'acceptation

test Go qui refuse une image sans numéro complet dans `marketplace/` ; libellés dans les 12 langues ; sur un vrai Pi, la marketplace et « Mes services » montrent la version, et « Mettre à jour » d'un service passe à la version annoncée.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
