# TODO-2.102 — Diagnostic : plus de journaux à télécharger (demande de l'utilisateur du 2026-12-04, page `https://<nom>.local/pi-appliance/diagnostic`)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-5
- **Dépend de** : TODO-2.55

## Objectif

Diagnostic : plus de journaux à télécharger (demande de l'utilisateur du 2026-12-04, page `https://<nom>.local/pi-appliance/diagnostic`). Aujourd'hui un seul fichier (`diagnostic.sh logs` : état des programmes, Traefik, disques, mémoire, journaux des services de pi-appliance et du noyau, ce démarrage et le précédent, au plus 3 000 lignes). Prévu : choix de ce qu'on télécharge, chaque fichier avec secrets et adresses e-mail masqués : journal complet du système (tous les programmes, pas seulement ceux de pi-appliance, avec SSH : `ssh.service`, connexions refusées), plusieurs démarrages en arrière, journaux de chaque service installé (conteneurs Docker, dont ceux qui redémarrent en boucle), journaux des scripts (`/var/lib/pi-appliance/system/*.log` : mises à jour, SSH, Cockpit, réseau), réglages lus (sshd `sshd -T`, NetworkManager, Traefik `dynamic/`, sans mots de passe) ; une archive `.zip` (ou `.tar.gz`) de tout d'un coup ; période choisie (dernière heure, jour, tout) ; taille annoncée avant le téléchargement. **Fait le 2026-12-04** (spécification 8.5, guide « Diagnostic ») : `diagnostic.sh logs <sorte> <période>` (pi-appliance, system avec SSH, boots sur quatre démarrages, services Docker avec leurs redémarrages, scripts, settings ; hour, day, all), même masquage, empreintes de mots de passe en plus ; `GET api/diagnostic/logs?kind=&period=` (`prepare=1` : taille avant le téléchargement, fichier gardé 10 minutes), `kind=all` : archive `.zip` faite par la console ; page diagnostic : listes « Journaux » et « Période », « Préparer le fichier » puis « Télécharger (taille) » (12 langues). Tests : `system/tests/diagnostic-test.sh` (chaque sorte sans secret), Go (choix, taille, archive lue par `archive/zip`). Reste : essai sur un vrai Pi (commandes réelles, archive ouverte sous Windows) ; version de la console à sortir.

## Critères d'acceptation

sur un vrai Pi, la page diagnostic propose ces téléchargements à un administrateur (et sans compte pendant les 24 heures du fichier `diagnostic`) ; aucun secret ni adresse e-mail dans les fichiers (test sans Pi) ; l'archive s'ouvre sous Windows ; textes dans les 12 langues.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
