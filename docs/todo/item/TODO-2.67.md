# TODO-2.67 — Application WordPress dans la marketplace (demande de l'utilisateur du 2026-11-22)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-9
- **Dépend de** : aucune

## Objectif

Application WordPress dans la marketplace (demande de l'utilisateur du 2026-11-22). Réalisé : manifeste `marketplace/wordpress/` (images officielles `wordpress:7.1-php8.4-apache` et `mariadb:11.4`, `arm64` vérifié sur Docker Hub), base dans le même service avec des mots de passe tirés au hasard sur le Pi, fichiers et base dans des volumes (donc dans les sauvegardes), installation faite au premier démarrage avec le compte `admin` et un mot de passe tiré au hasard (l'assistant de WordPress est fermé), traduction française téléchargée si le Pi a internet, accès par défaut « public », étiquettes `site-web` et `documents`, 1 024 Mo demandés (avertissement sur le Pi 3 B+ et le Zero 2 W), adresse du site (`WP_HOME`, `WP_SITEURL`) d'après l'adresse du service, donc suivie quand le nom du Pi change ; pas publié sous un chemin de l'adresse internet du Pi (WordPress n'a qu'une adresse) ; essayé dans Docker (installation, connexion, changement d'adresse, redémarrage).

## Critères d'acceptation

WordPress installé depuis la marketplace sur un vrai Pi, connexion de `admin` à `https://wordpress-<nom>.local/wp-admin/` avec le mot de passe affiché par la console, WordPress en français, image envoyée, article publié et lu depuis un autre appareil, extension installée, données gardées après un redémarrage, une mise à jour du service et une restauration de sauvegarde, site qui suit le nouveau nom du Pi, désinstallation avec la question sur les données.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
