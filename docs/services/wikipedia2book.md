---
title: Wikipedia2Book
---

# Wikipedia2Book

| Fiche | |
|---|---|
| Catégorie | Documents |
| État | bêta, à tester |
| Licence | AGPL-3.0 |
| Mémoire conseillée | 512 Mo |
| Place sur le disque | 1536 Mo |
| Nom proposé à l'installation | `livre` |
| Qui peut l'ouvrir, par défaut | « Sur internet, avec un compte » |
| Compte | votre compte de la console, sans autre mot de passe |

## Ce que c'est

Faites un livre PDF prêt à imprimer à partir d'articles Wikipédia, avec couverture, table des matières et chapitres. Rien n'est gardé sur le Pi : les articles sont demandés à Wikipédia au moment de faire le livre.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **Wikipedia2Book**, touchez **Installer**.
3. Gardez le nom proposé (`livre`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console et dans son adresse (`https://<adresse du Pi>/livre/` depuis internet).
4. Choisissez **Qui peut l'ouvrir** : par défaut « Sur internet, avec un compte ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir** (votre compte de la console suffit). Cherchez et choisissez les articles, rangez-les en chapitres, donnez un titre au livre, puis lancez la fabrication et téléchargez le PDF.

## Questions fréquentes

**Le Pi doit-il avoir internet ?**

Oui, pour demander les articles à Wikipédia.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Wikipedia2Book](https://github.com/gmoulard/wikipedia2book)
- [Wikipédia](https://fr.wikipedia.org/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/wikipedia2book/compose.yaml)
