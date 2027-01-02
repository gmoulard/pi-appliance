# TODO-2.96 — Logo pi-appliance dans l'onglet du navigateur des services (demande de l'utilisateur du 2026-12-03, exemple : `https://vdl.moulard.org/docs/`, page d'attente d'un site) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-26
- **Dépend de** : —. **Fait le 2026-12-03** (spécification, « Logo dans l'onglet », après les pages d'erreur) : routeur Traefik `pi-appliance-favicon` (`/favicon.ico`, priorité 2) vers `/pi-appliance/favicon.png` (logo de la console, 180 × 180) ; logo en `data:` dans la page d'attente des 6 sites ; essayé avec Traefik v3.7.19 sous Docker (`/favicon.ico` vers le logo, `/` et 404 inchangés). Le script `system/tests/traefik-console-test.sh` vérifie aussi `/favicon.ico`, mais il échoue sur ce PC Windows dès sa première étape, avant et après ce changement. Reste : essai sur un vrai Pi (une nouvelle version : `system/` et `internal/`)

## Objectif

Logo pi-appliance dans l'onglet du navigateur des services (demande de l'utilisateur du 2026-12-03, exemple : `https://vdl.moulard.org/docs/`, page d'attente d'un site) : la page d'attente des sites ne donne pas d'icône et `/favicon.ico` à la racine de l'adresse du Pi répond 404.

## Critères d'acceptation

sur un vrai Pi, la page d'attente d'un site et un service sans icône montrent le logo pi-appliance dans l'onglet, sous l'adresse internet et sous l'adresse de la maison ; un service qui a son icône garde la sienne.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
