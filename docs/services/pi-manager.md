---
title: Service d'adresses pi-appliance
---

# Service d'adresses pi-appliance

| Fiche | |
|---|---|
| Catégorie | Réseau |
| État | bêta, à tester |
| Licence | CC-BY-NC-ND-4.0 |
| Mémoire conseillée | 64 Mo |
| Place sur le disque | 64 Mo |
| Nom proposé à l'installation | `pi-manager` |
| Qui peut l'ouvrir, par défaut | « Tout le monde, sur internet » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Le service du projet qui donne à chaque Pi son adresse `<nom>.pi-appliance.com` et la tient à jour chez OVH. Il ne s'installe que sur un seul Pi, celui du responsable du projet, qui répond à `pi-manager.pi-appliance.com`.

Vous n'avez pas à l'installer : votre Pi l'utilise tout seul quand vous choisissez une adresse pi-appliance.com dans la console.

## Installer

Ce service est **réservé au compte du responsable du projet** : il apparaît dans la Marketplace des autres Pi, sans bouton « Installer ».

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **Service d'adresses pi-appliance**, touchez **Installer**.
3. Gardez le nom proposé (`pi-manager`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console et dans son adresse (`https://<adresse du Pi>/pi-manager/` depuis internet).
4. Remplissez « Clé d'application OVH (OVH_Application_key) ».
5. Remplissez « Secret d'application OVH (OVH_Application_secret) ».
6. Remplissez « Clé client OVH (OVH_Consumer_Key) ».
7. Choisissez **Qui peut l'ouvrir** : par défaut « Tout le monde, sur internet ». Vous pourrez le changer plus tard sur la fiche du service.
8. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Rien à faire de votre côté : dans la console, « Mon Pi », carte **Adresse sur internet**, choisissez un nom ; le Pi du projet l'enregistre et le tient à jour.

## Questions fréquentes

**Pourquoi ne puis-je pas l'installer ?**

Il demande les clés de l'API OVH du projet : il est réservé au compte du responsable du projet.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Dépôt du projet pi-appliance](https://github.com/gmoulard/pi-appliance)
- [API d'OVH](https://api.ovh.com/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/pi-manager/compose.yaml)
