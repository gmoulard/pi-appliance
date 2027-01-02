# TODO-2.58 — Adresse IP du Pi sur le Wi-Fi de la maison, à donner avant la bascule : elle n'est pas connue à ce moment-là (la connexion se fait après la réponse de la console) …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-3
- **Dépend de** : aucune

## Objectif

Adresse IP du Pi sur le Wi-Fi de la maison, à donner avant la bascule : elle n'est pas connue à ce moment-là (la connexion se fait après la réponse de la console, sur la même puce Wi-Fi que le point d'accès, qui se ferme ; `network.sh` ne la renvoie qu'avec le câble). Pistes : la garder après la connexion et l'afficher si le Wi-Fi de configuration se rouvre, ou l'afficher sur un écran branché au Pi. Tranché le 2026-11-26 : pas d'envoi par e-mail de l'adresse du Pi ; restent `<nom>.local` et le Wi-Fi de configuration rouvert qui l'affiche. Réalisé, première piste (spécification 4) : `ap.sh` garde chaque minute le nom et les adresses du Pi sur la maison (`/var/lib/pi-appliance/system/home-address`), `network.sh status` les rend (`lastHome`) et la console les redonne quand le Wi-Fi de configuration est rouvert. À vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : Wi-Fi de configuration rouvert après une bascule, nom et adresse du Pi sur la maison affichés.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
