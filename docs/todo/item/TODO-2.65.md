# TODO-2.65 — Écran « Réseau de la maison » faux sur un Pi déjà relié (capture du 2026-11-22) : « Le Pi n'est relié à aucun réseau. Adresse : 192.168.1.196. » et « Aucun Wi-Fi trouvé pour l'instant. »

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-3
- **Dépend de** : aucune

## Objectif

Écran « Réseau de la maison » faux sur un Pi déjà relié (capture du 2026-11-22) : « Le Pi n'est relié à aucun réseau. Adresse : 192.168.1.196. » et « Aucun Wi-Fi trouvé pour l'instant. ». Cause : `network.sh` lisait le nom du Wi-Fi dans la liste des Wi-Fi de nmcli (colonne `ACTIVE`), vide tant qu'aucune recherche n'a eu lieu depuis le démarrage ; la liste de la console n'est remplie qu'à l'ouverture du point d'accès ou par « Chercher à nouveau ». Corrigé (spécification 4) : l'état de la puce (`nmcli device status`) fait foi, le nom vient du réglage enregistré (`home_wifi_ssid`, `common.sh`), essai dans `system/tests/network-test.sh` ; la console lance d'elle-même une recherche quand la liste est vide et le point d'accès fermé (rien n'est coupé).

## Critères d'acceptation

sur un vrai Pi relié au Wi-Fi de la maison et redémarré, la carte dit « Le Pi est relié au Wi-Fi « … » » avec un point vert, et la liste des Wi-Fi visibles se remplit sans toucher à « Chercher à nouveau ».

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
