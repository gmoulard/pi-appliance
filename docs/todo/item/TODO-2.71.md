# TODO-2.71 — NautiLink sur le Pi de `vdl.moulard.org` (demande de l'utilisateur du 2026-11-24 ; décision D-62 de NautiLink) : le serveur central de NautiLink (en Go, API) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-11
- **Dépend de** : TODO-2.72, TODO-2.73, TODO-2.74, TODO-3.18

## Références

Citées dans le texte de l'action : D-62.

## Objectif

NautiLink sur le Pi de `vdl.moulard.org` (demande de l'utilisateur du 2026-11-24 ; décision D-62 de [NautiLink](https://github.com/gmoulard/NautiLink)) : le serveur central de NautiLink (en Go, API, plateforme Web, espace administrateur) installé par « Docker Compose libre », **pas** dans le catalogue public, publié à `https://vdl.moulard.org/nautilink/`, avec `https://nautilink.moulard.org` qui y redirige. Débloqué le 2026-11-25 : squelette du serveur NautiLink fait (TODO-3.7 de NautiLink), fonctions ci-dessous réalisées ; reste une version de la console et l'installation sur le Pi.

## Critères d'acceptation

sur le Pi de `vdl.moulard.org`, NautiLink installé par « Docker Compose libre », ouvert depuis un téléphone en 5G à `https://nautilink.moulard.org`, base dans le PostgreSQL partagé, e-mail d'essai reçu par le relais, données gardées après un redémarrage, une mise à jour et une restauration de sauvegarde.

## Décision attendue

Constaté le 2027-01-02 : d'après le `CLAUDE.md` du dépôt NautiLink, son serveur est passé du Pi à une machine Oracle Cloud (D-362 de NautiLink) et la configuration du Pi y est retirée (D-427). L'objectif de cette action n'a donc plus cours tel quel. Garder l'action, la retirer, ou la remplacer par un essai de « Docker Compose libre » avec une autre application (TODO-2.72 à TODO-2.74) : à l'utilisateur de choisir.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
