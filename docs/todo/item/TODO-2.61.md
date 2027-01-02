# TODO-2.61 — Adresse des services qui marche partout à la maison, Windows et Android compris : un nom `.local` à deux niveaux (`www.<nom>.local`) n'y est pas résolu de façon sûre …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-2
- **Dépend de** : TODO-2.48

## Objectif

Adresse des services qui marche partout à la maison, Windows et Android compris : un nom `.local` à deux niveaux (`www.<nom>.local`) n'y est pas résolu de façon sûre (seul `<nom>.local` l'est sous Windows). Choix de l'utilisateur du 2026-11-20 : (a), noms à un seul niveau. Réalisé (spécification 4, 6.2, 8.1, 8.4) :

## Critères d'acceptation

essai réussi sur un vrai Pi : adresses `<service>-<nom>.local` ouvertes depuis Windows 10/11, Android, iPhone, Mac et Linux, alerte du certificat une fois par service, connexion aux services protégés, services déplacés après une mise à jour depuis la v0.1.3.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [x] Adresse `<service>-<nom>.local` (`services.ServiceAddress`), règle Traefik `Host(...)` et `PI_HOST` ; un vrai nom de domaine (`-domain`, `<nom>.pi-appliance.com`, DuckDNS) garde `<service>.<domaine>` ; nom trop long (plus de 63 caractères avec celui du Pi) refusé à l'installation.
- [x] Services déjà installés déplacés vers la nouvelle adresse au démarrage de la console (donc après la mise à jour) et après un changement de nom (`services.Manager.Relocate` : labels et `PI_HOST` réécrits, service redémarré, ancienne adresse remise s'il ne redémarre pas ; `trusted_domains` de Nextcloud mis à jour).
- [x] Un certificat auto-signé par adresse de service, fait et renouvelé par `mdns.sh`, listé pour Traefik dans `dynamic/services-tls.yml` (pas de caractère générique possible pour `*-<nom>.local`) ; essayé avec un vrai Traefik v3.7.19 hors Docker (certificat choisi d'après le nom, ajout et renouvellement pris sans redémarrage) ; `system/tests/mdns-test.sh`.
- [x] Connexion aux services protégés : la console et `<service>-<nom>.local` sont voisins, aucun cookie ne vaut pour tout `.local` ; la console donne un code à usage unique (2 minutes, lié à l'adresse, au cookie `pi_login_state` du navigateur et à la session), que le service échange contre son propre cookie `pi_forward` ; cookie valable pour sa seule adresse ; déconnexion de la console qui ferme tout (`internal/auth`, `internal/console`).
- [x] Avertissement « Windows et certains Android ne la trouvent pas » retiré de la fiche des services, remplacé par l'explication de l'alerte du certificat, dans les 12 langues.
- [ ] À vérifier sur un vrai Pi : adresses ouvertes depuis Windows 10/11, Android, iPhone, Mac et Linux ; alerte du certificat une fois par service ; connexion à DokuWiki, Etherpad, Portainer et Cockpit ; déplacement des services d'un Pi mis à jour depuis la v0.1.3 (Nextcloud compris) ; déconnexion.
- [~] Le nom changé par `name.sh check` au démarrage (nom déjà pris sur le réseau) n'est vu par la console qu'à son redémarrage suivant : les services restent jusque-là à l'ancienne adresse. Réalisé (spécification 4, 6.2) : la console relit le nom du système toutes les 15 secondes (`services.Manager.RunFollowHostname`), le prend comme `Renamed` et déplace les services (`Relocate`), sans effet avec `-domain` ; tests Go `TestFollowHostname`, `TestRunFollowHostnameRelocates`. À vérifier sur un vrai Pi : second Pi du même nom sur le réseau, services à `<service>-<nom>-2.local` moins d'une minute après le démarrage, sans redémarrer la console.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
