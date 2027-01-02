# TODO-2.75 — Application Wikipedia2Book dans la marketplace (demande de l'utilisateur du 2026-11-25) : faire un livre PDF imprimable à partir d'articles Wikipédia, sur le Pi

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-10
- **Dépend de** : aucune

## Objectif

Application Wikipedia2Book dans la marketplace (demande de l'utilisateur du 2026-11-25) : faire un livre PDF imprimable à partir d'articles Wikipédia, sur le Pi. Réalisé (spécification 6.3) : manifeste `marketplace/wikipedia2book/` (image `python:3.12-slim`, `arm64` ; Wikipedia2Book 1.16.2 fixé par son commit, téléchargé sur GitHub avec ses dépendances PyPI et ses paquets Debian au premier démarrage, jamais dans l'image ni le dépôt), serveur lancé avec le compte `nobody`, 100 articles par livre au plus (volumes au-delà), 2 livres à la fois, accès par défaut « utilisateurs connectés », volume du programme jamais sauvegardé ; essayé sous Docker (amd64) sans les paquets Debian (injoignables depuis la session cloud).

## Critères d'acceptation

sur un vrai Pi, application installée depuis la marketplace, page ouverte à `https://livre-<nom>.local` par une personne connectée (refusée sans connexion), livre de quelques articles fabriqué et ouvert depuis un téléphone (couverture, table des matières, caractères chinois ou japonais lisibles), livre de plus de 100 articles découpé en volumes, durée du premier démarrage et mémoire d'une génération relevées sur un Pi 3 B+ ou un Pi 4, application qui redémarre sans retélécharger, mise à jour du service vers un autre commit.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
