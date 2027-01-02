# TODO-5.26 — Gestion des versions de la console dans « Entretien » (demande de l'utilisateur du 2026-11-24) : carte « Versions de la console » de « Mon Pi » (administrateurs) : version installée (numéro, date) …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-6
- **Dépend de** : TODO-5.18

## Objectif

Gestion des versions de la console dans « Entretien » (demande de l'utilisateur du 2026-11-24) : carte « Versions de la console » de « Mon Pi » (administrateurs) : version installée (numéro, date, commit court), versions publiées du canal choisi (numéro, date, « bêta », version installée marquée, résumé tiré des notes de version, lien vers les notes sur GitHub), bouton « Installer cette version » avec confirmation « mise à jour » ou « retour à une version précédente » (réglages faits depuis peut-être pas compris, services et données gardés), puis même avancement et même retour arrière automatique que la carte « Mises à jour » (spécification 5.4, 9.2). Fait : API `GET api/updates/versions` enrichie (`date`, `url`, `summary`), workflow « Image » qui met le résumé du `CHANGELOG.md` en tête des notes de version (les versions déjà publiées n'ont pas de résumé), écran dans les 12 langues ; tests Go ; essayé dans Chromium avec une fausse API (français et arabe : liste, confirmations, version envoyée, boutons cachés pendant l'installation).

## Critères d'acceptation

essai réussi sur un vrai Pi : passage à une version plus ancienne depuis la carte, puis retour à la dernière version, services et données gardés ; carte invisible pour un compte non administrateur ; résumé affiché pour une version publiée après ce changement.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
