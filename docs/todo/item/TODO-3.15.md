# TODO-3.15 — Code par e-mail comme double authentification (8.1)

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-13
- **Dépend de** : TODO-3.16

## Objectif

Code par e-mail comme double authentification (8.1). Réalisé : méthode par défaut d'un compte dont l'adresse est vérifiée (la vérification l'active), en plus ou à la place de l'application d'authentification ; à la connexion, la personne choisit (code par e-mail envoyé d'office si c'est la seule méthode). Code à 6 chiffres, 10 minutes, une seule fois, 5 essais, nouvel envoi après une minute, 5 envois par heure et par compte (20 par client), gardé haché (HMAC-SHA256) en mémoire ; codes de secours communs ; compte comme double authentification partout (exigence, carte « Console sur internet », actions sensibles, remise à zéro) ; « Mon compte » pour l'activer ou la désactiver (mot de passe) ; « Retirer la double authentification » et `pia user 2fa-off` retirent les deux méthodes ; e-mails en français et en anglais selon la langue du compte. Tests Go (`internal/auth/emailcode_test.go`, `internal/console/twofactor_test.go`).

## Critères d'acceptation

sur un vrai Pi, connexion avec le code reçu par e-mail (à la maison et depuis un téléphone en 4G, console ouverte sur internet), code expiré ou faux refusé, code de secours accepté, remise à zéro avec un code par e-mail.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
