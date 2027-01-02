# TODO-2.24 — Canaux de version stable et bêta

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-5
- **Dépend de** : aucune

## Objectif

Canaux de version stable et bêta. Réalisé (spécification 5.4) : choix « Versions proposées » dans la carte « Mises à jour » (stable par défaut, bêta avec confirmation), `PUT api/updates/channel`, canal gardé dans `updates.json` ; canal bêta d'après la liste des versions GitHub, préversions comprises ; une préversion n'est jamais proposée ni installée sur le canal stable ; étiquette `vx.y.z-beta.N` publiée en préversion par le workflow « Image » ; canal en bas de page, dans les 12 langues. À vérifier sur un vrai Pi avec une vraie préversion publiée.

## Critères d'acceptation

une vraie préversion `vx.y.z-beta.N` publiée, proposée sur le canal bêta et jamais sur le canal stable, installée sur un vrai Pi.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
