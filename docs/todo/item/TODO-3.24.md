# TODO-3.24 — Liste des Pi enregistrés à l'ouverture de la tour de contrôle (demande de l'utilisateur du 2026-12-04) : la page d'accueil de la tour (`https://pi-manager.pi-appliance.com/`) …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-28
- **Dépend de** : TODO-3.23. **Fait le 2026-12-04** (`internal/addresses/service/home.go`, test `TestHomeListsNames` ; spécification 10.2, page du site `docs/services/pi-manager.md`). Choix de l'agent, à confirmer par l'utilisateur : liste visible de tout le monde (la tour doit rester ouverte sur internet pour les consoles) ; la réserver au responsable du projet demanderait un accès à part pour cette page. **Image publiée le 2026-12-07** : la fiche du service restait sur l'image 0.3.11, sans cette page (« 404 page not found » à l'ouverture) : image 0.5.7 construite et posée dans `marketplace/pi-manager/compose.yaml` ; le workflow « Tag » lance désormais aussi « pi-manager » à chaque version. Reste : « Mettre à jour » pi-manager et pi-manager2 dans leur console, puis vérifier la page

## Objectif

Liste des Pi enregistrés à l'ouverture de la tour de contrôle (demande de l'utilisateur du 2026-12-04) : la page d'accueil de la tour (`https://pi-manager.pi-appliance.com/`, bouton « Ouvrir » de sa fiche) montre les noms déjà réservés, chacun avec son lien `https://<nom>.pi-appliance.com/`, sa date d'enregistrement et celle de son dernier signe de vie, triés par nom ; ni adresse IP ni clé (la page est ouverte à tout le monde, comme le service). Demande une version de l'image `pi-appliance-addresses`.

## Critères d'acceptation

sur pi-issy1, « Ouvrir » la tour de contrôle montre les noms réservés (les mêmes sur les deux tours), chacun ouvrable ; aucune adresse IP sur la page.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [ ] À la prochaine version : image `ghcr.io/gmoulard/pi-appliance-addresses:<version>` dans `marketplace/pi-manager/compose.yaml`, tours mises à jour.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
