# TODO-5.22 — Réorganiser les tuiles de l'interface, avec une sélection par étiquettes (`tags`) (spécification 5.2 ; réponses de l'utilisateur du 2026-11-22)

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-6
- **Dépend de** : aucune

## Objectif

Réorganiser les tuiles de l'interface, avec une sélection par étiquettes (`tags`) (spécification 5.2 ; réponses de l'utilisateur du 2026-11-22). Fait : barre à deux niveaux en haut de la console (types « Mon Pi », « Mes services », « Marketplace », puis thèmes de Mon Pi ou étiquettes du catalogue), choix multiple « l'un ou l'autre », tout affiché par défaut, choix gardé sur l'appareil ; page réordonnée (Mon Pi et tout ce qui s'y rattache, puis Mes services par ordre alphabétique, puis Marketplace) ; étiquettes des services hors catalogue choisies par l'administrateur (`PUT api/services/<nom>/tags`, `instance.json` ; réglage retiré le 2026-11-27, TODO-5.28) ; page marketplace du site : plusieurs étiquettes, choix dans l'adresse (`#etiquette=…`). Textes dans les 12 langues ; tests Go ; essayée dans Chromium (console avec de faux services, site avec le catalogue publié).

## Critères d'acceptation

essai réussi sur un vrai Pi, avec de vrais services et un compte non administrateur (barre « Mon Pi » réduite à « Mon compte »), sur téléphone.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
