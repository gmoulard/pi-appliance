# TODO-5.27 — Cartes par ordre alphabétique (demande de l'utilisateur du 2026-11-25 : « ordonne les blocs par ordre alphabétique ») (spécification 5.2)

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-17
- **Dépend de** : TODO-5.22

## Objectif

Cartes par ordre alphabétique (demande de l'utilisateur du 2026-11-25 : « ordonne les blocs par ordre alphabétique ») (spécification 5.2). Fait : « Marketplace » rangée par ordre alphabétique des noms d'application (ordre de la langue de la console, sans majuscules ni accents), Cockpit compris, « Docker Compose libre » à la fin (`app.js`) ; « Mes services » l'était déjà (TODO-5.22) ; « Mon Pi » garde son ordre (« Mises à jour » en premier, demande du 2026-11-25 ; titres qui changent avec la langue, cartes sans titre) : à confirmer par l'utilisateur ; vérifié par `system/tests/console-cards-test.sh`. Reste : essai sur un vrai Pi.

## Critères d'acceptation

sur un vrai Pi, la Marketplace (catalogue en ligne compris) et « Mes services » sont par ordre alphabétique ; `system/tests/console-cards-test.sh` réussit.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
