# TODO-3.23 — « Tour de contrôle pi-appliance » sur deux Pi en même temps (demande de l'utilisateur du 2026-12-04) : le service « Service d'adresses pi-appliance » (`marketplace/pi-manager/`) …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-28
- **Dépend de** : TODO-3.5 (première tour en ligne), TODO-3.19. **Fait le 2026-12-04** (spécification 6.5, 7.1, 10.2) : nom « Tour de contrôle pi-appliance » (manifeste, page du site `docs/services/pi-manager.md`, spécification, guide, environnement, clés OVH, deux phrases de la carte « Votre adresse pi-appliance.com » dans les 12 langues, messages de la console) ; **deux adresses, bascule par les consoles** (tranché par l'agent, à confirmer par l'utilisateur : pas de nom DNS qui bascule chez OVH, qui attendrait le TTL, demanderait à un Pi de décider seul que l'autre est mort et ferait échouer une fois sur deux le défi Let's Encrypt du nom partagé) : `pi-manager.pi-appliance.com` (installation nommée `pi-manager`, pi-issy1, seule adresse connue des consoles 0.3.7) et `pi-manager2.pi-appliance.com` (installation nommée `pi-manager2`, Pi de `vdl.moulard.org`) ; clé de manifeste `hostname` en liste, l'adresse suit le nom de l'installation ; `pi-manager2` interdit à la réservation ; console : tours essayées dans l'ordre, celle qui a répondu retenue, passage à l'autre quand l'une ne répond pas (`addresses.ServiceURLs`, `-addresses-url` en liste) ; registre recopié dans les deux sens (`internal/addresses/service/replica.go` : envoi à chaque changement, relecture chaque minute, demandes signées par une clé tirée des clés OVH, l'état le plus récent gagne, double réservation pendant une coupure : la première) ; chez OVH, seule la tour qui reçoit la demande écrit, un retrait déjà fait (404) n'est pas une erreur, réservation reçue deux fois sans erreur ; tests Go (deux tours, bascule, conflit, signatures). Reste : à la prochaine version, image `ghcr.io/gmoulard/pi-appliance-addresses:<version>` dans `marketplace/pi-manager/compose.yaml` (aujourd'hui 0.2.15, sans la recopie) et consoles de pi-issy1 et du Pi de vdl mises à jour ; puis les essais ci-dessous

## Objectif

« Tour de contrôle pi-appliance » sur deux Pi en même temps (demande de l'utilisateur du 2026-12-04) : le service « Service d'adresses pi-appliance » (`marketplace/pi-manager/`, TODO-3.5) est renommé « Tour de contrôle pi-appliance » (manifeste, textes de la console dans les 12 langues, page du site, spécification, guide, environnement ; identifiant `pi-manager` et image gardés) et tourne sur deux Pi, `issy.moulard.org` (pi-issy1) et `vdl.moulard.org` : si l'un ne répond pas, les consoles passent à l'autre. Registre des adresses (`registry.json`) recopié entre les deux tours ; écritures chez OVH sans conflit entre les deux. Demande une version de la console et de l'image `pi-appliance-addresses`.

## Critères d'acceptation

avec les deux tours installées, une adresse réservée depuis un Pi apparaît sur les deux tours en moins de 2 minutes ; tour d'issy arrêtée, un Pi garde son adresse à jour (changement d'adresse IP écrit chez OVH) et en réserve une nouvelle par l'autre tour ; tour relancée, son registre rattrape celui de l'autre ; aucune entrée `A` en double chez OVH ; une console 0.3.7 continue de marcher par `pi-manager.pi-appliance.com`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [x] Image de la tour avec la recopie des registres, `ghcr.io/gmoulard/pi-appliance-addresses:0.3.11` (workflow « pi-manager »), dans le manifeste intégré à la console 0.3.11 (le catalogue en ligne ne remplace pas un service réservé).
- [x] Chez OVH : entrées `pi-manager` vers la box de pi-issy1 et `pi-manager2` vers celle du Pi de `vdl.moulard.org` (une seule entrée par nom), ports 80 et 443 de chaque box vers son Pi. Vérifié le 2026-12-05 : alias de `issy.pi-appliance.com` et `vdl.pi-appliance.com`, certificats Let's Encrypt des deux tours, API qui répond depuis internet et depuis pi-issy1.
- [x] Installer la tour sur les deux Pi (noms `pi-manager` et `pi-manager2`, mêmes clés OVH) ; journal de chaque tour : « autre tour … jointe, registres recopiés ». Vu le 2026-12-05 dans le journal de la tour d'issy.
- [x] Clés OVH avec les droits sur la zone (`docs/clefOVH.md`) sur les deux tours : le 2026-12-05, la réservation de `issy` est refusée par OVH (« 403 This call has not been granted »). Réglé par DynHost (TODO-3.20), réservations de `issy` et `vdl` essayées le 2026-12-07.
- [~] Une tour utilisable quand l'autre ne l'est pas (demande de l'utilisateur du 2026-12-05) : la console passe aussi à l'autre tour sur un 503 (écriture chez OVH impossible) et sur une réponse qui n'est pas en JSON, montre le message de la tour quand aucune n'est disponible et écrit dans son journal chaque réponse incomprise ; la route Traefik de la tour n'a plus la page d'erreur `pi-appliance-errors`, qui changeait son 503 en HTML et faisait afficher « ne répond pas ». Tests Go ; demande une version de la console. À essayer : clés refusées sur une seule tour, réservation qui passe par l'autre.
- [ ] Essais des critères ci-dessous avec un troisième Pi : réservation recopiée, tour d'issy arrêtée (changement d'adresse IP et nouvelle réservation par vdl), tour relancée qui rattrape, zone OVH sans entrée en double, console 0.3.7.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
