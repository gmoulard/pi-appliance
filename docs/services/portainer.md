---
title: Portainer
---

# Portainer

| Fiche | |
|---|---|
| Catégorie | Administration |
| État | bêta, à tester |
| Licence | Zlib |
| Mémoire conseillée | 128 Mo |
| Place sur le disque | 512 Mo |
| Nom proposé à l'installation | `portainer` |
| Qui peut l'ouvrir, par défaut | les administrateurs du Pi, à la maison seulement (non modifiable) |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Voyez et gérez les conteneurs Docker du Pi depuis le navigateur, pour les personnes à l'aise avec l'informatique. Portainer a la main sur tout le Pi : il n'est ouvert qu'aux administrateurs, à la maison.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **Portainer**, touchez **Installer**.
3. Gardez le nom proposé (`portainer`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console.
4. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

La console choisit elle-même au hasard : « Mot de passe de l'administrateur de Portainer (identifiant admin) ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- Ne modifiez pas dans Portainer les services installés par la console : leurs mises à jour et leurs sauvegardes pourraient ne plus marcher.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir**, connectez-vous avec l'identifiant `admin` et le mot de passe de **Réglages avancés**. Choisissez l'environnement local pour voir les conteneurs, leurs journaux, leur consommation et leurs volumes.

## Questions fréquentes

**Puis-je installer des applications avec Portainer ?**

Oui, mais elles échappent à la console (ni mises à jour ni sauvegardes) ; préférez le [Docker Compose libre](../guide-utilisateur.html#docker-compose-libre).

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Site de Portainer](https://www.portainer.io/)
- [Documentation de Portainer](https://docs.portainer.io/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/portainer/compose.yaml)
