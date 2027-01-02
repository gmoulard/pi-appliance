# TODO-5.50 — Version dans la barre du haut et heure du commit (demande de l'utilisateur du 2026-12-10) : à droite de la barre « Appliance en service. », la version de pi-appliance ; dans « Version installée » …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-30
- **Dépend de** : aucune. Demande une version de la console. **Fait le 2026-12-10** (spécification 5.1 et 5.4) : `#heroVersion` (`index.html`, `styles.css`, `showHeroVersion` dans `app.js`), pour tout le monde, d'après `api/health` ; date du commit gravée avec l'heure (`%cI` au lieu de `%cs` dans les workflows « Image », « Go » et « Système », `vcs.time` complet à défaut), montrée en toutes lettres avec l'heure dans la langue de la console (`commitDate`) ; date d'une console plus ancienne (jour seul) toujours lue ; pied de page inchangé (jour seul). Tests Go, syntaxe de `app.js` ; pas vu dans un navigateur

## Objectif

Version dans la barre du haut et heure du commit (demande de l'utilisateur du 2026-12-10) : à droite de la barre « Appliance en service. », la version de pi-appliance ; dans « Version installée : 0.5.15 du 10 décembre 2026 · commit c50db4a » de la carte « Mises à jour », l'heure du commit en plus du jour.

## Critères d'acceptation

sur un vrai Pi en 0.5.16 ou plus, la barre du haut montre « pi-appliance 0.5.16 » à droite, sur ordinateur et sur téléphone, sans déborder ; « Mises à jour » montre « Version installée : 0.5.16 du … à HH:MM ».

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
