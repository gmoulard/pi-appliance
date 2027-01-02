# TODO-2.89 — Déplacer le panneau « Hébergement » dans « Réglages avancés » (demande de l'utilisateur relevée le 2026-12-02)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-20
- **Dépend de** : TODO-2.72, TODO-2.74. À trancher avec l'utilisateur : seulement pour un Docker Compose libre, ou aussi pour les applications du catalogue qui ont ces réglages ; panneau « Hébergement » gardé comme titre de section dans « Réglages avancés »

## Objectif

Déplacer le panneau « Hébergement » dans « Réglages avancés » (demande de l'utilisateur relevée le 2026-12-02). Réalisé le 2026-12-02 (`internal/console/web/app.js`, `advancedPanel` ajoute `hostingChooser` en bas des réglages avancés, pour tous les services web sauf PostgreSQL ; spécification 6.4) ; non vérifié : ni `go` ni `node` sur cette machine, écran pas essayé dans Chromium. Reste à vérifier : le panneau se rouvre-t-il après un réglage (la liste des services est rechargée) ? Contexte de la demande : aujourd'hui, `hostingChooser` (`internal/console/web/app.js`) montre dans la fiche de chaque service web un panneau « Hébergement » à part (publication sous le chemin `/<nom>/`, relais d'e-mails, domaines de redirection, spécification 6.4) ; ces réglages passent dans le bouton « Réglages avancés » du service, avec les comptes (TODO-2.86), le `.env` (TODO-2.85) et le reste, toujours réservés aux administrateurs.

## Critères d'acceptation

tests Go inchangés ou adaptés (API sans changement) ; spécification 5.2 et 6.4 mises à jour ; textes des 12 langues cohérents ; écran essayé dans Chromium : la fiche n'a plus de panneau « Hébergement » séparé, « Réglages avancés » le contient et chaque réglage (chemin, e-mails, domaines) marche comme avant ; sur un vrai Pi, mêmes réglages après un redémarrage et une mise à jour de la console.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
