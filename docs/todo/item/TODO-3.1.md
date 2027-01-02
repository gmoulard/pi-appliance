# TODO-3.1 — Traefik : point d'entrée unique, routage par sous-domaine et sélection de Let's Encrypt pour les domaines publics ; e-mail administrateur écrit localement et chargé au prochain démarrage de Traefik …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-12
- **Dépend de** : TODO-3.8

## Objectif

Traefik : point d'entrée unique, routage par sous-domaine et sélection de Let's Encrypt pour les domaines publics ; e-mail administrateur écrit localement et chargé au prochain démarrage de Traefik ; certificat local conservé pour les noms locaux et les adresses IP.

## Critères d'acceptation

essai réussi sur un vrai Pi : certificat Let's Encrypt obtenu pour un vrai domaine public, certificat local gardé pour `<nom>.local` et l'adresse IP.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
