# Performances des Pi

Temps de chargement des pages de la console sur les vrais Pi (TODO-0.12) : chaque page doit s'ouvrir en moins de 2 secondes, comme avant chaque publication (TODO-0.10). Mesure dans Chromium sans fenêtre, cache vide, processeur ralenti 4 fois (téléphone d'entrée de gamme), depuis le poste de développement. Seules les pages ouvertes sans connexion sont mesurées : la connexion (avec les appels `api/health` et `api/session`) et la page « introuvable ».

Une adresse `.local` n'est mesurable que si son certificat local auto-signé est reconnu par la machine de mesure ; elle est sinon notée « non mesuré ». À défaut, la console du Pi est mesurée par un tunnel SSH vers son port local (`ssh -L 127.0.0.1:18080:127.0.0.1:8080 root@<pi>.local`, puis `<pi>=http://host.docker.internal:18080`) : sans Traefik ni chiffrement, ce qui ôte quelques millisecondes. La mesure de 2 279 ms du 2026-12-07 à 11:25 sur pi-issy2 a été prise juste après la mise à jour en 0.5.7, pendant que le Pi redémarrait ses services ; les cinq mesures suivantes restent sous 750 ms.

Nouvelle mesure, ajoutée en bas du tableau (Docker, dossier du dépôt ; `--add-host` : les adresses `.local` ne se résolvent pas dans le conteneur, adresses IP vues depuis le poste le 2026-12-07) :

```sh
docker run --rm --add-host pi-issy1.local:192.168.1.37 --add-host pi-issy2.local:192.168.1.46 -v "$PWD:/src" -w /src golang:1.26 sh -c 'apt-get update -qq && apt-get install -y -qq chromium >/dev/null && PI_APPLIANCE_PIS="vdl=https://vdl.moulard.org,issy=https://issy.moulard.org,pi-issy1=https://pi-issy1.local,pi-issy2=https://pi-issy2.local" PI_APPLIANCE_PERF_FILE=docs/performances.md go test ./internal/loadtime -run TestPiLoadTime -v -count=1'
```

| Date (UTC) | Pi | Adresse | Version | Page | Temps |
|------|----|---------|---------|------|-------|
| 2026-12-07 10:54 | vdl | https://vdl.moulard.org | v0.5.6 | Connexion | 745 ms |
| 2026-12-07 10:54 | vdl | https://vdl.moulard.org | v0.5.6 | Page introuvable | 132 ms |
| 2026-12-07 10:54 | issy | https://issy.moulard.org | v0.5.5 | Connexion | 918 ms |
| 2026-12-07 10:54 | issy | https://issy.moulard.org | v0.5.5 | Page introuvable | 63 ms |
| 2026-12-07 10:54 | pi-issy1 | https://pi-issy1.local | — | — | non mesuré : certificat du Pi non reconnu (certificat local auto-signé) |
| 2026-12-07 10:54 | pi-issy2 | https://pi-issy2.local | — | — | non mesuré : certificat du Pi non reconnu (certificat local auto-signé) |
| 2026-12-07 11:25 | pi-issy2 (Pi 3B+ ; tunnel SSH vers la console sans Traefik ni TLS) | http://host.docker.internal:18080 | v0.5.7 | Connexion | 583 ms |
| 2026-12-07 11:25 | pi-issy2 (Pi 3B+ ; tunnel SSH vers la console sans Traefik ni TLS) | http://host.docker.internal:18080 | v0.5.7 | Page introuvable | 2279 ms (plus de 2 s) |
| 2026-12-07 11:26 | pi-issy2 (Pi 3B+ ; tunnel SSH vers la console sans Traefik ni TLS) | http://host.docker.internal:18080 | v0.5.7 | Connexion | 484 ms |
| 2026-12-07 11:26 | pi-issy2 (Pi 3B+ ; tunnel SSH vers la console sans Traefik ni TLS) | http://host.docker.internal:18080 | v0.5.7 | Page introuvable | 48 ms |
| 2026-12-07 11:27 | pi-issy2 (Pi 3B+ ; tunnel SSH vers la console sans Traefik ni TLS) | http://host.docker.internal:18080 | v0.5.7 | Connexion | 469 ms |
| 2026-12-07 11:27 | pi-issy2 (Pi 3B+ ; tunnel SSH vers la console sans Traefik ni TLS) | http://host.docker.internal:18080 | v0.5.7 | Page introuvable | 53 ms |
| 2026-12-07 11:27 | pi-issy2 (Pi 3B+ ; tunnel SSH vers la console sans Traefik ni TLS) | http://host.docker.internal:18080 | v0.5.7 | Connexion | 443 ms |
| 2026-12-07 11:27 | pi-issy2 (Pi 3B+ ; tunnel SSH vers la console sans Traefik ni TLS) | http://host.docker.internal:18080 | v0.5.7 | Page introuvable | 108 ms |
| 2026-12-07 11:27 | pi-issy2 (Pi 3B+ ; tunnel SSH vers la console sans Traefik ni TLS) | http://host.docker.internal:18080 | v0.5.7 | Connexion | 739 ms |
| 2026-12-07 11:27 | pi-issy2 (Pi 3B+ ; tunnel SSH vers la console sans Traefik ni TLS) | http://host.docker.internal:18080 | v0.5.7 | Page introuvable | 42 ms |
