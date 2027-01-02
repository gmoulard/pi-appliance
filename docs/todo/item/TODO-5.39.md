# TODO-5.39 — Application mobile : retirer l'étape « mettre pi-appliance à jour » qui suit l'appairage d'un téléphone (demande de l'utilisateur du 2026-12-03 ; étape ajoutée le 2026-12-01 avec TODO-5.31) …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-29
- **Dépend de** : TODO-5.31. **Fait le 2026-12-03** (commit 9a61936) : appels retirés de `ajout.dart` (code QR) et `console.dart` (« Appairer ce téléphone »), `miseajour.dart` et son test supprimés ; spécification 5.2 et `mobile/README.md` mis à jour ; `flutter analyze` et `flutter test` réussis sous Docker (Flutter 3.44.0). Reste : vérifier la publication par le workflow « Application mobile », puis un essai sur un vrai téléphone

## Objectif

Application mobile : retirer l'étape « mettre pi-appliance à jour » qui suit l'appairage d'un téléphone (demande de l'utilisateur du 2026-12-03 ; étape ajoutée le 2026-12-01 avec TODO-5.31, `mobile/lib/miseajour.dart`, spécification 5.2 « Dernière étape de l'appairage ») : après l'appairage, l'application ouvre directement la console. Demande une nouvelle version de l'application mobile.

## Critères d'acceptation

tests Flutter ; spécification 5.2 et `mobile/README.md` mis à jour ; sur un vrai téléphone, l'appairage avec le code QR de « Mon Pi » mène directement à la console, sans écran de mise à jour.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
