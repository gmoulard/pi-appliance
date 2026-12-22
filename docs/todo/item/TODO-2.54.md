# TODO-2.54 — Sous-tension (`hwmon: Undervoltage detected!` dans le journal du noyau, même essai) : la signaler dans le tableau de bord « Mon Pi » en langage courant (« alimentation trop faible) » …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-5
- **Dépend de** : aucune

## Objectif

Sous-tension (`hwmon: Undervoltage detected!` dans le journal du noyau, même essai) : la signaler dans le tableau de bord « Mon Pi » en langage courant (« alimentation trop faible : utilisez l'alimentation officielle du Pi »), à partir de `vcgencmd get_throttled` ou de `/sys/devices/platform/soc/soc:firmware/get_throttled`, avec l'historique depuis le démarrage. Réalisé (spécification 5.2) : tuile « Alimentation » de « Mon Pi », rouge en ce moment, orange depuis le démarrage, d'après `get_throttled` (champ `power` de `api/system`, `internal/system/power.go`), dans les 12 langues. À vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : tuile « Alimentation » rouge avec une alimentation trop faible, orange après coup, verte avec l'alimentation officielle.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
