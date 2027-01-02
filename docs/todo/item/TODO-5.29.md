# TODO-5.29 — Toutes les cartes de la console affichées (demande de l'utilisateur du 2026-11-25 : « valider que tous les blocs sont bien affichés ; le bloc mise à jour système disparaît ») (spécification 5.2, 9.2)

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-17
- **Dépend de** : TODO-5.22, TODO-4.5

## Objectif

Toutes les cartes de la console affichées (demande de l'utilisateur du 2026-11-25 : « valider que tous les blocs sont bien affichés ; le bloc mise à jour système disparaît ») (spécification 5.2, 9.2). Cause : la carte « Mises à jour » se cachait à la première lecture manquée de `api/updates` (par exemple quand Docker, donc Traefik, redémarre pendant l'installation des correctifs du système) et n'était plus relue ; un échec de `api/system` cachait tout « Mon Pi » pour de bon. Fait : carte cachée seulement sur `401`, `403`, `404`, sinon gardée avec « La console ne répond pas pour l'instant… » et relue toutes les 5 secondes ; « Mon Pi » gardé et relu chaque minute (`app.js`, 12 langues) ; essai `system/tests/console-cards-test.sh` (Chromium sans tête : chaque carte attendue d'un administrateur à l'ouverture, tout affiché, chaque thème, panne simulée), qui échoue sans la correction. Reste : essai sur un vrai Pi.

## Critères d'acceptation

sur un vrai Pi, la carte « Mises à jour » reste affichée pendant et après l'installation des correctifs du système, puis dit le résultat ; `system/tests/console-cards-test.sh` réussit.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
