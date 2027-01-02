# TODO-2.7 — Essai sur un vrai Pi (Pi 5, 4, 3 B+, Zero 2 W) : partition étendue, `pi-appliance.local`, secrets différents sur deux cartes flashées avec la même image, Traefik et console démarrés sans internet …

- **Section du TODO** : 2. Étape 1 — Local / Image système (4)
- **Lot** : LOT-2
- **Dépend de** : aucune

## Objectif

Essai sur un vrai Pi (Pi 5, 4, 3 B+, Zero 2 W) : partition étendue, `pi-appliance.local`, secrets différents sur deux cartes flashées avec la même image, Traefik et console démarrés sans internet, point d'accès ouvert même avec un câble, fermé après le choix du réseau, après 24 heures, rouvert après un redémarrage et après 10 minutes sans réseau, portail captif sur iPhone et Android, mémoire libre sur le Zero 2 W.

## Critères d'acceptation

chaque point de la liste essayé et réussi sur au moins un Pi de chaque modèle ; restent Pi 5, Zero 2 W, point d'accès sur la durée, portail captif, secrets sur deux cartes.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [x] **Image validée** par l'utilisateur le 2026-11-21 sur Raspberry Pi 3 B+ et Raspberry Pi 4 : site, guide et README le disent. Restent ouverts : Pi 5, Pi Zero 2 W (mémoire libre), point d'accès sur la durée (24 heures, réouverture après 10 minutes sans réseau), portail captif sur iPhone et Android.
- [ ] Premier essai sur un Pi 3B+ (2026-11-20, adresse 192.168.1.127) : image démarrée, console jointe, mais connexion refusée (« identifiant ou mot de passe incorrect »). Le fichier `reset` a été perdu par un redémarrage avant le choix du nouveau mot de passe (corrigé : demande gardée dans `reset-pending`, 8.4), puis Traefik a planté en boucle après une sous-tension (TODO-2.53, TODO-2.54) ; diagnostic seulement avec un écran (TODO-2.55) ; nom d'hôte inattendu (TODO-2.56). Restent à essayer sur ce Pi : réinitialisation par le fichier `reset` avec une image corrigée, puis le reste de la liste ci-dessus.
- [x] Deuxième essai, même carte SD dans un **Pi 4 Model B** (2026-11-20 soir, adresse 192.168.1.196, accès SSH pour les essais) : la même image démarre sur le 3B+ et sur le Pi 4 ; partition étendue (57,7 Go) ; clé du Pi et certificat local créés au premier démarrage ; Wi-Fi de configuration fermé après le choix du Wi-Fi de la maison ; aucun service en échec, pas de sous-tension. **Mise à jour depuis la console réussie** deux fois : version de développement vers v0.1.1 (15 h 08), puis v0.1.1 vers v0.1.3 (archive téléchargée, somme vérifiée, `updates.sh appliance`, nouvelle console en 10 secondes, services gardés). Fichier `reset` : demande ouverte, gardée après un redémarrage de la console, puis annulée. Traefik et console redémarrés sans internet (sorties vers internet bloquées) : console et service `www` répondent. Trouvé : la mise à jour n'installait pas les paquets ajoutés par une nouvelle version (`avahi-utils`, donc aucune adresse de service annoncée) — corrigé dans `install.sh --update` ; une fois le paquet installé, `www.pi3b-plus.local` est annoncé, mais Windows ne le résout pas (TODO-2.61) ; le catalogue en ligne publié avec `tags` est refusé par les consoles installées (confié à la session marketplace). Restent : point d'accès après 24 heures, rouvert après un redémarrage et après 10 minutes sans réseau, portail captif sur iPhone et Android, secrets différents sur deux cartes, Pi 5 et Zero 2 W.
- [x] Remarques de l'utilisateur sur cette première installation, corrigées dans la console : phrase d'accueil de l'assistant (ce qu'il est, pourquoi il s'affiche, sa durée) ; pays du Wi-Fi expliqué ; nom du Pi sorti de l'assistant et mis dans « Mon Pi » ; « Mon compte » (double authentification) caché pendant l'assistant ; adresse de la console donnée avant la bascule (`<nom>.local`, adresse IP avec le câble, liste des appareils de la box) ; logo framboise « La maison » à la place du logo photo ; schéma du premier démarrage dans le guide (`docs/premier-demarrage.svg`). À revoir sur le Pi avec une nouvelle image.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
