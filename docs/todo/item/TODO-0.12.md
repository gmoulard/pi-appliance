# TODO-0.12 — Tableau des performances des vrais Pi (demande de l'utilisateur du 2026-12-07 : « garde un tableau des performances avec mes pi », vdl.moulard.org, issy.moulard.org, pi-issy1.local, pi-issy2.local)

- **Section du TODO** : 0. Ménage du dépôt
- **Lot** : LOT-23
- **Dépend de** : aucune

## Objectif

Tableau des performances des vrais Pi (demande de l'utilisateur du 2026-12-07 : « garde un tableau des performances avec mes pi », vdl.moulard.org, issy.moulard.org, pi-issy1.local, pi-issy2.local). Fait le 2026-12-07 : [docs/performances.md](../../performances.md), une ligne par Pi et par page à chaque passage de `TestPiLoadTime` (`internal/loadtime/pis_test.go`, `PI_APPLIANCE_PIS`, `PI_APPLIANCE_PERF_FILE`) : connexion et page introuvable, dans les conditions du test avant publication. Première mesure : vdl 745 ms et 132 ms, issy 918 ms et 63 ms ; pi-issy1 et pi-issy2 non mesurés, leur certificat local auto-signé n'est pas reconnu par la machine de mesure. Le 2026-12-07, pi-issy2 (Pi 3B+, 0.5.7) mesuré par un tunnel SSH vers sa console (sans Traefik ni chiffrement) : connexion de 440 à 740 ms, page introuvable de 42 à 108 ms en cinq passages ; un pic à 2 279 ms juste après la mise à jour.

## Critères d'acceptation

les quatre Pi mesurés (fait pour vdl et issy ; pi-issy1 et pi-issy2 : certificat du Pi reconnu par la machine de mesure, décision de l'utilisateur) ; console de l'administrateur connecté mesurée aussi (compte de mesure à prévoir) ; mesure refaite après chaque version publiée.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
