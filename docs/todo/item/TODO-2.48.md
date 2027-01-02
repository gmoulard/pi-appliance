# TODO-2.48 — Valider la cohabitation de plusieurs Raspberry Pi pi-appliance dans la même maison : noms réseau uniques, accès à chaque console et service, absence de conflits réseau et procédure de configuration

- **Section du TODO** : 2. Étape 1 — Local / Image système (4)
- **Lot** : LOT-2
- **Dépend de** : TODO-2.7

## Objectif

Valider la cohabitation de plusieurs Raspberry Pi pi-appliance dans la même maison : noms réseau uniques, accès à chaque console et service, absence de conflits réseau et procédure de configuration.

## Critères d'acceptation

essais de [Essais avec plusieurs Pi](../../essais-plusieurs-pi.md) réussis avec deux Pi allumés dans la même maison : noms uniques, chaque console et chaque service joignables, pas de conflit.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Noms réseau uniques : `pi-appliance-XXXX` au premier démarrage (adresse matérielle), nom d'hôte, `<nom>.local` et Wi-Fi de configuration ; nom modifiable dans la console (par exemple `salon`) ; certificat refait (`name.sh`, `network.sh name`, `POST api/network/name`, `system/tests/name-test.sh`). À vérifier sur un vrai Pi, avec deux Pi allumés.
- [x] Wi-Fi de configuration sans accès à internet ni à la maison (pare-feu `ap-firewall.nft`, `system/tests/ap-firewall-test.sh`) : cause probable de l'incident du 2026-11-19.
- [x] Procédure d'essai sur du vrai matériel, dans une maison (plusieurs Pi) et dans plusieurs (DuckDNS, accès direct, VPN) : [Essais avec plusieurs Pi](../../essais-plusieurs-pi.md). Essais à faire avec une image construite après `bed9884`.
- [x] Nom vérifié à l'arrivée sur le réseau de la maison, au lieu de le proposer pendant la mise en route (remarque du premier essai sur Pi 3B+, 2026-11-20) : `name.sh check`, lancé une fois par démarrage par `ap.sh` dès que le Pi est relié, et par `network.sh wired` avant la réponse à la console ; nom pris (`avahi-resolve-host-name`, ou Pi renommé par avahi) → `<nom>-2`, `-3`, `-4`, sinon `pi-appliance-XXXX` au hasard ; nouveau nom annoncé par la console avec le câble ; paquet `avahi-utils` ajouté (`install.sh`). Testé sans Pi, avahi simulé (`system/tests/name-test.sh`).
- [ ] À essayer sur un vrai Pi, avec un autre appareil déjà nommé `<nom>` (par exemple un second Pi renommé ou un ordinateur dont on change le nom d'hôte) : réponse réelle d'`avahi-resolve-host-name` quand deux appareils annoncent le même nom (le Pi peut se répondre à lui-même en premier), détection du renommage `<nom>-2` d'avahi, délai d'avahi après l'arrivée sur le réseau (`CHECK_DELAY`, 5 secondes), certificat et Traefik relancés, console jointe sous le nouveau nom.
- [ ] Avec le Wi-Fi, le nouveau nom n'est connu qu'après la bascule : la console ne peut pas l'annoncer (même limite que l'adresse IP, TODO-2.58).
- [~] Le Pi changeait de nom à chaque démarrage et à chaque mise à jour (vrai Pi 3B+, v0.3.5, 2026-12-03 : `pi-issy1`, choisi dans la console, devenu `pi-issy1-2`) : `name.sh check` comparait la réponse d'avahi aux seules adresses de `hostname -I` au moment de la réponse, alors qu'`ap.sh` le lance juste après avoir fermé le Wi-Fi de configuration (`10.42.0.1` encore dans le cache d'avahi), et le refaisait à chaque démarrage, même pour un nom choisi par l'administrateur. Corrigé (spécification 4, « Nom libre sur le réseau de la maison ») : nom **confirmé** (`name-confirmed`) quand il est choisi dans la console ou trouvé libre une fois, et alors jamais plus changé par `check` ; seul le nom de départ `pi-appliance-XXXX` est vérifié (y compris après une remise à zéro) ; réponse comparée à toutes les adresses du Pi (`ip -o addr`, IPv4 et IPv6, Docker compris) et à celles qui sont toujours au Pi (Wi-Fi de configuration `10.42.0.*`, lien local, boucle locale) ; autre appareil vu deux fois à 5 secondes d'écart ; avahi pas prêt : rien n'est décidé ; avahi qui a renommé le Pi sans qu'un autre appareil ait le nom : relancé, nom gardé. Tests sans Pi : `system/tests/name-test.sh` (le Pi qui se répond par son câble, Docker, IPv6 ou `10.42.0.1`, réponse d'un instant, avahi pas prêt, nom confirmé, Pi d'une version précédente). À vérifier sur un vrai Pi : nom gardé après plusieurs redémarrages et une mise à jour ; nom de départ encore vérifié face à un second Pi du même nom.
- [x] Les adresses des services (`<service>.<nom>.local`) n'étaient pas annoncées par avahi (vu sur le Pi 3B+ le 2026-11-20 : `www.pi3b-plus.local` introuvable depuis Chrome sous Windows, `pi3b-plus.local` joignable) : `mdns.sh` et `pi-appliance-mdns.service` annoncent chaque service installé (`avahi-publish -a -R`), revérifié toutes les 15 secondes (services, adresse IP, nom du Pi, avahi relancé) ; test sans Pi `system/tests/mdns-test.sh`, faux avahi.
- [ ] À essayer sur un vrai Pi : `avahi-resolve-host-name -4 www-<nom>.local` depuis un autre Linux, puis ouvrir `https://www-<nom>.local/` depuis un Mac, un iPhone, un Android récent et Windows 10/11 (attendu : partout, TODO-2.61) ; Pi relié à la fois par câble et Wi-Fi (une seule adresse annoncée, celle du câble) ; changement d'adresse IP et de nom.
- [~] Après un changement de nom, les nouveaux services prennent le nouveau `<nom>.local` sans redémarrer la console (`services.Manager.Renamed`, appelé par `POST api/network/name` ; une adresse donnée par `-domain` ne bouge pas). À vérifier sur un vrai Pi.
- [~] Les services déjà installés gardaient l'ancien `<service>.<ancien nom>.local` (labels Traefik, `PI_HOST`) : ils sont déplacés d'eux-mêmes vers `<service>-<nouveau nom>.local` après le changement de nom, sans rien proposer (`services.Manager.Relocate`, TODO-2.61). À vérifier sur un vrai Pi.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
