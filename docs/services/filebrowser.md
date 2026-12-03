---
title: FileBrowser Quantum
---

# FileBrowser Quantum

| Fiche | |
|---|---|
| Catégorie | Fichiers |
| État | validé sur un Pi |
| Licence | Apache-2.0 |
| Mémoire conseillée | 256 Mo |
| Place sur le disque | 1024 Mo |
| Nom proposé à l'installation | `fichiers` |
| Qui peut l'ouvrir, par défaut | « Sur internet, avec un compte » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Rangez, envoyez, téléchargez, prévisualisez et partagez vos fichiers depuis le navigateur. Plus simple et plus léger que Nextcloud. Le compte `admin` voit aussi tout le Pi (source « Pi ») et les dossiers des sites web (source « Sites »).

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **FileBrowser Quantum**, touchez **Installer**.
3. Gardez le nom proposé (`fichiers`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console et dans son adresse (`https://<adresse du Pi>/fichiers/` depuis internet).
4. Choisissez **Qui peut l'ouvrir** : par défaut « Sur internet, avec un compte ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

La console choisit elle-même au hasard : « Mot de passe de l'administrateur de FileBrowser Quantum (identifiant admin) ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir**, connectez-vous avec l'identifiant `admin` et le mot de passe de **Réglages avancés**. La source « Fichiers » garde vos fichiers ; glissez-les dans la fenêtre pour les envoyer. Le compte `admin` crée dans FileBrowser les comptes des autres personnes.

Pour un site web du Pi : source « Sites », dossier du site (voir [Déposer les fichiers d'un site](../guide-utilisateur.html#fichiers-site)).

## Questions fréquentes

**Mon identifiant du Pi ne marche pas.**

FileBrowser a son propre compte : identifiant `admin`, mot de passe dans **Réglages avancés**.

**Puis-je abîmer le Pi avec la source « Pi » ?**

Oui, avec le compte `admin` : n'y modifiez pas les fichiers du système ni ceux des services installés par la console.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [FileBrowser Quantum](https://github.com/gtsteffaniak/filebrowser)
- [Documentation de FileBrowser Quantum](https://filebrowserquantum.com/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/filebrowser/compose.yaml)
