# Performances des Pi

Temps de chargement des pages de la console sur les vrais Pi (TODO-0.12) : chaque page doit s'ouvrir en moins de 2 secondes, comme avant chaque publication (TODO-0.10). Mesure dans Chromium sans fenêtre, cache vide, processeur ralenti 4 fois (téléphone d'entrée de gamme), depuis le poste de développement. Seules les pages ouvertes sans connexion sont mesurées : la connexion (avec les appels `api/health` et `api/session`) et la page « introuvable ».

Une adresse `.local` n'est mesurable que si son certificat local auto-signé est reconnu par la machine de mesure ; elle est sinon notée « non mesuré ».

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
