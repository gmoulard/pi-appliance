# TODO-5.35 — Version de l'application mobile visible dans l'application (demande de l'utilisateur du 2026-12-03). **Fait le 2026-12-03** : bouton « i » de « Mes Pi », « Application pi-appliance : version 2.1.0 » …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-29
- **Dépend de** : TODO-5.31

## Objectif

Version de l'application mobile visible dans l'application (demande de l'utilisateur du 2026-12-03). **Fait le 2026-12-03** : bouton « i » de « Mes Pi », « Application pi-appliance : version 2.1.0, build N » (`lib/version.dart`, `--dart-define=VERSION_APPLI` et `BUILD_APPLI` passés par le workflow « Application mobile ») ; test Flutter.

## Critères d'acceptation

sur un vrai téléphone, le bouton « i » donne la même version et le même numéro de build que le nom du fichier téléchargé sur la page `/app/`.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
