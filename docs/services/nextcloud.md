---
title: Nextcloud
---

# Nextcloud

| Fiche | |
|---|---|
| Catégorie | Fichiers |
| État | bêta, à tester |
| Licence | AGPL-3.0 |
| Mémoire conseillée | 1024 Mo |
| Place sur le disque | 2048 Mo |
| Nom proposé à l'installation | `cloud` |
| Qui peut l'ouvrir, par défaut | « Tout le monde, sur internet » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Vos fichiers, photos, agenda et contacts, chez vous, synchronisés sur tous vos appareils avec les applications Nextcloud. Il sert aussi à déposer les fichiers des sites web du Pi (dossiers « Site <nom> »).

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **Nextcloud**, touchez **Installer**.
3. Gardez le nom proposé (`cloud`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console.
4. Choisissez **Qui peut l'ouvrir** : par défaut « Tout le monde, sur internet ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.
6. Le premier démarrage de Nextcloud prend plusieurs minutes après l'installation.

La console choisit elle-même au hasard : « Mot de passe de l'administrateur de Nextcloud ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- La console relie elle-même chaque site web du Pi à Nextcloud (dossier « Site <nom> », réservé aux administrateurs de Nextcloud ; voir [les limites de ce dépôt](../guide-utilisateur.html#limites-depot-nextcloud)).
- Nextcloud reste à la maison : il ne marche pas sous une adresse partagée avec la console.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir**, connectez-vous avec l'identifiant `admin` et le mot de passe de **Réglages avancés**. Créez un compte par personne (menu **Comptes**), puis installez l'application Nextcloud sur les téléphones et les ordinateurs, avec l'adresse du service.

## Questions fréquentes

**Mon téléphone ne trouve pas Nextcloud hors de la maison.**

Nextcloud ne s'ouvre qu'à la maison ; de l'extérieur, passez par le [VPN WireGuard](wireguard.html).

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Site de Nextcloud](https://nextcloud.com/fr/)
- [Manuel de l'utilisateur de Nextcloud](https://docs.nextcloud.com/server/latest/user_manual/fr/)
- [Applications Nextcloud](https://nextcloud.com/fr/install/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/nextcloud/compose.yaml)
