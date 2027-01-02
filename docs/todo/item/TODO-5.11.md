# TODO-5.11 — Traduction dans les 12 langues

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-6
- **Dépend de** : aucune

## Objectif

Traduction dans les 12 langues.

## Critères d'acceptation

chaque page du site lisible dans les 12 langues, arabe et persan de droite à gauche, choix de la langue sur chaque page.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Site, première étape (2026-11-24, spécification 13) : accueil et marketplace dans les 12 langues (`docs/<langue>/`, textes dans `docs/_data/textes/<langue>.yml`), menu « Langue » sur chaque page, `lang`, `dir="rtl"` (arabe, persan), `hreflang`, accueil français qui ouvre la langue du navigateur ou celle choisie (`docs/langue.js`), étiquettes, catégories et libellés du catalogue traduits, pied de page (dates) dans la langue de la page. Construit avec Jekyll 4.4 et les plugins de GitHub Pages ; essayé dans Chromium (renvoi selon la langue, choix gardé, 11 pages marketplace et accueils, téléphone sans défilement horizontal, liens internes). Reste à vérifier : construction par GitHub Pages en ligne, lecture sur le téléphone en arabe et en persan.
- [ ] Faire relire les traductions par des personnes de chaque langue (écrites par Claude, sans relecture) ; à chaque changement du français (`_data/textes/fr.yml`, `marketplace.md`), changer les 11 autres et la date `traduit_le` de l'en-tête des pages traduites (« Traduit d'après la version française du … », en bas de chaque page traduite).
- [ ] Traduire le guide utilisateur (environ 40 ko de texte, trop gros pour cette étape), puis le premier démarrage et l'installation ; d'ici là, les pages traduites renvoient au guide français, en le disant.
- [ ] Noms et descriptions des applications du catalogue dans les 12 langues : demande une nouvelle clé de manifeste (par exemple `description_en`), donc `cmd/` et `internal/` et une version, lisible par les consoles déjà installées (spécification 6.5).
- [ ] Spécification, avancement, charte et pages du projet : restent en français (choix du 2026-11-24, destinées aux contributeurs).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
