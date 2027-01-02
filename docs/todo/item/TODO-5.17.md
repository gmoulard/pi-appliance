# TODO-5.17 — Ligne de commande du Pi, `pia <commande>` (lien vers `pi-appliance`, 5.2) : version du socle, état, catalogue, services, installer, désinstaller (données gardées par défaut), démarrer, arrêter …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-7
- **Dépend de** : aucune

## Objectif

Ligne de commande du Pi, `pia <commande>` (lien vers `pi-appliance`, 5.2) : version du socle, état, catalogue, services, installer, désinstaller (données gardées par défaut), démarrer, arrêter, redémarrer, SSH (allumer, éteindre, clés, mots de passe, avec garde-fous) ; services par l'API de la console avec un jeton lisible par root seul ; tests Go, essayée contre une vraie console.

## Critères d'acceptation

voir les points ci-dessous.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [ ] À vérifier sur un vrai Pi : installation et désinstallation d'un service, réglage de SSH (clé, mots de passe coupés puis remis), `version` (Docker, Traefik, modèle).
- [~] Jamais de `sudo` à taper (2026-11-21) : sans les droits de root, `pia` se relance lui-même par sudo, sauf `aide` et `version` ; aide, messages et guide sans `sudo pia`. À vérifier sur un vrai Pi (mot de passe demandé ou non selon le compte, `pia ssh desactiver` lancé par SSH).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
