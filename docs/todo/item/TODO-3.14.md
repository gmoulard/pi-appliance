# TODO-3.14 — Double authentification proposée à chaque création de compte et exigence vérifiée (8.1 ; décision de l'utilisateur du 2026-11-22 : facultative, mais proposée)

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-13
- **Dépend de** : TODO-3.15

## Objectif

Double authentification proposée à chaque création de compte et exigence vérifiée (8.1 ; décision de l'utilisateur du 2026-11-22 : facultative, mais proposée). Réalisé : carte « Protégez votre compte » (code par e-mail, application ou « Plus tard ») à l'invitation acceptée par lien, pour un compte créé par `pia user add` (qui l'annonce) et pour tout compte qui ne l'a pas encore vue (`two_factor_offer` de `api/session`, réponse gardée dans `accounts.json`) ; exigence posée par l'administrateur enregistrée avec le compte (plus en deux temps) et appliquée dès la première session : seul « Mon compte » est ouvert, ni services, ni partage, ni Cockpit, ni diagnostic, ni remise à zéro (trou corrigé). Plus proposée au premier administrateur pendant l'installation d'un nouveau Pi (décision de l'utilisateur du 2026-12-04, TODO-2.101) : il l'active dans « Mon compte ». Tests Go par chemin (`internal/console/twofactor_test.go`), parcours essayé dans Chromium.

## Critères d'acceptation

sur un vrai Pi, une invitation reçue par e-mail et un compte créé par `pia user add --require-2fa` proposent la double authentification, pas l'assistant de premier démarrage ; le compte exigé n'ouvre rien d'autre que « Mon compte » avant de l'activer, puis tout après.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
