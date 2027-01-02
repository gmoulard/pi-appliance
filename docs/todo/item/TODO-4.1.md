# TODO-4.1 — Fournisseur d'identité intégré à la console : OpenID Connect, *forward auth* Traefik, double authentification, invitations par e-mail ; rôles et invités (8.1, 8.3)

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-13
- **Dépend de** : TODO-3.16

## Objectif

Fournisseur d'identité intégré à la console : OpenID Connect, *forward auth* Traefik, double authentification, invitations par e-mail ; rôles et invités (8.1, 8.3). Première étape faite (8.1, `internal/auth`) : comptes utilisateur et invité (date de fin), invitations par lien à transmettre soi-même (interface `auth.Mailer` prête), double authentification TOTP facultative ou exigée par l'administrateur, codes de secours, *forward auth* (`/pi-appliance/api/auth/forward`, middleware Traefik `pi-appliance-auth@file`). Deuxième étape faite le 2026-11-24 (8.1, `internal/oidc`, `internal/console/oidc.go`) : fournisseur OpenID Connect (découverte, JWKS, « authorization code » avec PKCE S256 obligatoire, jeton d'identité ES256, userinfo), clients enregistrés par service (`api/oidc/clients`, secret montré une fois), reprise de la demande par la page de la console (`?oidc=`), services autorisés par compte (`PUT api/accounts/{nom}/services`, appliqué à l'authentification déléguée et à OpenID Connect), relecture de sécurité par l'agent (8.1) ; tests Go, parcours essayé dans Chromium. Écrit d'abord avec la bibliothèque standard de Go. Tranché le 2026-11-26 : le fournisseur passe sur la bibliothèque `github.com/zitadel/oidc` (v3.53.0, Go 1.26) ; fait le 2026-11-26 (`internal/oidc/storage.go` : stockage de la bibliothèque ; adresses non ouvertes filtrées), mêmes adresses et mêmes tests, plus des tests du flux code + PKCE, du refus d'une adresse de retour non enregistrée et des jetons expirés. Envoi des invitations par e-mail : fait (SMTP du Pi, TODO-3.16). Services autorisés dans « Comptes » : écran fait le 2026-11-26 (« Services ouverts à ce compte », 12 langues, essayé dans Chromium). Écran « Services reliés » fait le 2026-11-26 (carte de « Comptes » : relier, secret montré une fois, détacher ; 12 langues ; essayé dans Chromium). Tranché le 2026-11-26 : premier service relié Nextcloud, dont le conteneur fait confiance au certificat local du Pi par une nouvelle clé de manifeste ; fait le 2026-11-26 (clé `local_certificate` : copie du certificat montée en lecture seule, `<nom>.local` joint par host-gateway, import dans Nextcloud par `occ security:certificates:import` ; clé retirée du Compose publié, catalogue relu sans refus par le code de la 0.2.7 ; demande une nouvelle version, pas sortie). Reste : régler `user_oidc` dans Nextcloud, nouvelle version, essai sur un vrai Pi ; relecture de sécurité par une personne (11), essai sur un vrai Pi avec un service. Tranché le 2026-11-26 : déconnexion propagée aux services « plus tard » (laissée de côté, `end_session_endpoint` non ouvert). Le middleware est posé sur les services « connectés » depuis TODO-3.10.

## Critères d'acceptation

un service s'appuie sur la connexion de la console par OpenID Connect ; services autorisés par compte ; invitations envoyées par e-mail ; relecture de sécurité faite.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
