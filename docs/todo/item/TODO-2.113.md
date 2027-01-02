# TODO-2.113 — Indicateur des problèmes de tension (sous-alimentation) du Pi dans « Les derniers jours » de « Mon Pi » (demande de l'utilisateur du 2026-12-11). **Fait le 2026-12-11** (spécification 5.2) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-27
- **Dépend de** : TODO-2.23

## Objectif

Indicateur des problèmes de tension (sous-alimentation) du Pi dans « Les derniers jours » de « Mon Pi » (demande de l'utilisateur du 2026-12-11). **Fait le 2026-12-11** (spécification 5.2 ; `internal/metrics` : champ `undervoltage` de chaque heure de l'historique, vrai si la puce voit la sous-tension en ce moment ou si son bit « depuis le démarrage » passe à vrai entre deux mesures, test `TestUndervoltageByHour` ; `app.js` : bande « Alimentation » en tête des graphiques, verte ou rouge heure par heure, résumé « Alimentation trop faible pendant N heures, la dernière fois … » et conseil, 12 langues). Pas essayé dans un navigateur. Reste : une version, puis l'essai sur un vrai Pi.

## Critères d'acceptation

sur un vrai Pi mal alimenté (ou avec un disque USB gourmand), les heures concernées sont rouges sur 24 heures et 30 jours, et le résumé le dit ; vert avec une bonne alimentation.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
