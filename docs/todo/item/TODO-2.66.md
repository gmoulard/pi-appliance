# TODO-2.66 — Wi-Fi associé sans rien taper au premier démarrage (spécification 4 ; demande de l'utilisateur du 2026-11-22)

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-3
- **Dépend de** : aucune

## Objectif

Wi-Fi associé sans rien taper au premier démarrage (spécification 4 ; demande de l'utilisateur du 2026-11-22). Code écrit le 2026-11-23, pas encore essayé sur un vrai Pi.

## Critères d'acceptation

sur un vrai Pi au premier démarrage, avec une Livebox, le Pi rejoint le Wi-Fi de la maison après le bouton de la console puis le bouton WPS de la box, sans rien taper, et le retrouve après un redémarrage ; sans appui à temps, la console le dit en langage courant et la saisie à la main reste possible.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [ ] Essai sur un vrai Pi (3B+ et 4) avec une Livebox, au premier démarrage puis Pi déjà relié : association, Wi-Fi retrouvé après un redémarrage, erreur sans appui ; noter ce qui marche.
- [~] `network.sh wifi-wps` : NetworkManager ne fait pas le WPS sans agent de secrets, la puce lui est donc reprise le temps de l'appui (`managed no`) ; un `wpa_supplicant` à part (configuration dans `/run/pi-appliance/wps`, effacée aussitôt) reçoit le nom et le mot de passe, puis `wifi_join` les enregistre sous `pi-appliance-wifi` ; erreurs `wps-timeout` et `wps-failed`, point d'accès rouvert au premier démarrage ; essais dans `system/tests/network-test.sh`.
- [~] Console : bouton « Associer avec le bouton de la box » en premier (`POST api/network/wifi/wps`, réponse avant la fermeture du point d'accès), confirmation avant la coupure, consignes ensuite, résultat lu dans l'état (`lastError`) ; textes dans les 12 langues ; saisie à la main gardée.
- [ ] Piste : code QR Wi-Fi de l'étiquette de la box lu par l'application mobile (pi-appliance-pwa, jsQR), le mot de passe n'allant qu'au Pi.
- [ ] Piste : Wi-Fi Easy Connect (DPP), si le pilote de la puce du Pi et `wpa_supplicant` le permettent.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
