# TODO-2.44 — Etherpad : liens de partage pour une personne sans compte : « Partager un document » sur la carte d'Etherpad (personne connectée), lien d'un seul document valable 1, 7 ou 30 jours …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-10
- **Dépend de** : TODO-3.12

## Objectif

Etherpad : liens de partage pour une personne sans compte : « Partager un document » sur la carte d'Etherpad (personne connectée), lien d'un seul document valable 1, 7 ou 30 jours, retiré par son créateur ou l'administrateur ; middleware Traefik `pi-appliance-pad@file`, et Etherpad lui-même limite la connexion temps réel au document ouvert (spécification 6.3 ; `internal/auth/shares.go`, `internal/console/shares.go`, `internal/services/etherpad.go`) ; à vérifier sur un vrai Pi (document édité par un lien depuis internet, autres documents refusés par Etherpad, administration `/admin` d'Etherpad).

## Critères d'acceptation

essai réussi sur un vrai Pi : document édité par un lien depuis internet, autres documents refusés, lien retiré, administration `/admin` d'Etherpad.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
