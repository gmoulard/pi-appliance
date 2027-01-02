# TODO-2.91 — Mémoire libre trop juste pour un service : demander confirmation avant d'installer, sans bloquer (demande de l'utilisateur du 2026-12-02)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-25
- **Dépend de** : aucune

## Objectif

Mémoire libre trop juste pour un service : demander confirmation avant d'installer, sans bloquer (demande de l'utilisateur du 2026-12-02). Réalisé le 2026-12-02 (spécification 6.2) : à l'installation depuis la marketplace, la console compare la mémoire libre du Pi (`MemAvailable`, celle de la jauge) à `memory_mb` ; si elle manque, `POST api/services` répond 409 avec un risque `memory` (même circuit que les options dangereuses), la page demande « Installer quand même ? » et renvoie la demande confirmée ; en ligne de commande, `pia installer … --confirmer` ; la CLI lisait mal la liste des risques (objets), corrigé ; 1 phrase en 12 langues ; test Go (`TestInstallLowMemoryConfirmed`). Écran pas essayé dans Chromium.

## Critères d'acceptation

tests Go ; sur un vrai Pi chargé (jauge de mémoire rouge), la fenêtre de confirmation s'ouvre, « Annuler » n'installe rien, « OK » installe le service.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
