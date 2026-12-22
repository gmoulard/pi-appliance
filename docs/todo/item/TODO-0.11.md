# TODO-0.11 — Temps de chargement des pages du site www.pi-appliance.com vérifié avant chaque publication du site : chaque page en moins de 2 secondes (demande de l'utilisateur du 2026-12-07 : « Oui) » …

- **Section du TODO** : 0. Ménage du dépôt
- **Lot** : LOT-23
- **Dépend de** : TODO-0.10

## Objectif

Temps de chargement des pages du site www.pi-appliance.com vérifié avant chaque publication du site : chaque page en moins de 2 secondes (demande de l'utilisateur du 2026-12-07 : « Oui, le site aussi », à la suite de TODO-0.10). Fait le 2026-12-07 : test `TestSiteLoadTime` (`internal/loadtime/site_test.go`) qui sert le site construit par Jekyll comme GitHub Pages et ouvre chacune de ses pages HTML (65 au 2026-12-07) dans Chromium sans fenêtre, cache vide, processeur ralenti 4 fois et réseau d'un téléphone en 4G (40 ms, 9 Mbit/s) ; workflow « Site » (`.github/workflows/site.yml`) : construction par `actions/jekyll-build-pages` (le Jekyll de GitHub Pages), ce test, puis publication par `actions/deploy-pages` seulement s'il passe. Mesuré le 2026-12-07 : la plus lente, `specification.html`, 716 ms. Limite : le site est servi depuis l'exécuteur, pas depuis les serveurs de GitHub Pages. Reste à l'utilisateur : Settings → Pages → Source « GitHub Actions » (sinon le site reste publié depuis `main` sans le contrôle, et l'étape « Publication » du workflow échoue).

## Critères d'acceptation

le test échoue si une page dépasse 2 secondes (fait) ; source de GitHub Pages sur « GitHub Actions » ; une publication du site par le workflow « Site », contrôle vert, et www.pi-appliance.com à jour.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Les vérifications automatisables n'ont pas été relancées à cette date. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
