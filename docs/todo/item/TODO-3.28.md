# TODO-3.28 — Page d'accueil avec la liste des services de tous les Pi liés (demande de l'utilisateur du 2026-12-10) : la racine de l'adresse du Pi …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-28
- **Dépend de** : TODO-3.22, TODO-3.26. **Fait le 2026-12-10** (spécification 7.4 ; `internal/console/homerelay_services.go`, test `TestHomeRelayServices` ; textes en 12 langues) : la racine mène déjà à la console ; « Mes services » y montre en plus, à toute personne connectée, les services de chaque Pi publié (`GET api/home-relay/services`), reçus au jumelage et à chaque suivi ; Pi silencieux depuis plus de 90 minutes signalé. Depuis internet, il faut la console du Pi d'entrée ouverte sur internet (8.3), sans quoi personne ne peut s'y connecter

## Objectif

Page d'accueil avec la liste des services de tous les Pi liés (demande de l'utilisateur du 2026-12-10) : la racine de l'adresse du Pi, `https://pi-issy1.home/` à la maison et `https://issy.pi-appliance.com/` depuis internet, montre à **toute personne qui a un compte** (pas seulement aux administrateurs) la liste des services qu'elle peut ouvrir, ceux du Pi **et ceux de chaque Pi qu'il publie** (TODO-3.22, spécification 7.4), regroupés par Pi, chacun avec son lien (adresse de la maison à la maison, adresse internet depuis internet, par exemple `https://services1.pi-issy2.pi-issy1.pi-appliance.com/`). Sans compte : page de connexion. Même page sur le Pi publié (`https://pi-issy2.home/`, `https://pi-issy2.issy.pi-appliance.com/`), pour ses propres services. Depuis internet, seuls les services publiés sur internet (« Tout le monde », et « Personnes connectées » quand la console du Pi qui les porte est ouverte sur internet, 8.3) ; « maison seulement » montrés seulement à la maison ; les services des administrateurs seulement aux administrateurs. Le Pi d'entrée reçoit la liste des services du Pi publié à chaque suivi (`refresh`, toutes les 5 minutes, réponse déjà authentifiée par le secret commun) : nom, description, icône, accès, adresses ; un Pi publié silencieux garde sa dernière liste, marquée « pas de nouvelles depuis … ». Demande une version de la console (Pi d'entrée et Pi publié).

## Critères d'acceptation

tests Go ; sur deux vrais Pi jumelés, un compte non administrateur de pi-issy1 ouvre `https://pi-issy1.home/` puis, depuis un téléphone en 4G, `https://issy.pi-appliance.com/`, et voit les services de pi-issy1 et de pi-issy2 qu'il peut ouvrir, chaque lien ouvrant le bon service ; sans compte, la page demande la connexion ; un service « maison seulement » de pi-issy2 n'apparaît pas depuis internet ; un service installé sur pi-issy2 apparaît sur pi-issy1 dans les 5 minutes ; temps de chargement de la page sous 2 secondes.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Racine ouverte sur « Mes services » et tableau de toutes les adresses (demandes de l'utilisateur du 2026-12-10 : « je ne vois pas la liste des services dans https://issy.pi-appliance.com, j'ai une redirection vers /pi-appliance/ », puis « il faut voir tous les services avec les URL internet et interne dans un tableau »). La console s'ouvrait toujours sur « Mon Pi » pour un administrateur (TODO-5.25), d'où la liste cachée. Fait le 2026-12-11 : la racine renvoie vers `/pi-appliance/?vue=services`, qui ouvre « Mes services » pour tout compte (`pages.go`, `app.js`, test `TestRootPage`) ; tableau « Toutes les adresses » en tête de « Mes services » : Pi, service, adresse à la maison, adresse sur internet, de ce Pi puis des Pi qu'il publie (`home` et `internet` ajoutés à `api/home-relay/services`, test `TestHomeRelayServices` ; 12 langues). Vu dans Chromium (capture, console de l'administrateur, un service) et `TestPageLoadTime` sous 2 secondes ; demande une version de la console.
- [~] Tableau sur une page d'accueil à part, avec la console et Cockpit (demande de l'utilisateur du 2026-12-11 : « ces informations doivent être affichées quand on appelle https://pi-issy1.home/ ou https://issy.pi-appliance.com, pas dans le menu Mes services. Il devrait y avoir tous mes services, je ne trouve pas cockpit, et pi-appliance »). Fait le 2026-12-11 : la racine renvoie vers `/pi-appliance/?vue=accueil`, page seule à l'écran (tableau « Toutes les adresses », bouton « Ouvrir la console ») ; « Mes services » n'a plus le tableau et la console s'ouvre comme avant (« Mon Pi » pour un administrateur) ; `api/services` donne en plus `system` : la console (`/pi-appliance/`, adresse internet si elle est ouverte sur internet) et Cockpit (installé, pour un compte qui peut l'ouvrir, adresse internet s'il y est ouvert) (`systemAddresses`, test `TestSystemAddresses`). Demande une version de la console.
- [ ] Version de la console installée sur pi-issy1 et pi-issy2.

## Notes de l'ancien format

- Tranché le 2026-12-10 par l'utilisateur : les comptes de pi-issy1 et de pi-issy2 restent distincts ; tous les services de pi-issy2 que la page peut montrer le sont à tous les comptes de pi-issy1, ceux « Personnes connectées » avec la mention « demande un compte sur pi-issy2 » (le lien mène à la connexion de la console de pi-issy2).

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
