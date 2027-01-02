# TODO-0.9 — Branche principale `master` renommée `main` (demande de l'utilisateur du 2026-11-26)

- **Section du TODO** : 0. Ménage du dépôt
- **Lot** : LOT-19
- **Dépend de** : aucune

## Objectif

Branche principale `master` renommée `main` (demande de l'utilisateur du 2026-11-26). Tranché le 2026-11-26 : l'agent prépare, l'utilisateur change la branche par défaut dans les réglages GitHub puis supprime `master`. Tranché aussi le 2026-11-26 (spécification 15) : `master` est supprimée vite ; la prochaine version de la console lit le catalogue sur `main` ; les consoles pas encore mises à jour perdent le catalogue en ligne, ce qui est accepté. Fait le 2026-11-26 : `catalog.DefaultURL` (`…/main/docs/static/…`), lien de licence `blob/main/LICENSE` (`app.js`, `pages.go`, `docs/_layouts/default.html`), workflows « Catalogue » (déclencheur, extraction et envoi sur `main`) et « Tag » (seulement sur `main`), CLAUDE.md (branche principale, branche de push), documentation (pages marketplace des 12 langues, `environnement.md`, `manGit.md`, `essais-plusieurs-pi.md`, spécification 6.1 et 12) ; branche `main` créée sur GitHub au même point que `master`, qui reste poussée au même point d'ici sa suppression. Reste à l'utilisateur : Settings → Branches → branche par défaut `main` ; Settings → Pages, source `main` si elle est encore `master` ; supprimer `master` ; puis sortir une version (sur son accord) pour que les consoles lisent le catalogue sur `main`.

## Critères d'acceptation

`main` au même point que `master` (fait) ; `grep -rnw master` ne trouve plus que l'historique (CHANGELOG, Todo-done, `manGit.md` v0.1.0) et ce TODO (fait) ; workflows « Catalogue » et « Tag » essayés sur `main` ; branche par défaut `main` sur GitHub ; site www.pi-appliance.com publié depuis `main` ; une console de la version suivante lit le catalogue sur `main` après la suppression de `master` ; CLAUDE.md (branche principale, branche de push) mis à jour (fait).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
