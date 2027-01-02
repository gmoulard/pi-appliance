# TODO-2.53 — Traefik planté en boucle après une sous-tension, vu au premier essai sur un Pi 3B+ (2026-11-20) : `SIGILL: illegal instruction`, code de sortie 2, toujours au même `pc` …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-5
- **Dépend de** : aucune

## Objectif

Traefik planté en boucle après une sous-tension, vu au premier essai sur un Pi 3B+ (2026-11-20) : `SIGILL: illegal instruction`, code de sortie 2, toujours au même `pc` ; le fichier de l'image Docker `traefik:v3.7.19` était abîmé sur la carte SD, et la console devenait injoignable. Réparé à la main par `docker rm -f pi-appliance-traefik`, `docker rmi traefik:v3.7.19` puis `systemctl restart pi-appliance-traefik`, qui recharge l'image depuis `/usr/local/share/pi-appliance/traefik-image.tar`. Réalisé (spécification 4) : `traefik.sh check`, toutes les 2 minutes (`pi-appliance-traefik-check.timer`), recharge l'image depuis l'archive dès 3 redémarrages du conteneur depuis la vérification précédente, une fois par heure au plus ; test sans Pi `system/tests/traefik-repair-test.sh`. À vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : conteneur Traefik abîmé exprès (image retirée ou redémarrages en boucle), image rechargée seule depuis l'archive, console de nouveau joignable.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
