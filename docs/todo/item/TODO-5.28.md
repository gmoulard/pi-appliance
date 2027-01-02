# TODO-5.28 — Étiquette de chaque carte sous son titre (demande de l'utilisateur du 2026-11-25 : « dans l'affichage d'un bloc, mets le tag qui le caractérise, exemple : caméra affiche le tag maison ») …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-17
- **Dépend de** : TODO-5.22

## Objectif

Étiquette de chaque carte sous son titre (demande de l'utilisateur du 2026-11-25 : « dans l'affichage d'un bloc, mets le tag qui le caractérise, exemple : caméra affiche le tag maison ») (spécification 5.2, 6.5). Interprétation : les étiquettes de la barre du haut (TODO-5.22), pas le niveau d'accès. Fait : pastilles sous le titre des cartes de « Mes services » et de la « Marketplace » (étiquettes du catalogue ; « Caméra et timelapse » : « Maison »), de Cockpit, et des cases de « Mon Pi » (leurs thèmes ; « Mises à jour » : « État », « Entretien ») ; libellés déjà traduits dans les 12 langues (`app.js`, `styles.css`) ; essayé dans Chromium en français et en arabe, vérifié par `system/tests/console-cards-test.sh`. Demande de l'utilisateur du 2026-11-26/27 : plus de réglage « Étiquettes » dans les cartes de service (paragraphe, cases, bouton « Enregistrer les étiquettes »). Fait le 2026-11-27 : réglage retiré (`app.js`, 3 phrases des 12 langues, `PUT api/services/<nom>/tags`, `SetTags`, `tags_editable`) ; les étiquettes du catalogue, les pastilles et le filtre de la barre du haut restent ; les étiquettes déjà choisies pour un service hors catalogue sont effacées à la mise à jour de la console (décision de l'utilisateur du 2026-11-27 : champ `Tags` retiré de `services.Instance`, `ServiceView.Tags` rempli seulement depuis le catalogue, `EraseTags` au démarrage retire la clé `tags` des `instance.json`, journalisé, test Go) ; tests Go, essayé dans Chromium avec une console simulée (français, allemand, arabe). Reste : essai sur un vrai Pi, sur téléphone.

## Critères d'acceptation

sur un vrai Pi, sur téléphone, chaque carte de « Mon Pi », de « Mes services » et de la « Marketplace » montre ses étiquettes sous son titre, les mêmes que dans la barre du haut ; `system/tests/console-cards-test.sh` réussit ; plus de réglage des étiquettes dans les cartes de service, les étiquettes déjà choisies d'un service hors catalogue effacées après la mise à jour de la console (plus de clé `tags` dans son `instance.json`, plus de pastilles).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
