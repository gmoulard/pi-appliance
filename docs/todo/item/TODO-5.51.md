# TODO-5.51 — Onglet « Stockage SD/DD » toujours là dans « Mon Pi » (demande de l'utilisateur du 2026-12-12 : « ajoute une section stockage dans Mon Pi », puis « il ne faut jamais faire disparaître les onglets ») …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-30
- **Dépend de** : TODO-5.45

## Objectif

Onglet « Stockage SD/DD » toujours là dans « Mon Pi » (demande de l'utilisateur du 2026-12-12 : « ajoute une section stockage dans Mon Pi », puis « il ne faut jamais faire disparaître les onglets ») (spécification 5.2). L'onglet manquait sur un Pi où les cartes « Sauvegardes », « Disque USB » et « Préparer une carte SD » étaient cachées (API sans réponse) : un thème n'était proposé que s'il avait une carte à l'écran. **Fait le 2026-12-12** : les 8 onglets de « Mon Pi » sont toujours proposés, même sans carte à l'écran (alors « Rien ne correspond à ce choix ») ; nouvelle carte « Espace de stockage » (`#spaceBox`, thème « Stockage SD/DD »), avec les jauges de la carte SD et du disque USB, qui quittent la carte « État » (celle-ci garde la mémoire) ; libellé dans les 12 langues ; `system/tests/console-cards.cjs` attend la carte. `go vet ./...` et `go test ./...` passés le 2026-12-12 (Docker `golang:1.26`) ; `console-cards-test.sh` pas relancé. Reste : essai sur un vrai Pi. Demande une version de la console.

## Critères d'acceptation

À préciser : l'ancien format de cette action ne donnait pas de critères d'acceptation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
