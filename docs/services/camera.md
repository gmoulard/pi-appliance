---
title: Caméra et timelapse
---

# Caméra et timelapse

| Fiche | |
|---|---|
| Catégorie | Maison |
| État | bêta, à tester |
| Licence | GPL-3.0 |
| Mémoire conseillée | 384 Mo |
| Place sur le disque | 4096 Mo |
| Nom proposé à l'installation | `camera` |
| Qui peut l'ouvrir, par défaut | « Sur internet, avec un compte » |
| Compte | votre compte de la console, sans autre mot de passe |

## Ce que c'est

Regardez en direct le module caméra du Pi ou une webcam USB, enregistrez une vidéo quand quelque chose bouge et prenez une photo à intervalle régulier pour en faire un film en accéléré (timelapse). Les images restent sur le Pi.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Branchez la caméra **avant** d'installer (le Pi éteint pour le module caméra).
3. Sur la carte **Caméra et timelapse**, touchez **Installer**.
4. Gardez le nom proposé (`camera`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console et dans son adresse (`https://<adresse du Pi>/camera/` depuis internet).
5. Remplissez « Timelapse : une photo toutes les combien de minutes ? » (par défaut : 10).
6. Remplissez « Place maximale des vidéos et des photos, en Go (les plus anciennes sont effacées au-delà) » (par défaut : 2).
7. Choisissez **Qui peut l'ouvrir** : par défaut « Sur internet, avec un compte ». Vous pourrez le changer plus tard sur la fiche du service.
8. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.
9. La console demande de confirmer : le service voit et enregistre les images des caméras. Notez les **deux mots de passe** affichés à la fin : `regarder` pour regarder, `admin` pour les réglages.

La console choisit elle-même au hasard : « Mot de passe des réglages de la caméra (identifiant admin) », « Mot de passe pour regarder la caméra (identifiant regarder) ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- Une caméra branchée après l'installation apparaît quand vous touchez **Redémarrer**.
- Les vidéos et les photos ne sont pas dans les sauvegardes ; les plus anciennes sont effacées (vidéos après 7 jours, photos après 30 jours, ou plus tôt quand la place choisie est pleine).
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir**, connectez-vous avec l'identifiant `regarder`. Touchez l'image de la caméra pour retrouver les vidéos et les photos d'un jour ; le bouton **Timelapse** des photos assemble le film en accéléré. Les réglages (détection de mouvement, qualité) se font avec l'identifiant `admin`.

Voir aussi [Filmer avec une caméra](../guide-utilisateur.html#camera) dans le guide.

## Questions fréquentes

**Ai-je le droit de filmer ?**

Prévenez les personnes filmées : filmer quelqu'un sans le lui dire peut être interdit. Pour ne jamais ouvrir le service depuis internet, choisissez « La maison seulement ».

**Ma caméra n'apparaît pas.**

Vérifiez qu'elle était branchée au démarrage du Pi, puis touchez **Redémarrer** sur la fiche du service.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [motionEye (vidéo et détection de mouvement)](https://github.com/motioneye-project/motioneye)
- [MediaMTX (diffusion de la caméra du Pi)](https://github.com/bluenviron/mediamtx)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/camera/compose.yaml)
