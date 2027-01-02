# TODO-2.95 — Site Astro et Site Next.js ouverts sur internet comme les autres services de la marketplace, sous l'adresse internet du Pi (`https://<adresse>/<nom>/`) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-25
- **Dépend de** : TODO-2.69. **Fait le 2026-12-03** : `astro` et `nextjs` en mode « build » (`SITE_PATH` dans leur manifeste) ; seconde construction dans `.pi-path`, servie par nginx sous `X-Forwarded-Prefix` : Astro avec `--base /<nom>/`, Next.js avec un `next.config.mjs` de travail qui reprend celui du site et ajoute `basePath` (`next.config.ts` : site publié sans son chemin, dit dans le journal de construction) ; un service installé avant doit être mis à jour. Essayé sous Docker avec un site de démonstration de chaque sorte (liens et fichiers sous `/<nom>/`). Reste : essai sur un vrai Pi

## Objectif

Site Astro et Site Next.js ouverts sur internet comme les autres services de la marketplace, sous l'adresse internet du Pi (`https://<adresse>/<nom>/`), le niveau d'accès « Qui peut l'ouvrir » choisi à l'installation restant là pour limiter si besoin (demande de l'utilisateur du 2026-12-03). Aujourd'hui `astro` et `nextjs` ne sont pas dans `pathApps` (`internal/services/internet.go`) : la console ne les publie pas sous un chemin, faute d'une copie du site construite pour `/<nom>/` (comme Hugo et Jekyll, `SITE_PATH`). Demande une version de la console.

## Critères d'acceptation

tests Go ; un site Astro et un site Next.js de démonstration s'ouvrent à `https://<adresse>/<nom>/` avec leurs styles et leurs liens ; sur un vrai Pi, les deux s'ouvrent depuis internet, et « La maison seulement » les ferme.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
