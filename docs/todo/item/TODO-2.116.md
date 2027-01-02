# TODO-2.116 — Fiche du Partage réseau : comment s'y connecter (demande de l'utilisateur du 2026-12-15 : « dans ce service une fois installé expliquer comment se connecter en ligne de commande linux ou window »)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-27
- **Dépend de** : TODO-4.8. **Fait le 2026-12-15** (spécification 6.3, `shareHelp` de `app.js`, 12 langues). Reste : essai sur pi-issy2 (les commandes Windows et Linux, avec le mot de passe de la console), pas essayé dans un navigateur

## Objectif

Fiche du Partage réseau : comment s'y connecter (demande de l'utilisateur du 2026-12-15 : « dans ce service une fois installé expliquer comment se connecter en ligne de commande linux ou window »). Dans « Mes services », la fiche du Partage réseau installé a un bloc repliable « Se connecter au partage réseau » : identifiant `partage` et mot de passe dans « Réglages avancés » ; Windows (adresse `\\<nom du Pi>.local\partage` dans l'explorateur, `net use Z: … /user:partage`) ; Linux (`mount -t cifs` avec `cifs-utils`, ou `smbclient`) ; Mac (`smb://…` dans « Se connecter au serveur ») ; partage `disque-usb` pour le disque d'échange ; adresse IP si le `.local` n'est pas trouvé. Le nom vient de l'adresse de la console si elle finit par `.local`, sinon du nom du Pi. Demande une version de la console (Partage réseau n'est pas au catalogue en ligne).

## Critères d'acceptation

libellés dans les 12 langues ; sur un vrai Pi, le bloc s'affiche sur la fiche du Partage réseau installé, avec le nom du Pi ; `net use` sous Windows et `mount -t cifs` sous Linux, copiés depuis la fiche, ouvrent le partage.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
