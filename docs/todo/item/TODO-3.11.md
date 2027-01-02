# TODO-3.11 — Console fermée sur internet par défaut (8.3) : Traefik limite désormais `/pi-appliance` aux plages privées IPv4, à la boucle locale et aux plages locales IPv6, avec une priorité basse …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-13
- **Dépend de** : TODO-3.9, TODO-4.6

## Objectif

Console fermée sur internet par défaut (8.3) : Traefik limite désormais `/pi-appliance` aux plages privées IPv4, à la boucle locale et aux plages locales IPv6, avec une priorité basse ; le test Traefik vérifie le refus d'une source hors liste autorisée et laisse passer les routeurs des services. Reste à définir les plages réelles du VPN et du tunnel relais : si le pair du relais a une adresse privée, `ClientIP` l'autorise aussi. L'accès depuis un LAN IPv6 à adresse globale était également refusé : tranché le 2026-11-26, la console accepte aussi le préfixe IPv6 global du réseau de la maison, lu sur le Pi (adresses de l'interface vers la box, mises à jour quand il change), avec les mêmes plages pour Traefik (`pi-appliance-home@file`) et le pare-feu home-ports ; fait le 2026-11-26 (`internal/services/homeipv6.go`, `dynamic/home.yml` réécrit par la console, tests de refus et d'acceptation ; demande une nouvelle version, pas sortie). Ne pas cocher avant d'avoir défini ces réseaux et validé leur séparation. Plage du VPN définie le 2026-11-26 : `10.13.13.0/24`, appareils masqués derrière l'adresse Docker du conteneur WireGuard, acceptés comme la maison ; test Go `TestConsoleRangesMatchHome` (plages de la console identiques à `pi-appliance-home@file` et au pare-feu, adresses d'internet refusées, maison, Docker et VPN acceptés). Tranché le 2026-11-26 : sur un réseau IPv6 où le Pi n'a qu'une adresse en /128 (DHCPv6), le /64 qui la contient est considéré comme la maison (console, Traefik `home.yml`, pare-feu home-ports) ; la console de secours sur son port garde les adresses privées seulement. Fait le 2026-11-26 (`homeIPv6Prefix`, tests `TestHomeIPv6Prefix`, `TestHomeIPv6From128` : adresse du /64 acceptée, adresse hors du /64 refusée ; demande une nouvelle version, pas sortie). Reste : la plage du relais (TODO-3.9, boucle locale à exclure si le tunnel arrive par SSH), l'essai sur un vrai Pi (dont un réseau de la maison en IPv6 globale et un changement de préfixe par la box).

## Critères d'acceptation

plages du VPN et du relais définies ; console refusée depuis internet et par le relais, acceptée depuis la maison et le VPN ; essai sur un vrai Pi.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
