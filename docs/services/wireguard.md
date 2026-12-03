---
title: VPN WireGuard
---

# VPN WireGuard

| Fiche | |
|---|---|
| Catégorie | Réseau |
| État | bêta, à tester |
| Licence | GPL-3.0 |
| Mémoire conseillée | 64 Mo |
| Place sur le disque | 256 Mo |
| Nom proposé à l'installation | `vpn` |
| Page web | aucune : le Pi ouvre son port UDP 51820 |
| Compte | aucun : chaque appareil a sa propre clé |

## Ce que c'est

Retrouvez depuis l'extérieur les appareils de la maison (imprimante, disque réseau, ce Pi, les services « La maison seulement ») avec votre téléphone, configuré en scannant un QR code. Votre navigation sur internet ne passe pas par la maison.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **VPN WireGuard**, touchez **Installer**.
3. Gardez le nom proposé (`vpn`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console.
4. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.
5. Ouvrez le port **51820 en UDP** de la box vers le Pi : automatiquement (UPnP) ou à la main (voir [Ouvrir les ports de la box](../guide-utilisateur.html#ouvrir-les-ports)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Appareils** (fiche du service) ajoute un téléphone ou un ordinateur et montre son QR code ; retirez un appareil perdu au même endroit.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Installez l'application **WireGuard** sur le téléphone, touchez **+**, puis scannez le QR code donné par la console. Activez le VPN quand vous êtes hors de la maison : les adresses de la maison s'ouvrent comme si vous y étiez.

## Questions fréquentes

**Le VPN se connecte mais rien ne s'ouvre.**

Vérifiez que le port 51820 en UDP est ouvert sur la box vers le Pi, et que le Pi a une adresse sur internet.

**Toute ma navigation passe-t-elle par la maison ?**

Non : seules les adresses de la maison passent par le VPN.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Site de WireGuard](https://www.wireguard.com/)
- [Applications WireGuard](https://www.wireguard.com/install/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/wireguard/compose.yaml)
