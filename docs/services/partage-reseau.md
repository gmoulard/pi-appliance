---
title: Partage réseau
---

# Partage réseau

| Fiche | |
|---|---|
| Catégorie | Fichiers |
| État | bêta, à tester |
| Licence | GPL-3.0 (Samba) |
| Mémoire conseillée | 128 Mo |
| Place sur le disque | 1024 Mo |
| Nom proposé à l'installation | `partage` |
| Page web | aucune : le Pi ouvre son port TCP 445, à la maison seulement |
| Qui peut l'ouvrir | « La maison seulement (et le VPN) », non modifiable |
| Compte | son propre compte, `partage`, créé par la console |

## Ce que c'est

Un dossier du Pi qui s'ouvre comme un disque réseau dans l'explorateur de Windows, le Finder du Mac ou le gestionnaire de fichiers de Linux, comme sur un NAS (OpenMediaVault, Synology…). On y copie ses fichiers par glisser-déposer, sans navigateur. Le partage n'est joignable que depuis la maison, ou de l'extérieur par le [VPN WireGuard](wireguard.html) : jamais directement depuis internet.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **Partage réseau**, touchez **Installer**.
3. Gardez le nom proposé (`partage`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console. Le dossier partagé s'appelle toujours `partage`.
4. Touchez **Installer**. Le premier téléchargement peut prendre quelques minutes.

La console choisit elle-même au hasard : « Mot de passe du partage réseau (identifiant partage) ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

Un seul partage réseau par Pi : le port 445 ne sert qu'une fois.

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : à la place du bouton **Ouvrir**, elle montre le port du Pi (TCP 445). **Arrêter**, **Démarrer**, **Redémarrer** comme les autres.
- **Mettre à jour** apparaît quand une nouvelle version est disponible ; en cas d'échec, l'ancienne version revient.
- **Réglages avancés**, partie **Compte de l'application** : identifiant `partage` et son mot de passe, à afficher, copier ou changer.
- Les fichiers sont gardés sur la carte SD, ou sur le disque USB des données s'il y en a un ; ils sont dans les sauvegardes du Pi.
- **Désinstaller** demande si vous gardez les fichiers pour une prochaine installation.

## Utiliser

- **Windows** : dans l'explorateur, tapez `\\<nom du Pi>.local\partage` dans la barre d'adresse (par exemple `\\pi-appliance-1a2b.local\partage`), puis l'identifiant `partage` et son mot de passe. Pour le garder : clic droit sur « Ce PC », **Connecter un lecteur réseau**, même adresse.
- **Mac** : dans le Finder, menu **Aller**, **Se connecter au serveur**, `smb://<nom du Pi>.local/partage`, puis « Utilisateur enregistré » avec l'identifiant `partage`.
- **Linux** : dans le gestionnaire de fichiers, **Autres emplacements**, `smb://<nom du Pi>.local/partage`.
- **Téléphone** : une application de fichiers qui sait lire un partage SMB (« Fichiers » sur iPhone : **Se connecter au serveur**).

Si le nom `.local` ne répond pas, utilisez l'adresse du Pi sur le réseau de la maison (par exemple `\\192.168.1.20\partage`), que donne la page des appareils connectés de votre box.

## Questions fréquentes

**Le Pi n'apparaît pas tout seul dans le « Réseau » de Windows.**

C'est normal : tapez son adresse comme ci-dessus. L'annonce automatique demanderait de donner au service tout le réseau du Pi.

**Mon identifiant de la console ne marche pas.**

Le partage a son propre compte : identifiant `partage`, mot de passe dans **Réglages avancés**.

**Puis-je l'ouvrir depuis l'extérieur de la maison ?**

Oui, par le [VPN WireGuard](wireguard.html) du Pi. Le partage n'est jamais ouvert directement sur internet, et la console ne le redirige pas sur la box.

**Est-ce OpenMediaVault ?**

Non. OpenMediaVault est un système complet qui remplacerait celui du Pi. Le partage réseau en reprend la fonction principale (Samba), à côté des autres services.

## Liens

- [Samba](https://www.samba.org/)
- [Image Docker servercontainers/samba](https://github.com/ServerContainers/samba)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/partage-reseau/compose.yaml)
