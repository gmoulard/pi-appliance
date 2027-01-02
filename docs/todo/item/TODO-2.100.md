# TODO-2.100 — Relais d'e-mails : transmettre le message entier du service au lieu de le réécrire (demande de l'utilisateur du 2026-12-03, constatée sur les e-mails de NautiLink)

- **Section du TODO** : 2. Étape 1 — Local / Marketplace (6)
- **Lot** : LOT-11
- **Dépend de** : TODO-2.74

## Objectif

Relais d'e-mails : transmettre le message entier du service au lieu de le réécrire (demande de l'utilisateur du 2026-12-03, constatée sur les e-mails de NautiLink). Aujourd'hui `parseMessage` (`internal/relay/relay.go`) ne garde que le sujet et la partie `text/plain`, puis renvoie un nouveau message en texte brut, avec l'expéditeur de la console (« <service> (pi-appliance) <adresse du SMTP de la console> ») et `Auto-Submitted: auto-generated` : la version HTML, les images jointes (logo en `cid:`) et la mise en page sont perdues. Le relais garde ses contrôles (service reconnu, case « Envoi d'e-mails », limite d'envoi) et remplace seulement ce qu'il faut pour être accepté par le SMTP de la console (enveloppe, `From:` si le domaine diffère, éventuellement `Reply-To:` avec l'expéditeur choisi par le service). Demande une version de la console. **Fait le 2026-12-04** (spécification 6.4) : le relais transmet le message tel quel (`relay.Sender.SendService(service, to, message)`, plus de `parseMessage`) ; `mail.ServiceMessage` remplace `From:`, retire les en-têtes de transport (`Received`, `Bcc`, `Return-Path`, DKIM, ARC…), ajoute `Reply-To:` (expéditeur du service sur internet), `Date`, `Message-ID` et `Auto-Submitted` s'ils manquent ; 10 Mo au plus, annoncé par `SIZE`, refus 552 « message trop gros : 10 Mo au plus, images comprises » ; même limite d'envoi par service (`reserve`). `KindService` retiré. Tests `TestRelayMultipart` (texte, HTML, image `multipart/related` transmis à l'octet près), `TestRelayTooBig`, `TestSMTPSendServiceMessage`. Reste : sur un vrai Pi, un e-mail de NautiLink reçu mis en page dans une vraie boîte, hors des indésirables ; version de la console à sortir.

## Critères d'acceptation

tests Go avec un message `multipart/alternative` (texte, HTML, image `multipart/related`) transmis sans perte de ses parties ; message trop gros refusé avec une réponse claire ; spécification 6.4 mise à jour ; sur un vrai Pi, un e-mail de NautiLink reçu mis en page (logo, couleurs) dans une vraie boîte, hors des indésirables (SPF, DKIM, DMARC du SMTP de la console).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
