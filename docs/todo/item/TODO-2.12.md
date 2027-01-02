# TODO-2.12 — Quand le teste est OK alors bouton Rebbot. avec un message de confirmation qui indique a quelle URL on va pouvoir trouver la machine sur le reseau local

- **Section du TODO** : 2. Étape 1 — Local / Image système (4)
- **Lot** : LOT-3
- **Dépend de** : TODO-2.11

## Objectif

Quand le teste est OK alors bouton Rebbot. avec un message de confirmation qui indique a quelle URL on va pouvoir trouver la machine sur le reseau local. Info sur la suite de la procedure avec un timer a 10s. Réalisé (spécification 5.1) : « Redémarrer le Pi », message avec `https://<nom>.local/pi-appliance` et l'adresse IP, la suite (se connecter, choisir ses services dans la marketplace), compte à rebours de 10 secondes annulable ; `POST api/system/reboot` (administrateur) → `network.sh reboot` (`systemd-run --on-active=5 systemctl reboot`), fin de la mise en route enregistrée, page rechargée quand le Pi répond de nouveau. À vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : redémarrage après le compte à rebours, page rechargée seule, console jointe à `https://<nom>.local/pi-appliance`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
