# TODO-5.45 — Sous-étiquettes exclusives de « Mon Pi » (demande de l'utilisateur du 2026-12-04 : « dans le tag mon pi fait des sous tag exclusif : etat, Reseaux, Appli Mobile, Stockage SD/DD, Interne, compte) » …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-17
- **Dépend de** : TODO-5.22, TODO-5.28

## Objectif

Sous-étiquettes exclusives de « Mon Pi » (demande de l'utilisateur du 2026-12-04 : « dans le tag mon pi fait des sous tag exclusif : etat, Reseaux, Appli Mobile, Stockage SD/DD, Interne, compte, e-mail, OpenID et repartie les cartes dans ces tag de niv2 ») (spécification 5.2). **Fait le 2026-12-04** : les 4 thèmes (« Réseau et internet », « État », « Entretien », « Comptes et appareils ») remplacés par 8 thèmes, un seul par case ; « Mises à jour » n'est plus que dans « Interne » ; « Services reliés » (OpenID Connect) sort de « Comptes » dans sa propre section ; « Mon compte » range ses cartes une à une (« Appareils » dans « Appli mobile », les autres dans « Compte ») ; libellés dans les 12 langues ; `system/tests/console-cards.cjs` adapté (un seul thème par case). `go test ./...` et `console-cards-test.sh` passés le 2026-12-04 (erreur du test corrigée : la carte « Mises à jour » n'était jamais attendue, `=== theme === "Interne"`). Reste : essai sur un vrai Pi.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
