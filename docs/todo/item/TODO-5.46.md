# TODO-5.46 — Disposition des cartes de « Mon Pi » (demande de l'utilisateur du 2026-12-04 : « Optimise l'affichage des blocs dans mon pi ») (spécification 5.2). **Fait le 2026-12-04** : sur grand écran …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-17
- **Dépend de** : TODO-5.27, TODO-5.45

## Objectif

Disposition des cartes de « Mon Pi » (demande de l'utilisateur du 2026-12-04 : « Optimise l'affichage des blocs dans mon pi ») (spécification 5.2). **Fait le 2026-12-04** : sur grand écran (à partir de 1024 px de large environ), la console s'élargit et « Mon Pi » passe en grille : ses cartes sur trois colonnes, « Mon compte » aussi, les autres sections deux par deux (« Adresse sur internet » à côté d'« Accès depuis internet », « Envoi des e-mails » à côté d'« Alertes par e-mail »…) ; sur téléphone, une seule colonne comme avant ; « Mes services » et la « Marketplace » suivent la même grille ; assistant de mise en route et pages de connexion inchangés. Ordre des cartes de « Mon Pi » : « Mises à jour » toujours en premier, puis état du Pi, sauvegardes, graphiques des derniers jours, disque USB, application mobile, nom du Pi, préparer une carte SD, lien du diagnostic ; « Statistiques anonymes » passe à la fin de Mon Pi, après « Mon compte ». Cartes rares ou techniques repliées sous leur titre (étiquette visible) : « Préparer une carte SD » (ouverte d'elle-même pendant une copie), « Autres Pi de la maison » (ouverte quand ce Pi en publie un autre ou passe par un autre), « Connexion SSH » (ouverte quand SSH est autorisé) ; aucun nouveau texte, aucune fonction retirée (`index.html`, `styles.css`, `app.js`). Essai : `system/tests/console-cards-test.sh` vérifie en plus deux colonnes côte à côte sur grand écran, une seule colonne et rien qui déborde sur un téléphone de 360 px, la carte SD repliée avec son étiquette puis ouverte pendant une copie ; captures avant/après dans Chromium (bureau 1440 px : page de 9 700 à 5 600 px de haut ; téléphone 390 px). À confirmer par l'utilisateur : l'ordre des cartes et le choix des cartes repliées. Reste : essai sur un vrai Pi, sur ordinateur et sur téléphone.

## Critères d'acceptation

`system/tests/console-cards-test.sh` passe (cartes côte à côte sur grand écran, une seule colonne et rien qui déborde sur téléphone) ; même constat sur un vrai Pi (écrits le 2027-01-02 d'après l'objectif).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
