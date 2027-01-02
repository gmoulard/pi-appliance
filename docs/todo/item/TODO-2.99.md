# TODO-2.99 — « Qui peut l'ouvrir » à l'installation (et sur la fiche du service) : six choix (demande de l'utilisateur du 2026-12-03) : 1. la maison seulement …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-26
- **Dépend de** : TODO-2.97, TODO-2.98. **Fait le 2026-12-03** (spécification 8.2, guide « Ouvrir ses services depuis internet ») : niveaux `home-2fa`, `home-users`, `users-2fa` (`internal/services/access.go`, `HomeOnly`, `NeedsAccount`) ; middleware Traefik `pi-appliance-auth-2fa` et vérification `api/auth/forward-2fa` (page « Ce service demande la double authentification… ») ; libellés « où, puis qui » dans les 12 langues, « Tout le monde, sur internet » gardé ; `pia installer --acces` et sa page de manuel ; DokuWiki (comptes du Pi pour les quatre niveaux avec compte) ; tests Go `TestSetAccess`, `TestForwardTwoFactor` ; essayé avec Traefik v3.7.19 sous Docker (maison : vérification puis page ; hors de la maison : 403 sans appel à la console). Reste : essai sur un vrai Pi

## Objectif

« Qui peut l'ouvrir » à l'installation (et sur la fiche du service) : six choix (demande de l'utilisateur du 2026-12-03) : 1. la maison seulement, personnes qui ont un compte avec la double authentification ; 2. la maison seulement, personnes qui ont un compte ; 3. la maison seulement, sans compte ; 4. sur internet, personnes qui ont un compte avec la double authentification ; 5. sur internet, personnes qui ont un compte ; 6. sur internet, tout le monde, sans compte. Aujourd'hui trois choix : `public` (6), `users` (5), `home` (3), plus `admins` posé par le manifeste seulement (Portainer, Claude Code). Prévu : valeurs gardées pour les services installés, trois nouvelles (`home-2fa`, `home-users`, `users-2fa`) ; Traefik : `pi-appliance-home` suivi de la vérification d'accès de la console, et une vérification qui exige la double authentification (page qui explique comment l'activer dans « Mon compte ») ; publication sous l'adresse internet du Pi seulement pour 4 à 6 ; Etherpad, DokuWiki et `pia` suivent. Demande une version de la console.

## Critères d'acceptation

tests Go ; libellés dans les 12 langues ; essai sous Docker derrière Traefik (maison et internet, compte avec et sans double authentification) ; sur un vrai Pi, les six choix à l'installation et sur la fiche, chacun ouvre ou ferme le service comme dit.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
