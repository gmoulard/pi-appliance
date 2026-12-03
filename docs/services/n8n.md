---
title: n8n
---

# n8n

| Fiche | |
|---|---|
| Catégorie | Automatisation |
| État | bêta, à tester |
| Licence | Sustainable Use License |
| Mémoire conseillée | 1024 Mo |
| Place sur le disque | 3072 Mo |
| Nom proposé à l'installation | `n8n` |
| Qui peut l'ouvrir, par défaut | « Sur internet, avec un compte » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Automatisez des tâches entre vos services et des sites (recevoir un message, ranger un fichier, prévenir par e-mail…) en reliant des blocs dans un éditeur visuel, en anglais.

Licence « Sustainable Use License » : gratuite pour un usage personnel ou interne, mais ce n'est pas une licence libre.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **n8n**, touchez **Installer**.
3. Gardez le nom proposé (`n8n`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console.
4. Choisissez **Qui peut l'ouvrir** : par défaut « Sur internet, avec un compte ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

La console choisit elle-même au hasard : « Mot de passe du propriétaire de n8n (adresse e-mail admin@pi-appliance.local) ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- n8n reste à la maison : il ne marche pas sous une adresse partagée avec la console.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir**, connectez-vous avec l'adresse `admin@pi-appliance.local` et le mot de passe de **Réglages avancés**. Créez un *workflow*, ajoutez un déclencheur (heure, webhook, e-mail…) puis les blocs d'actions, et activez-le.

## Questions fréquentes

**Faut-il un Pi puissant ?**

n8n demande 1 Go de mémoire : un Pi 4 ou 5 est conseillé.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Site de n8n](https://n8n.io/)
- [Documentation de n8n](https://docs.n8n.io/)
- [Licence de n8n](https://docs.n8n.io/sustainable-use-license/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/n8n/compose.yaml)
