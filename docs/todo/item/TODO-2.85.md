# TODO-2.85 — Docker Compose libre : fichier `.env` donné par l'administrateur (demande de l'utilisateur du 2026-11-27, pour les codes de NautiLink, dont celui de l'API de Météo-France ; aujourd'hui) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-20
- **Dépend de** : TODO-2.81, TODO-2.82. Réalisé le 2026-11-27 (spécification 6.4, `internal/services/envfile.go`, `admin.env` ajouté au `.env` après une ligne de marque, `GET`/`PUT api/services/<nom>/env`, `GET api/compose/env?name=`, `env=keep|delete` de `rebuild`, 9 phrases en 12 langues) : tests Go (refus, réécriture du `.env` sans perte, modification avec retour à l'ancien, Reconstruire et Réinitialisation d'usine, préremplissage, réservé à l'administrateur) ; écran essayé dans Chromium avec une console simulée (installation préremplie, Source, Réglages avancés avec refus puis enregistrement, question de la Réinitialisation d'usine). À vérifier sur un vrai Pi avec NautiLink et la clé de Météo-France

## Objectif

Docker Compose libre : fichier `.env` donné par l'administrateur (demande de l'utilisateur du 2026-11-27, pour les codes de NautiLink, dont celui de l'API de Météo-France ; aujourd'hui, un `.env` modifié à la main est perdu à la réinstallation, seule façon de mettre à jour un Docker Compose libre). À l'installation, un champ libre facultatif « Contenu du fichier .env » (lignes `NOM=valeur`) sous le fichier Docker Compose ; son contenu est ajouté au `.env` du service, que le fichier Compose reprend (`${NOM}`). Les variables posées par la console (`PI_INSTANCE`, `PI_HOST`, `PI_SMTP_…`, `PI_DATABASE_…`) restent à elle : une ligne qui en reprend une est refusée avec un message. « Reconstruire » garde ce `.env` ; « Réinitialisation d'usine » demande dans sa confirmation s'il faut le garder ou l'effacer. « Source » l'affiche avec le fichier Docker Compose (déjà réservé à l'administrateur, avec le rappel qu'il peut contenir des mots de passe). « Réglages avancés » permet de le modifier ; le service redémarre, et s'il ne repart pas, l'ancien `.env` est remis et la console le dit. À la réinstallation d'un service désinstallé en gardant ses données, le champ est prérempli avec l'ancien `.env`. Tranché le 2026-11-27 (« Ok » de l'utilisateur) : « Reconstruire » est le bouton qui garde le `.env`, les variables de la console sont refusées dans le champ, le champ est prérempli à la réinstallation. Demande une version de la console.

## Critères d'acceptation

tests Go (lecture du champ, refus des variables de la console, d'une ligne sans `=` et d'une variable donnée deux fois (fait ; les lignes sont gardées telles quelles, guillemets compris, une ligne par variable : une apostrophe n'est pas refusée) ; `.env` gardé par « Reconstruire », gardé ou effacé selon la réponse par « Réinitialisation d'usine » ; champ prérempli à la réinstallation après une désinstallation qui garde les données ; API réservée à l'administrateur ; fait) ; spécification 6.4 mise à jour (fait) ; textes dans les 12 langues (fait) ; sur un vrai Pi, NautiLink installé avec `NAUTILINK_METEOFRANCE` dans le champ reçoit la variable, la garde après « Reconstruire », un redémarrage du Pi et une mise à jour de la console, la montre dans « Source » et la change par « Réglages avancés ».

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
