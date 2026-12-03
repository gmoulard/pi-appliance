---
title: Etherpad
---

# Etherpad

| Fiche | |
|---|---|
| Catégorie | Documents |
| État | bêta, à tester |
| Licence | Apache-2.0 |
| Mémoire conseillée | 384 Mo |
| Place sur le disque | 1024 Mo |
| Nom proposé à l'installation | `pad` |
| Qui peut l'ouvrir, par défaut | « Sur internet, avec un compte » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Écrivez un texte à plusieurs, en même temps, chacun depuis son appareil : chaque personne a sa couleur, et l'historique garde toutes les versions.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **Etherpad**, touchez **Installer**.
3. Gardez le nom proposé (`pad`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console.
4. Choisissez **Qui peut l'ouvrir** : par défaut « Sur internet, avec un compte ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

La console choisit elle-même au hasard : « Mot de passe de l'administrateur d'Etherpad ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- **Partager un document** (fiche du service) crée un lien pour une personne qui n'a pas de compte sur le Pi.
- Etherpad reste à la maison : il ne marche pas sous une adresse partagée avec la console.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir**, donnez un nom au document puis écrivez. Envoyez son adresse aux personnes qui ont un compte sur le Pi pour écrire ensemble ; le bouton d'historique montre les versions précédentes.

## Questions fréquentes

**Comment exporter un document ?**

Dans le document, le bouton d'import et d'export l'enregistre en texte, HTML ou Etherpad.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Site d'Etherpad](https://etherpad.org/)
- [Documentation d'Etherpad](https://docs.etherpad.org/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/etherpad/compose.yaml)
