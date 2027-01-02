# TODO-2.29 — Dépôt GitHub du catalogue et règles de contribution ; lecture en ligne : catalogue publié `docs/static/pi-appliance-<MD5>.json` …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-8
- **Dépend de** : aucune

## Objectif

Dépôt GitHub du catalogue et règles de contribution ; lecture en ligne : catalogue publié `docs/static/pi-appliance-<MD5>.json` (manifestes complets et applications prévues de `marketplace/planned.yaml`), vérifié à jour par `go test`, seule source des listes du site ; console qui le lit dans le dépôt GitHub toutes les 6 heures et à chaque clic sur le bouton « Marketplace » (une fois par minute au plus, catalogue inchangé non retéléchargé, 2026-11-23), revérifie chaque manifeste, refuse les options dangereuses ajoutées et les clés inconnues, garde le catalogue précédent en cas d'échec (`internal/catalog`, spécification 6.1). À vérifier sur un vrai Pi, une fois sur `main`.

## Critères d'acceptation

essai réussi sur un vrai Pi : catalogue relu depuis GitHub sur `main`, nouvelle application vue sans mise à jour de la console, catalogue abîmé refusé et précédent gardé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [ ] Signer le catalogue publié avec une clé du projet (Ed25519, clé privée en secret GitHub, signature faite par un workflow, clé publique dans le binaire) : aujourd'hui la confiance repose sur HTTPS, GitHub et la relecture des pull requests.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
