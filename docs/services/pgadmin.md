---
title: pgAdmin
---

# pgAdmin

| Fiche | |
|---|---|
| Catégorie | Données |
| État | bêta, à tester |
| Licence | PostgreSQL |
| Mémoire conseillée | 384 Mo |
| Place sur le disque | 512 Mo |
| Nom proposé à l'installation | `pgadmin` |
| Qui peut l'ouvrir, par défaut | « La maison seulement, sans compte » (et le VPN) |
| Compte | son propre compte : l'adresse e-mail choisie à l'installation et un mot de passe créé par la console |

## Ce que c'est

pgAdmin vous laisse consulter et modifier depuis votre navigateur une base PostgreSQL installée sur **un autre Pi**, éventuellement dans une autre maison. pgAdmin rejoint ce Pi par son service **VPN WireGuard**, comme le ferait un téléphone : rien n'est ouvert sur internet du côté de la base.

## Avant d'installer

Sur le Pi où se trouve la base :

1. Installez le service **VPN WireGuard** (voir [VPN WireGuard](wireguard.html)) et ouvrez le port 51820 en UDP de sa box.
2. Sur la fiche du VPN, touchez **Appareils**, ajoutez un appareil (« pgAdmin ») et gardez le **texte** de sa configuration : il ne s'affiche qu'une fois.
3. Vérifiez que la base est joignable à l'adresse de ce Pi dans le réseau de sa maison, sur le port 5432 (par exemple : le port 5432 ouvert dans les réglages avancés du service PostgreSQL, ou un service qui publie sa base sur cette adresse).

## Installer

1. Dans la console du Pi qui portera pgAdmin (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **pgAdmin**, touchez **Installer**.
3. Gardez le nom proposé (`pgadmin`) ou choisissez-en un autre, en minuscules.
4. Remplissez les champs avec la configuration de l'appareil gardée plus haut :

   | Champ de la console | Ligne de la configuration |
   |---|---|
   | VPN : Address de [Interface] | `Address` de la partie `[Interface]` |
   | VPN : PrivateKey de [Interface] | `PrivateKey` de la partie `[Interface]` |
   | VPN : PublicKey de [Peer] | `PublicKey` de la partie `[Peer]` |
   | VPN : PresharedKey de [Peer] | `PresharedKey` de la partie `[Peer]` |
   | VPN : Endpoint de [Peer] | `Endpoint` de la partie `[Peer]` |
   | VPN : AllowedIPs de [Peer] | `AllowedIPs` de la partie `[Peer]` |

   et votre adresse e-mail, qui sert d'identifiant dans pgAdmin.
5. Touchez **Installer**. La console choisit elle-même au hasard le « Mot de passe de pgAdmin » ; vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application**.

## Utiliser

1. Ouvrez pgAdmin depuis sa fiche et connectez-vous avec votre adresse e-mail et son mot de passe.
2. Touchez **Add New Server** : nom au choix ; onglet **Connection** : hôte = adresse du Pi de la base dans le réseau de sa maison (par exemple `192.168.1.20`, comprise dans « AllowedIPs »), port `5432`, base, utilisateur et mot de passe de la base.

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- Pour changer d'appareil VPN (appareil retiré sur l'autre Pi, clé perdue), ajoutez un nouvel appareil sur l'autre Pi, puis **Désinstallez** pgAdmin en gardant ses données et réinstallez-le avec la nouvelle configuration.
- **Désinstaller** demande si vous gardez ses données (serveurs enregistrés dans pgAdmin) pour une prochaine installation.

## Questions fréquentes

**pgAdmin s'ouvre mais le serveur ne répond pas.**

Vérifiez sur l'autre Pi que le VPN marche (port 51820 en UDP ouvert sur sa box), que l'appareil « pgAdmin » est toujours dans sa liste, et que l'adresse de la base fait partie de « AllowedIPs ».

**Le réseau de ma maison a les mêmes adresses que celui de l'autre Pi.**

Ce n'est pas gênant : seul pgAdmin passe par le VPN, pas le reste de votre maison.

## Liens

- [Site de pgAdmin](https://www.pgadmin.org/)
- [VPN WireGuard](wireguard.html)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/pgadmin/compose.yaml)
