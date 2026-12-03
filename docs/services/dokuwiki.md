---
title: DokuWiki
---

# DokuWiki

| Fiche | |
|---|---|
| Catégorie | Documents |
| État | bêta, à tester |
| Licence | GPL-2.0 |
| Mémoire conseillée | 128 Mo |
| Place sur le disque | 1024 Mo |
| Nom proposé à l'installation | `wiki` |
| Qui peut l'ouvrir, par défaut | « Sur internet, avec un compte » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Un wiki simple pour écrire et partager des pages (notes de famille, procédures, documentation), sans base de données : les pages sont des fichiers texte.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **DokuWiki**, touchez **Installer**.
3. Gardez le nom proposé (`wiki`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console et dans son adresse (`https://<adresse du Pi>/wiki/` depuis internet).
4. Choisissez **Qui peut l'ouvrir** : par défaut « Sur internet, avec un compte ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

La console choisit elle-même au hasard : « Mot de passe de l'administrateur de DokuWiki ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir**. Les comptes du Pi peuvent s'y connecter ; le compte `admin` de DokuWiki (mot de passe dans **Réglages avancés**) gère les droits et les extensions. Pour créer une page, tapez son nom dans la recherche puis touchez **Créer cette page**.

## Questions fréquentes

**Où sont mes pages ?**

Dans le volume du service sur le Pi ; elles sont dans les sauvegardes de la console.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Site de DokuWiki](https://www.dokuwiki.org/)
- [Manuel de DokuWiki (en français)](https://www.dokuwiki.org/fr:manual)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/dokuwiki/compose.yaml)
