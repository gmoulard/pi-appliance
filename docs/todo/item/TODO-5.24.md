# TODO-5.24 — Charge du Pi dans la barre du haut (demande de l'utilisateur du 2026-11-23) : « Appliance en service. » et, sur la même ligne (dessous sur téléphone) …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-6
- **Dépend de** : aucune

## Objectif

Charge du Pi dans la barre du haut (demande de l'utilisateur du 2026-11-23) : « Appliance en service. » et, sur la même ligne (dessous sur téléphone), « CPU x % · RAM y % · Disque z Go / t Go » pour un administrateur (`api/system`, disque USB s'il y en a un, sinon carte SD), relue chaque minute, dans les 12 langues ; essayé dans Chromium.

## Critères d'acceptation

essai réussi sur un vrai Pi, sur téléphone : valeurs justes (comparées à « Mon Pi »), mises à jour chaque minute, rien d'affiché pour un compte non administrateur ni après la déconnexion.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
