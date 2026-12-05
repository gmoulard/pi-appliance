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

- **Description courte** (80 caractères) : « Installez et retrouvez vos Raspberry Pi pi-appliance, sans mot de passe. »
- **Description longue** : reprendre « Ce qu'elle fait » de `docs/app/index.md`.
- **Icône 512 × 512**, **image de présentation 1024 × 500**, au moins 2 captures de téléphone.
- **Site** `https://www.pi-appliance.com/app/`, e-mail de contact, **politique de confidentialité** : URL obligatoire (voir TODO-5.48 : page à écrire).

## 4. Déclarations

- **Sécurité des données** : aucune donnée collectée ni partagée (l'application ne parle qu'aux Pi de la personne ; clé gardée dans l'Android Keystore).
- **Classification du contenu** : questionnaire, résultat « Tous publics ».
- **Public cible** : 18 ans et plus (évite les règles « enfants »).
- **Autorisations** : `FOREGROUND_SERVICE_CONNECTED_DEVICE` demande une déclaration (suivi de l'installation d'un Pi) ; Wi-Fi (`CHANGE_WIFI_STATE`, `CHANGE_NETWORK_STATE`) : expliquer qu'elle rejoint le Wi-Fi de configuration du Pi.
- **Accès à l'application** : aucune connexion exigée ; fournir une vidéo ou des notes (il faut un Pi).

## 5. Envoi

« Test » → « Test fermé » → créer la version, envoyer l'AAB, ajouter les testeurs, lancer. Après 14 jours et 12 testeurs : « Demander l'accès à la production », puis version de production (relecture de quelques jours).
