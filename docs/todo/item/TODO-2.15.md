# TODO-2.15 — Choix du pays du Wi-Fi dans le portail (l'image part sur la France ; le point d'accès reste sur le canal 6, permis partout) : `network.sh country`, `POST api/network/country` …

- **Section du TODO** : 2. Étape 1 — Local / Image système (4)
- **Lot** : LOT-3
- **Dépend de** : TODO-2.14

## Objectif

Choix du pays du Wi-Fi dans le portail (l'image part sur la France ; le point d'accès reste sur le canal 6, permis partout) : `network.sh country`, `POST api/network/country` ; à vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : pays choisi gardé après un redémarrage, Wi-Fi de la maison joint sur un canal propre au pays.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
