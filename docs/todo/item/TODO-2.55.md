# TODO-2.55 — Pas de diagnostic possible sans écran (même essai) : SSH coupé, compte `pi` verrouillé, console injoignable quand Traefik tombe …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-5
- **Dépend de** : aucune

## Objectif

Pas de diagnostic possible sans écran (même essai) : SSH coupé, compte `pi` verrouillé, console injoignable quand Traefik tombe ; il a fallu brancher un écran et un clavier et créer un compte avec l'assistant de Raspberry Pi OS. Décision de l'utilisateur (2026-11-20) : « une URL ». Réalisé (spécification 8.5, guide « Diagnostic du Pi sans écran ») : page `https://<adresse du Pi>/pi-appliance/diagnostic` (état des programmes du système, accès HTTPS par Traefik, alimentation et sous-tensions, carte SD, dernières erreurs, journaux téléchargeables avec secrets et adresses e-mail masqués, `diagnostic.sh`, test sans Pi `system/tests/diagnostic-test.sh`), ouverte à un administrateur connecté, ou sans compte pendant 24 heures après le dépôt du fichier `diagnostic` sur la carte SD (ou pendant une réinitialisation par `reset`) ; quand Traefik ne répond plus, console de secours sur le port 8443 (HTTPS, certificat local, maison seulement, diagnostic et connexion seulement). À vérifier sur un vrai Pi (Traefik arrêté à la main, fichier `diagnostic`, contenu du fichier des journaux).

## Critères d'acceptation

essai réussi sur un vrai Pi : page de diagnostic ouverte par un administrateur et par le fichier `diagnostic`, Traefik arrêté à la main puis console de secours sur le port 8443, journaux téléchargés sans secret.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
