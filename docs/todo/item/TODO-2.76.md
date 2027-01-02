# TODO-2.76 — Essais robustes des services (demande de l'utilisateur du 2026-11-25 : « les installations des services soit ne fonctionnent pas soit ne sont pas accessibles par le Web ») …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-8
- **Dépend de** : aucune

## Objectif

Essais robustes des services (demande de l'utilisateur du 2026-11-25 : « les installations des services soit ne fonctionnent pas soit ne sont pas accessibles par le Web », essayé avec `vdl.moulard.org`). Fait (spécification 6.2) : essai de bout en bout `system/tests/services-e2e-test.sh` (Traefik du Pi, console, Docker, chaque application installée par l'API, page et fichiers ouverts à la maison, connecté ou non, et depuis internet sous `/<service>/`), workflow « Services » sur exécuteur ARM 64 bits ; corrigés : Etherpad « 401 » une fois connecté, Adminer en boucle sans IPv6, adresse d'un service en panne menant à la console. Essayé le 2026-11-25 dans l'environnement de développement (amd64, sans internet dans les conteneurs) : 16 applications sur 18 passent (installation, page à la maison, connecté ou non, et sur internet pour hugo, jekyll, mkdocs, site-web et wordpress ; astro, nextcloud et nextjs non publiés, faute de marcher sous un chemin, les autres par leur niveau d'accès) ; caméra (image ARM seulement) et Wikipedia2Book (internet au premier démarrage) restent pour l'exécuteur ARM. Sur `vdl.moulard.org` (v0.2.1, vu depuis internet le 2026-11-25) : seuls `blog` et `docs` sont publiés et répondent (page « Site en construction ») ; `camera` et `claude` ne sont pas publiés, par leur niveau d'accès.

## Critères d'acceptation

workflow « Services » vert pour chaque application sur l'exécuteur ARM ; après la prochaine version, sur le Pi de `vdl.moulard.org` : Etherpad ouvert une fois connecté, chaque service publié ouvert depuis un téléphone en 5G à `https://vdl.moulard.org/<service>/`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Installation qui dit « réussie » alors qu'un conteneur redémarre en boucle (`docker compose up --wait` sans contrôle de santé) : à vérifier dans la console, après le démarrage, avant de répondre. Fait le 2026-11-30 (spécification 6.2, `internal/services/watch.go`) : conteneurs regardés 10 secondes après le démarrage (installation, Démarrer, Redémarrer, mise à jour, Reconstruire, réglages avancés, `.env`), échec si l'un redémarre au moins 2 fois, est en train de redémarrer, s'est arrêté sur une erreur ou échoue à son contrôle de santé ; tests Go. Reste : sur un vrai Pi, un Docker Compose libre dont le conteneur plante au démarrage n'est pas dit installé, et Nextcloud (base qui démarre lentement) s'installe toujours.
- [~] Nextcloud qui affiche « Créer un compte administrateur » puis « Host '172.20.0.3' is not allowed to connect to this MariaDB server » (signalé par l'utilisateur le 2026-12-07, sur pi-issy2) : base MariaDB préparée le 2026-12-05 pendant que le Pi manquait de place, interrompue avant de créer ses comptes, puis réutilisée par la réinstallation. Fait le 2026-12-07 (spécification 6.2) : contrôle de santé de MariaDB attendu par Nextcloud ; volumes et `.env` effacés quand une première installation échoue ; tests Go. Reste : sur un vrai Pi, Nextcloud installé de bout en bout sans formulaire (une version de la console). Dépend de : aucune.
- [~] Désinstaller : fenêtre à trois boutons nommés « Garder les données », « Tout effacer », « Annuler » à la place de la question « OK : les garder / Annuler : les supprimer », qui a fait garder la base cassée de Nextcloud sur pi-issy2 (demande de l'utilisateur du 2026-12-07). Fait (spécification 6.2, `askUninstall` dans `internal/console/web/app.js`), traduit dans les 11 langues, tests Go, fenêtre essayée dans Chromium sans Pi. Critères d'acceptation : sur un vrai Pi, « Tout effacer » supprime les volumes du service (date du volume de la base changée à la réinstallation), « Garder les données » les garde, « Annuler » et Échap ne font rien ; la fenêtre n'apparaît pas en bas de page tant qu'on n'a pas cliqué sur « Désinstaller » (0.5.6 et 0.5.7 la montraient vide sous la liste des services : `.card` la forçait en `display: flex`, corrigé le 2026-12-07 dans `styles.css`). Dépend de : aucune.
- [x] Console ouverte sur internet dans l'essai, pour essayer les services « personnes connectées » sous `/<service>/` (2027-01-02) : renvoi vers la connexion sans compte, page et fichiers ouverts avec. Le choix « avec la double authentification » n'est pas essayé par ce script.

## Compte rendu

**2027-01-02** — Revenue de `[?]` à `[~]` : le workflow « Services » était rouge (passage du 2026-12-28 : filebrowser, mkdocs, pgadmin, portainer, wordpress), alors que « vert pour chaque application » est un critère. Deux défauts du script d'essai, pas des applications : le compte était créé avant que Traefik n'écoute sur le port 443, et certains exécuteurs de GitHub tiennent déjà `127.0.0.2:443` pour leur propre proxy, ce qui empêchait Traefik de démarrer (échec au hasard). Traefik écoute maintenant sur 10443 dans l'essai, et le port 443 de la maison et d'internet y est mené par iptables ; pgAdmin, ajouté depuis, demande une configuration VPN que l'essai ne donnait pas. Corrigés dans `system/tests/services-e2e-test.sh`. Essayé sous Docker (amd64) : pgadmin, mkdocs, portainer, dokuwiki, filebrowser, wordpress-markdown et site-web passent. Reste : le workflow vert sur l'exécuteur ARM.


Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
