# TODO-5.36 — « Le Pi ne répond pas » dans l'application loin de la maison, console ouverte sur internet (constat de l'utilisateur du 2026-12-03 avec pi-vdl, `vdl.moulard.org`, depuis le Wi-Fi du travail) …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-29
- **Dépend de** : TODO-5.31, TODO-3.12

## Objectif

« Le Pi ne répond pas » dans l'application loin de la maison, console ouverte sur internet (constat de l'utilisateur du 2026-12-03 avec pi-vdl, `vdl.moulard.org`, depuis le Wi-Fi du travail) : l'application ne connaissait l'adresse internet de la console que par le code QR de « Mon Pi » (paramètre `w`) ; un Pi ajouté par recherche ou par son adresse n'en avait pas. **Fait le 2026-12-03** : `api/hello` rend `internet` (adresse de la console sur internet, console ouverte seulement), gardé par l'application (`applyHello`) ; tests Go (`TestHelloInternet`) et Flutter (`test/hello_test.dart`). Sorti dans la version 0.3.2 de la console (2026-12-03) et l'application 2.1.0 build 1037. Contournement en attendant : ajouter de nouveau le Pi en scannant le code QR de « Mon Pi ».

## Critères d'acceptation

un téléphone qui a ajouté pi-vdl par recherche à la maison ouvre sa console depuis le Wi-Fi du travail ou en 4G.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
