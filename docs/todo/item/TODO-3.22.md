# TODO-3.22 — Pi publié par un autre Pi de la maison (demande de l'utilisateur du 2026-12-02, spécification 7.4) : la box ne fait suivre le port 443 que vers un seul Pi (pi-issy1) …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-28
- **Dépend de** : TODO-3.5 (adresse `pi-issy1.pi-appliance.com`) ou TODO-3.7 (domaine personnel), TODO-3.8 (port 443 ouvert vers le Pi d'entrée)

## Objectif

Pi publié par un autre Pi de la maison (demande de l'utilisateur du 2026-12-02, spécification 7.4) : la box ne fait suivre le port 443 que vers un seul Pi (pi-issy1), qui fait suivre à un autre Pi de la maison (pi-issy2) ses noms `pi-issy2.<adresse>` et `<service>.pi-issy2.<adresse>` sous chaque adresse internet du Pi d'entrée (`services1.pi-issy2.pi-issy1.pi-appliance.com`, `services1.pi-issy2.issy.moulard.org` quand `issy.moulard.org` et `*.issy.moulard.org` sont des alias de `pi-issy1.pi-appliance.com`). **Fait le 2026-12-02** : carte « Autres Pi de la maison » d'« Accès depuis internet » (jumelage par code, à la maison, textes en 12 langues) ; `internal/console/homerelay.go` (API `api/home-relay`, demandes signées par la clé de l'appliance, code jamais envoyé, réponses authentifiées) ; Traefik : routeur TCP par nom demandé sans déchiffrer, avec l'en-tête PROXY, sur le Pi d'entrée (`dynamic/home-relay.yml`), en-tête PROXY accepté des réseaux privés et résolveur `letsencryptalpn` (défi TLS-ALPN, port 443) dans `traefik.yml` ; tests Go et essai Docker avec deux vrais Traefik (`system/tests/traefik-relay-test.sh` : adresse du visiteur gardée, service « maison seulement » fermé au visiteur relayé, en-tête forgé depuis internet ignoré). Sorti dans la version 0.3.0 (2026-12-03).

## Critères d'acceptation

sur deux vrais Pi, depuis un téléphone en 4G, `https://services1.pi-issy2.pi-issy1.pi-appliance.com/` et `https://services1.pi-issy2.issy.moulard.org/` ouvrent le service de pi-issy2 avec un certificat Let's Encrypt valide ; un service « maison seulement » de pi-issy2 reste fermé depuis internet ; après un changement de l'adresse de pi-issy2 sur le réseau de la maison, le service se rouvre dans les 5 minutes ; « Ne plus publier » ferme ces adresses.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [ ] Essai sur deux vrais Pi de la même maison, avec la box qui fait suivre le port 443 vers le Pi d'entrée.
- [ ] Écran essayé dans Chromium (`system/tests/console-cards.cjs`) ; vu seulement dans le navigateur de la session, sans le jumelage de deux consoles.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
