# TODO-5.43 — Catalogue en ligne pas relu au démarrage de la console, bouton daté dans « Mon Pi » (demande de l'utilisateur du 2026-12-04 : « Au démarrage) » …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-29
- **Dépend de** : TODO-2.29

## Objectif

Catalogue en ligne pas relu au démarrage de la console, bouton daté dans « Mon Pi » (demande de l'utilisateur du 2026-12-04 : « Au démarrage, enlève la lecture tout de suite du catalogue en ligne. Mets en fin de liste un bouton "Dernière mise à jour DD MMM YYYY HH:MM rafraîchir la liste" ») (spécification 6.1). **Fait le 2026-12-04** : `catalog.Source.Run` attend 6 heures avant sa première lecture (la copie `<données>/catalog.json` sert jusque-là) ; l'ouverture de la console (TODO-5.25) et le bouton « Marketplace » relisent toujours le catalogue ; bouton « Dernière mise à jour 04 déc. 2026 14:30 : rafraîchir la liste » (« Rafraîchir la liste » tant que le catalogue n'a pas été lu en ligne) dans la carte « Mises à jour » de « Mon Pi », à côté de « Chercher maintenant » (déplacé le 2026-12-05 à la demande de l'utilisateur : « le bouton ne doit être ni dans la marketplace ni dans mes services, mais dans Mon Pi » ; il était sorti de la page et visible partout), `POST api/catalog/refresh`, grisé pendant la lecture ; la phrase « Catalogue mis à jour en ligne le … » du haut retirée (`index.html`, `app.js`, 12 langues). Tests Go. Reste : essai dans un navigateur et sur un vrai Pi.

## Critères d'acceptation

sur un vrai Pi redémarré, le journal ne montre pas de lecture du catalogue au démarrage ; le bouton est en bas de la marketplace avec la date de la dernière lecture, et un clic la met à jour.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
