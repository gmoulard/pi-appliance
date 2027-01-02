# TODO-2.98 — Caméra et timelapse, et Claude Code, ouverts sur internet selon leur réglage « Qui peut l'ouvrir », comme les autres services de la marketplace …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-26
- **Dépend de** : TODO-2.69, TODO-2.95

## Objectif

Caméra et timelapse, et Claude Code, ouverts sur internet selon leur réglage « Qui peut l'ouvrir », comme les autres services de la marketplace (demandes de l'utilisateur du 2026-12-03). **Caméra faite le 2026-12-03** : `camera` en mode « relative » dans `pathApps` (`internal/services/internet.go`), motionEye calculant ses adresses d'après celle de la page ; essayé sous Docker derrière un nginx qui retire `/camera` (connexion, réglages, fichiers, aucune demande hors du chemin) ; description de l'application et guide mis à jour (« pas publiées sur internet » ne tenait plus). Claude Code (`claude-code`) a le niveau `admins` : administrateurs du Pi, **à la maison seulement**, sans choix (spécification 8.2, comme Portainer : la main sur tout le Pi) ; l'ouvrir sur internet change cette règle.

## Critères d'acceptation

tests Go ; sur un vrai Pi, la caméra s'ouvre depuis internet avec un compte du Pi (et pas sans compte), « La maison seulement » la ferme ; Claude Code reste fermé depuis internet.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Tranché le 2026-12-03 par l'utilisateur : Claude Code **ne s'ouvre pas depuis internet**, il reste aux administrateurs du Pi, à la maison seulement (rien à changer).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
