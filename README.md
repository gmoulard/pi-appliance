# pi-appliance

<img src="docs/pi-appliance-logo.png" alt="Logo pi-appliance" width="200">

**pi-appliance transforme un Raspberry Pi en appliance** : un boîtier personnel, à la maison, sur lequel on déploie des services en quelques clics. C'est un nœud de **Fog Computing** : vos services tournent chez vous et restent accessibles depuis internet.

On flashe une image système prête à l'emploi sur la carte SD, et le Pi fonctionne aussitôt, sans installation manuelle.

> **État du projet** : expérimental. L'image système, publiée avec chaque [version](https://github.com/gmoulard/pi-appliance/releases/latest), est validée sur Raspberry Pi 3 B+ et Raspberry Pi 4 ; le Pi 5 et le Pi Zero 2 W restent à essayer. Le produit visé est décrit dans la [spécification](docs/specification.md), l'avancement dans le [TODO](docs/todo/TODO.md). Pour essayer la première version de la console : [guide utilisateur](docs/guide-utilisateur.md).

> **Logo et charte** : la maison au π, en framboise, voir la [charte graphique](docs/charte-graphique.md).

## Trois parties, un seul nom

Tout s'appelle pi-appliance :

1. **l'image pi-appliance**, à flasher sur la carte SD : Raspberry Pi OS Lite 64 bits et le socle, publiée avec chaque [version](https://github.com/gmoulard/pi-appliance/releases/latest) ;
2. **le socle pi-appliance**, toujours installé sur le Pi : Docker, Traefik, les services et les outils du système, la **console** web (`/pi-appliance`), d'où tout se fait, et la **commande `pia`**, ligne de commande du Pi ; il se met à jour depuis la console ;
3. **l'application mobile**, [app.pi-appliance.com](https://app.pi-appliance.com) (adresse provisoire : [gmoulard.github.io/pi-appliance-pwa](https://gmoulard.github.io/pi-appliance-pwa/)) (dépôt [pi-appliance-pwa](https://github.com/gmoulard/pi-appliance-pwa)) : la documentation sans réseau et un lien direct vers ses Pi.

## Comment ça marche

L'image pi-appliance empile trois couches :

1. **Raspberry Pi OS** (ex-Raspbian), l'image système standard ;
2. **Docker**, pour faire tourner chaque service dans ses conteneurs ;
3. **la couche produit pi-appliance** : une console web d'administration, une **marketplace** d'applications installables et le reverse proxy **Traefik**, qui publie les services sur internet avec des certificats HTTPS.

## Parcours type

1. J'achète un Raspberry Pi (Pi 5, Pi 4, Pi 3 B+ ou Pi Zero 2 W) et je télécharge l'image pi-appliance.
2. Je la flashe sur une carte SD et je démarre le Pi.
3. S'il n'a pas de réseau, il crée un Wi-Fi « pi-appliance » : je m'y connecte avec mon téléphone et je choisis le Wi-Fi de la maison.
4. J'ouvre la console : `https://pi-appliance.local/pi-appliance` depuis la maison (ou `https://localhost/pi-appliance` sur le Pi lui-même).
5. Je me connecte avec mon identifiant et mon mot de passe.
6. Je choisis mon adresse, `<nom>.pi-appliance.com` (ou mon propre domaine), et je crée mes utilisateurs.
7. Je coche dans la marketplace les services que je veux : Nextcloud, site web, wiki, Etherpad, VPN…
8. pi-appliance télécharge les images Docker, configure Traefik et ouvre chaque service, à la maison comme sur internet, à l'adresse `https://<service>.<nom>.pi-appliance.com`, avec un seul identifiant pour tous les services.

Objectif : moins de 15 minutes entre la carte SD et un service prêt à l'emploi, à la maison et sur internet, sans aucune connaissance technique. Toutes vos données restent chez vous, en sécurité. Cette version est encore expérimentale.

## Contenu du dépôt

| Chemin | Contenu |
|--------|---------|
| `cmd/pi-appliance/`, `internal/` | Console pi-appliance, en Go : interface web, installation des services, réseau du Pi, tableau de bord, adresse pi-appliance.com tenue à jour, sauvegardes chiffrées sur disque USB, alertes par e-mail, statistiques anonymes, catalogue lu en ligne, administration du système par Cockpit, diagnostic du Pi sans écran, ligne de commande du Pi (`pia <commande>`, `internal/cli`) ; `cmd/pi-appliance-stats` : service du projet qui les reçoit ; `cmd/pi-appliance-relay` : relais du projet pour les Pi sans accès direct (pas encore installé) ; `cmd/marketplace-json` : catalogue publié dans `docs/static/` |
| `marketplace/` | Catalogue des applications : un manifeste Docker Compose par application (Nextcloud, site web, DokuWiki, Etherpad, FileBrowser Quantum, n8n, WordPress, WordPress vers Markdown, Wikipedia2Book, PostgreSQL, VPN WireGuard, Portainer, Claude Code, Caméra et timelapse, sites statiques Hugo, MkDocs, Jekyll, Astro et Next.js) et `planned.yaml`, les applications prévues |
| `image/` | Construction de l'image système avec pi-gen (`image/build.sh`) et de l'archive de mise à jour publiée avec chaque version (`image/update-archive.sh`) |
| `system/` | Couche système installée sur le Pi : services systemd, Traefik, point d'accès Wi-Fi, secrets du premier démarrage (`system/install.sh`) |
| `tools/` | Outils du développeur, hors de l'appliance : `pia.ps1` (Windows PowerShell) lance une commande en root, en parallèle, sur les Pi de sa liste par clé SSH (`-l` : liste et état des Pi, version de pi-appliance comprise, `-d 1,3` : Pi choisis, `-Setup` : installe la clé une fois) ; sans paramètre, il affiche son aide |
| [`docs/`](docs/) | [Guide utilisateur](docs/guide-utilisateur.md), [questions fréquentes](docs/faq.md), [captures d'écran](docs/captures.md), [installation du socle sans l'image](docs/installation.md), [essais avec plusieurs Pi](docs/essais-plusieurs-pi.md), [Spécification](docs/specification.md), [TODO](docs/todo/TODO.md), [actions réalisées](docs/todo/Todo-done.md), [notes d'installation du prototype](docs/prototype.md), [mémo Git](docs/manGit.md), [environnement (DNS, GitHub Pages, AWS CLI)](docs/environnement.md), [charte graphique](docs/charte-graphique.md), [logos](docs/logo/), site www.pi-appliance.com (`index.html`, `site.css`, `CNAME`, `_config.yml`, `_layouts/`, textes des 12 langues dans `_data/textes/`, pages traduites dans `en/`, `es/`… `fa/`) |
| `.claude/skills/` | Sous-module : [skills Claude Code](https://github.com/gmoulard/claude_skills) partagés |

Les anciens prototypes (configuration des Pi, tunnel autossh, DNS dynamique OVH, sauvegarde, services Docker, caméra, GPIO) ont été retirés du dépôt ; ils restent consultables dans l'historique git, [au commit `4ee13f9`](https://github.com/gmoulard/pi-appliance/tree/4ee13f9f0ef665e21388101aa5e06e20d3548c79).

Après un clone, récupérer les skills :

```shell
git submodule update --init
```

## Console : construire et lancer

Avec Go 1.26 ou plus :

```shell
go test ./...
go run ./cmd/pi-appliance -data ./tmp   # puis http://localhost:8080/pi-appliance/
GOOS=linux GOARCH=arm64 go build -o pi-appliance-arm64 ./cmd/pi-appliance   # binaire pour le Pi
```

Image système à flasher, avec Docker (environ une heure, voir `image/build.sh`) :

```shell
GOOS=linux GOARCH=arm64 go build -o pi-appliance-arm64 ./cmd/pi-appliance
image/build.sh pi-appliance-arm64   # puis image/deploy/pi-appliance-<date>.img.xz et .sha256
```

Options : `-addr` (adresse d'écoute, `:8080`), `-data` (dossier des services installés, `/var/lib/pi-appliance`), `-domain` (adresse de l'appliance, `pi-appliance.local`), `-catalog-url` (catalogue de la marketplace lu en ligne dans ce dépôt ; vide : catalogue intégré seulement). L'installation des services demande Docker et Docker Compose ; pour l'instant, elle n'est possible que depuis le Pi lui-même (`http://localhost:8080/pi-appliance/`).

## Pour qui

Pour tout le monde : aucune connaissance technique n'est nécessaire. Tout se fait depuis la console, dans un navigateur, sans ligne de commande.

## Versions

| Composant | Version | Modifications majeures |
|-----------|---------|------------------------|
| Logiciel du Pi (console, socle ; mise à jour proposée aux Pi installés) | 0.5.25 (dernière publiée : [0.5.23](https://github.com/gmoulard/pi-appliance/releases/tag/v0.5.23)) | 0.5.25 : la console revient d'elle-même quand Traefik s'est arrêté ou a été abîmé. 0.5.24 : les fichiers déposés par FileBrowser Quantum ou copiés sur le Pi se voient aussi dans le dossier « Site <nom> » de Nextcloud. 0.5.23 : le Pi ne sature plus sa mémoire quand la carte « Mises à jour » reste ouverte. 0.5.22 : un même disque USB pour les données des services et les sauvegardes, sans rien effacer. 0.5.21 (0.5.20 non publiée) : « Mon Pi » : une seule carte « Stockage » (espace, disques USB, sauvegardes, carte SD) ; onglets de « Mon Pi » toujours affichés ; bande « Alimentation » dans les graphiques. 0.5.19 : disque d'échange lisible par Windows et Mac (exFAT, Partage réseau), disque des sauvegardes en exFAT, copies de dossiers par rsync. 0.5.18 : l'adresse du Pi ouvre une page d'accueil avec le tableau de toutes les adresses, console pi-appliance et Cockpit compris ; le tableau quitte « Mes services ». 0.5.17 : l'adresse du Pi ouvre la console sur « Mes services », avec un tableau de tous les services (ce Pi et les Pi qu'il publie) et de leurs adresses à la maison et sur internet. 0.5.16 : version dans la barre du haut de la console, heure du commit dans « Version installée ». 0.5.15 : les services d'un Pi publié par un autre Pi de la maison apparaissent dans « Mes services » de ce dernier, pour toute personne connectée. 0.5.14 : un Pi publié par un autre Pi de la maison s'ouvre à sa propre adresse pi-appliance.com ; Nextcloud reste sur l'adresse d'internet. 0.5.13 : ligne de commande : `pia acces`, `pia chemin` et `pia reglages` pour régler un service installé (qui peut l'ouvrir, chemin /<nom>/, variables, ports et volumes). 0.5.12 : étapes terminées cochées en vert ; état du Pi visible dans la tour de contrôle (comptes connectés). 0.5.11 : la tour de contrôle s'installe avec son image 0.5.10. 0.5.10 : réservation des adresses avec une clé OVH limitée à DynHost. 0.5.9 : adresses pi-appliance.com tenues à jour par DynHost d'OVH ; version de chaque service dans la marketplace et « Mes services ». 0.5.8 : la fenêtre de désinstallation ne s'affiche plus en bas de « Mes services » ; la tour de contrôle s'ouvre sur la liste des Pi enregistrés. 0.5.7 : plus besoin de se reconnecter après une mise à jour ou un redémarrage du Pi. 0.5.6 : Nextcloud s'installe sans l'erreur « not allowed to connect to this MariaDB server » ; désinstallation avec les boutons « Garder les données » et « Tout effacer ». 0.5.5 : plus de démarrage bloqué par le dialogue « renommer l'utilisateur » de Raspberry Pi OS ; la fiche d'installation dit si les fichiers iront sur le disque USB ou la carte SD. 0.5.4 : même logiciel que la 0.5.3, avec une nouvelle image de carte SD. 0.5.3 : Disque USB : les images des services vont aussi sur le disque, la carte SD ne se remplit plus (déplacées toutes seules sur les Pi qui ont déjà un disque). 0.5.2 : « Préparer une carte SD » : toutes les versions avec image proposées, carte protégée en écriture signalée ; abonnement aux mises à jour automatiques (facultatif). 0.5.1 (0.5.0 non publiée) : Sauvegarde chez un proche : adresse du Pi affichée avec le code, Pi de destination affiché ; « Mon Pi » en grille, cartes réordonnées ; la tour de contrôle liste les Pi enregistrés. 0.4.0 : La marketplace s'affiche de nouveau en entier ; e-mails des services mis en page, avec leurs images ; diagnostic : journaux au choix et archive .zip ; bouton « Mettre à jour pi-appliance ». 0.3.11 : Tour de contrôle pi-appliance installée avec son nouveau programme. 0.3.10 : Nouveau service « Partage réseau » : un dossier du Pi en disque réseau sous Windows, Mac et Linux, à la maison seulement ; marketplace plus rapide à s'afficher. 0.3.9 : Disque USB : le formatage marche enfin (données des services et sauvegardes). 0.3.8 : Tour de contrôle pi-appliance sur deux Pi qui se relaient. 0.3.7 : SSH avec son compte de la console : clé publique demandée à l'ouverture, plus de coupure « Too many authentication failures ». 0.3.6 : Mise en route plus simple (Wi-Fi en boutons, sans langue ni double authentification) ; le Pi garde son nom ; Cockpit dans « Mes services » et de nouveau ouvrable ; « Mon compte » : connexion SSH avec son compte de la console ; étiquettes « Validé » et « Bêta, à tester » dans la marketplace ; l'application mobile retrouve le Pi loin de la maison |
| Image de carte SD | [0.5.4](https://github.com/gmoulard/pi-appliance/releases/tag/v0.5.4) | 0.5.4 : le logiciel de la 0.5.3 dès le premier démarrage (images des services sur le disque USB, « Mon Pi » en grille, sauvegarde chez un proche, partage réseau, mise en route simplifiée). 0.2.4 : Depuis internet, tout ce qu'un compte fait à la maison, confirmé par mot de passe et double authentification ; le Pi se met ensuite à jour tout seul vers la dernière version du logiciel |
| Application mobile (Android, iPhone) | [2.2.0](https://www.pi-appliance.com/app/) | Appairage automatique (plus de bouton « Appairer ce téléphone ») ; le Pi installé reste dans « Mes Pi » ; adresses de la maison et d'internet gardées et essayées tour à tour. 2.1.0 : Même logo, mêmes couleurs et mêmes boutons que le site et la console ; dernière étape de l'appairage : le Pi prend la dernière version de pi-appliance. 2.0.0 : application Flutter qui remplace l'application web (installe un nouveau Pi par son Wi-Fi, ajoute un Pi par le code QR de « Mon Pi », ouvre la console sans mot de passe ; téléchargement sur le site seulement, APK signé, IPA à signer soi-même) |

Détail : [`CHANGELOG.md`](CHANGELOG.md) pour le logiciel du Pi, [`mobile/README.md`](mobile/README.md) pour l'application.

## Licence

Version : [`VERSION`](VERSION), historique : [`CHANGELOG.md`](CHANGELOG.md).

Le code de pi-appliance est public, sous licence [CC BY-NC-ND 4.0 avec des permissions supplémentaires](LICENSE) : chacun peut l'utiliser, le diffuser tel quel et l'intégrer sans le modifier dans un projet non commercial, en citant le projet ; les versions modifiées et les projets dérivés ne sont pas permis, sauf pour proposer une contribution ([`CONTRIBUTING.md`](CONTRIBUTING.md)) ; un usage commercial demande l'accord de l'auteur (guillaume@moulard.org). Les versions jusqu'à 0.2.1 restent sous GNU AGPL-3.0.

Contact du projet : [admin@pi-appliance.com](mailto:admin@pi-appliance.com).

## Site

Le site du projet est publié par GitHub Pages sur [www.pi-appliance.com](https://www.pi-appliance.com) (source : dossier `docs/`, fichier `docs/CNAME`), avec la [charte graphique](docs/charte-graphique.md).
