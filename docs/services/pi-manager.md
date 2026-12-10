---
title: Tour de contrôle pi-appliance
---

# Tour de contrôle pi-appliance

| Fiche | |
|---|---|
| Catégorie | Réseau |
| État | bêta, à tester |
| Licence | CC-BY-NC-ND-4.0 |
| Mémoire conseillée | 64 Mo |
| Place sur le disque | 64 Mo |
| Nom proposé à l'installation | `pi-manager` (premier Pi), `pi-manager2` (second Pi) |
| Qui peut l'ouvrir, par défaut | « Tout le monde, sur internet » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Le service du projet qui donne à chaque Pi son adresse `<nom>.pi-appliance.com` et la tient à jour chez OVH (il s'appelait « Service d'adresses pi-appliance » jusqu'au 4 décembre 2026). Il tourne sur deux Pi du responsable du projet, qui se relaient : le premier répond à `pi-manager.pi-appliance.com`, le second à `pi-manager2.pi-appliance.com`. Si l'un ne répond plus, les Pi passent tout seuls à l'autre ; les deux gardent la même liste d'adresses, recopiée de l'un à l'autre.

Vous n'avez pas à l'installer : votre Pi l'utilise tout seul quand vous choisissez une adresse pi-appliance.com dans la console.

## Installer

Ce service est **réservé au compte du responsable du projet** : il apparaît dans la Marketplace des autres Pi, sans bouton « Installer ».

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **Tour de contrôle pi-appliance**, touchez **Installer**.
3. Sur le premier Pi, gardez le nom proposé (`pi-manager`) : le service répond à `pi-manager.pi-appliance.com`. Sur le second Pi, tapez le nom `pi-manager2` : il répond à `pi-manager2.pi-appliance.com`.
4. Remplissez « Clé d'application OVH (OVH_Application_key) ».
5. Remplissez « Secret d'application OVH (OVH_Application_secret) ».
6. Remplissez « Clé client OVH (OVH_Consumer_Key) ». Tapez les mêmes trois clés sur les deux Pi : sans elles, les deux tours ne se reconnaissent pas et ne recopient pas leur liste d'adresses.
7. Choisissez **Qui peut l'ouvrir** : par défaut « Tout le monde, sur internet ». Vous pourrez le changer plus tard sur la fiche du service.
8. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

Chez OVH, le nom `pi-manager` mène à la box du premier Pi et `pi-manager2` à celle du second, chacun par une seule entrée ; chaque box fait suivre les ports 80 et 443 vers son Pi.

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Rien à faire de votre côté : dans la console, « Mon Pi », carte **Adresse sur internet**, choisissez un nom ; la tour de contrôle l'enregistre et le tient à jour, par l'un ou l'autre des deux Pi du projet.

Sur le Pi du projet, **Ouvrir** la tour de contrôle (fiche du service dans « Mes services ») montre une carte par Pi déjà enregistré, aux couleurs de pi-appliance, avec une pastille « en ligne » ou « silencieux » et ce que ce Pi a envoyé : son nom, avec un lien vers son adresse, sa version de pi-appliance, son modèle, son système, le nombre de services installés, la date de son enregistrement, l'heure de son dernier signe de vie (« silencieux » au-delà de 48 heures) et celle de la dernière mise à jour de son adresse chez OVH ; une information qu'il n'a pas envoyée n'apparaît pas. Leur adresse IP n'y figure pas ; le détail, en cliquant sur le nom, demande de se connecter.

## Questions fréquentes

**Pourquoi ne puis-je pas l'installer ?**

Il demande les clés de l'API OVH du projet : il est réservé au compte du responsable du projet.

**Que se passe-t-il quand un des deux Pi est arrêté ?**

Les autres Pi passent à l'autre tour, qui garde les adresses à jour et en réserve de nouvelles. Au retour du Pi arrêté, sa tour reprend tout seule la liste d'adresses de l'autre.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Dépôt du projet pi-appliance](https://github.com/gmoulard/pi-appliance)
- [API d'OVH](https://api.ovh.com/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/pi-manager/compose.yaml)
