# TODO-2.52 — Remise à zéro de l'installation depuis l'adresse `https://<adresse du Pi>/pi-appliance/reset-to-factory` : retour au premier démarrage (comptes, réglages, assistant) …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-4
- **Dépend de** : aucune

## Objectif

Remise à zéro de l'installation depuis l'adresse `https://<adresse du Pi>/pi-appliance/reset-to-factory` : retour au premier démarrage (comptes, réglages, assistant), avec confirmation claire de ce qui sera effacé. Sans protection, toute personne du réseau de la maison effacerait le Pi : réserver la page à un administrateur connecté, ou à la présence du fichier `reset` sur la carte SD (8.5). Tranché le 2026-11-26 : elle efface tout sauf le réseau Wi-Fi ; l'autorisation ne change pas (administrateur connecté qui redonne son mot de passe, ou fichier `reset`) ; la confirmation dit ce qui sera effacé et que seul le Wi-Fi est gardé ; un disque USB de sauvegarde branché n'est jamais formaté ni effacé, seulement oublié. Réalisé le 2026-11-26 (spécification 8.5, guide « Remettre le Pi à zéro », `internal/console/factory.go`) : services et leurs données toujours effacés (PostgreSQL en dernier), nom de départ repris (`network.sh name-default`, `name.sh default`), adresse pi-appliance.com libérée, console sur internet, accès direct par la box, alertes, canal des mises à jour, accès à Cockpit, réglages et clé des sauvegardes effacés, disque de sauvegarde oublié (`backup-disk.sh forget`, démonté et retiré de `/etc/fstab`), console redémarrée ; refusée pendant une sauvegarde ; textes en 12 langues ; tests Go et scripts (`backup-disk-test.sh`). Tranché le 2026-11-26 : le disque de sauvegarde reste intact, sauvegardes comprises (déjà le cas) ; le disque des données des services reste le disque des données (déjà le cas) ; l'historique des mesures (processeur, mémoire, température) est effacé aussi : fait le 2026-11-26 (`metrics.History.Clear`, fichier `history.json` supprimé ; tests Go `TestClear`, `TestFactoryResetErasesAllButWiFi` ; texte de la confirmation en 12 langues). À vérifier sur un vrai Pi (disque démonté sans être effacé, graphiques vides après la remise à zéro, nouveau nom `<nom>.local`, redémarrage).

## Critères d'acceptation

essai réussi sur un vrai Pi : remise à zéro depuis la console et pendant un `reset`, retour à l'assistant, réseau, nom, sauvegardes et services gardés comme annoncé.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
