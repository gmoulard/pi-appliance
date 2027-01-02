# TODO-2.33 — Copie des données d'un service avant sa mise à jour, pour un retour arrière complet : volumes copiés dans des volumes de secours, service arrêté, remis en cas d'échec, place vérifiée avant …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-8
- **Dépend de** : aucune

## Objectif

Copie des données d'un service avant sa mise à jour, pour un retour arrière complet : volumes copiés dans des volumes de secours, service arrêté, remis en cas d'échec, place vérifiée avant (`internal/services/data.go`) ; à vérifier sur un vrai Pi. Les sauvegardes (9.1) restent à faire.

## Critères d'acceptation

essai réussi sur un vrai Pi : mise à jour d'un service qui échoue exprès, données remises comme avant.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
