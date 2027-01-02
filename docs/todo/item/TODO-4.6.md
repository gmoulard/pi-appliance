# TODO-4.6 — VPN WireGuard avec QR code (6.3) : manifeste `marketplace/wireguard/` (`linuxserver/wireguard`, port UDP 51820 du Pi par la nouvelle clé `host_ports`, service sans page web), clés tirées sur le Pi …

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-16
- **Dépend de** : TODO-3.8

## Objectif

VPN WireGuard avec QR code (6.3) : manifeste `marketplace/wireguard/` (`linuxserver/wireguard`, port UDP 51820 du Pi par la nouvelle clé `host_ports`, service sans page web), clés tirées sur le Pi, écran « Appareils » avec QR code montré une fois, `AllowedIPs` limités au réseau de la maison ; à vérifier sur un vrai Pi, avec un téléphone hors de la maison. La redirection du port UDP 51820 sur la box : par UPnP ou à la main (TODO-3.8).

## Critères d'acceptation

essai réussi sur un vrai Pi : téléphone hors de la maison relié par le code QR, réseau de la maison joignable, rien d'autre.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
