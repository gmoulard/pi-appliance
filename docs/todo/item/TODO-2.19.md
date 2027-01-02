# TODO-2.19 — Vérification de l'e-mail par un code (5.1, 8.1)

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-4
- **Dépend de** : TODO-3.16

## Objectif

Vérification de l'e-mail par un code (5.1, 8.1). Réalisé avec l'envoi par le SMTP du Pi (TODO-3.16), sans attendre le service du projet : dans « Mon compte » (ou la proposition de double authentification à la création du compte), un code à 6 chiffres envoyé à l'adresse du compte, valable 10 minutes, la vérifie ; la vérification active par défaut le code par e-mail comme double authentification (TODO-3.15) ; adresse non vérifiée rappelée en haut de la console. API `POST api/account/email/send`, `POST api/account/email/confirm` ; tests Go et parcours essayé dans Chromium.

## Critères d'acceptation

sur un vrai Pi, avec un vrai compte Gmail ou OVH réglé dans « Envoi des e-mails », le code arrive (pas dans les indésirables), vérifie l'adresse de l'administrateur créé par l'assistant et le rappel disparaît.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
