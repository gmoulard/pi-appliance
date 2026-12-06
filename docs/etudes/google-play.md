# Publier pi-appliance sur Google Play

Mode d'emploi de TODO-5.48 (demande de l'utilisateur du 2026-12-06). **Aucun secret ici.**

| Quoi | Valeur |
|------|--------|
| Identifiant (« package ») | `com.pi_appliance.app` (déjà dans `mobile/android/app/build.gradle.kts`) |
| Fichier à envoyer | l'AAB signé `pi-appliance-<version>-build<n>.aab`, produit par le workflow « Application mobile » (artefact `…-android`, secrets `ANDROID_KEYSTORE…`) |
| Nom | pi-appliance |
| Prix | gratuit, sans achat ni publicité |
| Langue principale | français |
| Catégorie | Outils |

## 1. Compte développeur

[Play Console](https://play.google.com/console/signup) : compte Google, 25 $ une seule fois, type « personnel » ou « organisation » (une organisation demande un numéro D-U-N-S). Vérification d'identité (pièce, parfois plusieurs jours). Un compte personnel créé après novembre 2023 doit faire un **test fermé de 12 testeurs pendant 14 jours** avant la production.

## 2. Créer l'application

« Créer une application » : nom `pi-appliance`, français, Application, Gratuite, cocher les déclarations. Puis « Intégrité de l'application » : laisser **Play App Signing** activé. La clé du dépôt (empreinte dans TODO-5.31) devient la **clé d'envoi** ; Google garde la clé de signature réelle : l'ajouter ensuite à `docs/.well-known/assetlinks.json` (empreinte de « Signature de l'application » de la Play Console), en gardant l'ancienne, sans quoi les liens d'application ne se vérifient plus pour les installations du Play Store.

## 3. Contenu de la fiche

Images (préparées le 2026-12-06 à partir du symbole « La maison », à envoyer dans « Fiche Play Store principale ») :

- icône 512 × 512 : [icone-512.png](google-play-images/icone-512.png) ;
- image de présentation 1024 × 500 : [presentation-1024x500.png](google-play-images/presentation-1024x500.png) ;
- 5 captures d'écran de téléphone (923 × 1780, barres d'état et de navigation retirées pour rester sous le rapport 2:1 exigé), dans l'ordre : [Mes Pi](google-play-images/captures/1-mes-pi.png), [Ajouter un Pi](google-play-images/captures/2-ajouter-un-pi.png), [Installer un Pi](google-play-images/captures/3-installer-un-pi.png), [la console](google-play-images/captures/4-console.png), [Pi de la maison](google-play-images/captures/5-pi-de-la-maison.png).

Textes :

- **Nom** : pi-appliance
- **Description courte** (80 caractères sur 80) : Installez vos Raspberry Pi et ouvrez-les sans mot de passe, depuis le téléphone.
- **Description détaillée** (1303 caractères sur 4000) :

```
pi-appliance transforme un Raspberry Pi en petit serveur pour la maison : vos fichiers, vos sites, vos services, sans ligne de commande. Cette application l'accompagne sur votre téléphone.

Installer un nouveau Pi
Branchez le Pi : l'application rejoint elle-même son Wi-Fi de configuration, sans passer par les réglages du téléphone, puis ouvre l'assistant de mise en route.

Retrouver vos Pi
Ajoutez un Pi déjà installé en scannant le code QR de sa console (carte « Application mobile » de « Mon Pi »), en les cherchant sur le réseau de la maison ou en tapant son adresse. L'application garde le nom et l'adresse de chaque Pi, à la maison comme sur internet, et essaie l'autre quand l'une ne répond pas.

Ouvrir sans mot de passe
Une fois le téléphone appairé, une clé gardée par la puce de sécurité du téléphone remplace le mot de passe. Elle ne quitte jamais l'appareil.

Ouvrir la console et les services
La console du Pi et vos services (Nextcloud, site web…) s'ouvrent dans l'application. Elle indique si le Pi répond à la maison ou sur internet.

Respect de la vie privée
Aucun compte, aucune publicité, aucun traceur : tout reste sur votre téléphone. L'application ne parle qu'à vos propres Pi.

Il faut un Raspberry Pi avec pi-appliance, logiciel libre et gratuit : https://www.pi-appliance.com
```

- **Site** `https://www.pi-appliance.com/app/`, e-mail de contact public `guillaume@moulard.org`, **politique de confidentialité** `https://www.pi-appliance.com/app/confidentialite.html` (déjà saisie).
- **Catégorie** : Outils.

## 4. Déclarations

- **Sécurité des données** : aucune donnée collectée ni partagée (l'application ne parle qu'aux Pi de la personne ; clé gardée dans l'Android Keystore).
- **Classification du contenu** : questionnaire, résultat « Tous publics ».
- **Public cible** : 18 ans et plus (évite les règles « enfants »).
- **Autorisations** : `FOREGROUND_SERVICE_CONNECTED_DEVICE` demande une déclaration (suivi de l'installation d'un Pi) ; Wi-Fi (`CHANGE_WIFI_STATE`, `CHANGE_NETWORK_STATE`) : expliquer qu'elle rejoint le Wi-Fi de configuration du Pi.
- **Accès à l'application** : aucune connexion exigée ; fournir une vidéo ou des notes (il faut un Pi).

## 5. Envoi du fichier AAB en test fermé

1. **Récupérer l'AAB signé** : le workflow « Application mobile » le range dans l'artefact `pi-appliance-<version>-build<n>-android` de l'exécution (APK d'essai, APK signé et AAB signé, conservé 90 jours ; le dernier : 2.2.0, build 1045, exécution 47294006792). Pour le télécharger, dans un dossier vide :

   ```
   gh run download 47294006792 -R gmoulard/pi-appliance -n pi-appliance-2.2.0-build1045-android
   ```

   Un nouvel AAB : onglet « Actions », « Application mobile », « Run workflow » sur `main`, puis `gh run list --workflow mobile.yml`. Chaque exécution a un numéro de build plus grand (`MOBILE_NUMERO_DEPART` + numéro d'exécution) : Google refuse deux fois le même.
2. **Play Console** : pi-appliance, « Test et publication », « Tests », « Test fermé », « Créer un test » (piste « Test fermé »), puis « Créer une version ».
3. **Intégrité de l'appli** : accepter Play App Signing. L'AAB est signé par la clé du dépôt, qui devient la clé d'envoi ; Google signe ensuite avec sa propre clé.
4. **Importer** le fichier `.aab`, nom de version `2.2.0`, notes de version en français (« Première version de test »), « Enregistrer », « Examiner la version », « Lancer le déploiement ».
5. **Testeurs** : onglet « Testeurs », créer une liste d'adresses Gmail (12 au moins, qui doivent rester inscrits 14 jours de suite), copier le lien d'inscription, le leur envoyer. Chaque testeur ouvre le lien, accepte, puis installe l'application depuis le Play Store.
6. **Après 14 jours** avec 12 testeurs : « Demander l'accès à la production » sur le tableau de bord, répondre aux questions, puis créer la version de production avec le même AAB ou un plus récent.
7. **Liens d'application** : une fois Play App Signing actif, « Intégrité de l'appli », « Signature de l'application », copier l'empreinte SHA-256 et l'ajouter à `docs/.well-known/assetlinks.json` en gardant celle de la clé d'envoi.

L'APK du site et l'application du Play Store ont des signatures différentes : un téléphone qui a l'un doit désinstaller avant d'installer l'autre.
