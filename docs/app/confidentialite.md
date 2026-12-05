# Politique de confidentialité de l'application pi-appliance

Dernière mise à jour : 6 décembre 2026. Application concernée : pi-appliance pour Android et iPhone (identifiant `com.pi_appliance.app`).

**En une phrase : l'application ne collecte rien sur vous.** Elle n'a ni compte, ni serveur, ni publicité, ni outil de statistiques ou de rapport de plantage, et ne vend ni ne partage aucune donnée.

## Ce que l'application garde sur votre téléphone

Ces informations restent sur le téléphone et n'en sortent jamais vers nous ni vers un tiers :

- la liste de vos Pi (nom, identifiant, adresses dans la maison et sur internet) ;
- une clé qui prouve à votre Pi que le téléphone est le vôtre. Elle est créée et gardée par le système (Android Keystore, Secure Enclave sur iPhone) et ne peut pas être copiée ;
- les certificats de vos Pi, pour reconnaître chacun d'eux.

Désinstaller l'application, ou toucher « Désappairer » ou « Retirer de la liste », efface ces informations du téléphone.

## Avec qui l'application échange

- **Vos propres Pi**, à la maison ou par leur adresse sur internet : pour afficher leur console, leurs services et les mettre à jour. Ces échanges ne passent par aucun serveur du projet.
- **Rien d'autre.** L'application ne contacte aucun serveur de pi-appliance, d'analyse ou de publicité. Le site www.pi-appliance.com, où l'on télécharge l'application, n'est pas contacté par l'application.

## Autorisations demandées

| Autorisation | À quoi elle sert |
|--------------|------------------|
| Appareil photo | Lire le code QR de la carte « Application mobile » de « Mon Pi ». L'image est analysée sur le téléphone et n'est ni gardée ni envoyée. |
| Réseau et Wi-Fi | Rejoindre le Wi-Fi de configuration d'un nouveau Pi (« pi-appliance-… »), chercher les Pi sur le réseau de la maison et leur parler. |
| Notifications et service au premier plan | Suivre l'installation d'un nouveau Pi pendant que l'application est en arrière-plan. |

## Bibliothèques de Google

La lecture du code QR utilise la bibliothèque ML Kit de Google, qui travaille sur le téléphone. L'application elle-même n'envoie aucune donnée à Google.

## Enfants

L'application s'adresse aux personnes qui installent un Raspberry Pi chez elles. Elle ne collecte aucune donnée, y compris sur les enfants.

## Changements et contact

Si cette politique change, la nouvelle version remplace celle-ci sur cette page, avec sa date. Une question : guillaume@moulard.org. Le code de l'application est public : dossier [`mobile/`](https://github.com/gmoulard/pi-appliance/tree/main/mobile) du dépôt.
