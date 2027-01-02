# TODO-3.9 — Relais : serveur, tunnel sortant (à partir de l'ancien `all-pi/autossh.sh`, historique git), bascule automatique, limites de l'offre gratuite, nombre maximal d'appliances et liste d'attente …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-14
- **Dépend de** : TODO-3.5, TODO-4.4

## Objectif

Relais : serveur, tunnel sortant (à partir de l'ancien `all-pi/autossh.sh`, historique git), bascule automatique, limites de l'offre gratuite, nombre maximal d'appliances et liste d'attente (pas d'offre payante, 20 appliances au plus, TODO-1.45). Tranché le 2026-11-26 : bascule sur le relais automatique dès que le test de l'accès direct depuis internet échoue, avec un message dans la console.

## Critères d'acceptation

un Pi sans port ouvert joignable depuis internet par le relais, bascule automatique, limites et liste d'attente appliquées.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [x] Relais écrit (2026-11-26, spécification 7.3) : `cmd/pi-appliance-relay`, paquets `internal/tunnel` (protocole, client de l'appliance, en-tête PROXY) et `internal/tunnel/server` (ports 80 et 443, nom lu sans rien déchiffrer, connexions sortantes de l'appliance signées par la clé de son adresse, renvoi des autres noms au reverse proxy du Pi du projet, 5 Mbit/s par sens, 20 Go par mois, places et liste d'attente, `places.json` sans adresse IP) ; tests Go de bout en bout (HTTP, HTTPS avec le certificat du Pi, liste d'attente, place rendue, refus sans adresse, quota, renvoi).
- [x] Nombre de places (tranché le 2026-11-26, TODO-1.45) : `-max` vaut 20 par défaut (valeur provisoire, à revoir après la mesure du débit du Pi du projet), liste d'attente au-delà ; une place n'est jamais rendue d'office, seulement quand le Pi la rend (option `-idle-release` retirée, test Go : place et rang gardés après un an sans connexion).
- [ ] Console : client du relais lancé par la console, entrée Traefik dédiée qui n'accepte que l'en-tête PROXY du tunnel (un visiteur relayé ne doit jamais passer pour la maison, TODO-3.11), état dans « Accès depuis internet » (place, liste d'attente, quota), textes en 12 langues. Pas branché le 2026-11-26 : le refus d'un visiteur relayé qui se ferait passer pour la maison (connexion sans en-tête PROXY, en-tête forgé, entrée dédiée joignable depuis le réseau de la maison) se vérifie contre un vrai Traefik (Docker, `system/tests/`), indisponible dans la session ; toutes les entrées des routeurs (console, services, défi Let's Encrypt du port 80) sont à revoir avec.
- [ ] Bascule automatique : dès l'échec du test de l'accès direct (TODO-3.8), message dans la console, `<nom>.pi-appliance.com` vers le relais (service d'adresses, TODO-3.5), retour à l'accès direct ; domaines personnels par le relais.
- [ ] Installer le relais sur le Pi du projet (certificat de `relais.pi-appliance.com`, entrée DNS, reverse proxy derrière le relais, TODO-4.4), essai avec un vrai Pi sans port ouvert.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
