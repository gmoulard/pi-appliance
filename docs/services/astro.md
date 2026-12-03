---
title: Site Astro
---

# Site Astro

| Fiche | |
|---|---|
| Catégorie | Site web |
| État | bêta, à tester |
| Licence | MIT (Astro, Node.js) et BSD-2-Clause (nginx) |
| Mémoire conseillée | 1024 Mo |
| Place sur le disque | 2048 Mo |
| Nom proposé à l'installation | `astro` |
| Qui peut l'ouvrir, par défaut | « Tout le monde, sur internet » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Astro fabrique un site rapide à partir d'un projet JavaScript (pages `.astro`, Markdown, composants). Vous déposez le projet sur le Pi, il le construit et le publie tout seul à chaque changement.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **Site Astro**, touchez **Installer**.
3. Gardez le nom proposé (`astro`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console et dans son adresse (`https://<adresse du Pi>/astro/` depuis internet).
4. Choisissez **Qui peut l'ouvrir** : par défaut « Tout le monde, sur internet ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Déposez les fichiers du site par Nextcloud (dossier « Site <nom> »), par FileBrowser Quantum (source « Sites ») ou directement sur le Pi, dans `/var/lib/pi-appliance/services/<nom>/www` : voir [Déposer les fichiers d'un site](../guide-utilisateur.html#fichiers-site).

Le projet doit contenir `package.json` et le dossier `src/`. À chaque changement, le Pi installe les dépendances et construit le site ; la première construction prend plusieurs minutes sur un Pi.

## Questions fréquentes

**Le site affiche « Site en construction », est-ce normal ?**

Oui, tant que son dossier est vide : la page explique comment publier la première page, avec un exemple à copier.

**Mon site ne change pas après une modification, pourquoi ?**

Sa fiche dans « Mes services » dit s'il est construit, en construction ou si la construction a échoué. En cas d'échec, le fichier caché `.pi-appliance-build.log`, dans le dossier du site, explique l'erreur ; la version précédente du site reste en ligne.

**Faut-il un Pi puissant ?**

La construction demande 1 Go de mémoire : un Pi 4 ou 5 est conseillé.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Site d'Astro](https://astro.build/)
- [Documentation d'Astro (en français)](https://docs.astro.build/fr/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/astro/compose.yaml)
