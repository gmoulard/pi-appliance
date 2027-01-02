# TODO-5.47 — Abonnement aux mises à jour automatiques de pi-appliance dans « Mises à jour » (demande de l'utilisateur du 2026-12-05) …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-30
- **Dépend de** : TODO-5.44

## Objectif

Abonnement aux mises à jour automatiques de pi-appliance dans « Mises à jour » (demande de l'utilisateur du 2026-12-05 : « Dans le bloc mis a jour ajout la possibilité de s'abonner pour faire les mise a jour automatiquement de pi-appliance ») (spécification 9.2, 5.4). **Fait le 2026-12-05** : case « S'abonner aux mises à jour automatiques de pi-appliance » sous « Versions proposées », décochée par défaut, avec confirmation ; abonné, la dernière version du canal choisi s'installe seule après chaque recherche (quotidienne, « Chercher maintenant », ou dès l'abonnement), sauf installation en cours, image à flasher ou version déjà ratée ; correctifs du système et services toujours à la demande ; `PUT api/updates/auto`, `appliance.auto` de `GET api/updates`, réglage dans `updates.json`, arrêté par la remise à zéro ; textes traduits dans les 11 langues ; tests Go (`internal/updates/auto_test.go`). Reste : essai sur un vrai Pi.

## Critères d'acceptation

sur un vrai Pi abonné qui n'a pas la dernière version, elle s'installe seule (dès l'abonnement ou à la recherche suivante) et la console redémarre sur la nouvelle version ; désabonné, rien ne s'installe seul ; l'abonnement survit au redémarrage du Pi et à une mise à jour.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
