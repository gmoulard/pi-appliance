# TODO-4.7 — Statistiques anonymes et leur service de réception (8.4, 10.2) : réglage dans la console avec l'envoi exact sous les yeux, envoi au plus quotidien (`internal/stats`) …

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-1
- **Dépend de** : TODO-2.22, TODO-4.4
- **Bloqué par** : voir les critères

## Objectif

Statistiques anonymes et leur service de réception (8.4, 10.2) : réglage dans la console avec l'envoi exact sous les yeux, envoi au plus quotidien (`internal/stats`), service de réception sans adresse IP (`cmd/pi-appliance-stats`). Restent l'étape de l'assistant (TODO-2.22) et la mise en ligne du service sur le Pi du projet (TODO-4.4).

## Critères d'acceptation

envoi exact reçu par le service des statistiques en ligne, sans adresse IP ; réglage dans l'assistant.

## Notes de l'ancien format

- **Désactivée le 2026-11-22** (demande de l'utilisateur) : code gardé, réactivable. Interrupteur `stats.Available` (`internal/stats/stats.go`, `false`) : la console ne propose plus l'écran « Statistiques anonymes » (`api/stats` répond 503, l'écran reste caché) et n'envoie plus rien, même si l'administrateur les avait acceptées. Pour réactiver : `stats.Available = true`, puis nouvelle version ; le réglage gardé dans `stats.json` reprend. Bloqué par : décision de l'utilisateur de la réactiver.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
