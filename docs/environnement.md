# Environnement du projet

Les services hors du dépôt dont dépend pi-appliance, et comment y accéder. Ce fichier est publié sur le site : **aucun secret ici** (identifiants, clés, jetons, numéros de compte).

## Domaine `pi-appliance.com`

Clés de l'API OVH à créer ou à refaire : [clefOVH.md](clefOVH.md).

- **DNS** : zone chez **OVH** (tranché le 2026-11-26, TODO-3.19), serveurs de noms `dns17.ovh.net` et `ns17.ovh.net` (délégation au registre depuis le 2026-11-25, DNSSEC actif ; plus aucun serveur AWS chez les résolveurs, constat du 2026-12-02). Clés de l'API OVH dans les secrets GitHub Actions `OVH_Application_name`, `OVH_Application_key`, `OVH_Application_secret`, `OVH_Consumer_Key`, et sur les Pi de la tour de contrôle pour le service d'adresses (TODO-3.20), jamais sur les Pi des utilisateurs.
- L'ancienne zone d'AWS Route 53 n'est plus annoncée : une modification faite dans Route 53 n'a plus d'effet. Elle n'est pas encore supprimée : elle le sera avec la revue du compte AWS (choix du 2026-12-04, étape 4 ci-dessous).

### Passage chez OVH (TODO-3.19)

Étapes, à faire par l'utilisateur (les clés et la délégation ne sont pas dans le dépôt) :

État au 2026-12-02 : étape 3 faite ; racine, `www`, SPF et DMARC en place ; `app` (`CNAME gmoulard.github.io.`, créée le 2026-11-30) répond en HTTPS mais `http://app` ne renvoie pas encore vers https (« Enforce HTTPS » à cocher dans GitHub Pages) ; entrées DKIM d'Amazon SES présentes mais non vérifiées ; `vdl`, `envoi`, `adresses` et `stats` absents ; étape 4 pas faite. Vérifier par DNS sur HTTPS (`https://dns.google/resolve?name=app.pi-appliance.com`) : la Livebox de la maison modifie les réponses DNS ordinaires.

1. Recréer dans la zone OVH les enregistrements de l'ancienne zone : ceux du site (ci-dessous), `app` (adresse du code QR de « Mon Pi » ; l'application web du dépôt pi-appliance-pwa est abandonnée depuis le 2026-11-30, TODO-5.31), `adresses` et `stats` (Pi du projet, quand ces services seront installés), ceux d'Amazon SES (trois `CNAME` DKIM, SPF s'il y en a un, `_dmarc`), les sous-domaines de machines encore utiles et les adresses `<nom>` déjà réservées (en `A` vers l'adresse IP de leur box, TODO-3.20).
2. Vérifier les clés et la zone avec le workflow « OVH » (`.github/workflows/ovh.yml`, action « verifier ») ; il écrit aussi une entrée DynHost à la demande (action « dynhost »).
3. Changer les serveurs de noms du domaine pour ceux d'OVH (donnés par le workflow), puis vérifier : `dig NS pi-appliance.com`, www.pi-appliance.com et app.pi-appliance.com en HTTPS, e-mails d'Amazon SES toujours signés DKIM.
4. Supprimer la zone Route 53 (identifiant `Z01037363SBTB2LIT0ZB4`) et l'utilisateur IAM du service d'adresses s'il a été créé.

### Enregistrements du site

| Nom | Type | Valeur |
|---|---|---|
| `pi-appliance.com` | `A` | `185.199.108.153`, `185.199.109.153`, `185.199.110.153`, `185.199.111.153` |
| `pi-appliance.com` | `AAAA` | `2606:50c0:8000::153`, `2606:50c0:8001::153`, `2606:50c0:8002::153`, `2606:50c0:8003::153` |
| `www.pi-appliance.com` | `CNAME` | `gmoulard.github.io` |

### Autres enregistrements présents

- E-mail par **Amazon SES** : trois `CNAME` DKIM `*._domainkey` vers `*.dkim.amazonses.com`, et `_dmarc` en `TXT` (`v=DMARC1; p=none;`). Tranché le 2026-11-26 : ces entrées et le compte AWS sont à revoir plus tard, après le passage de la zone chez OVH ; d'ici là, rien n'est supprimé (entrées recréées telles quelles chez OVH, compte AWS gardé).
- Sous-domaines de machines : `mac`, `ia4ccm`, `mbpdevrenaudin.home`.
- Probablement à supprimer : `todrop`, `ip-10-0-0-85.eu-west-3.compute.internal`.

<a id="service-dadresses"></a>

### Tour de contrôle pi-appliance

La tour de contrôle pi-appliance (« Service d'adresses pi-appliance » jusqu'au 2026-12-04 ; `cmd/pi-appliance-addresses`, [spécification 7.1](specification.md)) tient à jour chez OVH, par DynHost, l'entrée `<nom>.pi-appliance.com` (et l'alias `*.<nom>.pi-appliance.com`), vers l'adresse IP que chaque appliance lui envoie ; elle crée l'entrée et son propre identifiant DynHost (`pi-appliance.com-tours`) par l'API OVH. Il s'installe depuis la marketplace du Pi du projet (service « pi-manager », réservé au compte gmoulard@gmail.com, adresse e-mail vérifiée ; choix de l'utilisateur du 2026-12-02) ; il n'est pas encore installé. Il tourne sur **deux Pi** qui se relaient (demande de l'utilisateur du 2026-12-04, TODO-3.23) : pi-issy1 (`issy.moulard.org`), installation nommée `pi-manager`, et le Pi de `vdl.moulard.org`, installation nommée `pi-manager2` ; les deux registres se recopient tout seuls. Il lui faut :

- les **clés de l'API OVH**, les mêmes que les secrets GitHub Actions `OVH_Application_key`, `OVH_Application_secret`, `OVH_Consumer_Key` (décision de l'utilisateur du 2026-11-26), tapées à l'installation du service (fichier `.env` du service, droits 600, sauvegardé avec lui : choix du 2026-12-02) **sur les deux Pi de la tour de contrôle seulement, les mêmes sur les deux** (la recopie du registre est signée par une clé tirée de ces trois clés), jamais dans le dépôt ni sur les Pi des utilisateurs ; droits nécessaires : `GET`, `POST`, `PUT`, `DELETE` sur `/domain/zone/pi-appliance.com/*` et `GET` sur `/domain/zone/pi-appliance.com` (clé à créer sur <https://eu.api.ovh.com/createToken/> ; constat du 2026-12-07 : la clé en place n'avait aucun droit sur la zone) ; ils se lisent avec le workflow « OVH » (action « verifier »). Les noms du projet (`www`, `mail`…) sont refusés par le service lui-même (`internal/addresses/names.go`) ;
- l'image `ghcr.io/gmoulard/pi-appliance-addresses:<version>`, construite par le workflow « pi-manager » (`.github/workflows/pi-manager.yml`, à chaque étiquette `vX.Y.Z` ou à la demande) ; le paquet est à rendre **public** une fois dans GitHub (Packages), sinon le Pi ne peut pas le télécharger ;
- les noms `pi-manager.pi-appliance.com` (vers pi-issy1) et `pi-manager2.pi-appliance.com` (vers le Pi de `vdl.moulard.org`) chez OVH (entrée `A` vers l'adresse IP publique de la box de chaque Pi, ou `CNAME` vers son adresse `<nom>.pi-appliance.com` ou `issy.moulard.org` / `vdl.moulard.org`) et les ports 80 et 443 de chaque box redirigés vers son Pi ; jamais deux entrées pour un même nom (le certificat Let's Encrypt de chaque tour se prend sur son propre nom) ; Traefik du Pi pose `X-Real-IP` et la console y écrit le routeur et le certificat ; Traefik du Pi n'a pas de journal des accès (réglage par défaut, `traefik.yml`), ce que demande la spécification 10.2 (TODO-4.4).

## Site web

- **GitHub Pages** du dépôt `gmoulard/pi-appliance` : source « GitHub Actions » à régler dans Settings → Pages (TODO-0.11 ; le workflow « Site » construit `docs/`, vérifie le temps de chargement de chaque page et publie ; tant que la source est une branche, le site est publié depuis `main` sans ce contrôle), domaine `www.pi-appliance.com` (fichier `docs/CNAME`), HTTPS actif.
- Jekyll : `docs/_config.yml`, gabarit `docs/_layouts/default.html`.

## AWS CLI

La CLI n'est pas installée sur le poste Windows. Elle tourne dans Docker (image `amazon/aws-cli`), avec la configuration AWS dans `%USERPROFILE%\AWS\.aws` (pas dans `%USERPROFILE%\.aws`) :

```powershell
docker run --rm -v "$env:USERPROFILE\AWS\.aws:/root/.aws:ro" amazon/aws-cli sts get-caller-identity
```

- Lecture seule (`:ro`) suffit pour les commandes qui utilisent des clés d'accès. Une connexion SSO (`aws sso login`) écrit son cache : montez alors le dossier sans `:ro`.
- Choisir un autre profil : `-e AWS_PROFILE=<profil>`. Le compte AWS du projet (gardé, TODO-3.19) est sur le profil `default`.

## Poste de développement

- Windows 11, PowerShell ; Go pour le code (`go vet ./... && go test ./...`).
- Binaire du Pi : `GOOS=linux GOARCH=arm64 go build ./cmd/pi-appliance`.
