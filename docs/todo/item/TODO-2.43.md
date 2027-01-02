# TODO-2.43 — 6.5.4 Valider le dépôt par Nextcloud sur Raspberry Pi réel et documenter les limites

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-9
- **Dépend de** : TODO-2.39, TODO-2.37

## Objectif

6.5.4 Valider le dépôt par Nextcloud sur Raspberry Pi réel et documenter les limites.

## Critères d'acceptation

essai réussi sur un vrai Pi : fichiers déposés dans le dossier « Site <nom> » de Nextcloud, site mis à jour, dossier retiré à la désinstallation ; limites écrites dans le guide.

## Validation humaine attendue

Par l'utilisateur, sur un vrai Pi en 0.5.24 ou plus, avec Nextcloud et un « Site web » installés :

1. ouvrir Nextcloud avec le compte `admin` : le dossier « Site <nom> » est là (au plus 5 minutes après la fin du premier démarrage) ; y déposer un `index.html` ; la page du site change ;
2. déposer un fichier dans le même dossier par FileBrowser Quantum : il se voit dans Nextcloud ;
3. désinstaller le site avec « Garder les données » : le dossier disparaît de Nextcloud ;
4. dire si une limite du [guide](../../guide-utilisateur.md#limites-depot-nextcloud) est fausse ou manque.

## Compte rendu

**2027-01-02** — Essai complet sous Docker (amd64, pas un vrai Pi) avec la console, Traefik et les images de la marketplace (Nextcloud 30.0.17, Site web, Hugo) : dossiers créés seuls, `index.html` déposé par WebDAV puis servi, site Hugo construit 5 secondes après le dépôt, dossier invisible pour un compte ordinaire, dossier retiré à la désinstallation, fichiers gardés et repris à la réinstallation.

- Défaut trouvé et corrigé (0.5.24) : un fichier déposé sans passer par Nextcloud restait invisible dans son dossier (option `filesystem_check_changes` absente d'un stockage créé par `occ`) ; tests Go `TestLinkNextcloud` et `TestLinkNextcloudWatchesOldLinks`, corrigé aussi vérifié sous Docker sur des dossiers créés par l'ancienne console.
- Limites écrites dans le guide, constatées dans cet essai : administrateurs seulement, fichier de plus de 1 Go envoyé d'un bloc refusé (413 ; 600 Mo passent), `.htaccess` refusé, ZIP non ouvert, journal de construction caché.
- Reste : le constat sur un vrai Pi, ci-dessus.


Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
