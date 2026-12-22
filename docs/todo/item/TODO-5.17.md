# TODO-5.17 — Ligne de commande du Pi, `pia <commande>` (lien vers `pi-appliance`, 5.2) : version du socle, état, catalogue, services, installer, désinstaller (données gardées par défaut), démarrer, arrêter …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-7
- **Dépend de** : aucune

## Objectif

Ligne de commande du Pi, `pia <commande>` (lien vers `pi-appliance`, 5.2) : version du socle, état, catalogue, services, installer, désinstaller (données gardées par défaut), démarrer, arrêter, redémarrer, SSH (allumer, éteindre, clés, mots de passe, avec garde-fous) ; services par l'API de la console avec un jeton lisible par root seul ; tests Go, essayée contre une vraie console.

## Critères d'acceptation

voir les points ci-dessous.

## Sous-points

- [ ] À vérifier sur un vrai Pi : installation et désinstallation d'un service, réglage de SSH (clé, mots de passe coupés puis remis), `version` (Docker, Traefik, modèle).
- [~] Jamais de `sudo` à taper (2026-11-21) : sans les droits de root, `pia` se relance lui-même par sudo, sauf `aide` et `version` ; aide, messages et guide sans `sudo pia`. À vérifier sur un vrai Pi (mot de passe demandé ou non selon le compte, `pia ssh desactiver` lancé par SSH).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
