# TODO-3.5 — Service d'adresses du projet : réservation liée à la clé du Pi, alias vers DuckDNS, signes de vie, libération après 90 jours, noms interdits (7.1, 10.2)

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-1
- **Dépend de** : TODO-3.19
- **Bloqué par** : Pi du projet et clés OVH (TODO-3.19) à poser par l'utilisateur

## Objectif

Service d'adresses du projet : réservation liée à la clé du Pi, alias vers DuckDNS, signes de vie, libération après 90 jours, noms interdits (7.1, 10.2). Code écrit avec l'inscription, sous TODO-5.10 ; reste à l'installer sur le Pi du projet. Tranché le 2026-11-26 : le service garde les clés OVH (jamais sur les Pi) et écrit chez OVH l'adresse IP que chaque Pi lui envoie, à la place des alias vers DuckDNS dans Route 53 (TODO-3.20). **Fait le 2026-12-02** (demande de l'utilisateur : service de la marketplace réservé au compte gmoulard@gmail.com ; spécification 6.5, 7.1, 10.2) : service « pi-manager » (`marketplace/pi-manager/`), clés de manifeste `owners` (visible de tous, installé seulement par un compte de ces adresses, vérifiées ; 403 sinon ; jamais publié au format 1 ni lu en ligne) et `hostname` (adresse fixe `pi-manager.pi-appliance.com`, routeur Traefik et certificat Let's Encrypt écrits par la console) ; image `ghcr.io/gmoulard/pi-appliance-addresses` (`cmd/pi-appliance-addresses/Dockerfile`, workflow « pi-manager ») ; clés OVH tapées à l'installation, lues dans l'environnement, sauvegardées avec le service (choix du 2026-12-02) ; adresse du service dans les consoles : `https://pi-manager.pi-appliance.com` (au lieu de `adresses.pi-appliance.com`) ; nom `pi-manager` interdit à la réservation ; phrase de la carte en 12 langues ; tests Go. Version 0.2.15 sortie le 2026-12-02 (socle seul), image `ghcr.io/gmoulard/pi-appliance-addresses:0.2.15` construite par le workflow « pi-manager », téléchargeable sans compte. Reste : entrée `pi-manager` chez OVH vers la box de pi-issy1 (Pi du projet) et ports 80 et 443 redirigés, installation depuis la console de pi-issy1 avec le compte gmoulard@gmail.com vérifié, puis essai d'une réservation depuis un autre Pi.

## Critères d'acceptation

service installé sur le Pi du projet, adresse réservée depuis un vrai Pi et résolue sur internet. Bloqué par : Pi du projet et clés OVH (TODO-3.19) à poser par l'utilisateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
