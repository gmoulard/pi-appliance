# TODO-3.19 — Zone DNS `pi-appliance.com` chez OVH (demande de l'utilisateur du 2026-11-26). **Fait le 2026-12-04** (documentation ; ligne « Services hors du dépôt » du `CLAUDE.md` passée à OVH) …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-21
- **Dépend de** : aucune

## Objectif

Zone DNS `pi-appliance.com` chez OVH (demande de l'utilisateur du 2026-11-26). **Fait le 2026-12-04** (documentation ; ligne « Services hors du dépôt » du `CLAUDE.md` passée à OVH, demande de l'utilisateur) : [Environnement](../../environnement.md) décrit la zone chez OVH (serveurs de noms, état du 2026-12-02) ; l'identifiant de la zone Route 53 n'y reste que pour sa suppression (étape 4) ; exemple de l'AWS CLI sans Route 53. Reste, à faire par l'utilisateur : « Enforce HTTPS » de `app` dans GitHub Pages ; vérifier les entrées DKIM d'Amazon SES ; créer `vdl`, `envoi`, `adresses`, `stats` quand leurs services seront installés ; supprimer la zone Route 53 plus tard, avec la revue du compte AWS (choix de l'utilisateur du 2026-12-04). Pas de vérification DNS dans la session du 2026-12-04 (DNS sur HTTPS refusé par le réseau de la session). **Constat du 2026-12-02** (lecture seule : DNS sur HTTPS, RDAP du registre, curl) : délégation faite au registre (DNS17 et NS17.OVH.NET depuis le 2026-11-25, DNSSEC actif) et chez les résolveurs, plus aucun serveur AWS ; racine, `www`, SPF et DMARC en place ; `app` répond en HTTPS (certificat Let's Encrypt) mais `http://app` ne renvoie pas vers https (« Enforce HTTPS » à cocher) ; entrées DKIM d'Amazon SES présentes sous `_domainkey` mais non vérifiées ; `vdl`, `envoi`, `adresses` et `stats` absents. Pas terminé. **Constat du 2026-11-30** : serveurs de noms d'OVH en service (`dns17.ovh.net`, `ns17.ovh.net`), `www` en place (`CNAME gmoulard.github.io.`), mais **`app` absent** (NXDOMAIN) : le code QR de « Mon Pi » et l'adresse provisoire `gmoulard.github.io/pi-appliance-pwa/` (renvoyée vers `app.pi-appliance.com` par GitHub Pages) mènent à une page morte ; entrée `app` `CNAME gmoulard.github.io.` créée chez OVH par l'utilisateur le 2026-11-30 (vérifiée : `http://app.pi-appliance.com/` répond) ; reste le certificat HTTPS de GitHub Pages, puis « Enforce HTTPS ». Tranché le 2026-11-26 : la zone passe d'AWS Route 53 chez OVH ; Route 53 est retiré du code (TODO-3.20), de la documentation et du CLAUDE.md. Enregistrements à reprendre : `www` (site), `app` (application mobile, dépôt pi-appliance-pwa, dont le CLAUDE.md cite aussi Route 53 : à changer dans ce dépôt-là), `adresses`, `envoi`, `stats`, ceux d'Amazon SES (DKIM, SPF, DMARC) et les adresses `<nom>` déjà réservées. Clés de l'API OVH dans les secrets GitHub Actions `OVH_Application_name`, `OVH_Application_key`, `OVH_Application_secret`, `OVH_Consumer_Key`, jamais dans le dépôt ni sur les Pi des utilisateurs. Tranché le 2026-11-26 : les entrées DKIM et DMARC d'Amazon SES et le compte AWS sont à revoir plus tard, après le passage de la zone chez OVH ; d'ici là rien n'est supprimé (entrées recréées telles quelles chez OVH, compte AWS gardé).

## Critères d'acceptation

`dig NS pi-appliance.com` donne les serveurs d'OVH ; www.pi-appliance.com et app.pi-appliance.com ouverts en HTTPS ; e-mails d'Amazon SES toujours signés DKIM ; `docs/environnement.md`, CLAUDE.md et spécification (7.1, 10.1, 10.2, 12) sans Route 53 (le paquet `internal/sigv4` reste pour les stockages compatibles S3) ; zone Route 53 supprimée par l'utilisateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Workflow « OVH » (`.github/workflows/ovh.yml`, à la demande, 2026-11-26) : « verifier » lit les droits des clés `OVH_*`, la zone et les serveurs annoncés ; « dynhost » crée ou met à jour l'entrée DynHost `<nom>.pi-appliance.com` (demande de l'utilisateur du 2026-11-26 : `vdl.pi-appliance.com`, adresse reprise de `vdl.moulard.org`). Reste : la délégation de la zone à OVH (serveurs annoncés), puis l'envoi par le service d'adresses (TODO-3.20).
- [~] Étapes du passage écrites dans [environnement](../../environnement.md#passage-chez-ovh-todo-319) (2026-11-26) : enregistrements à recréer, vérification par le workflow, délégation, suppression de la zone Route 53. Reste, à faire par l'utilisateur : workflow « OVH » réussi avec les secrets `OVH_*` (environnement GitHub « OVH »), enregistrements recréés, délégation, vérifications, zone Route 53 supprimée ; CLAUDE.md et `docs/environnement.md` à remettre sans Route 53 une fois la délégation faite.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
