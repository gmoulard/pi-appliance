# TODO-2.94 — Sites web : dire où déposer les fichiers en chemin absolu sur le Pi (`/var/lib/pi-appliance/services/<nom>/www`) et comment les déposer avec FileBrowser Quantum …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-25
- **Dépend de** : TODO-2.92. **Fait le 2026-12-03** : FileBrowser ne joignait pas ce dossier (`/var/lib/pi-appliance` en 0700, FileBrowser en uid 1000) ; source « Sites » de FileBrowser, un dossier par site monté par la console (boucle de Nextcloud, override réécrit et FileBrowser recréé s'il est en marche), groupe `www-data` et droits partagés avec Nextcloud (groupe, écriture du groupe, setgid des dossiers, sans suivre de lien symbolique) ; pages d'attente des six sites (section « Autres façons de déposer les fichiers ») et fiche du site (`site_dir`, `filebrowser_folder`) ; spécification 6.3, guide « Déposer les fichiers d'un site » ; tests, essai dans Docker avec la vraie image (dépôt dans un fichier et un dossier créés par Nextcloud, redémarrage sans boucle). Reste : essai sur un vrai Pi ; version de la console à sortir (code de `internal/`)

## Objectif

Sites web : dire où déposer les fichiers en chemin absolu sur le Pi (`/var/lib/pi-appliance/services/<nom>/www`) et comment les déposer avec FileBrowser Quantum, dans la page d'attente des sites et sur leur fiche (demande de l'utilisateur du 2026-12-03).

## Critères d'acceptation

tests Go ; page d'attente des 6 sites et fiche du service qui donnent le chemin et la marche à suivre ; sur un vrai Pi, un fichier envoyé par FileBrowser dans « Sites/<nom> » est publié, et un fichier créé par Nextcloud se modifie depuis FileBrowser (et l'inverse).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
