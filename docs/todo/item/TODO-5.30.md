# TODO-5.30 — Cartes « Mises à jour » et « Versions de la console » réunies, messages de la console en bas à droite (demande de l'utilisateur du 2026-11-25) …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-17
- **Dépend de** : aucune

## Objectif

Cartes « Mises à jour » et « Versions de la console » réunies, messages de la console en bas à droite (demande de l'utilisateur du 2026-11-25 : « Quand il y a des messages d'erreur il faut qu'il soit affiché avec un petit bouton OK et quand c'est des messages d'information il faut les voir apparaître en bas à droite et disparaître naturellement ») (spécification 5.2, 5.4). Fait : versions publiées dans la carte « Mises à jour » ; `showMessage` : erreurs gardées jusqu'à « OK », informations et réussites qui disparaissent seules (4 à 12 s), au plus 4 à la fois ; carte « Envoi des e-mails » passée à ces messages ; essayé dans Chromium (ordinateur et iPhone 13).

## Critères d'acceptation

sur un vrai Pi, depuis un téléphone, une erreur (mauvais réglage e-mail) reste jusqu'à « OK », un « Réglage enregistré » disparaît seul ; la carte « Mises à jour » montre la version installée et la liste des versions publiées.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
