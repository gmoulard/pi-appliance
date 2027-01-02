# Guide de pi-appliance

pi-appliance, ce sont trois parties qui portent le même nom :

- **l'image pi-appliance**, à copier sur la carte SD : le système du Pi, prêt à l'emploi ; à télécharger : [pi-appliance-v0.5.4.img.xz](https://github.com/gmoulard/pi-appliance/releases/download/v0.5.4/pi-appliance-v0.5.4.img.xz) (environ 720 Mio) et sa [somme de contrôle](https://github.com/gmoulard/pi-appliance/releases/download/v0.5.4/pi-appliance-v0.5.4.img.xz.sha256), puis [l'installer](#telecharger-limage-experimentale) ;
- **le socle pi-appliance**, toujours installé sur le Pi : sa **console**, la page web d'où l'on règle le Pi et installe ses services, et ses outils, dont la commande **`pia`** pour ceux qui passent par la ligne de commande ([voir plus bas](#ligne-de-commande)) ; déjà dans l'image, il se met à jour depuis la console (« Mon Pi », « Mises à jour ») ; à télécharger seulement pour l'[installer sans l'image](installation.md) : fichier `-arm64.tar.gz` de la [dernière version](https://github.com/gmoulard/pi-appliance/releases/latest) ;
- **l'application mobile**, pour Android et iPhone : elle installe un nouveau Pi par son Wi-Fi, ajoute un Pi par le code QR de « Mon Pi » et ouvre sa console ; à télécharger sur la [page de l'application](https://www.pi-appliance.com/app/).

> **État du projet : expérimental.** L'image système est validée sur Raspberry Pi 3 B+ et Raspberry Pi 4 ; le Pi 5 et le Pi Zero 2 W restent à essayer. Ce n'est pas encore une version stable : gardez une copie de vos données importantes ailleurs.

**Dans ce guide**

1. [Ce que contient cette version](#contenu)
2. [Ce qui n'est pas encore disponible](#pas-encore-disponible)
3. [Télécharger et installer l'image](#telecharger-limage-experimentale)
   - [Ce qui se passe au premier démarrage](#premier-demarrage)
   - [Retrouver la console sur le réseau de la maison](#retrouver-la-console)
   - [Retrouver son Pi sur son téléphone : l'application mobile](#application-mobile)
   - [Déposer les fichiers d'un site](#fichiers-site)
4. [Envoi des e-mails et double authentification](#envoi-des-e-mails)
   - [Régler l'envoi des e-mails](#envoi-des-e-mails)
   - [Protéger son compte : la double authentification](#double-authentification)
5. [Administrer le Pi depuis internet](#console-sur-internet)
   - [Ouvrir les ports de la box](#ouvrir-les-ports)
6. [Ligne de commande du Pi (SSH)](#ligne-de-commande)
7. [Mot de passe oublié : le lien par e-mail](#mot-de-passe-oublie), ou [le fichier reset](#fichier-reset) ; [mot de passe d'une application](#mots-de-passe-des-applications), à retrouver ou changer
8. [Remettre le Pi à zéro](#remise-a-zero)
9. [Diagnostic du Pi sans écran](#diagnostic)
10. [Faire dépanner son Pi par Claude](#depannage-par-claude)
11. [Domaine personnel chez OVH](#domaine-personnel-chez-ovh)
12. [Lancer la console depuis les sources](#depuis-les-sources)
13. [Pour aller plus loin](#pour-aller-plus-loin)

## Ce que contient cette version {#contenu}

- Une console en 12 langues avec création du compte administrateur, connexion et assistant de première mise en route (réseau, test du Wi-Fi, adresse sur internet, accès depuis internet, autres comptes, redémarrage), chaque étape pouvant être passée et refaite plus tard.
- L'[ouverture des ports de la box](#ouvrir-les-ports) par le Pi lui-même (UPnP), avec votre accord, ou à la main avec le guide de votre box, et un test de l'accès depuis internet ; pas encore essayé sur une vraie box.
- La configuration du réseau filaire ou du Wi-Fi depuis la console, ainsi qu'un point d'accès Wi-Fi de configuration au premier démarrage de l'image.
- Un tableau de bord avec l'état du Pi, des graphiques et des alertes de mémoire et de stockage.
- Une marketplace avec les applications installables du catalogue, rangées par ordre alphabétique avec leurs étiquettes sous leur nom, et le [Docker Compose libre](#docker-compose-libre) pour installer une application qui n'y est pas.
- L'installation de plusieurs instances, les commandes de démarrage et d'arrêt, la mise à jour des applications avec retour arrière, et le choix de conserver ou supprimer leurs données à la désinstallation.
- La gestion des disques USB, toute dans la carte « Disque USB » de « Mon Pi » : chaque disque branché, ce qu'il porte, et un bouton par action (y placer les données des services, y faire les sauvegardes, en faire le disque d'échange lisible par Windows et Mac, le retirer, remettre les données sur la carte SD). Un disque déjà en FAT32 ou exFAT (formaté sous Windows ou sur un Mac) sert aux sauvegardes ou à l'échange sans être effacé. Un disque en NTFS (le format habituel des disques durs de Windows) sert aussi de disque d'échange sans être effacé.
- Les sauvegardes chiffrées sur un second disque USB, chaque nuit et à la demande, et la restauration d'un service à une date choisie (écran « Sauvegardes » dans « Mon Pi »), pas encore essayées sur un vrai Pi.
- Dans le même écran, pas encore essayés sur un vrai Pi : « Parcourir » une sauvegarde pour télécharger un fichier (un dossier arrive en .zip) ou le « Remettre en place » ; la « Sauvegarde en ligne » vers un stockage compatible S3 (OVH, Scaleway, Backblaze, AWS…), chiffrée, sans même le nom de vos services lisible ; la « Sauvegarde chez un proche » qui a aussi un pi-appliance (son Pi affiche son adresse internet et un code, vous saisissez les deux sur le vôtre, qui affiche ensuite ce Pi de destination ; chacun réserve à l'autre un espace limité et ne peut pas lire ce qu'il garde).
- Un code à scanner avec l'[application mobile](#application-mobile), dans « Mon Pi », pour retrouver le Pi et ses services sur le téléphone.
- L'[envoi des e-mails](#envoi-des-e-mails) par votre propre boîte e-mail (Gmail, OVH, Free, Orange…), et la [double authentification](#double-authentification) par un code reçu par e-mail ou par une application du téléphone, proposée à chaque nouveau compte, et les [alertes par e-mail](#alertes-par-e-mail) aux administrateurs ; pas encore essayés sur un vrai Pi.
- La restauration de l'appliance entière sur une nouvelle carte SD depuis la mise en route (« Remettre une sauvegarde », depuis le disque USB de sauvegarde seulement) : le Pi reprend le nom du Pi sauvegardé, donc la même adresse `<nom>.local`.

Ces fonctions sont présentes dans le code, mais restent à valider sur du matériel réel. La liste des essais restants est dans la page [Avancement](todo/TODO.html).

## Ce qui n'est pas encore disponible {#pas-encore-disponible}

- Une version stable de l'image, et des essais sur Pi 5 et Pi Zero 2 W.
- La réservation d'une adresse `*.pi-appliance.com`. Les services s'ouvrent déjà depuis internet sous l'adresse du Pi (voir [Ouvrir ses services depuis internet](#services-sur-internet)), pas encore essayé sur un vrai Pi.

## Télécharger et installer l'image {#telecharger-limage-experimentale}

L'image est publiée avec chaque version de pi-appliance, sur la page [dernière version](https://github.com/gmoulard/pi-appliance/releases/latest) : le fichier **`pi-appliance-vX.Y.Z.img.xz`** (environ 720 Mio compressé, 3,3 Gio une fois décompressé) et son fichier de somme de contrôle **`pi-appliance-vX.Y.Z.img.xz.sha256`**, où `X.Y.Z` est le numéro de version (par exemple `0.1.6`). Elle est validée sur Raspberry Pi 3 B+ et Raspberry Pi 4. Un Pi déjà installé n'a pas besoin d'être reflashé : il se met à jour depuis la console (« Mon Pi », « Mises à jour »). Une version qui ne change que le socle est publiée sans image : sa page le dit et donne le lien de la dernière image ; flashez celle-ci, puis mettez le Pi à jour depuis la console.

L'image contient le socle pi-appliance et sa console : rien d'autre à installer. Seule la personne qui configure le Pi, avec le compte administrateur créé au premier démarrage, peut l'administrer. Chaque Pi a son propre nom, `pi-appliance-XXXX`, modifiable dans la console (section « Réseau de la maison », « Nom du Pi sur le réseau ») : un Pi nommé `salon` s'ouvre à `https://salon.local/pi-appliance/`.

L'image est destinée aux Raspberry Pi 5, 4, 3 B+ et Zero 2 W. Il faut une carte micro-SD de 16 Go ou plus, un ordinateur et [Raspberry Pi Imager](https://www.raspberrypi.com/software/). Le flashage efface entièrement la carte SD.

1. Sur la page de la [dernière version](https://github.com/gmoulard/pi-appliance/releases/latest), téléchargez dans le même dossier le fichier `.img.xz` et son fichier `.img.xz.sha256` (s'il n'y en a pas, suivez le lien de la dernière image donné sur cette page). L'archive `-arm64.tar.gz` sert aux mises à jour depuis la console : inutile de la télécharger.
2. **Vérifiez le téléchargement avant de flasher.** Sous Windows PowerShell, depuis le dossier décompressé :

   ```powershell
   $image = ".\pi-appliance-v0.1.6.img.xz"   # remplacez par le nom de votre fichier
   $expected = (Get-Content "$image.sha256").Split()[0]
   $actual = (Get-FileHash $image -Algorithm SHA256).Hash
   if ($actual -ne $expected) { throw "Somme SHA-256 invalide : ne flashez pas cette image." }
   ```

   Sous Linux ou macOS, dans ce même dossier :

   ```shell
   sha256sum -c pi-appliance-v*.img.xz.sha256
   ```

   Ne flashez pas l'image si la vérification échoue.
3. Décompressez le fichier `.img.xz` avec 7-Zip pour obtenir le fichier `.img`.
4. Téléchargez et ouvrez [Raspberry Pi Imager](https://www.raspberrypi.com/software/). Choisissez le modèle de Pi, puis **Choisir l'OS > Utiliser une image personnalisée** et sélectionnez le `.img`. Choisissez la carte SD, puis lancez l'écriture. Confirmez l'effacement demandé par Imager.
5. Insérez la carte dans le Raspberry Pi et démarrez-le. Au premier démarrage, le Pi ouvre un réseau Wi-Fi de configuration **`pi-appliance-XXXX`** (quatre caractères qui changent d'un Pi à l'autre), sans mot de passe, pour une durée maximale de 24 heures. Il ne donne accès ni à internet ni à votre réseau : seulement au portail. Connectez-y votre téléphone ou ordinateur, puis ouvrez `https://10.42.0.1/pi-appliance/` si le portail ne s'affiche pas automatiquement.
6. Dans l'assistant, créez le mot de passe administrateur et choisissez le Wi-Fi de la maison ou le réseau filaire. Le navigateur peut signaler le certificat local auto-signé : ne continuez que si vous êtes bien connecté au point d'accès de votre propre Pi. Une fois le réseau configuré, le Wi-Fi de configuration se ferme : reconnectez votre téléphone ou votre ordinateur au Wi-Fi de la maison, puis ouvrez `https://pi-appliance-XXXX.local/pi-appliance/`. Voir [Retrouver la console](#retrouver-la-console) si cette adresse ne s'ouvre pas.

7. De retour dans l'assistant, sur le réseau de la maison, cliquez sur **Tester le Wi-Fi** (ou **Tester le câble réseau**) : la console vérifie que le Pi est bien relié, que la box répond et qu'il se reconnectera tout seul. Si tout est en ordre, cliquez sur **Redémarrer le Pi** : la console affiche l'adresse où le retrouver et redémarre le Pi au bout de 10 secondes (bouton **Ne pas redémarrer** pour annuler). Une à deux minutes plus tard, la page revient d'elle-même sur l'écran de connexion.

8. L'assistant n'installe pas de service. Une fois connecté, faites défiler la page sous **Mes services** jusqu'à la rubrique **Marketplace**. Sélectionnez une application, choisissez son nom puis cliquez sur **Installer**. Une adresse locale comme `www-pi-appliance-XXXX.local` (le nom du service, un tiret, puis le nom du Pi) apparaît dans **Mes services** quand l'installation réussit ; elle s'ouvre depuis tous les appareils de la maison, ordinateurs Windows et téléphones Android compris. La première fois, le navigateur affiche pour cette adresse la même alerte que pour la console : vous pouvez continuer. Les services installés avec une version précédente, à une adresse comme `www.pi-appliance-XXXX.local`, passent d'eux-mêmes à la nouvelle adresse après la mise à jour de pi-appliance, et suivent aussi le nouveau nom du Pi si vous le changez : mettez à jour vos favoris. Pour un site web, les fichiers se déposent par **Nextcloud** : installez aussi Nextcloud depuis la marketplace ; quelques minutes après, un dossier **Site <nom-du-site>** apparaît dans Nextcloud pour son compte administrateur. Les fichiers placés dans ce dossier sont servis directement par le site.

### Ce qui se passe au premier démarrage {#premier-demarrage}

![Premier démarrage : flasher la carte, démarrer le Pi, se connecter au Wi-Fi pi-appliance-XXXX, ouvrir le portail, créer le compte, choisir le Wi-Fi de la maison, retrouver la console](premier-demarrage.svg)

1. **Flashage** : Raspberry Pi Imager écrit l'image sur la carte micro-SD, depuis votre ordinateur.
2. **Démarrage** : au premier démarrage, le Pi agrandit sa partition, se donne son nom `pi-appliance-XXXX` et crée ses clés ; comptez quelques minutes.
3. **Wi-Fi de configuration** : le Pi ouvre le Wi-Fi `pi-appliance-XXXX`, sans mot de passe, pendant 24 heures au plus. Il ne sert qu'à configurer le Pi : il ne donne accès ni à internet ni à votre réseau.
4. **Portail** : une fois connecté à ce Wi-Fi, le téléphone ouvre souvent le portail tout seul ; sinon, ouvrez `https://10.42.0.1/pi-appliance/`. Le navigateur affiche une alerte sur le certificat : vous pouvez continuer.
5. **Compte** : choisissez un identifiant (un nom court, par exemple `marie` : ce n'est pas l'adresse e-mail), votre adresse e-mail et un mot de passe d'au moins 12 caractères. Vous pouvez coller le mot de passe dans les deux cases, et le copier depuis la première (Ctrl+C sur un ordinateur ; sur un téléphone, touchez d'abord **Afficher**). L'assistant « Mise en route » s'ouvre ensuite ; il revient à chaque connexion tant qu'il n'est pas terminé. Il ne demande ni la langue (celle de votre navigateur, sinon le français ; elle se change à tout moment en bas de la page), ni de protéger votre compte : la [double authentification](#double-authentification) s'active quand vous voulez dans « Mon compte ».
6. **Wi-Fi de la maison** : choisissez le pays, puis votre Wi-Fi, en touchant son grand bouton framboise dans la liste des Wi-Fi trouvés, et son mot de passe (le bouton **Afficher** montre ce que vous tapez), ou le câble réseau s'il est branché sur la box. Avant de couper le Wi-Fi de configuration, la console affiche l'adresse où la retrouver ; avec le câble, elle donne aussi l'adresse IP du Pi.
7. **Retrouver la console** : reconnectez votre téléphone ou votre ordinateur au Wi-Fi de la maison et ouvrez l'adresse indiquée (ci-dessous), puis reconnectez-vous : l'assistant reprend.
8. **Vérification et mise à jour** : **Tester le Wi-Fi** vérifie la connexion sans rien couper. Si tout est en ordre et qu'internet répond, le Pi se met à jour tout seul, une seule fois : son système, puis la dernière version de pi-appliance (de quelques minutes à une demi-heure ; ne débranchez pas le Pi et gardez la page ouverte, elle se recharge toute seule). Puis **Continuer**. Sans internet, ou si la mise à jour échoue, vous la ferez plus tard dans « Mon Pi » ; ensuite, rien ne se met plus à jour sans votre accord.
9. **Internet et comptes**, trois étapes que **Passer cette étape** laisse pour plus tard (même carte dans la console) : l'**adresse sur internet** (votre domaine ; pi-appliance.com quand le service sera ouvert), l'**accès depuis internet** ([ouvrir les ports de la box](#ouvrir-les-ports) et tester), puis les **autres comptes** (invitations pour la famille).
10. **Redémarrage** : **Redémarrer le Pi** rappelle l'adresse du Pi, compte 10 secondes et redémarre le Pi, qui doit retrouver votre réseau tout seul. La mise en route est alors terminée ; vos services se choisissent ensuite dans la marketplace.

### Retrouver la console sur le réseau de la maison {#retrouver-la-console}

- Ouvrez `https://pi-appliance-XXXX.local/pi-appliance/`, où `pi-appliance-XXXX` est le nom du Wi-Fi de configuration de votre Pi (ou le nom que vous lui avez donné dans « Mon Pi »).
- Si un autre appareil de la maison porte déjà ce nom, le Pi en prend un autre en arrivant sur votre réseau (`pi-appliance-XXXX-2`, par exemple). Avec le câble, la console vous donne le nouveau nom avant la bascule ; avec le Wi-Fi, cherchez le Pi dans la liste des appareils de votre box.
- Si cette adresse ne s'ouvre pas (certains téléphones Android et ordinateurs Windows ne trouvent pas les adresses en `.local`), utilisez l'adresse IP du Pi : la console la donne avant la bascule si le Pi est relié par câble ; sinon, cherchez l'appareil `pi-appliance-XXXX` dans la liste des appareils connectés de votre box (son interface d'administration, souvent `http://192.168.1.1`). Ouvrez alors `https://<adresse du Pi>/pi-appliance/`, par exemple `https://192.168.1.127/pi-appliance/`. **N'oubliez pas `/pi-appliance/` à la fin.**
- Le navigateur affiche une alerte (« La connexion n'est pas privée », « Avertissement : risque probable de sécurité ») : le Pi protège la connexion avec son propre certificat, que le navigateur ne connaît pas encore. Choisissez « Paramètres avancés », puis « Continuer ».
- En haut de la console, une barre choisit ce qui est affiché : touchez « Mon Pi », « Mes services » ou « Marketplace », puis, si vous voulez, un thème ou une étiquette (« Réseaux », « Fichiers »…). « Mon Pi », « Mes services » et « Marketplace » s'affichent un seul à la fois ; vous pouvez en revanche toucher plusieurs thèmes ou étiquettes. Touchez de nouveau votre choix pour tout revoir. La console se souvient de votre choix sur cet appareil. Un service ajouté avec « Docker Compose libre » reçoit ses étiquettes dans sa fiche (« Étiquettes »).
- En bas de chaque page : la version de pi-appliance, la référence du code (commit) et sa date, la licence et le lien vers le code source. Donnez-les si vous signalez un problème.

La partition, le premier démarrage, le Wi-Fi de configuration et la mise à jour depuis la console sont validés sur Raspberry Pi 3 B+ et Raspberry Pi 4 ; l'ouverture automatique du portail sur téléphone reste à essayer. L'accès aux applications depuis internet n'est pas encore disponible.

### Retrouver son Pi sur son téléphone : l'application mobile {#application-mobile}

L'[application mobile](https://app.pi-appliance.com) garde la liste de vos Pi et de leurs services sur le téléphone, avec ce guide lisible sans réseau.

1. Sur le téléphone, ouvrez `https://app.pi-appliance.com` et ajoutez l'application à l'écran d'accueil. Tant que cette adresse ne répond pas, utilisez l'adresse provisoire `https://gmoulard.github.io/pi-appliance-pwa/`. Les deux adresses ne partagent pas leurs données : une liste de Pi faite sur l'une n'apparaît pas sur l'autre.
2. Dans la console, ouvrez « Mon Pi » : la carte « Application mobile » montre un code à scanner (seulement pour l'administrateur).
3. Dans l'application, touchez « Scanner le code » et visez ce code. Vous pouvez aussi copier le lien de la carte et l'ouvrir sur le téléphone, par exemple en vous l'envoyant par message. Sans la console sous la main, « Ajouter un Pi » accepte aussi la seule adresse du Pi sur internet (par exemple `salon.pi-appliance.com`) : l'application demande au Pi son nom et ses services (pi-appliance v0.1.10 ou plus récent depuis l'adresse provisoire).

Scanner le code depuis l'application **appaire** aussi le téléphone à votre compte : ensuite, l'application ouvre la console sans mot de passe, à la maison. Le code change toutes les quelques minutes et ne sert qu'une fois : ne le montrez qu'à vos propres téléphones. Le lien à copier, lui, n'appaire pas le téléphone. Les téléphones appairés sont listés dans « Mon compte », rubrique « Appareils » : retirez-y un téléphone perdu ou que vous n'utilisez plus. Depuis le téléphone lui-même, « Désappairer » dans l'application fait la même chose.

Le code et le lien ne contiennent aucun mot de passe : seulement le nom du Pi, ses adresses et celles de ses services (et, pour le code, le code d'appairage de quelques minutes). Pour lire l'état du Pi, l'application demande au Pi son nom, sa version et la liste de ses services ; n'importe qui qui connaît l'adresse du Pi peut lire ces informations, rien d'autre.

## Régler l'envoi des e-mails {#envoi-des-e-mails}

Le Pi envoie lui-même ses e-mails (invitations des nouveaux comptes, liens « mot de passe oublié », codes de connexion), avec une boîte e-mail que vous avez déjà. Administrateur : dans la console, carte **Envoi des e-mails**, entrez les réglages d'envoi de votre boîte, puis touchez **Envoyer un e-mail d'essai** : il arrive à votre adresse, et le Pi enregistre ces réglages comme vérifiés (« Vérifié le … »). S'il ne part pas, la carte dit quoi corriger, juste sous les boutons ; regardez aussi dans les courriers indésirables. **Enregistrer** garde les réglages sans les essayer. Depuis internet (console ouverte par son adresse internet, même chez vous), chaque changement demande en plus le mot de passe de votre compte de la console, et votre code de double authentification si elle est activée.

| Boîte e-mail | Serveur d'envoi | Sécurité et port | Identifiant et mot de passe |
| --- | --- | --- | --- |
| Gmail | `smtp.gmail.com` | STARTTLS, 587 | votre adresse Gmail et un **mot de passe d'application** (voir ci-dessous) |
| OVH (adresse de votre domaine) | `ssl0.ovh.net` | TLS, 465 | l'adresse e-mail complète et son mot de passe |
| Free | `smtp.free.fr` | TLS, 465 | votre adresse Free (sans `@free.fr` si elle est refusée) et le mot de passe de la boîte |
| Orange | `smtp.orange.fr` | TLS, 465 | votre adresse Orange complète et le mot de passe de la boîte |

**Gmail** refuse votre mot de passe habituel : dans votre compte Google, activez la validation en deux étapes, puis ouvrez **Sécurité**, **Mots de passe des applications**, créez-en un (par exemple « pi-appliance ») et collez dans la console les 16 lettres affichées. Vous pourrez le retirer à tout moment, sans changer votre mot de passe Google.

Le mot de passe reste sur le Pi : la console ne le réaffiche jamais (laissez le champ vide pour le garder) et il n'est écrit dans aucun journal. Le mieux est une boîte e-mail réservée au Pi, ou un mot de passe d'application. Depuis internet, chaque changement demande en plus le mot de passe de votre compte, et votre code de double authentification si elle est activée. **Ne plus envoyer d'e-mails** efface le réglage ; les comptes qui recevaient leur code de connexion par e-mail devront alors utiliser leur application ou un code de secours.

### Alertes par e-mail {#alertes-par-e-mail}

Une fois l'envoi réglé, le Pi prévient par e-mail les administrateurs dont l'adresse est vérifiée (dans « Mon compte ») quand quelque chose ne va pas : disque presque plein (carte SD ou disque USB rempli à 90 %), service arrêté depuis plus de 10 minutes sans qu'on l'ait arrêté dans la console, Pi qui manque de courant, sauvegarde de la nuit en échec, correctifs de sécurité à installer, certificat d'une adresse internet bientôt expiré. Pas de rafale : un e-mail par type d'alerte et par jour au plus, puis un autre quand tout est rentré dans l'ordre. Dans « Mon Pi », carte **Alertes par e-mail**, décochez les types que vous ne voulez pas recevoir.

## Protéger son compte : la double authentification {#double-authentification}

Avec la double authentification, quelqu'un qui apprend votre mot de passe ne peut pas se connecter : à chaque connexion, la console demande en plus un code à 6 chiffres. Elle est facultative, mais proposée à chaque nouveau compte invité (carte « Protégez votre compte », dans « Mon Pi ») ; le premier administrateur, lui, l'active quand il veut dans « Mon compte » ; l'administrateur peut l'exiger pour un compte, qui ne peut alors rien ouvrir d'autre que « Mon compte » avant de l'avoir activée. Deux façons de recevoir le code, dans « Mon compte », seules ou ensemble :

- **Code par e-mail** (le plus simple, quand l'envoi des e-mails est réglé) : **Vérifier mon adresse e-mail**, puis tapez le code reçu. Votre adresse est alors vérifiée, et à chaque connexion la console vous envoie un code, valable 10 minutes et une seule fois. Pas reçu ? **Renvoyer le code** après une minute.
- **Application d'authentification** (Aegis, Google Authenticator, Microsoft Authenticator…) : **Activer la double authentification**, photographiez le QR code, puis tapez le code affiché. Elle marche même sans e-mail, et protège aussi si quelqu'un prend votre boîte e-mail.

Si les deux sont actives, la console demande le code de l'application et propose **Recevoir un code par e-mail**. À la première activation, la console affiche **10 codes de secours** : notez-les et gardez-les en lieu sûr ; chacun permet une connexion sans téléphone ni e-mail. Téléphone ou boîte e-mail perdus, et codes de secours égarés : un administrateur touche **Retirer la double authentification** sur votre compte (ou `pia user 2fa-off <compte>`), puis vous la réactivez.

## Administrer le Pi depuis internet {#console-sur-internet}

La console est fermée sur internet tant que vous ne l'ouvrez pas. Pour l'ouvrir :

1. Conseillé : à la maison, dans « Mon compte », activez la [double authentification](#double-authentification) (code par e-mail ou application). Ce n'est pas obligatoire, mais depuis internet n'importe qui peut essayer de deviner votre mot de passe ; avec elle, il faut aussi un code.
2. Donnez une adresse internet au Pi, dans « Adresse sur internet » : votre adresse pi-appliance.com, que le Pi tient à jour avec l'adresse IP de votre box. Si vous avez votre propre nom de domaine, vous pouvez aussi, chez votre fournisseur, faire pointer un de ses noms vers votre box (par exemple `maison.exemple.fr`), puis le taper dans la carte « Console sur internet », champ « Votre adresse personnelle », et toucher **Enregistrer l'adresse**. La carte affiche l'entrée à créer chez votre fournisseur : de préférence un alias (**CNAME**) vers votre adresse pi-appliance.com, par exemple `maison.exemple.fr. CNAME monpi.pi-appliance.com.`, qui suit l'adresse de votre box sans mot de passe de votre fournisseur sur le Pi. Choisissez un sous-domaine (`maison.exemple.fr`) plutôt que le domaine seul (`exemple.fr`), où un alias ne peut pas être créé. La console refuse un nom qui n'existe pas encore sur internet : attendez quelques minutes après le changement chez le fournisseur.
3. Dans votre box, faites suivre les ports **80** et **443** vers le Pi : c'est ce qui permet d'obtenir le certificat de sécurité de l'adresse. Le Pi peut le demander lui-même à la box, ou vous le faites à la main : voir [Ouvrir les ports de la box](#ouvrir-les-ports).
4. Dans « Adresse sur internet », carte « Console sur internet », touchez **Ouvrir la console sur internet**. La carte donne l'adresse à utiliser, par exemple `https://monpi.pi-appliance.com/pi-appliance/`, ou `https://maison.exemple.fr/pi-appliance/` avec votre adresse personnelle.

Depuis internet, la console demande votre mot de passe, puis le code reçu par e-mail ou celui de votre application si vous avez activé la double authentification. Certaines actions restent possibles seulement à la maison : remettre le Pi à zéro, réinitialiser le mot de passe par le fichier `reset`, appairer un téléphone. Vous pouvez refermer la console à tout moment, même depuis internet.

**Cockpit depuis internet, et pour les utilisateurs** : Cockpit (l'administration du système du Pi, dans la Marketplace) n'est ouvert qu'aux administrateurs, à la maison. Sur sa carte, une fois installé, un administrateur peut cocher, à la maison, **Ouvrir aussi depuis internet** (il faut que la console y soit ouverte ; il s'ouvre alors à `https://<adresse>/cockpit/`) et **Ouvrir aussi aux utilisateurs de la console** (pas aux invités ; ils le trouvent dans « Mes services »). Attention : toute personne qui y entre a **tous les droits sur le Pi**, même depuis internet, et la double authentification n'est pas exigée : un mot de passe volé suffit. Décochez pour refermer, même depuis internet.

## Ouvrir ses services depuis internet {#services-sur-internet}

Un service s'ouvre depuis internet à l'adresse internet du Pi suivie de son nom : par exemple `https://maison.exemple.fr/hugo/` pour le service `hugo`, ou `https://monpi.pi-appliance.com/hugo/`. Il n'y a **rien à créer** chez votre fournisseur de nom de domaine : c'est la même adresse que la console, qui doit déjà exister (voir [Administrer le Pi depuis internet](#console-sur-internet), étapes 2 et 3).

« Qui peut l'ouvrir » se choisit à l'installation, et se change sur la fiche du service, parmi six choix :

- **« Tout le monde, sur internet »** : le service s'ouvre depuis internet dès que le Pi a une adresse internet, même console fermée.
- **« Sur internet, avec un compte »** : seulement quand la console est ouverte sur internet, car la connexion passe par elle ; chaque personne se connecte avec son compte du Pi.
- **« Sur internet, avec un compte et la double authentification »** : de même, et seulement pour les comptes qui ont activé la double authentification dans « Mon compte » ; les autres voient une page qui leur dit de l'activer.
- **« La maison seulement, sans compte »**, **« La maison seulement, avec un compte »**, **« La maison seulement, avec un compte et la double authentification »** : jamais depuis internet ; à la maison (et par le VPN), sans connexion, avec son compte du Pi, ou avec un compte qui a la double authentification.

Sur la fiche du service (« Mes services »), la ligne « Depuis internet » donne son adresse. Quand vous ouvrez la console depuis internet, le bouton **Ouvrir** mène à cette adresse ; il est grisé, avec une phrase qui explique pourquoi, si le service ne s'ouvre pas depuis internet. Certaines applications ne marchent pas sous une adresse partagée avec la console (Nextcloud, n8n, Etherpad) : elles restent à la maison, la fiche le dit. Les sites Astro et Next.js et Caméra et timelapse s'y ouvrent ; un site Astro ou Next.js installé avant cette version doit être mis à jour (touchez **Mettre à jour**). Un [Docker Compose libre](#docker-compose-libre) n'y est publié que si vous cochez sur sa fiche « Ce service marche sous le chemin /<nom>/ ». Pour un site Hugo ou Jekyll installé avant cette version, touchez **Mettre à jour** : il est alors construit aussi pour son adresse sur internet. WordPress et DokuWiki s'ouvrent aussi depuis internet, à l'adresse du Pi suivie de leur nom (par exemple `https://vdl.moulard.org/wiki/`) ; s'ils ont été installés avant cette version, touchez **Mettre à jour** sur leur fiche (vos pages et articles sont gardés). FileBrowser Quantum s'ouvre aussi depuis internet, à l'adresse du Pi suivie de son nom (par exemple `https://vdl.moulard.org/fichiers/`) ; s'il a été installé avant cette version, touchez **Mettre à jour** sur sa fiche (vos fichiers sont gardés). Son adresse de la maison ne change pas : elle mène toute seule à la page de FileBrowser. Un « Site web » simple marche sous cette adresse si ses liens sont relatifs (`page.html`, pas `/page.html`). MkDocs et WordPress vers Markdown y marchent tels quels.

**À savoir :** sous internet, le service partage l'adresse de la console. Une page de ce service pourrait donc agir dans la console au nom d'une personne connectée. N'ouvrez sur internet que des services de confiance, dont vous connaissez le contenu.

## Retrouver ou changer le mot de passe d'une application {#mots-de-passe-des-applications}

Plusieurs applications de la Marketplace (FileBrowser Quantum, WordPress, Portainer, DokuWiki, Nextcloud, n8n, Etherpad, Caméra et timelapse, PostgreSQL) ont leur propre compte administrateur, différent de votre compte de la console : par exemple, FileBrowser Quantum demande l'identifiant `admin`, pas votre identifiant du Pi. La console choisit son mot de passe au hasard à l'installation. Pour le retrouver, administrateur : dans « Mes services », sur la fiche de l'application, touchez **Réglages avancés**. En haut, la partie **Compte de l'application** donne l'**identifiant** à taper dans l'application (par exemple `admin`), puis le **mot de passe**, masqué. Touchez **Afficher** pour le lire, ou **Copier** à côté de l'identifiant puis du mot de passe pour les coller dans la page de connexion de l'application.

Vous pouvez aussi **changer le mot de passe** : tapez le nouveau (au moins 12 caractères) à la place de l'ancien, puis touchez **Changer le mot de passe**. L'application redémarre quelques secondes pour le prendre (pour PostgreSQL, les services qui y ont leur base se reconnectent tout seuls). Si quelque chose ne marche pas, l'ancien mot de passe reste. Si vous changez un mot de passe dans l'application elle-même, la console ne le sait pas et continue d'afficher l'ancien : changez-le plutôt ici. Depuis internet, la console vous demande d'abord le mot de passe de votre compte. Ne montrez ces mots de passe qu'à des personnes de confiance.

## Déposer les fichiers d'un site {#fichiers-site}

Un site de la Marketplace (Site web, Hugo, MkDocs, Jekyll, Astro, Next.js) affiche « Site en construction » tant que son dossier est vide. La fiche du site, dans « Mes services », dit où sont ses fichiers. Trois façons d'y déposer les vôtres :

- **Avec Nextcloud** : ouvrez Nextcloud avec un compte administrateur de Nextcloud, puis le dossier **« Site <nom> »** (par exemple « Site blog »).
- **Avec FileBrowser Quantum** : ouvrez-le avec son compte `admin`, choisissez la source **« Sites »**, puis le dossier du site (par exemple `blog`), et glissez-y vos fichiers. Le dossier apparaît quelques minutes après l'installation de FileBrowser Quantum ou du site.
- **Directement sur le Pi**, en ligne de commande : le dossier est `/var/lib/pi-appliance/services/<nom>/www` (par exemple `/var/lib/pi-appliance/services/blog/www`). Copiez-y les fichiers avec `sudo`, puis donnez-les à l'utilisateur `www-data` : `sudo chown -R www-data:www-data /var/lib/pi-appliance/services/blog/www`.

C'est le même dossier dans les trois cas : un fichier déposé par FileBrowser Quantum se voit dans Nextcloud à l'ouverture du dossier et s'y modifie, quelques minutes plus tard au plus. Déposez le contenu du site (par exemple `_config.yml` et `_posts` pour Jekyll), pas une archive ZIP.

### Limites du dépôt par Nextcloud {#limites-depot-nextcloud}

- **Administrateurs seulement** : le dossier « Site <nom> » n'apparaît que pour les comptes du groupe `admin` de Nextcloud. Pour qu'une autre personne dépose des fichiers, ajoutez son compte à ce groupe : elle administre alors aussi Nextcloud.
- **Quelques minutes d'attente** : le dossier apparaît une fois que Nextcloud a fini son premier démarrage, au plus 5 minutes après.
- **Gros fichiers** : un fichier de plus de 1 Go envoyé d'un seul bloc est refusé (erreur 413). Une vidéo plus grosse se copie directement sur le Pi.
- **Pas de ZIP ni de `.htaccess`** : une archive ZIP est rangée telle quelle, sans être ouverte, et Nextcloud refuse un fichier nommé `.htaccess`.
- **Sites construits** (Hugo, MkDocs, Jekyll, Astro, Next.js) : le site change après sa construction, pas dès le dépôt. S'il ne change pas, lisez `.pi-appliance-build.log` dans le même dossier : le journal de la dernière construction. C'est un fichier caché, que Nextcloud montre avec « Afficher les fichiers cachés » dans « Paramètres des fichiers ».
- **Site désinstallé** : son dossier disparaît de Nextcloud. Si vous avez choisi « Garder les données », les fichiers restent sur le Pi et reviennent avec un site du même nom.

Ce dépôt a été essayé avec le vrai Nextcloud de la Marketplace, mais pas encore sur un vrai Pi.

## Installer une application hors du catalogue : le Docker Compose libre {#docker-compose-libre}

La marketplace propose aussi, en dernier, la carte **Docker Compose libre** (administrateurs seulement). Elle installe n'importe quelle application qui se décrit par un fichier Docker Compose (`compose.yaml`), même si elle n'est pas dans le catalogue.

1. Ouvrez la carte. Elle est déjà remplie avec un petit exemple qui s'installe tel quel, **whoami** : une page qui affiche ce que votre navigateur a envoyé. Installez-le pour voir comment cela marche, ou remplacez-le par votre propre fichier.
2. Pour prendre le fichier d'une application, deux façons :
   - **collez-le** dans la zone du fichier ;
   - ou touchez **Lire le fichier à une adresse web** et donnez son adresse, par exemple la page GitHub du fichier ou même du dossier qui le contient : la console le télécharge, puis remplit le fichier, le nom du service, le conteneur à ouvrir et son port. Relisez-les avant d'installer.
3. Donnez un **nom** au service (lettres minuscules, chiffres et tirets : la console corrige pendant la saisie). Il s'ouvrira à la maison à l'adresse `https://<nom>-<nom du Pi>.local`.
4. Dites **quel conteneur** ouvrir à cette adresse et **sur quel port** il répond.
5. Touchez **Installer**.

Des exemples à adapter se trouvent dans la bibliothèque de [Websoft9](https://github.com/Websoft9/docker-library/tree/main/apps) (lien sur la carte) : leurs réglages sont dans un fichier `.env` à part, à recopier dans le fichier Compose.

**À savoir :**

- Ce service n'est **ni vérifié ni pris en charge** par le projet pi-appliance : la console le rappelle avant l'installation.
- Si le fichier donne la main sur tout le Pi (conteneur privilégié, dossiers du système, réseau du Pi, accès à Docker), la console vous prévient clairement et vous demande de confirmer.
- Les images doivent être prêtes à télécharger : un fichier qui construit sa propre image (`build`) est refusé.
- Il s'installe et se désinstalle comme les autres services (mêmes niveaux d'accès, même question sur les données, mêmes sauvegardes). Pour le changer, modifiez le fichier et réinstallez-le : il n'a pas de mise à jour depuis la marketplace.
- Sur internet, il ne s'ouvre à `https://<adresse du Pi>/<nom>/` que si vous cochez sur sa fiche **Ce service marche sous le chemin /<nom>/**, et seulement si l'application elle-même est réglée pour ce chemin (voir [Ouvrir ses services depuis internet](#services-sur-internet)).
  Par la [ligne de commande](#ligne-de-commande), par exemple pour pgAdmin installé sous le nom `pgadmin` : `pia reglages pgadmin --var SCRIPT_NAME=/pgadmin` (la variable qui fait marcher pgAdmin sous ce chemin, dans ses réglages avancés), `pia chemin pgadmin on` (la case), puis `pia acces pgadmin users` (sur internet, avec un compte) ; la commande donne ensuite l'adresse du service depuis internet.
- Si l'application ne démarre pas ou s'arrête, son adresse affiche « Service indisponible » : regardez alors son état dans « Mes services ».

## Ouvrir les ports de la box {#ouvrir-les-ports}

Depuis internet, on arrive sur votre box, pas sur le Pi. Pour que vos services et la console s'ouvrent depuis l'extérieur, la box doit **faire suivre** vers le Pi :

- le port **80** et le port **443** (TCP) : les pages web et le certificat de sécurité ;
- le port **51820** (UDP), seulement si vous avez installé le VPN WireGuard.

Ces réglages s'appellent selon les box « redirection de ports », « NAT/PAT » ou « translation de ports ». Ils ne servent à rien si votre fournisseur partage l'adresse de votre box avec d'autres abonnés (fréquent en 4G ou 5G, et chez Free sans adresse « full-stack ») : le test de la console vous le dit.

### Automatiquement (UPnP)

Dans la console, « Mon Pi », carte **Accès depuis internet**, touchez **Ouvrir les ports automatiquement** et confirmez. Le Pi demande lui-même à la box d'ouvrir ces ports vers lui, pour une heure, et renouvelle la demande toutes les 30 minutes ; il ajoute le port de WireGuard quand vous l'installez et le referme quand vous le désinstallez. La carte montre, port par port, ce que la box a accepté. **Ne plus ouvrir les ports** les referme tous.

Il faut que l'**UPnP** soit activé dans la box (souvent appelé « UPnP » ou « UPnP IGD », parfois coupé par défaut). Si la carte dit que la box ne répond pas, activez-le (voir votre box ci-dessous) ou ouvrez les ports à la main. Si elle dit qu'un port est déjà donné à un autre appareil, retirez cette ancienne redirection dans la page de la box, puis réessayez.

### À la main

1. Notez l'adresse du Pi sur votre réseau : elle est dans la carte **Accès depuis internet** (« Adresse du Pi sur votre réseau »), ou dans la liste des appareils de la box (nom `pi-appliance-XXXX` ou celui que vous avez choisi).
2. Conseillé : dans la box, donnez toujours la même adresse au Pi (réglage « bail DHCP statique », « adresse IP fixe » ou « réservation d'adresse »). Sinon, après une coupure, la box pourrait lui en donner une autre et les redirections ne mèneraient plus nulle part.
3. Dans la page de la box, créez une règle par port : port externe et port interne identiques (80, puis 443, en **TCP** ; 51820 en **UDP** pour WireGuard), appareil ou adresse de destination : le Pi.
4. Testez (voir plus bas).

Les menus changent d'un modèle à l'autre et au fil des mises à jour : les chemins ci-dessous sont ceux des modèles récents, cherchez des noms proches si les vôtres diffèrent.

- **Orange Livebox** : ouvrez `http://192.168.1.1` ; le mot de passe d'administration est, sauf si vous l'avez changé, les 8 premiers caractères de la clé de sécurité Wi-Fi imprimée sous la box. Allez dans **Paramètres avancés**, **Réseau**, onglet **NAT/PAT** : créez une règle « personnalisée » par port (port interne, port externe, protocole, appareil : le Pi). L'onglet **DHCP** donne une adresse fixe au Pi, l'onglet **UPnP** active l'ouverture automatique. Si le pare-feu de la Livebox est réglé sur « élevé », passez-le en « moyen » ou autorisez ces ports.
- **Freebox** : ouvrez `http://mafreebox.freebox.fr` (ou l'application Freebox), **Paramètres de la Freebox**, mode **avancé**. **Gestion des ports** : **Ajouter une redirection** par port (IP de destination : le Pi). **DHCP**, **Baux statiques** : adresse fixe du Pi. **UPnP IGD** : ouverture automatique. Important : si votre Freebox partage son adresse IPv4 avec d'autres abonnés, les ports 80 et 443 ne sont pas à vous ; demandez gratuitement une **adresse IP fixe V4 full-stack** dans votre espace abonné (« Ma Freebox », « Demander une adresse IP fixe V4 full-stack »), puis redémarrez la Freebox.
- **Box de SFR** : ouvrez `http://192.168.1.1`, menu **Réseau v4** (ou **Paramètres avancés**, **Réseau**), page **NAT** (« Translation de ports ») : ajoutez une règle par port vers l'adresse du Pi. **DHCP** : adresse fixe du Pi. **UPnP** : ouverture automatique.
- **Bouygues Telecom Bbox** : ouvrez `https://mabbox.bytel.fr` (ou `http://192.168.1.254`), **Services de la box** (ou **Réseau avancé**), **Redirection de ports** (« NAT/PAT ») : ajoutez une règle par port vers le Pi. **DHCP** : adresse fixe du Pi. **UPnP** : ouverture automatique.

Si votre box sert elle-même une page sur le port 80 ou 443 depuis internet (« accès à distance » à l'administration de la box), coupez cet accès ou faites-le passer sur un autre port, sinon la redirection est refusée.

### Tester l'accès depuis internet

Dans la carte **Accès depuis internet**, touchez **Tester l'accès depuis internet**. Le Pi vérifie ce qu'il peut vérifier seul : qu'il a une adresse sur internet (pi-appliance.com ou votre domaine), votre adresse publique, que la box répond et a bien une adresse publique à elle, que l'adresse du Pi mène à votre box, et les ports ouverts automatiquement.

Le Pi ne peut pas se tester lui-même depuis internet : depuis la maison, son adresse passe par la box sans sortir sur internet, ce qui ne prouve rien. L'essai qui fait foi : **coupez le Wi-Fi de votre téléphone** et ouvrez en 4G l'adresse donnée par le test, par exemple `https://monpi.pi-appliance.com/pi-appliance/`. Si la page de connexion de la console s'affiche (ou une page « introuvable » de pi-appliance tant que la console n'est pas ouverte sur internet), l'accès marche.

### Plusieurs Pi dans la maison {#plusieurs-pi-internet}

La box ne fait suivre le port 443 que vers un seul Pi. Si vous en avez plusieurs, ouvrez les ports vers l'un d'eux, celui qui a l'adresse sur internet (par exemple `pi-issy1.pi-appliance.com`) : il fera suivre aux autres ce qui leur est destiné.

1. Sur ce Pi, dans **Accès depuis internet**, carte **Autres Pi de la maison**, touchez **Publier un autre Pi de la maison**. Il affiche son adresse sur votre réseau et un code, valable une heure.
2. Sur l'autre Pi (par exemple `pi-issy2`), même carte : tapez cette adresse et ce code, puis **Passer par l'autre Pi**.

Les services de `pi-issy2` ouverts à tous s'ouvrent alors depuis internet à `https://<service>.pi-issy2.pi-issy1.pi-appliance.com/`. Avec votre propre domaine (par exemple `issy.moulard.org`, alias de `pi-issy1.pi-appliance.com`), ajoutez chez votre fournisseur de domaine un deuxième alias, `*.issy`, vers la même adresse : ils s'ouvrent aussi à `https://<service>.pi-issy2.issy.moulard.org/`. Les services « maison seulement » de `pi-issy2` restent fermés depuis internet. Donnez à chaque Pi une adresse fixe dans la box (**DHCP**, ci-dessus) : si l'adresse du premier Pi change, il faut refaire ces deux étapes.

## Changer de version de pi-appliance {#versions-de-la-console}

Dans « Mon Pi », thème « Interne », la carte **Versions de la console** (administrateurs seulement) montre la version installée sur le Pi, sa date et son commit. Touchez **Voir les versions publiées** : la liste donne les versions du canal choisi dans « Mises à jour » (stables, ou stables et bêta), la plus récente en premier, avec leur date, un court résumé quand il existe et un lien vers leurs notes sur GitHub.

**Installer cette version** installe la version de votre choix : une plus récente (mise à jour), ou une plus ancienne si la dernière vous gêne (retour à une version précédente). Avant un retour en arrière, sachez que les réglages faits depuis peuvent ne pas être compris par l'ancienne version ; vos services et leurs données sont gardés. Comme pour une mise à jour, la console et l'accès aux services sont coupés une minute ou deux, et si la version choisie ne démarre pas, celle d'avant revient toute seule. Une version marquée comme à flasher ne s'installe pas depuis la console : il faut écrire son image sur la carte SD. La même chose se fait en ligne de commande avec `pia update list` et `pia update <version>` ([ligne de commande](#ligne-de-commande)).

## Ligne de commande du Pi (SSH) {#ligne-de-commande}

Pour vous connecter au Pi par SSH avec votre compte de la console : dans « Mon compte », carte **Connexion SSH**, retapez votre mot de passe et cliquez « Autoriser SSH avec mon compte » (depuis la maison). La carte donne la commande à taper, `ssh <votre nom>@<nom-du-pi>.local`, et le mot de passe est celui de la console (il suit ses changements). Un administrateur a aussi `sudo`, avec le même mot de passe ; un invité n'a pas SSH. Pour vous connecter sans mot de passe, collez votre clé publique dans le champ « Clé publique SSH » (le contenu du fichier `id_ed25519.pub` du dossier `.ssh` de votre compte sur l'ordinateur ; sous Windows, `C:\Users\<vous>\.ssh\id_ed25519.pub` ; pas de fichier : tapez `ssh-keygen -t ed25519` une fois) ; plus tard, « Clés publiques » les change ou les retire. « Ne plus autoriser SSH » efface ce compte du Pi et son dossier. Si l'ordinateur répond « Too many authentication failures » sans demander le mot de passe (il essaie d'abord toutes ses clés SSH ; corrigé par une version de pi-appliance plus récente que la 0.3.6), tapez `ssh -o PubkeyAuthentication=no <votre nom>@<nom-du-pi>.local`.

Pour les personnes à l'aise avec SSH, le Pi a une commande `pia` (nom long : `pi-appliance`). Tout ce qu'elle fait se fait aussi dans la console. Connectez-vous au Pi (`ssh <compte>@<nom-du-pi>.local`), puis :

```sh
pia aide                             # toutes les commandes
man pia                              # le manuel complet : chaque commande et ses options
pia version                          # version du socle : pi-appliance, système, Docker, Traefik
pia update                           # installer la dernière version de pi-appliance
pia update list                      # versions publiées, celle du Pi signalée
pia update v0.1.6                    # installer cette version (plus récente ou plus ancienne)
pia etat                             # la console répond-elle, état des services
pia catalogue                        # marketplace : applications installables, validées ou bêta
pia catalogue --etiquette fichiers   # filtrer (aussi --categorie, --statut valide|beta, --installables)
pia catalogue etiquettes             # étiquettes, statuts et catégories
pia catalogue relire                 # relire le catalogue en ligne tout de suite
pia catalogue nextcloud              # détail et paramètres d'une application
pia installer nextcloud              # installer (--nom, --acces, --param nom=valeur) ; mémoire
                                     # trop juste, caméra, accès à tout le Pi : une question avant
pia compose compose.yaml --nom site  # Docker Compose libre (fichier, adresse web, ou - : entrée standard)
pia services                         # services installés
pia redemarrer cloud                 # demarrer, arreter, redemarrer
pia desinstaller cloud               # données gardées ; --effacer-donnees pour les effacer
pia acces cloud users-2fa            # qui peut l'ouvrir : home-2fa, home-users, home, users-2fa, users, public
pia chemin site on                   # Docker Compose libre qui marche sous /site/ : le publier sur internet ainsi
pia reglages site                    # réglages avancés : conteneur, variables, ports, volumes
pia reglages site --var TZ=Europe/Paris --port 8443:443 --volume photos:/photos
                                     # ajoute ou remplace ce qui est donné, garde le reste
                                     # (--conteneur, --retirer-var, --retirer-port, --retirer-volume)
pia user list                        # comptes de la console
pia user show paul                   # détail, téléphones appairés, liens de partage
pia user add paul paul@exemple.fr    # nouveau compte : un lien pour choisir son mot de passe
pia user add ines ines@exemple.fr --role guest --until 2026-12-31
pia user edit paul --role admin      # aussi --until, --require-2fa yes|no
pia user edit paul --email paul@nouveau.fr   # nouvelle adresse, à vérifier par un code
pia user reset paul                  # nouveau lien de mot de passe (oublié, invitation expirée)
pia user 2fa-off paul                # retirer la double authentification (téléphone ou boîte e-mail perdus)
pia user delete paul
pia mail                             # envoi des e-mails : réglage actuel
pia mail regler --serveur smtp.free.fr --securite tls --identifiant jean.dupont --expediteur jean.dupont@free.fr --essai vous@exemple.fr
                                     # mot de passe demandé sans s'afficher ; enregistré si l'essai part
pia mail essai vous@exemple.fr       # e-mail d'essai
pia mail effacer                     # le Pi n'envoie plus d'e-mails
pia ssh                              # SSH : en marche ? mots de passe ? clés ?
pia ssh cle ajouter "ssh-ed25519 AAAA… moi@portable"
pia ssh mot-de-passe desactiver      # clé SSH seulement (refusé tant qu'il n'y a pas de clé)
```

Pour ne pas avoir à répondre aux questions de confirmation (par exemple dans un script), ajoutez `-force` n'importe où sur la ligne : `pia -force desinstaller cloud --effacer-donnees`. La réponse est alors toujours oui : vérifiez bien la commande avant de la lancer.

Inutile de taper `sudo` : quand une commande a besoin des droits d'administrateur du Pi (toutes sauf `aide` et `version`), `pia` les demande lui-même, avec le mot de passe de votre compte si le Pi le réclame. Après avoir coupé les mots de passe, gardez votre session ouverte et vérifiez dans un autre terminal que votre clé marche.

## Mot de passe oublié : le lien par e-mail {#mot-de-passe-oublie}

Sur l'écran de connexion, touchez **Mot de passe oublié ?**, tapez votre identifiant ou l'adresse e-mail de votre compte, puis **Recevoir le lien par e-mail**. Ouvrez le lien reçu dans l'heure et choisissez un nouveau mot de passe ; le lien ne sert qu'une fois. Votre ancien mot de passe reste valable tant que vous n'en avez pas choisi un nouveau, et si la double authentification est activée, le code (par e-mail ou de l'application) vous est toujours demandé. Rien reçu après quelques minutes ? Regardez dans les courriers indésirables. Sans e-mail (Pi sans internet, adresse perdue), utilisez le fichier `reset` ci-dessous pour le compte administrateur ; pour un autre compte, l'administrateur donne un nouveau lien.

## Mot de passe administrateur oublié : le fichier reset {#fichier-reset}

Si la console répond « identifiant ou mot de passe incorrect », vérifiez d'abord l'identifiant : c'est le nom choisi à la création du compte (par exemple `marie`), **pas l'adresse e-mail**. Si le mot de passe administrateur est vraiment perdu, le fichier `reset` permet d'en choisir un nouveau sans rien perdre : les services installés, leurs données et les autres comptes sont conservés.

1. Éteignez le Pi en débranchant son alimentation, puis retirez la carte micro-SD et insérez-la dans un ordinateur.
2. Ouvrez la partition de démarrage de la carte, qui apparaît comme un disque nommé **`bootfs`**. Si l'ordinateur propose de formater la carte ou de réparer d'autres partitions, refusez : seule `bootfs` est lisible sous Windows, et c'est la bonne.
3. Créez à la racine de `bootfs` un fichier vide nommé exactement **`reset`**, sans extension. Sous Windows, affichez d'abord les extensions (Explorateur de fichiers, **Affichage > Afficher > Extensions de noms de fichiers**) : un « nouveau document texte » renommé `reset` s'appelle en réalité `reset.txt` et ne marche pas. Sous macOS ou Linux, dans un terminal : `touch /Volumes/bootfs/reset` (macOS) ou `touch /media/$USER/bootfs/reset` (Linux).
4. Éjectez proprement la carte, remettez-la dans le Pi et rebranchez son alimentation.
5. Ouvrez la console : elle affiche « Le fichier reset a été trouvé sur la carte SD ». Choisissez le nouveau mot de passe du premier compte administrateur (12 caractères au moins), puis connectez-vous avec votre identifiant et ce mot de passe. Toutes les sessions ouvertes auparavant sont fermées. Si la double authentification était activée, le code vous est encore demandé.

Le Pi efface le fichier `reset` dès qu'il l'a lu, mais garde la demande jusqu'au choix du nouveau mot de passe : un redémarrage entre-temps ne la perd pas (images construites après le 20 novembre 2026 ; avec les précédentes, il faut redéposer le fichier).

## Remettre le Pi à zéro {#remise-a-zero}

Pour repartir de la mise en route, comme au premier démarrage (par exemple avant de donner le Pi à quelqu'un d'autre), ouvrez `https://<adresse du Pi>/pi-appliance/reset-to-factory`, connecté avec un compte administrateur. **Tout est effacé, sauf le Wi-Fi de la maison** : les comptes, les services installés et toutes leurs données, le nom du Pi (il reprend son nom de départ, `pi-appliance-XXXX` : la page ouvre ensuite sa nouvelle adresse `<nom>.local`), l'adresse sur internet, tous les réglages (e-mails, alertes, sauvegardes, mises à jour) et l'historique des graphiques (processeur, mémoire, température). Rien ne pourra être récupéré. Un disque USB de sauvegarde branché n'est ni effacé ni formaté : le Pi l'oublie, et vos sauvegardes restent dessus ; un disque USB des données des services reste le disque des données, vidé de ses services ; pour les remettre, choisissez « Remettre une sauvegarde » à la mise en route, avec le mot de passe administrateur en vigueur à leur date. Il faut redonner votre mot de passe (et le code de vérification si la double authentification est activée), puis cocher « J'ai compris ce qui sera effacé ».

Mot de passe perdu : déposez d'abord le fichier `reset` (ci-dessus) ; tant que le nouveau mot de passe n'est pas choisi, la page de remise à zéro s'ouvre aussi sans mot de passe.

## Diagnostic du Pi sans écran {#diagnostic}

Si un service ou la console se comporte mal, ouvrez `https://<adresse du Pi>/pi-appliance/diagnostic` (lien « Diagnostic du Pi » dans « Mon Pi »), connecté avec un compte administrateur. La page dit si chaque programme du Pi est en marche, si l'alimentation a été trop faible, la place sur la carte SD et les dernières erreurs. Sous « Journaux à télécharger », choisissez quoi (en cas de doute, « Programmes de pi-appliance », ou « Tout, dans un fichier .zip » si la personne qui vous aide le demande) et la période, touchez **Préparer le fichier** : la page dit sa taille, puis **Télécharger** l'enregistre. Envoyez-le à la personne qui vous aide : les mots de passe et les adresses e-mail y sont masqués.

Sans compte administrateur (mot de passe perdu, compte pas encore créé) : déposez sur la partition `bootfs` de la carte SD un fichier vide nommé exactement **`diagnostic`**, comme le fichier `reset` (voir ci-dessus), puis remettez la carte et rebranchez le Pi. La page s'ouvre alors sans compte, depuis la maison, pendant 24 heures ; le bouton « Fermer l'accès sans compte » la referme plus tôt.

Si la console ne s'ouvre plus du tout (programme Traefik en panne), essayez `https://<nom du Pi>.local:8443/pi-appliance/diagnostic` : le Pi ouvre cette console de secours, qui ne montre que le diagnostic, quand Traefik ne répond plus depuis une minute et demie. Si rien ne répond, débranchez puis rebranchez l'alimentation du Pi.

Si vous avez choisi un compte et activé SSH dans les réglages de Raspberry Pi Imager, ils sont gardés : une personne à l'aise avec l'informatique peut aussi se connecter au Pi par SSH. Le Wi-Fi réglé dans Imager, lui, est ignoré : le Wi-Fi de la maison se choisit dans le portail.

## Transformer un site WordPress en fichiers Markdown {#wordpress-vers-markdown}

L'application **WordPress vers Markdown** de la marketplace transforme les articles et les pages d'un site WordPress en fichiers texte Markdown, avec leurs images : pour garder une copie de son blog, ou pour le passer dans un générateur de site comme Hugo, MkDocs ou Jekyll. Pas encore essayé sur un vrai Pi.

1. Dans votre WordPress (celui du Pi ou un autre), ouvrez **Outils → Exporter**, choisissez **Tout le contenu**, puis **Télécharger le fichier d'export** : vous obtenez un fichier `.xml`.
2. Dans la **Marketplace** de la console, installez **WordPress vers Markdown**, puis ouvrez le service (bouton **Ouvrir**). Par défaut, seules les personnes qui ont un compte sur le Pi peuvent l'ouvrir.
3. Choisissez le fichier `.xml` (40 Mo au plus), cochez les réglages voulus (télécharger les images, ranger les articles par année et par mois, mettre la date au début du nom de chaque article), puis touchez **Convertir**.
4. La page montre l'avancement. À la fin, touchez **Télécharger le fichier .zip** : chaque article y a son dossier, avec son texte (`index.md`) et ses images.

Les images sont prises sur le site WordPress d'origine, qui doit être en ligne ; celles qui n'ont pas pu être téléchargées sont listées dans le fichier `images-manquantes.txt` du `.zip`. Votre fichier reste sur le Pi : rien n'est envoyé ailleurs que les demandes d'images à votre site. Il est effacé du Pi peu après le téléchargement, et au plus tard une heure après la conversion. Une seule conversion à la fois sur le Pi. La première fois, le Pi doit avoir internet pour télécharger l'outil de conversion (quelques minutes).

## Filmer avec une caméra : Caméra et timelapse {#camera}

L'application **Caméra et timelapse** de la marketplace montre en direct la caméra du Pi (le petit module branché par une nappe) ou une webcam USB, enregistre une vidéo quand quelque chose bouge, et prend une photo toutes les quelques minutes pour en faire un film en accéléré (timelapse). Pas encore essayé sur un vrai Pi avec une caméra.

1. Branchez la caméra **avant** d'installer (le Pi éteint pour le module caméra).
2. Dans la **Marketplace**, installez **Caméra et timelapse**. Vous pouvez choisir l'intervalle des photos du timelapse (10 minutes par défaut) et la place maximale des vidéos et des photos (2 Go par défaut). La console vous demande de confirmer : le service voit et enregistre les images des caméras.
3. Notez les **deux mots de passe** affichés à la fin : identifiant `regarder` pour regarder, identifiant `admin` pour les réglages. Ils ne seront plus affichés.
4. Ouvrez le service (bouton **Ouvrir**) et connectez-vous avec `regarder`. Les vidéos et les photos d'un jour se retrouvent en touchant l'image de la caméra ; le bouton **Timelapse** des photos assemble le film en accéléré.

Une caméra branchée plus tard apparaît quand vous touchez **Redémarrer** sur la fiche du service.

**Vie privée** : les images restent sur le Pi. Par défaut, seules les personnes qui ont un compte sur la console ouvrent le service, à la maison ou depuis internet si le Pi y est ouvert ; choisissez « La maison seulement » à l'installation (ou plus tard sur sa fiche) pour ne jamais l'ouvrir depuis internet. Prévenez les personnes filmées : filmer quelqu'un sans le lui dire peut être interdit.

**Place sur la carte SD** : les vidéos sont effacées après 7 jours, les photos après 30 jours, et les plus anciennes plus tôt quand la place choisie est pleine ou qu'il reste moins de 1 Go sur le disque. Les vidéos et les photos ne sont pas dans les sauvegardes.

## Faire dépanner son Pi par Claude {#depannage-par-claude}

Pour les personnes à l'aise avec l'informatique : l'application **Claude Code** de la marketplace laisse Claude, l'assistant d'Anthropic, dépanner le Pi depuis l'application Claude de votre téléphone (ou depuis [claude.ai/code](https://claude.ai/code)), sans brancher d'ordinateur ni ouvrir de port sur la box. Pas encore essayé sur un vrai Pi.

- **Il faut un abonnement Claude** (Pro ou Max).
- **Claude aura tous les droits sur votre Pi** : il peut tout lire, tout modifier, tout effacer. Chaque action passe par votre application Claude, où vous l'acceptez ou la refusez. Seuls les administrateurs l'installent et l'ouvrent, depuis la maison.

1. Dans la **Marketplace**, installez **Claude Code** et confirmez l'avertissement.
2. Ouvrez le service (bouton **Ouvrir**) : une page noire, un terminal, s'affiche. La première fois, Claude Code y est téléchargé chez Anthropic (quelques minutes).
3. Touchez **Entrée**, choisissez votre abonnement Claude, ouvrez le lien affiché, connectez-vous à Claude, puis collez le code donné dans la page et touchez **Entrée**.
4. Claude Code pose deux questions la première fois (faire confiance au dossier, activer Remote Control) : répondez **y** (oui) aux deux.
5. Ouvrez l'application Claude : une session « Raspberry Pi <nom du Pi> » apparaît. Décrivez votre problème, Claude regarde le Pi et propose ses commandes.

Vous pouvez fermer la page du service : Claude reste en marche, et repart seul après un redémarrage du Pi. Quand vous n'en avez plus besoin, touchez **Arrêter** sur sa fiche (« Mes services ») : la connexion avec Anthropic se coupe. La connexion à votre compte Claude reste sur le Pi : elle n'est **jamais copiée dans les sauvegardes** ; sur un autre Pi, il faudra vous reconnecter.

## Domaine personnel chez OVH {#domaine-personnel-chez-ovh}

Un nom de votre domaine peut servir d'adresse sur internet à la console et aux services, par exemple `maison.exemple.fr` : la console s'ouvre alors à `https://maison.exemple.fr/pi-appliance/` et chaque service à `https://maison.exemple.fr/<service>/`, avec un certificat de sécurité obtenu par le Pi. Une seule entrée est à créer chez OVH ; le Pi ne reçoit jamais de mot de passe ni de clé de votre compte OVH. Pas encore essayé sur un vrai Pi.

**Pour l'instant :** les adresses `<nom>.pi-appliance.com` ne sont pas encore ouvertes (la tour de contrôle pi-appliance, le service du projet qui les tient à jour, n'est pas encore en ligne). D'ici là, seule l'entrée **A** ci-dessous (adresse IP de la box) est possible ; elle cesse de marcher si l'adresse IP de votre box change.

### Chez OVH

1. Choisissez un sous-domaine de votre domaine, par exemple `maison.exemple.fr`. C'est préférable au domaine seul (`exemple.fr`), où un alias ne peut pas être créé.
2. Dans l'espace client OVH, ouvrez **Noms de domaine**, votre domaine, onglet **Zone DNS**, puis **Ajouter une entrée** :
   - si vous avez une adresse pi-appliance.com (carte « Votre adresse pi-appliance.com » de la console) : une entrée **CNAME**, sous-domaine `maison`, cible `<nom>.pi-appliance.com.` (avec le point final), par exemple `maison.exemple.fr. CNAME monpi.pi-appliance.com.` ; elle suit l'adresse de votre box sans rien changer chez OVH ;
   - sinon : une entrée **A**, sous-domaine `maison`, cible l'adresse IP publique de votre box (la console la montre dans « Accès depuis internet », **Tester l'accès depuis internet**).
3. Ne remplacez pas les serveurs DNS du domaine et ne modifiez pas ses autres entrées, notamment celles du site web ou des e-mails. N'utilisez pas la redirection web d'OVH à la place de l'entrée DNS, et ne créez pas d'entrée par service : les services s'ouvrent sous la même adresse.
4. La nouvelle entrée peut mettre jusqu'à quelques heures à être connue partout.

### Dans la console pi-appliance

1. Dans « Adresse sur internet », carte « Console sur internet », tapez le nom choisi dans **Votre adresse personnelle** (`maison.exemple.fr`) et touchez **Enregistrer l'adresse**. La carte rappelle l'entrée à créer chez OVH.
2. Faites suivre les ports **80** et **443** de la box vers le Pi (voir [Ouvrir les ports de la box](#ouvrir-les-ports)) : c'est ce qui permet au Pi d'obtenir le certificat de l'adresse.
3. Pour administrer le Pi depuis internet, touchez **Ouvrir la console sur internet** (voir [Administrer le Pi depuis internet](#console-sur-internet)). Les services marqués « Tout le monde, sur internet » s'ouvrent sous cette adresse même console fermée (voir [Ouvrir ses services depuis internet](#services-sur-internet)).
4. Vérifiez depuis un téléphone en 4G, Wi-Fi coupé : `https://maison.exemple.fr/pi-appliance/` doit s'ouvrir avec un cadenas, sans alerte de sécurité.

Pour retirer l'adresse : **Retirer l'adresse** dans la carte, puis supprimez l'entrée chez OVH.

## Lancer la console depuis les sources {#depuis-les-sources}

Cette procédure est destinée aux contributeurs, pas à l'installation d'une appliance. Elle nécessite Go 1.26 ou plus. Docker et Docker Compose sont nécessaires pour installer des services depuis la console.

À la racine du dépôt :

```shell
go test ./...
go run ./cmd/pi-appliance -data ./tmp
```

Ouvrir ensuite **http://localhost:8080/pi-appliance/** dans le navigateur et créer le compte administrateur. Les données de cette instance de développement sont écrites dans `./tmp`.

Pour construire l'image système, utiliser le workflow [Image](https://github.com/gmoulard/pi-appliance/actions/workflows/image.yml). Il est réservé aux essais et à la contribution tant que les tests sur un vrai Pi ne sont pas terminés.

## Pour aller plus loin {#pour-aller-plus-loin}

- [Questions fréquentes](faq.html) : les réponses courtes, avec le lien vers la bonne section de ce guide.
- [Captures d'écran](captures.html) : la console, sur téléphone et sur ordinateur.
- [Installer le socle sans l'image](installation.html) : Docker, Traefik, console et services systemd sur un Raspberry Pi OS existant.
- [Essais avec plusieurs Pi](essais-plusieurs-pi.html) : procédure technique pour essayer plusieurs Pi dans une maison, et des Pi dans d'autres maisons joints depuis internet.
- [Marketplace](marketplace.html) : catalogue actuel, applications envisagées et guide de contribution.
- [Spécification](specification.html) : fonctionnement visé par le projet.
- [Avancement](todo/TODO.html) : fonctions réalisées et essais restants.
- [Code source](https://github.com/gmoulard/pi-appliance) : dépôt et workflows.
