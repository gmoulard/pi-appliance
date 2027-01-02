# TODO-5.49 — Réglages d'un service installé dans `pia` (demande de l'utilisateur du 2026-12-09 : ouvrir depuis internet, avec un compte, pgAdmin installé en Docker Compose libre sur pi-issy1) …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-7
- **Dépend de** : TODO-5.17, TODO-5.37

## Objectif

Réglages d'un service installé dans `pia` (demande de l'utilisateur du 2026-12-09 : ouvrir depuis internet, avec un compte, pgAdmin installé en Docker Compose libre sur pi-issy1 ; « Ajoute-les à pia »). **Fait le 2026-12-09** (spécification 5.2, `internal/cli/settings.go`) : `pia acces <service> <niveau>` (« Qui peut l'ouvrir »), `pia chemin <service> on|off` (« Ce service marche sous le chemin /<nom>/ », TODO-2.72), `pia reglages <service>` (affichage) et `pia reglages <service> --conteneur … --var NOM=valeur --port PI:CONTENEUR[/udp] --volume SOURCE:CIBLE[:ro] --retirer-var … --retirer-port … --retirer-volume … --confirmer` (lire, fusionner, réécrire ; risques à confirmer) ; alias `access`, `subpath`, `advanced` ; adresse depuis internet ou raison de son absence après `acces` et `chemin` ; aide, `man pia` et guide ; tests Go (faux serveur).

## Critères d'acceptation

sur pi-issy1 mis à jour, `pia reglages pgadmin --conteneur pgadmin --var SCRIPT_NAME=/pgadmin`, `pia chemin pgadmin on` et `pia acces pgadmin users` ouvrent pgAdmin depuis internet, à `https://<adresse du Pi>/pgadmin/`, après connexion avec un compte de la console ; `pia reglages pgadmin` montre la variable ; l'écran de la console montre les mêmes réglages.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
