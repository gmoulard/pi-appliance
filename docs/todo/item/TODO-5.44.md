# TODO-5.44 — Bouton « Mettre à jour pi-appliance » dans « Mises à jour » (demande de l'utilisateur du 2026-12-04 : « Dans "Mises à jour" mettre un bouton "update pi-appliance" qui recherche et installe la) » …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-30
- **Dépend de** : TODO-5.26

## Objectif

Bouton « Mettre à jour pi-appliance » dans « Mises à jour » (demande de l'utilisateur du 2026-12-04 : « Dans "Mises à jour" mettre un bouton "update pi-appliance" qui recherche et installe la dernière version si elle existe ») (spécification 5.4). **Fait le 2026-12-04** : le bouton est toujours dans la carte « Mises à jour » (sauf pendant une installation) ; il cherche la dernière version publiée sur le canal (`POST api/updates/appliance/check`, `updates.Checker.CheckAppliance`, sans `apt-get update`), puis, après confirmation, l'installe comme « Installer pi-appliance <version> » (même suivi, même retour arrière) ; sinon il dit « pi-appliance est à jour » (avec la version), qu'une installation est en cours, ou que la version demande une nouvelle image ; libellé « Installer pi-appliance <version> » quand la nouvelle version est déjà connue (`app.js`, 12 langues). Test `TestCheckApplianceHTTP`, `go vet ./... && go test ./...` réussis. Demande une nouvelle version de la console. Reste : essai dans un navigateur et sur un vrai Pi (mise à jour réelle depuis le bouton).

## Critères d'acceptation

sur un vrai Pi qui n'a pas la dernière version, « Mettre à jour pi-appliance » la trouve, l'installe après confirmation et la page se recharge sur la nouvelle version ; sur un Pi à jour, le bouton dit « pi-appliance est à jour » ; sans internet, un message clair.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
