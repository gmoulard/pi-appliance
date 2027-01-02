# TODO-2.64 — Application n8n (https://n8n.io/, automatisation de tâches entre services par un éditeur visuel) dans la marketplace (demande de l'utilisateur du 2026-11-22 ; licence *Sustainable Use License*) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-10
- **Dépend de** : aucune

## Objectif

Application n8n (https://n8n.io/, automatisation de tâches entre services par un éditeur visuel) dans la marketplace (demande de l'utilisateur du 2026-11-22 ; licence *Sustainable Use License*, *fair-code*, pas une licence libre : choix de l'utilisateur, la proposer quand même). Réalisé : manifeste `marketplace/n8n/` (image `n8nio/n8n:2.48.7`, version « stable », `arm64` vérifié sur Docker Hub), compte propriétaire `admin@pi-appliance.local` créé avec un mot de passe tiré au hasard sur le Pi et remis à chaque démarrage (l'assistant de n8n est fermé), clé de chiffrement `N8N_ENCRYPTION_KEY` tirée au hasard, adresses de l'éditeur et des webhooks d'après l'adresse du service, statistiques d'usage coupées, données dans un volume, accès par défaut « utilisateurs connectés », étiquettes `administration` et `maison`, 1 024 Mo demandés (avertissement sur un Pi de 1 Go ou moins), licence dite dans la fiche et la spécification 6.3 ; pas publié sous un chemin de l'adresse internet du Pi (une seule adresse de base pour l'éditeur et les webhooks) ; essayé dans Docker (connexion, webhook appelé, redémarrage, changement de mot de passe).

## Critères d'acceptation

n8n installé depuis la marketplace sur un vrai Pi, connexion avec le mot de passe affiché par la console, éditeur ouvert à `https://n8n-<nom>.local`, un flux simple (par exemple un webhook qui écrit dans un fichier) enregistré et lancé, données gardées après un redémarrage et une mise à jour du service, désinstallation avec la question sur les données ; mémoire et durée du premier démarrage relevées sur un Pi 3 B+ ou un Pi 4.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
