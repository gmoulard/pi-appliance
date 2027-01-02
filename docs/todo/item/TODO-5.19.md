# TODO-5.19 — Comptes de la console par la ligne de commande (demande de l'utilisateur du 2026-11-22) : `pia user list|show|add|edit|reset|2fa-off|delete` (spécification 5.2) …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-7
- **Dépend de** : aucune

## Objectif

Comptes de la console par la ligne de commande (demande de l'utilisateur du 2026-11-22) : `pia user list|show|add|edit|reset|2fa-off|delete` (spécification 5.2), lien d'invitation au lieu d'un mot de passe tapé, `show` avec téléphones appairés et liens de partage (`GET api/accounts/{nom}`) ; tests, essayé contre une vraie console ; à vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : chaque commande `pia user` essayée, invitation acceptée depuis un autre appareil.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
