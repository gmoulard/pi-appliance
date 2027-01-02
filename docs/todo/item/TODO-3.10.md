# TODO-3.10 — Accès par service : public, connectés, maison (8.2) : choix à l'installation et sur la fiche du service, middlewares Traefik `pi-appliance-auth@file` et `pi-appliance-home@file` …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-12
- **Dépend de** : aucune

## Objectif

Accès par service : public, connectés, maison (8.2) : choix à l'installation et sur la fiche du service, middlewares Traefik `pi-appliance-auth@file` et `pi-appliance-home@file` ; à vérifier sur un vrai Pi. Hors de la maison, un service « connectés » s'ouvre sous l'adresse internet du Pi quand la console y est ouverte (TODO-3.17).

## Critères d'acceptation

essai réussi sur un vrai Pi : service public, connectés et maison essayé depuis la maison et depuis un téléphone en 4G.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [x] Traefik : middleware `pi-appliance-home@file` (plages privées et locales, comme la console en TODO-3.11), à côté de `pi-appliance-auth@file`.
- [x] Services : niveau d'accès gardé par service (`instance.json`), valeur par défaut du manifeste (`access`), label `middlewares` posé à l'installation et gardé à la mise à jour ; changement avec redémarrage et retour arrière s'il ne redémarre pas.
- [x] API : `access` dans `POST api/services`, `PUT api/services/{nom}/access` (administrateur), niveau rendu par `GET api/services`.
- [x] Écrans : choix à l'installation et dans la fiche du service, en langage courant, dans les 12 langues.
- [x] Spécification 8.2 marquée réalisée, limites notées.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
