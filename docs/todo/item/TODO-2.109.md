# TODO-2.109 — Service pgAdmin pour une base PostgreSQL d'un autre Pi, par le VPN WireGuard de ce Pi-là (demande de l'utilisateur du 2026-12-08) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-10
- **Dépend de** : TODO-4.6

## Objectif

Service pgAdmin pour une base PostgreSQL d'un autre Pi, par le VPN WireGuard de ce Pi-là (demande de l'utilisateur du 2026-12-08 : « creer un service dans pi-appliance pour pgAdmin qui saura utiliser la connection VPN », pour la base de NautiLink). Fait (spécification 6.3) : manifeste `marketplace/pgadmin/` (pgAdmin 4 et client WireGuard `vpn` configuré par six paramètres), fiche `docs/services/pgadmin.md`.

## Critères d'acceptation

essai réussi sur deux vrais Pi : appareil ajouté au VPN WireGuard du Pi de la base, pgAdmin installé sur l'autre Pi avec sa configuration, page de pgAdmin ouverte à la maison, base de l'autre Pi consultée par son adresse dans le réseau de sa maison.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Mis en place à la main le 2026-12-08 (demande de l'utilisateur : « met en place sur issy les services nécessaires pour faire interroger la bd sur vdl ») : VPN WireGuard `vpn` installé sur pi-vdl (console 0.5.11), appareil « pgAdmin issy » (10.13.13.2) ; pgAdmin installé sur pi-issy1 par `pia compose` (le manifeste n'est pas encore dans le catalogue publié), point d'accès `vdl.moulard.org:51820`, `AllowedIPs` réduit à `10.13.13.1/32`, accès remis en « maison seulement » (`PUT api/services/pgadmin/access` : le Compose libre s'installe en « public »). Requête réussie depuis pgAdmin d'issy sur la base NautiLink de vdl (`10.13.13.1:5432`, PostgreSQL 16.6). Constats à traiter dans le produit : (1) la base de NautiLink n'a aucun port publié (réseau interne `base-interne`) et le pare-feu du VPN ne laisse passer que le réseau de la maison : contourné sur pi-vdl par `/usr/local/sbin/vpn-base-relay.sh` et `vpn-base-relay.timer` (chaque minute : conteneur du VPN relié à `pi-nautilink_base-interne`, `alpine/socat:1.8.0.3` dans l'espace réseau du VPN, écoute 5432 vers `base:5432`), à remplacer par une option du VPN « donner accès à la base d'un service » ; (2) la console de vdl donne `Endpoint = pi-vdl.local` alors que le Pi a `vdl.moulard.org` ; (3) pi-issy1 (Pi 3B+, 1 Go) a redémarré pendant le premier téléchargement de pgAdmin, installation à refaire ; (4) le mot de passe de la base NautiLink est encore celui par défaut. Fait le 2026-12-09 : image épinglée `dpage/pgadmin4:9.19.0` ; identifiant fixe `admin@pi-appliance.local` (comme n8n et RaspiSMS) et mot de passe changé par la console (`setup.py update-user`, essayé dans un conteneur sur pi-vdl) ; pgAdmin publié dans le catalogue en ligne. Reste : réinstaller pgAdmin depuis la marketplace sur pi-issy1 (après une version de la console pour le changement de mot de passe).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
