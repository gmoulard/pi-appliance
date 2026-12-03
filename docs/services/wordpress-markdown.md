---
title: WordPress vers Markdown
---

# WordPress vers Markdown

| Fiche | |
|---|---|
| Catégorie | Documents |
| État | validé sur un Pi |
| Licence | MIT |
| Mémoire conseillée | 512 Mo |
| Place sur le disque | 1024 Mo |
| Nom proposé à l'installation | `markdown` |
| Qui peut l'ouvrir, par défaut | « Sur internet, avec un compte » |
| Compte | votre compte de la console, sans autre mot de passe |

## Ce que c'est

Transformez les articles et les pages d'un site WordPress en fichiers Markdown, avec leurs images, à partir de son fichier d'export : pour garder une copie de son blog, ou le passer dans Hugo, MkDocs ou Jekyll.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **WordPress vers Markdown**, touchez **Installer**.
3. Gardez le nom proposé (`markdown`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console et dans son adresse (`https://<adresse du Pi>/markdown/` depuis internet).
4. Choisissez **Qui peut l'ouvrir** : par défaut « Sur internet, avec un compte ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

1. Dans WordPress : **Outils → Exporter**, **Tout le contenu**, **Télécharger le fichier d'export** (`.xml`).
2. Touchez **Ouvrir** (votre compte de la console suffit), choisissez le fichier (40 Mo au plus), cochez les réglages voulus puis **Convertir**.
3. À la fin, touchez **Télécharger le fichier .zip** : chaque article y a son dossier, avec son texte (`index.md`) et ses images.

Voir aussi [Transformer un site WordPress en fichiers Markdown](../guide-utilisateur.html#wordpress-vers-markdown).

## Questions fréquentes

**Des images manquent.**

Elles sont prises sur le site d'origine, qui doit être en ligne ; celles qui manquent sont listées dans `images-manquantes.txt` du `.zip`.

**Mon fichier reste-t-il sur le Pi ?**

Il est effacé peu après le téléchargement, et au plus tard une heure après la conversion.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [wordpress-export-to-markdown (l'outil de conversion)](https://github.com/lonekorean/wordpress-export-to-markdown)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/wordpress-markdown/compose.yaml)
