# TODO-2.93 — État de chaque application dans la marketplace (demande de l'utilisateur du 2026-12-03) : étiquettes « Validé » (FileBrowser Quantum, Docker Compose libre, WordPress vers Markdown) et « Bêta » …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-25
- **Dépend de** : rien

## Objectif

État de chaque application dans la marketplace (demande de l'utilisateur du 2026-12-03) : étiquettes « Validé » (FileBrowser Quantum, Docker Compose libre, WordPress vers Markdown) et « Bêta, à tester » (toutes les autres ; Cockpit passé en « Validé » le 2026-12-04, demande de l'utilisateur), filtrables comme les autres étiquettes (spécification 6.5). **Fait le 2026-12-03** : clé `status` des manifestes, publiée à côté du fichier Compose (lisible par les consoles déjà installées), libellés en 12 langues, console et site ; tests Go ; catalogue publié régénéré. Dans la console à partir de la version 0.3.3 (2026-12-03).

## Critères d'acceptation

dans la marketplace de la console et sur le site, chaque application porte « Validé » ou « Bêta, à tester », et le filtre par étiquette les sépare ; une console 0.3.2 lit toujours le catalogue publié.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
