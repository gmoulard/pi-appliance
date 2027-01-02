# TODO-3.16 — Envoi des e-mails par SMTP sur chaque Pi (10.2 ; choix de l'utilisateur du 2026-11-22, à la place du service TODO-3.6, retiré le 2026-11-26 : seule voie d'envoi des e-mails)

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-13
- **Dépend de** : aucune

## Objectif

Envoi des e-mails par SMTP sur chaque Pi (10.2 ; choix de l'utilisateur du 2026-11-22, à la place du service TODO-3.6, retiré le 2026-11-26 : seule voie d'envoi des e-mails). Réalisé : carte « Envoi des e-mails » (administrateur) : serveur, port, sécurité STARTTLS ou TLS (jamais en clair), identifiant, mot de passe, adresse d'expédition, bouton « Envoyer un e-mail d'essai », aide pour Gmail (mot de passe d'application), OVH, Free et Orange ; bouton d'essai toujours visible, qui essaie les réglages tapés et les enregistre « vérifiés » s'il part, messages dans la carte, autres cartes mises à jour sans recharger, invitation qui dit pourquoi l'e-mail n'est pas parti avec un bouton « Envoyer le lien par e-mail » (demandes de l'utilisateur du 2026-11-25 : bouton absent et champs vides au rechargement, car l'erreur d'enregistrement s'affichait hors de vue) ; réglage dans `<données>/smtp.json` (droits 600, mot de passe jamais renvoyé par l'API ni journalisé, sauvegardé seulement dans la configuration chiffrée), changé depuis la maison ou, depuis internet, avec mot de passe et code de double authentification (choix de l'utilisateur du 2026-11-25), effacé par la remise à zéro ; invitations, « mot de passe oublié », codes de vérification et de connexion passent par lui ; 60 e-mails par heure au plus. Bibliothèque standard de Go (`net/smtp`, `crypto/tls`), tests avec un faux serveur SMTP local (`internal/mail/smtp_test.go`). `pia mail` (réglage, essai, effacement) et `pia user edit --email`, bouton « Changer l'adresse e-mail » dans « Comptes » ; depuis internet, réglage sans double authentification exigée (demandes de l'utilisateur du 2026-11-25).

## Critères d'acceptation

sur un vrai Pi, e-mail d'essai reçu avec Gmail (mot de passe d'application) et au moins un autre fournisseur (OVH, Free ou Orange), puis une invitation et un « mot de passe oublié » reçus ; message clair avec un mauvais mot de passe. Réglage incomplet : la carte dit quoi corriger ; essai réussi : « Vérifié le … », réglage toujours là après rechargement, « Mon compte » propose de vérifier l'adresse.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [ ] À revoir par l'utilisateur (repris de TODO-3.6, retiré) : la double authentification n'est pas retirée par le lien « mot de passe oublié » (8.5) ; messages seulement en français et en anglais.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
