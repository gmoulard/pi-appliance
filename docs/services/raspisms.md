---
title: RaspiSMS
---

# RaspiSMS

| Fiche | |
|---|---|
| Catégorie | Communication |
| État | bêta, à tester |
| Licence | GPL-3.0-or-later |
| Mémoire conseillée | 768 Mo |
| Place sur le disque | 1536 Mo |
| Nom proposé à l'installation | `sms` |
| Qui peut l'ouvrir, par défaut | « Sur internet, avec un compte » |
| Compte | son propre compte, créé par la console |

## Ce que c'est

Envoyez et recevez des SMS depuis le navigateur : messages programmés, contacts et groupes, réponses. Les SMS partent par un fournisseur (OVH, Twilio…, qui les facture) ou par un téléphone Android qui sert de relais.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **RaspiSMS**, touchez **Installer**.
3. Gardez le nom proposé (`sms`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console et dans son adresse (`https://<adresse du Pi>/sms/` depuis internet).
4. Choisissez **Qui peut l'ouvrir** : par défaut « Sur internet, avec un compte ». Vous pourrez le changer plus tard sur la fiche du service.
5. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.

La console choisit elle-même au hasard : « Mot de passe de l'administrateur de RaspiSMS (adresse e-mail admin@pi-appliance.local) ». Vous le retrouvez dans **Réglages avancés**, partie **Compte de l'application** (voir le [guide](../guide-utilisateur.html#mots-de-passe-des-applications)).

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- **Qui peut l'ouvrir** se change sur la fiche ; le service redémarre quelques secondes (voir [Ouvrir ses services depuis internet](../guide-utilisateur.html#services-sur-internet)).
- **Réglages avancés**, partie **Compte de l'application** : identifiant et mot de passe de l'application, à afficher, copier ou changer.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

Touchez **Ouvrir**, connectez-vous avec l'adresse `admin@pi-appliance.local` et le mot de passe de **Réglages avancés**. Ajoutez d'abord un **téléphone** (le fournisseur ou le relais Android), puis vos contacts, et envoyez un premier SMS.

## Questions fréquentes

**Les SMS sont-ils gratuits ?**

Par un fournisseur, chaque SMS est facturé par lui ; par un téléphone Android relais, c'est le forfait de ce téléphone.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Site de RaspiSMS](https://raspisms.fr/)
- [Documentation de RaspiSMS](https://documentation.raspisms.fr/)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/raspisms/compose.yaml)
