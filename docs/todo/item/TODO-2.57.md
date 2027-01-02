# TODO-2.57 — Pays du Wi-Fi déduit de la langue du navigateur au premier démarrage (par exemple `de` → Allemagne), au lieu de la France par défaut

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-3
- **Dépend de** : aucune

## Objectif

Pays du Wi-Fi déduit de la langue du navigateur au premier démarrage (par exemple `de` → Allemagne), au lieu de la France par défaut. Aujourd'hui `network.sh status` renvoie le pays du noyau (FR dans l'image) sans dire s'il a été choisi : il faut d'abord distinguer « choisi » de « par défaut », puis proposer le pays déduit sans l'appliquer en silence. Réalisé (spécification 4) : `countryChosen` dans `network.sh status`, pays déduit de la région ou de la langue du navigateur et proposé par un bouton sous la liste des pays, dans les 12 langues. À vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : navigateur réglé en allemand, Allemagne proposée sans être appliquée, choix gardé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
