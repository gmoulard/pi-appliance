# TODO-5.21 — Rappel de la licence, lien vers le dépôt git, version et numéro de commit dans tous les pieds de page HTML et de l'application (spécification 5.4 ; réponses de l'utilisateur du 2026-11-22)

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-6
- **Dépend de** : aucune

## Objectif

Rappel de la licence, lien vers le dépôt git, version et numéro de commit dans tous les pieds de page HTML et de l'application (spécification 5.4 ; réponses de l'utilisateur du 2026-11-22). Fait : console (« pi-appliance x.y.z · commit 1a2b3c4 du … · Code public, licence CC BY-NC-ND 4.0 · Code source », 12 langues ; version cachée pour une version de développement ; canal retiré du pied de page, il reste dans « Mises à jour ») ; commit et date gravés dans le binaire (`-X main.commit`, `-X main.date`, workflows « Image », « Go », « Système » ; `vcs.revision` à défaut) et rendus par `api/health` ; pages de message de la console et nouvelles pages d'erreur 404 et 502 à 504 derrière Traefik (`pages.go`, routeur de dernier recours `pi-appliance-not-found`, middleware `pi-appliance-errors` sur les services et Cockpit) dans la langue du navigateur ; site (lien vers `LICENSE`) ; application mobile (dépôt `pi-appliance-pwa`, son commit et sa date en plus de ceux de la documentation). Tests Go (pages, langues, `api/health`) ; console essayée dans Chromium.

## Critères d'acceptation

essai réussi sur un vrai Pi : pages d'erreur derrière le vrai Traefik (adresse inconnue, service arrêté, service qui démarre, Cockpit non installé, console demandée depuis internet), ordre des priorités (console 2, `api/hello` 3, dernier recours 1). Le test `system/tests/traefik-console-test.sh` est adapté mais n'a pas pu tourner ici (pas de Docker) : il tourne dans le workflow « Système ». Un service installé avant cette version n'a la page « service indisponible » qu'après sa réinstallation ou un changement de « Qui peut l'ouvrir ».

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
