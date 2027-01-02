# TODO-2.77 — Nom du service corrigé pendant la saisie (demande de l'utilisateur du 2026-11-25 : « Normalise automatiquement les noms des services ») …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-8
- **Dépend de** : aucune

## Objectif

Nom du service corrigé pendant la saisie (demande de l'utilisateur du 2026-11-25 : « Normalise automatiquement les noms des services », capture du champ « Nom du service » avec « Mon blog » refusé par « Veuillez respecter le format requis »). Fait (spécification 6.2) : minuscules, sans accents, tirets, dans la console (`normalizeServiceName`) et sur le serveur (`marketplace.NormalizeLabel`), tests Go et essai dans Chromium.

## Critères d'acceptation

sur un vrai Pi, depuis un téléphone, « Mon blog » s'installe sous le nom `mon-blog`, dans la marketplace et dans le Docker Compose libre.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
