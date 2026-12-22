# TODO-2.45 — Permettre à l'administrateur de déployer et gérer ses propres services Docker Compose depuis la console, à partir de fichiers `compose.yaml`, sans les ajouter au catalogue …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-8
- **Dépend de** : aucune

## Objectif

Permettre à l'administrateur de déployer et gérer ses propres services Docker Compose depuis la console, à partir de fichiers `compose.yaml`, sans les ajouter au catalogue ; inclure les réglages avancés et signaler les options dangereuses (6.4) : écran « Réglages avancés » sur chaque service (variables, ports, volumes), carte « Docker Compose libre » dans la marketplace, options dangereuses signalées et confirmées, pas bloquées (`internal/services/advanced.go`, `custom.go`) ; à vérifier sur un vrai Pi. Règles d'accès et sauvegardes viendront pour tous les services.

## Critères d'acceptation

essai réussi sur un vrai Pi : service Docker Compose libre installé, réglages avancés changés, option dangereuse signalée et confirmée.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
