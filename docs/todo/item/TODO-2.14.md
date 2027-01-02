# TODO-2.14 — API réseau de la console (`internal/network`, branchée sur `/usr/local/lib/pi-appliance/network.sh`, option `-network-script`), réservée à l'administrateur connecté …

- **Section du TODO** : 2. Étape 1 — Local / Image système (4)
- **Lot** : LOT-3
- **Dépend de** : TODO-2.7

## Objectif

API réseau de la console (`internal/network`, branchée sur `/usr/local/lib/pi-appliance/network.sh`, option `-network-script`), réservée à l'administrateur connecté ; essayée contre un faux `network.sh`, reste l'essai sur un vrai Pi (ligne ci-dessus) :

## Critères d'acceptation

essai réussi sur un vrai Pi : liste des Wi-Fi, connexion au Wi-Fi de la maison (bon et mauvais mot de passe), câble, point d'accès rouvert en cas d'échec.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- `GET api/network` → `network.sh status` : `{"accessPoint": {"open", "ssid", "reason", "closesInSeconds"}, "configured": "" | "wifi" | "wired", "wired": {"connected"}, "wifi": {"connected", "ssid"}, "addresses": ["192.168.1.20"], "lastError": ""}` ;
- `GET api/network/wifi` → `network.sh wifi-list` : `{"scannedAt", "networks": [{"ssid", "signal" (0 à 100), "security": "open" | "wpa" | "wpa3" | "enterprise"}]}` ;
- `POST api/network/wifi/scan` → `network.sh wifi-scan` : même réponse ; prévenir que le point d'accès se ferme quelques secondes (le téléphone se reconnecte) ;
- `POST api/network/wifi` `{"ssid", "password", "hidden"}` → `network.sh wifi-join` (corps passé tel quel sur l'entrée standard) : répondre `202` **avant** de lancer la commande (quelques secondes plus tard), car le point d'accès se ferme et le téléphone perd la réponse ; dire à l'utilisateur de rejoindre le Wi-Fi de la maison puis d'ouvrir `https://pi-appliance.local/pi-appliance`. En cas d'échec, le point d'accès se rouvre et `lastError` vaut `wrong-password`, `not-found`, `timeout` ou `failed` ;
- `POST api/network/wired` → `network.sh wired` : `{"ok": true}` ou `{"ok": false, "error": "no-cable", "message"}` ;
- écrans du portail : liste des Wi-Fi, mot de passe, choix du câble, temps restant avant la fermeture du point d'accès, explication de l'alerte du certificat.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
