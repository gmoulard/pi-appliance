# TODO-3.25 — Détail d'un Pi dans la tour de contrôle (demande de l'utilisateur du 2026-12-07) : sa configuration et la date de la dernière mise à jour de son adresse IP chez OVH (DynHost) …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-28
- **Dépend de** : TODO-3.24

## Objectif

Détail d'un Pi dans la tour de contrôle (demande de l'utilisateur du 2026-12-07) : sa configuration et la date de la dernière mise à jour de son adresse IP chez OVH (DynHost) ; tranché le 2026-12-07 : la tour montre ce qu'elle sait **et** ce que chaque Pi lui envoie (version, matériel, système, disques, services installés), **seulement aux personnes connectées** (comptes de la console du Pi de la tour). **Fait le 2026-12-07** (spécification 7.1) : `PUT /api/status` signé (`addresses.PiStatus`, envoyé par la console au démarrage, au chargement de la console et chaque jour ; `system.Describe` pour modèle, système, noyau et démarrage), registre avec dates DynHost, dernier refus d'OVH et dernier état (recopiés entre tours) ; page `GET /pi/{nom}` (heures de Paris) liée depuis la liste ; console : routeur Traefik protégé `/pi/` pour le service pi-manager, `Remote-*` effacés sur ses autres routeurs (`pi-appliance-tower`, `console.yml`) ; tests Go. Reste : une version (console et image de la tour), les deux tours et les Pi mis à jour, puis l'essai.

## Critères d'acceptation

sur `https://pi-manager.pi-appliance.com/`, cliquer sur `issy` demande la connexion de la console de pi-issy1, puis montre la configuration de pi-issy1 (version, modèle, services) et la date de la dernière mise à jour DynHost ; sans connexion, `/pi/issy` répond 401 même avec un en-tête `Remote-User` forgé ; même chose sur `pi-manager2`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
