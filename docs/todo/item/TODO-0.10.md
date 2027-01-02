# TODO-0.10 — Temps de chargement des pages vérifié avant chaque mise en production : chaque page en moins de 2 secondes (demande de l'utilisateur du 2026-12-07) …

- **Section du TODO** : 0. Ménage du dépôt
- **Lot** : LOT-23
- **Dépend de** : aucune

## Objectif

Temps de chargement des pages vérifié avant chaque mise en production : chaque page en moins de 2 secondes (demande de l'utilisateur du 2026-12-07 : « fait un test avant chaque mise en production que les temps de chargement de chaque page met moins de 2 sec »). Fait le 2026-12-07 : test `TestPageLoadTime` (`internal/console/loadtime_test.go`, mesure commune au paquet `internal/loadtime`, `chromedp`) qui ouvre dans Chromium sans fenêtre, cache vide et processeur ralenti 4 fois, les pages de la console (création du compte, connexion, console de l'administrateur avec un service installé, diagnostic, remise à zéro) et les pages servies par Go (page introuvable, service indisponible), et échoue au-delà de 2 secondes (fin du chargement et des demandes à la console) ; exigé (`PI_APPLIANCE_LOAD_TIME=1`, navigateur obligatoire) par le workflow « Image » avant toute publication et par le workflow « Go » à chaque envoi ; sauté ailleurs sans navigateur. Mesuré le 2026-12-07 dans un conteneur : de 50 à 800 ms. Limite : la console d'essai a de faux Docker et de faux scripts du système, le temps de réponse d'un vrai Pi n'est pas compté. Mesure sur le vrai Pi `pi-issy1` (`https://pi-issy1.local/pi-appliance/`) demandée par l'utilisateur le 2026-12-07 : impossible depuis le navigateur intégré, qui refuse le certificat local auto-signé du Pi ; reste à faire (certificat du Pi reconnu par l'ordinateur, adresse internet avec un certificat Let's Encrypt, ou mesure par l'utilisateur dans son navigateur).

## Critères d'acceptation

le test échoue si une page dépasse 2 secondes (fait) ; le workflow « Image » refuse de publier une version sans le passer (fait) ; une version publiée avec ce contrôle vert ; temps mesuré sur un vrai Pi (`pi-issy1`, puis un Pi 3B+) depuis un téléphone, chaque page en moins de 2 secondes.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
