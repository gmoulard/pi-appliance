---
title: Claude Code
---

# Claude Code

| Fiche | |
|---|---|
| Catégorie | Administration |
| État | bêta, à tester |
| Licence | Propriétaire (Anthropic) |
| Mémoire conseillée | 512 Mo |
| Place sur le disque | 1024 Mo |
| Nom proposé à l'installation | `claude` |
| Qui peut l'ouvrir, par défaut | les administrateurs du Pi, à la maison seulement (non modifiable) |
| Compte | votre compte de la console, sans autre mot de passe |

## Ce que c'est

Laissez Claude, l'assistant d'Anthropic, dépanner le Pi depuis l'application Claude de votre téléphone ou depuis claude.ai/code, sans brancher d'ordinateur ni ouvrir de port sur la box. Il faut un abonnement Claude (Pro ou Max).

**Claude aura tous les droits sur votre Pi** : chaque action passe par votre application Claude, où vous l'acceptez ou la refusez.

## Installer

1. Dans la console du Pi (`/pi-appliance`), connectez-vous avec un compte **administrateur**, puis touchez **Marketplace**.
2. Sur la carte **Claude Code**, touchez **Installer**.
3. Gardez le nom proposé (`claude`) ou choisissez-en un autre, en minuscules : c'est le nom du service dans la console.
4. Touchez **Installer**. Le premier téléchargement peut prendre plusieurs minutes ; la console montre l'avancement étape par étape.
5. Confirmez l'avertissement : Claude aura tous les droits sur le Pi.

## Administrer

- Le service a sa **fiche** dans « Mes services » de la console : **Ouvrir**, **Arrêter**, **Démarrer**, **Redémarrer**.
- **Mettre à jour** apparaît quand une nouvelle version est disponible (« Nouvelle version disponible ») ; en cas d'échec, l'ancienne version revient.
- Touchez **Arrêter** quand vous n'en avez plus besoin : la connexion avec Anthropic se coupe.
- La connexion à votre compte Claude reste sur le Pi et n'est jamais copiée dans les sauvegardes.
- **Désinstaller** demande si vous gardez ses données pour une prochaine installation.

## Utiliser

1. Touchez **Ouvrir** : un terminal s'affiche. La première fois, Claude Code y est téléchargé chez Anthropic (quelques minutes).
2. Touchez **Entrée**, choisissez votre abonnement, ouvrez le lien affiché, connectez-vous, collez le code donné, puis **Entrée**.
3. Répondez **y** aux deux questions de la première fois.
4. Dans l'application Claude, ouvrez la session « Raspberry Pi <nom du Pi> » et décrivez votre problème.

Voir aussi [Faire dépanner son Pi par Claude](../guide-utilisateur.html#depannage-par-claude).

## Questions fréquentes

**Puis-je fermer la page ?**

Oui : Claude reste en marche et repart seul après un redémarrage du Pi.

**Est-ce un logiciel libre ?**

Non : Claude Code est un logiciel d'Anthropic, téléchargé chez Anthropic au premier démarrage, pas fourni par pi-appliance.

**Le service ne s'ouvre pas, que faire ?**

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, le [diagnostic du Pi](../guide-utilisateur.html#diagnostic) dit ce qui ne va pas.

## Liens

- [Claude Code (Anthropic)](https://www.anthropic.com/claude-code)
- [ttyd (le terminal dans le navigateur)](https://github.com/tsl0922/ttyd)
- [Manifeste du service dans le dépôt pi-appliance](https://github.com/gmoulard/pi-appliance/blob/main/marketplace/claude-code/compose.yaml)
