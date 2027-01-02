# TODO-5.37 — Marketplace complète dans `pia` (demande du 2026-12-03) : ce que la carte Marketplace de la console sait faire en plus de catalogue, installer, désinstaller …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-7
- **Dépend de** : TODO-5.17

## Objectif

Marketplace complète dans `pia` (demande du 2026-12-03) : ce que la carte Marketplace de la console sait faire en plus de catalogue, installer, désinstaller, démarrer et arrêter. **Fait le 2026-12-03** (spécification 5.2, `internal/cli/marketplace.go`) : source du catalogue (en ligne et sa date, intégré, lecture ratée, services refusés) en tête de `pia catalogue` ; statut « validé » / « bêta » (TODO-2.93) et « réservé » (TODO-3.5) ; filtres `--etiquette` (l'une ou l'autre), `--categorie`, `--statut`, `--installables` ; `pia catalogue etiquettes` ; `pia catalogue relire` (`api/catalog/refresh`) ; détail complet (catégorie, étiquettes, licence, accès, ports, avertissement, paramètres obligatoires, ligne d'installation) ; `installer` vérifie paramètres, accès et service réservé avant d'envoyer, nom normalisé, avancement avec pourcentage et étape de l'échec, risques (mémoire, caméra, options dangereuses) expliqués puis une question (`--confirmer` ou `-force` d'avance) ; `pia compose <fichier|adresse|->` (Docker Compose libre : lecture par adresse, conteneur et port devinés, `.env` repris d'une ancienne installation) ; aide de `pia` et guide. Tests Go (`internal/cli/marketplace_test.go`, fausse console). Pas essayé contre une vraie console.

## Critères d'acceptation

sur un vrai Pi, `pia catalogue` (source, filtres, `relire`), `pia installer` d'un service bêta avec mémoire trop juste (question puis installation), `pia compose` depuis une adresse GitHub, avancement visible pendant le téléchargement.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
