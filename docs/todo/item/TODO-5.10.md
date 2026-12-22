# TODO-5.10 — Inscription d'une adresse `<nom>.pi-appliance.com`, avec le service d'adresses de TODO-3.5 (spécification 7.1, 10.2)

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-1
- **Dépend de** : TODO-3.5, TODO-3.20
- **Bloqué par** : service d'adresses pas encore installé (TODO-3.5)

## Objectif

Inscription d'une adresse `<nom>.pi-appliance.com`, avec le service d'adresses de TODO-3.5 (spécification 7.1, 10.2). Code écrit et essayé avec un faux Route 53 ; à essayer avec la vraie zone et sur un vrai Pi une fois le service installé. Tranché le 2026-11-26 : écriture chez OVH, enregistrement `A` vers l'adresse IP envoyée par le Pi, au lieu de Route 53 et DuckDNS (TODO-3.20).

## Critères d'acceptation

adresse `<nom>.pi-appliance.com` réservée depuis un vrai Pi, services joignables à `https://<service>.<nom>.pi-appliance.com` avec un certificat Let's Encrypt. Bloqué par : service d'adresses pas encore installé (TODO-3.5).

## Sous-points

- [x] Règles des noms, communes à la console et au service (`internal/addresses`) : 3 à 30 caractères, lettres minuscules sans accent, chiffres et tirets, ni tiret au début ou à la fin, ni deux tirets de suite (`xn--`) ; noms interdits : noms réservés au projet, sous-domaines déjà présents dans la zone, marques, termes injurieux.
- [x] Clé de l'appliance : Ed25519, tirée au premier démarrage de la console (`<données>/address-key`, droits 600) ; demandes signées (méthode, chemin, date, corps), refusées à plus de 5 minutes d'écart.
- [x] Service d'adresses du projet (`cmd/pi-appliance-addresses`, `internal/addresses/service`) : « ce nom est-il libre ? », réservation liée à la clé de l'appliance, une adresse par appliance, registre `registry.json` sur le Pi du projet (nom, clé publique, cible, dates ; ni adresse IP ni e-mail).
- [x] Écriture dans Route 53 par le service (remplacée par l'API OVH, enregistrement `A`, le 2026-11-26, TODO-3.20) : `CNAME` `<nom>.pi-appliance.com` et `*.<nom>.pi-appliance.com` vers le nom DuckDNS, API `ChangeResourceRecordSets` signée en SigV4 (bibliothèque standard), clés AWS sur le Pi du projet, politique IAM limitée dans [environnement](../../environnement.md#service-dadresses).
- [x] Carte « Votre adresse pi-appliance.com » de l'écran « Adresse sur internet » : nom vérifié pendant la saisie, réservation, adresse et cible affichées ; textes dans les 12 langues (traductions à faire relire).
- [x] Mise à jour de l'adresse : nouvelle cible envoyée quand le nom DuckDNS change, signe de vie chaque jour (remplacé le 2026-11-26 par l'envoi de l'adresse IP de la box, TODO-3.20) ; adresse reprise du service si le Pi a perdu son état.
- [x] Désinscription depuis la console (alias retirés, nom rendu libre) ; libération automatique après 90 jours sans signe de vie, signalée dans la console.
- [x] Limites contre les abus, compteurs en mémoire seulement : 3 réservations par adresse IP et par jour, 200 par jour en tout, 10 changements de cible par jour et par adresse, 30 questions par minute et par adresse IP, 30 jours avant qu'un nom libéré soit repris.
- [~] Faire de l'adresse réservée le domaine des services et de Traefik (aujourd'hui l'option `-domain` de la console), pour que `https://<service>.<nom>.pi-appliance.com` marche avec un certificat Let's Encrypt. **Fait le 2026-11-30** (spécification 8.2, « Adresse propre sous pi-appliance.com ») : adresse réservée prise d'elle-même, chaque service publié a en plus `https://<service>.<nom>.pi-appliance.com/` (routeur `pi-<nom>-subdomain` dans `services-internet.yml`, certificat par le défi HTTP, pas de certificat générique), adresse à la maison et `-domain` inchangés, Nextcloud dans `trusted_domains`, retiré à la libération ; tests Go. Choix fait seul : adresse en plus plutôt que remplacer le domaine des services (pas de NAT loopback exigé, aucun service redémarré). Reste à vérifier sur un vrai Pi avec la vraie zone (certificat obtenu, connexion d'un service « personnes connectées », Nextcloud), et à régler la limite de Let's Encrypt par domaine (*Public Suffix List* ou hausse demandée) avant d'ouvrir les réservations à tous.
- [ ] Page du site www.pi-appliance.com (13) qui dit si un nom est libre (`GET /api/names/{nom}`, ouvert par CORS) et renvoie vers la console pour la réservation.
- [~] Étape « Adresse » de l'assistant de premier démarrage (TODO-2.22) : la carte pi-appliance.com y apparaît dès que le service répond.
- [ ] Installer le service sur le Pi du projet derrière son reverse proxy (`X-Real-IP` posé, journal des accès coupé), créer l'utilisateur IAM et ses clés, `adresses.pi-appliance.com` dans la zone (avec TODO-4.4).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
