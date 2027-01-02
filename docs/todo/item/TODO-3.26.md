# TODO-3.26 — Nextcloud de pi-issy2 injoignable depuis internet (signalé par l'utilisateur le 2026-12-10 : « l'install de nextcloud plante ») …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-28
- **Dépend de** : TODO-3.22

## Objectif

Nextcloud de pi-issy2 injoignable depuis internet (signalé par l'utilisateur le 2026-12-10 : « l'install de nextcloud plante », page « Cette page n'existe pas » et certificat refusé sur `https://cloud.issy2.pi-appliance.com/`). Constat du 2026-12-10 : Nextcloud est bien installé et répond sur pi-issy2 ; trois causes. (1) pi-issy2 est publié par pi-issy1 (TODO-3.22) mais a aussi réservé sa propre adresse `issy2.pi-appliance.com`, qui mène à la même box donc à pi-issy1, qui ne la fait pas suivre (seulement `pi-issy2.issy.pi-appliance.com` et `*.pi-issy2…`) : il répond lui-même, avec son certificat local et sa page d'erreur. (2) Sur pi-issy2, les routeurs de cette adresse (console et `<service>.issy2.pi-appliance.com`) demandent leur certificat par le défi HTTP, qui arrive à pi-issy1 : aucun certificat Let's Encrypt obtenu. (3) Le manifeste de Nextcloud force `OVERWRITEHOST` à l'adresse de la maison : depuis internet, Nextcloud renvoie vers `https://cloud-pi-issy2.local/login`, et les adresses relayées manquent à `trusted_domains`.

## Critères d'acceptation

tests Go ; sur pi-issy2, depuis un téléphone en 4G, `https://cloud.issy2.pi-appliance.com/` ouvre la page de connexion de Nextcloud avec un certificat Let's Encrypt valide, et la connexion reste sur cette adresse.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Pi d'entrée : faire suivre aussi l'adresse pi-appliance.com du Pi publié (`issy2.pi-appliance.com`, `*.issy2.pi-appliance.com`), donnée par le Pi publié au jumelage et à chaque suivi ; refusée si c'est une adresse du Pi d'entrée ou d'un autre Pi publié. Fait le 2026-12-10 (spécification 7.4, `internal/console/homerelay.go`, test `TestHomeRelayOwnAddress`) ; demande une version de la console, installée sur pi-issy1 et pi-issy2.
- [~] Pi publié : certificats de ses propres adresses par le défi TLS-ALPN (`letsencryptalpn`) tant qu'il passe par un Pi d'entrée. Fait le 2026-12-10 (`certResolver` de `internal/console/internet.go`). Sorti dans la 0.5.14 (2026-12-10), installée sur pi-issy1 et pi-issy2 : pi-issy1 fait bien suivre `cloud.issy2.pi-appliance.com`, mais son Traefik répondait lui-même aux défis TLS-ALPN (« tls: unrecognized name ») : `allowACMEByPass: true` sur l'entrée `websecure` de `traefik.yml`, posé à la main sur pi-issy1 le 2026-12-10 ; demande une version pour les autres Pi (et pour que la mise à jour suivante de pi-issy1 le garde). Vérifié le 2026-12-10 depuis pi-issy1 (même chemin qu'un visiteur d'internet) : certificats Let's Encrypt obtenus pour `issy2.pi-appliance.com`, `cloud.issy2.pi-appliance.com` et les noms relayés en `pi-appliance.com`, `https://cloud.issy2.pi-appliance.com/` renvoie vers sa page de connexion (200) ; reste l'essai depuis un téléphone en 4G.
- [~] Nextcloud : plus d'`OVERWRITEHOST` (le nom demandé est gardé, `trusted_domains` protège). Fait le 2026-12-10 (manifeste et catalogue publié) ; sur pi-issy2, retiré à la main du `compose.yaml` et de `config.php` : `cloud.issy2.pi-appliance.com` renvoie vers sa propre page de connexion. Un Nextcloud déjà installé ailleurs garde `overwritehost`.
- [ ] Adresses relayées (`cloud.pi-issy2.issy.pi-appliance.com`) ajoutées à `trusted_domains` de Nextcloud.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
