# TODO-5.52 — Une seule carte « Stockage » dans « Mon Pi » (demande de l'utilisateur du 2026-12-12 : « redesign les cartes stockage pour les regrouper en 1 plus cohérente ») …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-30
- **Dépend de** : TODO-5.51, TODO-2.112

## Objectif

Une seule carte « Stockage » dans « Mon Pi » (demande de l'utilisateur du 2026-12-12 : « redesign les cartes stockage pour les regrouper en 1 plus cohérente ») (spécification 5.2). **Fait le 2026-12-12** : les cartes « Espace de stockage », « Disque USB » (avec les copies de dossiers), « Sauvegardes » et « Préparer une carte SD » deviennent les quatre parties (`.storage-part`, titres de niveau 4) d'une seule carte « Stockage » (`#storageCard`, thème « Stockage SD/DD »), sur toute la largeur de « Mon Pi », parties côte à côte sur grand écran et l'une sous l'autre sur téléphone ; une partie sans réponse de son API reste cachée, la carte entière seulement quand toutes le sont ; ordre de « Mon Pi » : « Mises à jour », « État », « Les derniers jours », puis « Stockage » ; titre « Stockage » dans les 12 langues ; aucune fonction retirée. Version 0.5.20 non publiée (`TestPageLoadTime` du workflow « Image » : l'observateur de la carte réécrivait `hidden` sans fin, la page ne se stabilisait jamais), corrigé en 0.5.21. `go vet ./...`, `PI_APPLIANCE_LOAD_TIME=1 go test ./...` et `system/tests/console-cards-test.sh` (adapté : carte unique sur toute la largeur, étiquette sous son titre) passés le 2026-12-12. Reste : essai sur un vrai Pi, sur ordinateur et sur téléphone.

## Critères d'acceptation

sur un vrai Pi, « Mon Pi » montre une seule carte « Stockage » avec ses quatre parties (espace, disque USB, sauvegardes, carte SD), côte à côte sur grand écran et l'une sous l'autre sur téléphone (écrits le 2027-01-02 d'après l'objectif).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
