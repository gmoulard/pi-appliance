# TODO-2.106 — Lieu des fichiers d'un service dans sa fiche d'installation (demande de l'utilisateur du 2026-12-06 : « dans l'install de nextcloud) » …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-24
- **Dépend de** : une version publiée (`internal/`)

## Objectif

Lieu des fichiers d'un service dans sa fiche d'installation (demande de l'utilisateur du 2026-12-06 : « dans l'install de nextcloud, il faut que l'installeur propose un montage sur le disque dur quand il existe ») (spécification 6.2). Constat : les volumes Docker de tous les services, Nextcloud compris, sont déjà sur le disque USB quand les données y ont été déplacées (`storage.sh`, `data-root`) ; rien à choisir service par service, mais la fiche ne le disait pas. L'erreur rapportée en même temps (« Host '172.20.0.3' is not allowed to connect to this MariaDB server ») venait d'une base MariaDB créée pendant les erreurs du disque USB de pi-issy2 le 2026-12-05 (sous-alimentation) : initialisation arrêtée (`Got error 5 "Input/output error" from storage engine Aria`), réparée en désinstallant puis réinstallant Nextcloud. **Fait le 2026-12-06** : la fiche d'installation de chaque application dit « Les fichiers de ce service seront rangés sur le disque USB. », ou sur la carte SD avec le conseil de brancher un disque USB et de le choisir dans « Mon Pi » (`app.js`, 12 langues). Reste : essai sur un vrai Pi.

## Critères d'acceptation

sur un vrai Pi, la fiche d'installation de chaque application dit « Les fichiers de ce service seront rangés sur le disque USB. » quand les données sont sur le disque USB, et la carte SD, avec le conseil de brancher un disque, sinon (écrits le 2027-01-02 d'après l'objectif).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
