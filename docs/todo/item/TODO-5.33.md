# TODO-5.33 — Appairage de l'application mobile depuis internet (demande de l'utilisateur du 2026-12-03), pour un compte avec double authentification (spécification 8.1). **Fait le 2026-12-03** …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-29
- **Dépend de** : TODO-3.12 (console ouverte sur internet)

## Objectif

Appairage de l'application mobile depuis internet (demande de l'utilisateur du 2026-12-03), pour un compte avec double authentification (spécification 8.1). **Fait le 2026-12-03** : `api/device/code` et `api/device/pair` ne sont plus à la maison seulement ; console ouverte sur internet, ils refusent (403, message en langage courant) un compte sans double authentification, y compris avec un code tiré à la maison (`auth.ErrPairingTwoFactor`) ; tests Go (`TestDevicePairingFromInternet`). Sorti dans la version 0.3.1 (2026-12-03).

## Critères d'acceptation

sur un vrai Pi dont la console est ouverte sur internet, depuis un téléphone en 4G, un compte avec double authentification appaire le téléphone ; un compte sans double authentification est refusé avec un message clair.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
