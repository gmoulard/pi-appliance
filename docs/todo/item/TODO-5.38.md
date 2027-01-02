# TODO-5.38 — Page de manuel de `pia` (demande de l'utilisateur du 2026-12-03 : « il n'y a pas de man page pour pia »). **Fait le 2026-12-03** (spécification 5.2) : `man pia` et `man pi-appliance`, en français …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-7
- **Dépend de** : TODO-5.17

## Objectif

Page de manuel de `pia` (demande de l'utilisateur du 2026-12-03 : « il n'y a pas de man page pour pia »). **Fait le 2026-12-03** (spécification 5.2) : `man pia` et `man pi-appliance`, en français (`system/usr/local/share/man/man1/pia.1`, posée par `install.sh`, `man-db` ajouté à ses paquets, vérifiée par `01-check`) ; commandes, options, `-force`, codes de sortie, fichiers, exemples ; test `TestManPage` (toute commande et option des aides doit y être) ; page relue avec `man` sous Debian, sans avertissement ; l'aide et le guide y renvoient.

## Critères d'acceptation

sur un vrai Pi mis à jour, `man pia` s'affiche (accents compris) et `man pi-appliance` donne la même page.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
