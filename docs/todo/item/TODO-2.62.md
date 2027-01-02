# TODO-2.62 — Dépannage par Claude Code, application de la marketplace (spécification 6.3 ; décisions de l'utilisateur : « tout le Pi » le 2026-11-21) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-10
- **Dépend de** : aucune

## Objectif

Dépannage par Claude Code, application de la marketplace (spécification 6.3 ; décisions de l'utilisateur : « tout le Pi » le 2026-11-21, puis « Claude comme un service normal installable via la marketplace » le 2026-11-23, qui remplace la conception hors marketplace : image du projet, script `claude-code.sh`, compte `pi-claude` par SSH, carte dans « Mon Pi ») : Claude Code en mode Remote Control dans un conteneur, piloté depuis l'application Claude, pour dépanner le Pi sans ordinateur ni port ouvert. Demandé après une séance de dépannage à distance (2026-11-21) où Claude ne pouvait pas atteindre le Pi. Réalisé : manifeste `marketplace/claude-code/` (image `tsl0922/ttyd:1.7.8`, `arm64` ; Claude Code téléchargé chez Anthropic au premier démarrage, jamais dans l'image ni le dépôt), conteneur privilégié avec `pid: host` et commande `sur-le-pi` (nsenter, root sur le Pi), accès `admins` fixe, installation confirmée, avertissement traduit dans les 12 langues, abonnement Claude dit dans la fiche, terminal web pour se connecter une fois au compte Claude, boucle qui garde Remote Control en marche, volume exclu des sauvegardes (étiquette `pi-appliance.backup: "false"`, spécification 6.5, 9.1), `host-pid` compté parmi les options qui donnent tous les droits (`services.MarketplaceRisks`) ; essayé sous Docker amd64 sans Claude Code (téléchargement fermé dans l'environnement d'essai).

## Critères d'acceptation

sur un vrai Pi, Claude Code installé depuis la marketplace, connexion au compte Claude depuis la page du service (téléphone), Claude ouvre une session Remote Control sur le Pi depuis l'application Claude et y lance une commande sur le système hôte (`sur-le-pi`, par exemple `sur-le-pi systemctl status pi-appliance`) ; Remote Control repart seul après un redémarrage du Pi ; arrêt et désinstallation depuis la console ; volume absent d'une sauvegarde ; mémoire acceptable sur un Pi 3 B+.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
