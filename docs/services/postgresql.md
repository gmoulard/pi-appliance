---
title: PostgreSQL
---

# PostgreSQL

| Fiche | |
|---|---|
| Catégorie | Données |
| État | bêta, à tester |
| Licence | PostgreSQL |
| Mémoire conseillée | 256 Mo |
| Place sur le disque | 1024 Mo |
| Nom proposé à l'installation | `base` |
| Qui peut l'ouvrir, par défaut | « La maison seulement, sans compte » (et le VPN) |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Une base de données pour vos tableaux, projets et applications, que vous consultez et modifiez depuis le navigateur avec Adminer. Les autres services du Pi peuvent aussi y avoir leur base.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **PostgreSQL**, touchez **Installer**.
3. Gardez le nom proposé (`base`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console.
4. Choisissez **Qui peut l'ouvrir** : par défaut « La maison seulement, sans compte » (et le VPN). Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

La console choisit elle-même au hasard : « Mot de passe de la base (utilisateur postgres) ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir** : Adminer s'affiche. Connectez-vous avec l'utilisateur `postgres` et le mot de passe de **Réglages avancés**, serveur `db`. Créez une base, des tables, importez ou exportez en SQL ou CSV.

## Questions fréquentes

**Puis-je ouvrir la base depuis internet ?**

Non, elle reste à la maison ; de l'extérieur, passez par le [VPN WireGuard](wireguard.html).

**Changer son mot de passe casse-t-il les autres services ?**

Non : changé dans **Réglages avancés**, les services qui y ont leur base se reconnectent tout seuls.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Site de PostgreSQL](https://www.postgresql.org/)
- [Documentation de PostgreSQL (en français)](https://docs.postgresql.fr/)
- [Adminer](https://www.adminer.org/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/postgresql/compose.yaml)
