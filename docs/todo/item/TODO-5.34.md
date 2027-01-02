# TODO-5.34 — Application mobile : services ouverts dans le navigateur du téléphone, pas dans l'application (demande de l'utilisateur du 2026-12-03, spécification 8.1). **Fait le 2026-12-03** …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-29
- **Dépend de** : TODO-5.31

## Objectif

Application mobile : services ouverts dans le navigateur du téléphone, pas dans l'application (demande de l'utilisateur du 2026-12-03, spécification 8.1). **Fait le 2026-12-03** : liste « Services » et liens de la console vers une page qui n'est pas la console ouverts par `url_launcher` (`openInBrowser`, `opensInBrowser` de `mobile/lib/actions.dart`), à l'adresse internet du service s'il en a une, sinon à celle de la maison ; `flutter analyze` et `flutter test` (`test/navigateur_test.dart`). Nouvelle version de l'application à publier (workflow « Application mobile »).

## Critères d'acceptation

sur un vrai téléphone Android et un iPhone, un service de la liste et le bouton « Ouvrir » d'un service dans la console s'ouvrent dans le navigateur ; la console, la connexion et l'assistant restent dans l'application.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
