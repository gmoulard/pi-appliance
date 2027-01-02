# TODO-2.107 — Rester connecté après une mise à jour de pi-appliance (demande de l'utilisateur du 2026-12-07 : « pourquoi à chaque update de pi-appliance, il faut que je me reconnecte !!! ») …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-24
- **Dépend de** : aucune

## Objectif

Rester connecté après une mise à jour de pi-appliance (demande de l'utilisateur du 2026-12-07 : « pourquoi à chaque update de pi-appliance, il faut que je me reconnecte !!! », correction acceptée le même jour). Cause : les sessions de la console n'étaient gardées qu'en mémoire, et une mise à jour redémarre la console. Fait le 2026-12-07 : sessions de la console et sessions déléguées enregistrées dans `sessions.json` (droits 600, à côté des comptes), avec l'empreinte SHA-256 du jeton et non le jeton ; relues au démarrage, les expirées oubliées ; fichier réécrit à l'ouverture et à la fermeture d'une session, et au plus une fois par heure pour une prolongation (carte SD ménagée). Mot de passe changé, compte supprimé, réinitialisation et remise à zéro ferment toujours les sessions.

## Critères d'acceptation

tests Go (session gardée après réouverture du magasin, déconnexion et expiration gardées) (fait) ; sur un vrai Pi, après une mise à jour de pi-appliance vers une version qui a déjà cette correction, la console reste connectée.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Notes de l'ancien format

- Essai sur un vrai Pi le 2026-12-07 : pi-issy2 (Pi 3B+) mis à jour de 0.5.5 en 0.5.7 par `pia update v0.5.7`, console revenue en 0.5.7 ; puis connexion dans Chrome, session enregistrée dans `sessions.json` (droits 600, une session, expiration à 7 jours), console redémarrée (`systemctl restart pi-appliance`, comme une mise à jour) : la page rechargée est restée connectée (confirmé par l'utilisateur).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
