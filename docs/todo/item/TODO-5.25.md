# TODO-5.25 — Ouverture de la console (demande de l'utilisateur du 2026-11-24) : à l'arrivée sur la console (connexion ou page rechargée), afficher d'abord « Mon Pi » (choix « Mon Pi » de la barre du haut) …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-6
- **Dépend de** : TODO-5.22, TODO-2.29. **Fait le 2026-11-24** : la console s'ouvre toujours sur « Mon Pi » (choix fait seul : le type n'est plus gardé d'une ouverture à l'autre, les étiquettes le restent ; un compte sans « Mon Pi » voit tout ce qu'il a) ; `POST api/catalog/refresh` (déjà là pour le bouton Marketplace, une lecture par minute au plus, ancien catalogue gardé en cas d'échec) lancé à l'ouverture sans être attendu, marketplace et date « Catalogue mis à jour en ligne le … » rafraîchies à la réponse (`app.js`) ; essayé dans Chromium. Reste : essai sur un vrai Pi. **Ajout du 2026-12-03** (demande de l'utilisateur) : message « Chargement de vos services… » et « Chargement des services de la marketplace… » tant que ces listes ne sont pas arrivées ; essayé dans Chromium

## Objectif

Ouverture de la console (demande de l'utilisateur du 2026-11-24) : à l'arrivée sur la console (connexion ou page rechargée), afficher d'abord « Mon Pi » (choix « Mon Pi » de la barre du haut, sans effacer le choix gardé ensuite par la personne ? à préciser) et lancer aussitôt, en arrière-plan, le téléchargement du catalogue de la marketplace en ligne (au lieu d'attendre la relecture toutes les 6 heures), sans ralentir l'ouverture de la page ; date du catalogue mise à jour dans « Marketplace ».

## Critères d'acceptation

sur un vrai Pi, la console s'ouvre sur « Mon Pi » ; une application ajoutée au catalogue publié apparaît dans la Marketplace dès l'ouverture suivante de la console, sans attendre 6 heures ; la page ne s'ouvre pas plus lentement (catalogue lu en arrière-plan, ancien catalogue gardé si le téléchargement échoue) ; essayé dans Chromium.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
