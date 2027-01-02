# TODO-2.70 — Mise à jour d'un service dont seul le contenu d'une `configs` du fichier Compose change (scripts embarqués de Claude Code, FileBrowser, WordPress vers Markdown…) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-8
- **Dépend de** : aucune. **Fait le 2026-11-24** : la mise à jour d'un service (et son retour arrière) lance `up --detach --wait --remove-orphans --force-recreate` (internal/services/update.go), pour toutes les applications ; volumes gardés ; test Go ; essayé dans Docker (Compose 5.7.1) : un conteneur arrêté puis relancé avec `--force-recreate` prend la nouvelle `configs`, données d'un volume gardées. Reste : essai sur un vrai Pi (mise à jour de WordPress vers Markdown ou FileBrowser)

## Objectif

Mise à jour d'un service dont seul le contenu d'une `configs` du fichier Compose change (scripts embarqués de Claude Code, FileBrowser, WordPress vers Markdown…) : `docker compose up --detach --wait` ne recrée pas le conteneur, l'ancien script reste (constaté sous Docker Compose 5.7 le 2026-11-23). Aujourd'hui contourné à la main par une variable de version dans le manifeste (`VERSION_DU_SERVEUR` de WordPress vers Markdown). Piste : `--force-recreate` à la mise à jour d'un service, ou empreinte des `configs` dans une variable posée par la console.

## Critères d'acceptation

test Go ou essai sous Docker : manifeste dont seule une `configs` change, mise à jour depuis la console, nouveau contenu présent dans le conteneur ; données gardées.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
