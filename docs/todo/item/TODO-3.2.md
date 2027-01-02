# TODO-3.2 — DuckDNS tenu à jour par l'appliance (`internal/ddns`, API `api/duckdns` réservée à l'administrateur) ; à vérifier sur un vrai Pi

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-21
- **Dépend de** : aucune

## Objectif

DuckDNS tenu à jour par l'appliance (`internal/ddns`, API `api/duckdns` réservée à l'administrateur) ; à vérifier sur un vrai Pi. Tranché le 2026-11-26 : DuckDNS sera retiré, remplacé par l'adresse `<nom>.pi-appliance.com` tenue à jour chez OVH (TODO-3.20, TODO-3.21) ; cette action se ferme avec TODO-3.21, sans essai. Code retiré le 2026-11-26 (TODO-3.21) ; à cocher quand TODO-3.21 le sera.

## Critères d'acceptation

essai réussi sur un vrai Pi : adresse DuckDNS mise à jour après un changement d'adresse IP de la box, ou DuckDNS retiré (TODO-3.21).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
