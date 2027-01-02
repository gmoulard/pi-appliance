# TODO-2.50 — Cockpit Project : administration du système du Pi depuis le navigateur (journaux, services systemd, réseau, disques, terminal)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-10
- **Dépend de** : aucune

## Objectif

Cockpit Project : administration du système du Pi depuis le navigateur (journaux, services systemd, réseau, disques, terminal). Cockpit s'installe sur le système (paquet Debian `cockpit`), pas dans un conteneur : prévoir son installation depuis la console et son passage derrière Traefik, accès maison seulement, réservé aux administrateurs. Vérifier qu'il ne se met pas en conflit avec NetworkManager et les scripts de la console (réseau, disque USB). Réalisé (spécification 6.4, `cockpit.sh`, `internal/cockpit`) ; à vérifier sur un vrai Pi :

## Critères d'acceptation

voir le dernier point ci-dessous.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [x] Script système `cockpit.sh` (`status`, `install`, `sync`, `remove` ; `password` retiré le 2026-11-23) : paquets `cockpit-ws`, `cockpit-system`, `cockpit-bridge`, `cockpit-networkmanager`, `cockpit-storaged` sans les paquets recommandés, ni PackageKit (les mises à jour restent dans la console, 9.2) ; installation et retrait hors du service de la console (`systemd-run`), suivis dans `status`.
- [x] Connexion unique (demande de l'utilisateur du 2026-11-23, remplace le compte `pi-admin` au mot de passe choisi dans la console) : un compte système par administrateur de la console (groupe `pia-cockpit`, `sudo`, refusé par SSH), mot de passe tiré au hasard gardé par la console, donné à Cockpit par Traefik (`api/auth/forward-cockpit`, `Authorization` et `X-Superuser`) ; droits suivis dans la minute (administrateur retiré ou devenu utilisateur : compte supprimé) ; carte renommée « Cockpit ».
- [x] Cockpit écoute sur `127.0.0.1:9090` seulement (`cockpit.socket.d`), sous `/cockpit/` (`cockpit.conf`), derrière Traefik (`dynamic/cockpit.yml`) : maison seulement, réservé aux administrateurs connectés à la console (*forward auth* `api/auth/forward-admin`, middleware `pi-appliance-admin@file`).
- [x] Cohabitation : NetworkManager garde la main (Cockpit passe par lui) ; la console prévient de ne pas toucher au point d'accès `pi-appliance-ap`, au disque USB des données ni à celui des sauvegardes ; pas de mise à jour automatique (pas de PackageKit).
- [x] API `api/cockpit` (administrateur) et carte « Administration du système », traduite dans les 12 langues : dans la Marketplace de la console, parmi les services (étiquette « Administration »), et non plus dans « Mon Pi » (demande de l'utilisateur du 2026-11-23, essayé dans Chromium) ; retirée des applications « À venir » du site (`planned.yaml`).
- [~] Premier essai sur un vrai Pi 3B+ (2026-12-03, v0.3.3) : paquets installés, compte système créé, mais « Échec de la connexion » à l'ouverture : Traefik envoie `X-Forwarded-Proto: wss` sur la connexion WebSocket et Cockpit la refuse (origine `https://…` attendue `wss://…`). Corrigé le 2026-12-03 (`dynamic/cockpit.yml` : `X-Forwarded-Proto: https` forcé vers Cockpit ; test `system/tests/traefik-cockpit-test.sh`, Cockpit 314 et Traefik v3.7.19 essayés dans Chromium) ; arrive sur le Pi avec la prochaine version. À revoir sur le vrai Pi.
- [~] Une fois installé, Cockpit restait dans la Marketplace et n'était pas dans « Mes services » (vrai Pi 3B+, v0.3.5, 2026-12-03) : la carte de l'administrateur était toujours rangée dans la Marketplace (spécification 6.4 d'alors), installé ou non ; seule la carte d'un utilisateur admis (TODO-3.4) allait dans « Mes services ». Corrigé (spécification 6.4, « Écran ») : installé (ou en cours de désinstallation), la carte passe dans « Mes services », parmi les services par ordre alphabétique, avec « Ouvrir Cockpit », qui peut l'ouvrir et « Désinstaller », et n'est plus dans la Marketplace ; pas installé (ou en cours d'installation), dans la Marketplace seulement (`placeCockpit`, `app.js`). Essayé dans Chromium avec un faux `cockpit.sh` (`system/tests/console-cards-test.sh` : installation, carte dans « Mes services », désinstallation, retour dans la Marketplace, ordre alphabétique). À vérifier sur un vrai Pi.
- [ ] À vérifier sur un vrai Pi : installation des paquets sous Raspberry Pi OS, connexion par `https://<Pi>/cockpit/` sans formulaire avec le compte de la console (connexion unique), accès administrateur sans mot de passe redemandé, compte système supprimé quand l'administrateur est retiré, (en-tête `Origin` accepté derrière Traefik, WebSocket), terminal, page réseau sans casser le point d'accès, page des disques avec le disque USB monté par la console.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
