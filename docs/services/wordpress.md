---
title: WordPress
---

# WordPress

| Fiche | |
|---|---|
| Catégorie | Site web |
| État | bêta, à tester |
| Licence | GPL-2.0-or-later |
| Mémoire conseillée | 1024 Mo |
| Place sur le disque | 2048 Mo |
| Nom proposé à l'installation | `wordpress` |
| Qui peut l'ouvrir, par défaut | « Tout le monde, sur internet » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Créez un site ou un blog et écrivez vos pages et articles depuis le navigateur, avec des milliers de thèmes et d'extensions.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **WordPress**, touchez **Installer**.
3. Gardez le nom proposé (`wordpress`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console et dans son adresse (`https://<adresse du Pi>/wordpress/` depuis internet).
4. Choisissez **Qui peut l'ouvrir** : par défaut « Tout le monde, sur internet ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.
6. Le premier démarrage de WordPress prend une à deux minutes après l'installation.

La console choisit elle-même au hasard : « Mot de passe de l'administrateur de WordPress (identifiant admin) ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir**, puis allez sur `/wp-admin` et connectez-vous avec l'identifiant `admin` et le mot de passe de **Réglages avancés**. Écrivez un article (**Articles → Ajouter**), choisissez un thème (**Apparence → Thèmes**), ajoutez des extensions (**Extensions**).

## Questions fréquentes

**Comment récupérer mes articles en Markdown ?**

Avec le service [WordPress vers Markdown](wordpress-markdown.html), à partir de l'export de WordPress.

**Mes articles sont-ils sauvegardés ?**

Oui, la base et les fichiers de WordPress sont dans les sauvegardes de la console.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [WordPress en français](https://fr.wordpress.org/)
- [Documentation de WordPress](https://fr.wordpress.org/support/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/wordpress/compose.yaml)
