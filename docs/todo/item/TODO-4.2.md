# TODO-4.2 — Alertes par e-mail, désactivables par type (8.6), par le SMTP du Pi (TODO-3.16)

- **Section du TODO** : 4. Étape 3 — Le reste
- **Lot** : LOT-16
- **Dépend de** : TODO-3.16

## Objectif

Alertes par e-mail, désactivables par type (8.6), par le SMTP du Pi (TODO-3.16). Réalisé le 2026-11-24 (`internal/alerts`, `internal/console/alerts.go`, carte « Alertes par e-mail » de « Mon Pi », API `api/alerts`) : disque presque plein (carte SD, disque USB, 90 %), service rouge plus de 10 minutes sans avoir été arrêté exprès, sous-tension (une fois par démarrage), sauvegarde de la nuit en échec, correctifs de sécurité en attente, certificat Let's Encrypt qui expire dans moins de 14 jours ; aux administrateurs dont l'adresse est vérifiée ; un e-mail par type et par jour au plus, puis « retour à la normale » ; textes de la console en 12 langues, e-mails en français et en anglais ; tests Go (`internal/alerts`, faux SMTP dans `internal/mail`) ; carte essayée dans Chromium (fr, de, ar). À vérifier sur un vrai Pi. Tranché le 2026-11-26 : alertes « compte créé ou supprimé » et « mot de passe changé » envoyées tout de suite, à chaque fois, aux autres administrateurs et à la personne concernée, pas à l'auteur du changement. Réalisé le 2026-11-26 (`internal/alerts/events.go`, appels dans `internal/console/accounts.go`, `recovery.go`, `console.go`) : création et suppression d'un compte dans « Comptes », mot de passe changé dans « Mon compte », par le lien « Mot de passe oublié » ou par le fichier `reset` ; types `account` et `password` dans la carte, textes en 12 langues, e-mails en français et en anglais ; tests Go (`internal/alerts`, `internal/console`). Tranché le 2026-11-26 : l'alerte « mot de passe changé » part toujours au titulaire du compte, même s'il l'a changé lui-même (protection en cas de vol du compte) ; les autres règles restent (autres administrateurs, pas l'auteur pour les autres alertes). Fait le 2026-11-26 (`internal/alerts/events.go` ; tests Go `TestNotifyEveryTimeButNotTheAuthor`, `TestAccountAlerts`). À vérifier sur un vrai Pi. Pas encore : appliance injoignable depuis internet, connexion inhabituelle (8.6).

## Critères d'acceptation

essai réussi sur un vrai Pi : alerte reçue par e-mail pour chaque type (disque plein, service en panne, correctif de sécurité), chaque type désactivable.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
