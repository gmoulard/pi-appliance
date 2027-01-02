# TODO-2.74 — Relais d'envoi d'e-mails pour les services : serveur SMTP interne, joignable seulement par les conteneurs, sans mot de passe dans les services, qui renvoie par le SMTP réglé dans la console …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-11
- **Dépend de** : TODO-4.2. Réalisé le 2026-11-25 (spécification 6.4, `internal/relay`) : relais sur l'adresse du Pi vue des conteneurs, port 2525, service reconnu par l'adresse de son conteneur, case « Envoi d'e-mails » ; essayé sous Docker avec le serveur NautiLink ; à vérifier sur un vrai Pi avec une vraie boîte

## Objectif

Relais d'envoi d'e-mails pour les services : serveur SMTP interne, joignable seulement par les conteneurs, sans mot de passe dans les services, qui renvoie par le SMTP réglé dans la console (section 10.2) ; adresse de l'expéditeur choisie par service ; limite d'envoi pour éviter qu'un service envoie du spam. Demande une version de la console.

## Critères d'acceptation

test Go ou essai sous Docker ; sur un vrai Pi, e-mail envoyé par un service reçu dans une vraie boîte, refusé depuis le réseau de la maison.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
