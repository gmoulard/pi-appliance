# TODO-2.101 — Installation d'un nouveau Pi plus simple (demandes de l'utilisateur du 2026-12-04, spécification 5.1 et 8.1)

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-4
- **Dépend de** : aucune

## Objectif

Installation d'un nouveau Pi plus simple (demandes de l'utilisateur du 2026-12-04, spécification 5.1 et 8.1). Réalisé : chaque Wi-Fi trouvé est un grand bouton framboise (le choisi plus foncé et entouré) ; copier-coller dans le mot de passe et sa confirmation (coller n'était pas bloqué ; Ctrl+C et Ctrl+X copient la sélection d'un mot de passe masqué, que le navigateur refuse de copier ; « Afficher » sur un téléphone) ; plus d'étape « Langue » (celle du navigateur, sinon le français, changée en bas de la page) ; plus de carte « Protégez votre compte » pour le premier administrateur (`POST api/setup` enregistre la proposition comme faite ; la double authentification reste dans « Mon compte » et proposée aux comptes invités). Textes dans les 12 langues, test Go (`TestSetupDoesNotOfferTwoFactor`), écrans essayés dans Chromium (console avec un faux `network.sh`).

## Critères d'acceptation

sur un vrai Pi, avec un téléphone Android et un iPhone, la liste des Wi-Fi en boutons framboise faciles à toucher, un mot de passe collé dans les deux cases à la création du compte, l'assistant sans question de langue ni de double authentification.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
