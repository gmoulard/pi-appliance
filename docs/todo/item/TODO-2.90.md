# TODO-2.90 — Application RaspiSMS dans la marketplace (demande de l'utilisateur relevée le 2026-12-02)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-10
- **Dépend de** : TODO-2.47

## Objectif

Application RaspiSMS dans la marketplace (demande de l'utilisateur relevée le 2026-12-02). Réalisé le 2026-12-02 : image construite par le projet (`marketplace/raspisms/image/`, workflow « RaspiSMS », `ghcr.io/gmoulard/pi-appliance-raspisms:3.9.5`), base MariaDB propre au service, accès « utilisateurs connectés », mot de passe de l'administrateur montré et modifiable dans les réglages avancés (`internal/services/passwords.go`) ; essayé sous Docker (amd64) : connexion de l'administrateur, mauvais mot de passe refusé, tâches de fond relancées après un redémarrage, liens en `https://` derrière Traefik, mot de passe changé. Tranché le 2026-12-02 (réponse de l'utilisateur) : image construite par le projet, base propre. Contexte : [RaspiSMS](https://raspisms.fr/), logiciel libre d'envoi et de réception de SMS par internet (SMS programmés, réponses, plusieurs fournisseurs dont OVH et Twilio, ou un téléphone Android comme passerelle avec l'application RaspiSMS Relay), proposé comme service du catalogue (`marketplace/raspisms/`, spécification 6.3).

## Critères d'acceptation

manifeste `marketplace/raspisms/` accepté par `go test` (catalogue publié `docs/static/` régénéré, étiquettes, 12 langues) ; spécification 6.3 mise à jour ; sur un vrai Pi, application installée depuis la marketplace, page ouverte à `https://sms-<nom>.local` par une personne connectée (refusée sans connexion), un SMS d'essai envoyé par un fournisseur ou par un téléphone relais et la réponse reçue, données gardées après un redémarrage, une mise à jour et une restauration de sauvegarde, mémoire relevée sur un Pi 3 B+ ou un Pi 4.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
