---
title: Site web
---

# Site web

| Fiche | |
|---|---|
| Catégorie | Site web |
| État | bêta, à tester |
| Licence | Apache-2.0 et PHP-3.01 |
| Mémoire conseillée | 128 Mo |
| Place sur le disque | 1024 Mo |
| Nom proposé à l'installation | `www` |
| Qui peut l'ouvrir, par défaut | « Tout le monde, sur internet » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Votre site internet, hébergé chez vous : pages HTML simples ou en PHP, servies par Apache.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **Site web**, touchez **Installer**.
3. Gardez le nom proposé (`www`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console et dans son adresse (`https://<adresse du Pi>/www/` depuis internet).
4. Choisissez **Qui peut l'ouvrir** : par défaut « Tout le monde, sur internet ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Déposez les fichiers du site par Nextcloud (dossier « Site <nom> »), par FileBrowser Quantum (source « Sites ») ou directement sur le Pi, dans `/var/lib/pi-appliance/services/<nom>/www` : voir [Déposer les fichiers d'un site](../guide-utilisateur.html#fichiers-site).

Remplacez le fichier `index.html` du dossier (la page « Site en construction ») par la page d'accueil de votre site, puis ajoutez vos pages, images et styles. Les pages `.php` marchent aussi. Sous l'adresse internet du Pi, préférez les liens relatifs (`page.html`, pas `/page.html`).

## Questions fréquentes

**Le site affiche « Site en construction », est-ce normal ?**

Oui, tant que son dossier est vide : la page explique comment publier la première page, avec un exemple à copier.

**Puis-je utiliser une base de données ?**

Oui, avec le service [PostgreSQL](postgresql.html) du Pi.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Apache HTTP Server](https://httpd.apache.org/)
- [PHP (en français)](https://www.php.net/manual/fr/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/site-web/compose.yaml)
