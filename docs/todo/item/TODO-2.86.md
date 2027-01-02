# TODO-2.86 — Revoir et changer dans la console l'identifiant et le mot de passe tirés au hasard à l'installation d'une application (demandes de l'utilisateur du 2026-12-01) …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-25
- **Dépend de** : aucune

## Objectif

Revoir et changer dans la console l'identifiant et le mot de passe tirés au hasard à l'installation d'une application (demandes de l'utilisateur du 2026-12-01 : le compte du Pi ne marche pas dans FileBrowser, qui demande son compte `admin`, au mot de passe montré une seule fois ; puis « le champ user à côté » et « pouvoir le modifier » dans les réglages avancés). Réalisé : section « Compte de l'application » en tête des « Réglages avancés » (administrateurs), identifiant et mot de passe masqué avec « Afficher », chacun avec « Copier » ; mot de passe modifiable pour toutes les applications du catalogue (« tout mettre en modifiable », 2026-12-01 : FileBrowser, n8n et Etherpad le reprennent au démarrage ; DokuWiki, WordPress, Nextcloud, PostgreSQL et Caméra par une commande dans le conteneur ; Portainer par son API), service relancé, ancien `.env` remis en cas d'échec ; essayé sous Docker pour chacune (motionEye dans son image seule) ; confirmation par le mot de passe du compte depuis internet ; 12 langues ; tests Go. Le bouton « Mots de passe » à part de la 0.2.11 est retiré. L'identifiant ne se change pas (FileBrowser garderait l'ancien compte `admin`).

## Critères d'acceptation

sur un vrai Pi, FileBrowser installé, « Réglages avancés » montre `admin` et le mot de passe, connexion à FileBrowser avec eux ; mot de passe changé dans la console, connexion à FileBrowser avec le nouveau et refus de l'ancien, de même pour WordPress et la caméra sur un Pi ; section absente pour un compte qui n'est pas administrateur ; depuis internet, mot de passe du compte demandé avant de les montrer.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
