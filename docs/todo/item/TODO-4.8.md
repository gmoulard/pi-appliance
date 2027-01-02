# TODO-4.8 — Accès « maison seulement » d'un service sans page web, avec le format de manifeste pour un tel service (`host_ports`, venu avec TODO-4.6), sans Traefik (6.4)

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-16
- **Dépend de** : TODO-4.1, TODO-4.6

## Objectif

Accès « maison seulement » d'un service sans page web, avec le format de manifeste pour un tel service (`host_ports`, venu avec TODO-4.6), sans Traefik (6.4). Retiré le 2026-11-26 : Samba (lecteur réseau à la maison, dossiers commun et personnels), et ce qui ne servait qu'à lui : l'annuaire LDAP de la console, un mot de passe propre à Samba et la synchronisation des comptes vers le conteneur, le choix d'une image `arm64`, le manifeste Samba, le stockage externe de Nextcloud vers ce partage ; retiré aussi de la liste « À venir » (`marketplace/planned.yaml`, catalogue publié régénéré). **Fait le 2026-11-26** (spécification 6.4, `internal/services/homeports.go`), gardé, il sert à tout service sans page web (base ouverte sur le réseau de la maison) : `access: home` sur un service sans page web, pare-feu nftables `<données>/home-ports.nft` (plages de la maison, avant la redirection de Docker) chargé avant la création du service (installation refusée sinon), réécrit à la désinstallation et au démarrage de la console, rechargé au démarrage par `pi-appliance-firewall.service` ; `access` refusé à l'installation d'un service sans page web ; non publié au format 1 (les consoles 0.2.7 et avant ouvriraient les ports à tous) ; tests Go, dont un essai réel du pare-feu dans un espace réseau à part ; choix du pare-feu fait seul. À vérifier avec Docker sur un vrai Pi (port publié par Docker refusé depuis internet, ouvert à la maison et par le VPN) ; demande une nouvelle version. **Samba repris le 2026-12-04** (demande de l'utilisateur : « un service OpenMediaVault », système complet qui ne tourne pas en conteneur ; spécification 6.3) : service « Partage réseau », `marketplace/partage-reseau/compose.yaml`, port TCP 445 maison seulement, un seul compte `partage` au mot de passe tiré par la console, sans LDAP ni synchronisation des comptes ; l'ouverture automatique des ports ne redirige plus un port « maison seulement » sur la box (`console.DirectPorts`, test Go). Essayé sous Docker (amd64) avec `smbclient`. À vérifier sur un vrai Pi : installation depuis la console, ouverture depuis Windows (`\\<nom du Pi>.local\partage`) et un Mac, refus depuis internet ; arrive avec la 0.3.10 (service non publié au format 1). Reste : la manière de publier un tel service aux consoles récentes (question de la spécification 15).

## Critères d'acceptation

lecteur réseau ouvert depuis Windows, Mac et Linux à la maison, dossiers commun et personnels selon les comptes, refusé hors de la maison.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
