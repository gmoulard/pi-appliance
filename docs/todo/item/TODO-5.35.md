# TODO-5.35 — Version de l'application mobile visible dans l'application (demande de l'utilisateur du 2026-12-03). **Fait le 2026-12-03** : bouton « i » de « Mes Pi », « Application pi-appliance : version 2.1.0 » …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-29
- **Dépend de** : TODO-5.31

## Objectif

Version de l'application mobile visible dans l'application (demande de l'utilisateur du 2026-12-03). **Fait le 2026-12-03** : bouton « i » de « Mes Pi », « Application pi-appliance : version 2.1.0, build N » (`lib/version.dart`, `--dart-define=VERSION_APPLI` et `BUILD_APPLI` passés par le workflow « Application mobile ») ; test Flutter.

## Critères d'acceptation

sur un vrai téléphone, le bouton « i » donne la même version et le même numéro de build que le nom du fichier téléchargé sur la page `/app/`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
