# TODO-2.46 — Générateurs de sites statiques (SSG) MkDocs, Astro, Hugo, Jekyll et Next.js : manifestes `marketplace/hugo/`, `mkdocs/`, `jekyll/`, `astro/`, `nextjs/` (constructeur + nginx) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-9
- **Dépend de** : TODO-2.43

## Objectif

Générateurs de sites statiques (SSG) MkDocs, Astro, Hugo, Jekyll et Next.js : manifestes `marketplace/hugo/`, `mkdocs/`, `jekyll/`, `astro/`, `nextjs/` (constructeur + nginx), sources déposées par Nextcloud (nouvelle clé `files` des manifestes), site reconstruit à chaque changement, site précédent gardé en cas d'échec, état de la construction dans la console (spécification 6.3) ; page d'attente qui explique comment publier la première page (dossier Nextcloud, site minimal propre à chaque générateur, journal), pour les cinq générateurs et le Site web, essayée sous Docker le 2026-11-23 ; essayés sous Docker (amd64), à vérifier sur un vrai Pi (durée et mémoire des constructions).

## Critères d'acceptation

essai réussi sur un vrai Pi : un site de chaque générateur construit et reconstruit après un changement, durée et mémoire notées, site précédent gardé en cas d'échec.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [x] FTP du site web retiré le 2026-11-20 : l'image `stilliard/pure-ftpd:hardened-1.0.52` n'existait pas sur Docker Hub, et `stilliard/pure-ftpd` n'a pas de version `arm64`, ce qui faisait échouer l'installation du site web. Le dépôt d'un ZIP est retiré en même temps.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
