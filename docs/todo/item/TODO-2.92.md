# TODO-2.92 — FileBrowser Quantum ouvert à la racine `/` du Pi (demande de l'utilisateur du 2026-12-03 ; lecture et écriture, compte `admin` de FileBrowser seulement, spécification 6.3). **Fait le 2026-12-03** …

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-25
- **Dépend de** : TODO-2.68

## Objectif

FileBrowser Quantum ouvert à la racine `/` du Pi (demande de l'utilisateur du 2026-12-03 ; lecture et écriture, compte `admin` de FileBrowser seulement, spécification 6.3). **Fait le 2026-12-03** : source « Pi » (`/:/pi`), en premier, `denyByDefault` et règle d'accès d'`admin` posée au démarrage, `private`, dossiers du noyau et de Docker non indexés ; mémoire conseillée 256 Mo ; catalogue publié régénéré. Pas de version (manifeste seul). Essayé dans Docker. Corrigé le 2026-12-03 : la règle d'accès existait déjà au 2e démarrage et le conteneur redémarrait en boucle sur pi-vdl (« the resource already exists ») ; essayé dans Docker sur trois démarrages de suite.

## Critères d'acceptation

sur un vrai Pi, après la mise à jour du service, le compte `admin` arrive à `/` et peut écrire dans le dossier personnel du compte du Pi ; un autre compte de FileBrowser ne peut pas ouvrir « Pi » ; l'index de `/` se termine sans manquer de mémoire.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
