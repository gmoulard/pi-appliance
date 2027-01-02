# TODO

Feuille de route de pi-appliance, dans l'ordre de construction de la section 16 de la [spécification](../specification.md). Les numéros entre parenthèses renvoient à ses sections.

États : `[ ]` à faire ; `[~]` en cours (fait en partie, ou une vérification automatisable n'est pas encore passée) ; `[?]` à valider par une personne (tout ce qui est automatisable est passé, il reste un constat humain, le plus souvent un essai sur un vrai Pi, décrit dans « Validation humaine attendue » de la fiche : ces actions sont déplacées dans [Actions à valider](Todo-a-valider.md) et passent dans [Actions réalisées](Todo-done.md) en `[x]` une fois le constat fait) ; `[!]` bloqué (attend une décision, un accès ou un matériel : la raison est dite) ; `[x]` réalisé et validé. Une action ouverte dit de quoi elle dépend (« Dépend de : ») et ses critères d'acceptation ; elle n'est cochée `[x]` qu'une fois ses critères remplis. Les actions réalisées tiennent sur une ligne ; une fois validées, elles sont déplacées dans [Actions réalisées](Todo-done.md), sauf si un de leurs points reste ouvert. Chaque action ouverte tient sur une ligne ; son détail et ses critères d'acceptation sont dans sa fiche `item/<identifiant>.md` (`h` à la place de `:` dans le nom du fichier). Les actions `[~]` d'avant le 2026-12-22 peuvent encore attendre un constat humain : elles passent en `[?]` quand on les revoit.

<div id="todo-filters" class="todo-filters" role="group" aria-label="Filtrer les actions">
  <label><input id="todo-show-completed" type="checkbox"> Réalisées et validées</label>
  <label><input id="todo-show-progress" type="checkbox" checked> En cours</label>
  <label><input id="todo-show-pending" type="checkbox" checked> À faire</label>
  <label><input id="todo-show-blocked" type="checkbox" checked> Bloquées</label>
</div>

## Lots

Groupes d'actions cohérents, réalisés chacun par le sous-agent `todo` (une action = un commit poussé ; « Réalise LOT-n avec l'agent todo »). La plupart des actions en cours n'attendent plus qu'un essai sur un vrai Pi.

| Lot | Titre | Actions | Dépend de | État |
|-----|-------|---------|-----------|------|
| LOT-1 | Décisions et accès du projet | TODO-0.8, TODO-1.45, TODO-3.5, TODO-5.10, TODO-4.4, TODO-4.7 | aucun | [!] |
| LOT-2 | Image et premier démarrage sur un vrai Pi | TODO-2.1, TODO-2.3, TODO-2.4, TODO-2.7, TODO-2.48, TODO-2.56, TODO-2.61, TODO-5.9 | aucun | [~] session_01GwDBoYyWMTRSNzkUnsc1wA-lot2 · main · 2027-01-02 15:14 |
| LOT-3 | Assistant : réseau de la maison | TODO-2.11, TODO-2.12, TODO-2.14, TODO-2.15, TODO-2.57, TODO-2.58, TODO-2.65, TODO-2.66 | LOT-2 | [?] |
| LOT-4 | Assistant : suite et remise à zéro | TODO-2.63, TODO-2.19, TODO-2.20, TODO-2.22, TODO-2.52, TODO-2.101 | LOT-2 | [?] |
| LOT-5 | Tableau de bord et santé du Pi | TODO-2.23, TODO-2.24, TODO-2.26, TODO-2.53, TODO-2.54, TODO-2.55, TODO-2.102 | LOT-2 | [?] |
| LOT-6 | Écrans de la console | TODO-5.11, TODO-5.16, TODO-5.31, TODO-5.21, TODO-5.22, TODO-5.24, TODO-5.25, TODO-5.26, TODO-5.32 | LOT-2 | [?] |
| LOT-7 | Ligne de commande `pia` | TODO-5.17, TODO-5.18, TODO-5.19, TODO-5.20, TODO-5.37, TODO-5.38, TODO-5.49 | LOT-2 | [?] |
| LOT-8 | Catalogue et cycle de vie des services | TODO-2.29, TODO-2.33, TODO-2.45, TODO-2.51, TODO-2.60, TODO-2.70, TODO-2.72, TODO-2.76, TODO-2.77 | LOT-2 | [~] session_01GwDBoYyWMTRSNzkUnsc1wA-lot8 · main · 2027-01-02 15:21 |
| LOT-9 | Sites web | TODO-2.39, TODO-2.43, TODO-2.46, TODO-2.67, TODO-2.69 | LOT-8 | [~] session_01GwDBoYyWMTRSNzkUnsc1wA-lot9 · main · 2027-01-02 15:14 |
| LOT-10 | Applications de la marketplace | TODO-2.44, TODO-2.47, TODO-2.49, TODO-2.50, TODO-2.62, TODO-2.64, TODO-2.68, TODO-2.75, TODO-2.90, TODO-2.109 | LOT-8 | [?] |
| LOT-11 | Services partagés et NautiLink | TODO-2.71, TODO-2.73, TODO-2.74, TODO-2.84, TODO-2.100 | LOT-8 | [~] |
| LOT-12 | Accès depuis internet | TODO-3.1, TODO-3.8, TODO-3.10, TODO-3.17, TODO-3.18 | LOT-2 | [?] |
| LOT-13 | Console sur internet et comptes | TODO-3.4, TODO-3.11, TODO-3.12, TODO-3.14, TODO-3.15, TODO-3.16, TODO-4.1 | LOT-12 | [?] |
| LOT-14 | Services du projet | TODO-3.7, TODO-3.9 | LOT-1 | [?] |
| LOT-15 | Sauvegardes et restauration | TODO-4.3, TODO-4.10, TODO-4.11, TODO-4.12, TODO-4.13, TODO-4.14 | LOT-2 | [?] |
| LOT-16 | Alertes, mises à jour et applications de l'étape 3 | TODO-4.2, TODO-4.5, TODO-4.6, TODO-4.8, TODO-4.9 | LOT-2 | [?] |
| LOT-17 | Cartes de la console : affichage, ordre, étiquettes | TODO-5.27, TODO-5.28, TODO-5.29, TODO-5.30, TODO-5.45, TODO-5.46 | LOT-6 | [?] |
| LOT-19 | Branche principale `main` | TODO-0.9 | aucun | [?] |
| LOT-20 | Docker Compose libre : Rebuild, Source et `.env` | TODO-2.81, TODO-2.82, TODO-2.85, TODO-2.87, TODO-2.89 | LOT-8 | [?] |
| LOT-21 | DNS chez OVH et DynDNS des Pi (sans DuckDNS) | TODO-3.19, TODO-3.20, TODO-3.21, TODO-3.2 | aucun (installation du service : LOT-1) | [?] |
| LOT-22 | Préparer une carte SD depuis la console | TODO-2.83, TODO-2.88, TODO-2.103 | aucun | [?] |
| LOT-23 | Temps de chargement et performances des Pi | TODO-0.10, TODO-0.11, TODO-0.12 | aucun | [ ] |
| LOT-24 | Console : session, carte SD pleine, premier démarrage, fiche d'installation | TODO-2.107, TODO-2.104, TODO-2.105, TODO-2.106 | aucun | [ ] |
| LOT-25 | Marketplace : états, mémoire, sites web, FileBrowser | TODO-2.92, TODO-2.93, TODO-2.86, TODO-2.91, TODO-2.94, TODO-2.95 | LOT-9, LOT-10 | [ ] |
| LOT-26 | Marketplace : accès « Qui peut l'ouvrir », DokuWiki, versions, disque USB | TODO-2.96, TODO-2.97, TODO-2.98, TODO-2.99, TODO-2.108, TODO-2.110 | LOT-9, LOT-25 | [ ] |
| LOT-27 | Disques USB, sauvegardes, tension et Partage réseau | TODO-2.111, TODO-2.112, TODO-2.113, TODO-2.114, TODO-2.115, TODO-2.116 | LOT-5, LOT-16, LOT-26 | [ ] |
| LOT-28 | Tour de contrôle et Pi liés | TODO-3.22, TODO-3.23, TODO-3.24, TODO-3.26, TODO-3.25, TODO-3.27, TODO-3.28 | LOT-1, LOT-12, LOT-14, LOT-21 | [ ] |
| LOT-29 | Application mobile : appairage, services et catalogue ; page par service du site | TODO-5.40, TODO-5.33, TODO-5.34, TODO-5.35, TODO-5.36, TODO-5.39, TODO-5.42, TODO-5.43 | LOT-6, LOT-8, LOT-13 | [ ] |
| LOT-30 | Mises à jour, Google Play et cartes de « Mon Pi » | TODO-5.44, TODO-5.47, TODO-5.48, TODO-5.50, TODO-5.51, TODO-5.52, TODO-5.53 | LOT-6, LOT-17, LOT-27 | [ ] |

LOT-18 (installer un nouveau Pi par l'application, TODO-2.78 à TODO-2.80) a été retiré le 2026-11-26 avec ses actions ; son numéro n'est pas repris.

## 0. Ménage du dépôt

- [!] **[TODO-0.8](item/TODO-0.8.md)**: Faire relire `LICENSE` (CC BY-NC-ND 4.0 et permissions supplémentaires, 2026-11-25) et l'accord de contribution de `CONTRIBUTING.md` par un juriste avant de vendre des licences commerciales (1.2). Dépend de : aucune. Bloqué par : choix d'un juriste par l'utilisateur.

Le reste est réalisé : voir [Actions réalisées](Todo-done.md).

## 1. Décisions

## 2. Étape 1 — Local

### Image système (4)


Code écrit dans `image/` et `system/` pour les cinq points ci-dessus (spécification, section 4), vérifié sans Pi seulement (`shellcheck`, `yamllint`, Traefik essayé dans Docker, pi-gen préparé sans construire). À cocher après :

  - [x] **TODO-2.8**: test PI4B OK
    - [x] **TODO-2.9**: ajouté un bouton pour pouvoir voir le password du wiki. Réalisé (spécification 5.1) : bouton « Afficher » / « Masquer » à côté de chaque mot de passe de la console (Wi-Fi, création du compte, connexion…), remasqué à l'envoi, dans les 12 langues.
    - [x] **TODO-2.10**: ne pas proposer l'intallation directe des service. Réalisé (spécification 5.1) : l'étape « Vos premiers services » est retirée de l'assistant, remplacée par « Vérification et redémarrage » ; les services se choisissent ensuite dans la marketplace.
    - [x] **TODO-2.13**: Dans la DOC guide-utilisateur apres 6. explique ce qui se passer.

### Console (5)

  - Critères d'acceptation : essai réussi sur un vrai Pi : disque USB formaté, données de Docker copiées, Docker et Traefik redémarrés, services gardés, Pi qui démarre avec le disque débranché ; restent le retour sur la carte SD, le changement de disque et l'alerte par e-mail (par le SMTP du Pi, TODO-3.16 ; service du projet retiré, TODO-3.6).


### Marketplace (6)

  - [x] **TODO-2.40**: ~~6.5.1 ZIP : endpoint administrateur, vérification du ZIP, extraction sûre, remplacement du contenu du site.~~ Retiré le 2026-11-20.
  - [x] **TODO-2.41**: 6.5.2 Nextcloud : dossier partagé monté dans Nextcloud et dans chaque instance du site web.
  - [x] **TODO-2.42**: ~~6.5.3 FTP : service FTP installé avec un compte `pi`, un port configurable et un mot de passe généré.~~ Retiré le 2026-11-20 : l'image FTP choisie n'existait pas pour le Pi.
- [~] **[TODO-2.76](item/TODO-2.76.md)**: Essais robustes des services (demande de l'utilisateur du 2026-11-25 : « les installations des services soit ne fonctionnent pas soit ne sont pas accessibles par le Web ») … Dépend de : aucune.
- [ ] **[TODO-2.71](item/TODO-2.71.md)**: NautiLink sur le Pi de `vdl.moulard.org` (demande de l'utilisateur du 2026-11-24 ; décision D-62 de [NautiLink](https://github.com/gmoulard/NautiLink)) : le serveur central de NautiLink (en Go, API) … Dépend de : TODO-2.72, TODO-2.73, TODO-2.74, TODO-3.18.



## 3. Étape 2 — Internet (7)




## 4. Étape 3 — Le reste

- [!] **[TODO-4.4](item/TODO-4.4.md)**: Services du projet : sauvegarde hors de la maison, Pi de secours ; installer le service des statistiques (`cmd/pi-appliance-stats`) sous `stats.pi-appliance.com` … Dépend de : aucune. Bloqué par : Pi du projet et comptes (AWS, OVH) de l'utilisateur. Tranché le 2026-11-26 : le compte AWS (et les entrées d'Amazon SES) est à revoir plus tard, après le passage de la zone chez OVH (TODO-3.19) ; rien n'est supprimé d'ici là.
- [!] **[TODO-4.7](item/TODO-4.7.md)**: Statistiques anonymes et leur service de réception (8.4, 10.2) : réglage dans la console avec l'envoi exact sous les yeux, envoi au plus quotidien (`internal/stats`) … Dépend de : TODO-2.22, TODO-4.4. Bloqué par : voir la fiche.

## 5. Site www.pi-appliance.com (13)

- [!] **[TODO-5.9](item/TODO-5.9.md)**: Publication d'une version stable de l'image après les essais sur un vrai Pi ; captures d'écran et FAQ. Dépend de : TODO-2.7, TODO-2.48. Bloqué par : essais sur un vrai Pi de TODO-2.7 et TODO-2.48, puis demande expresse de l'utilisateur pour construire l'image.
- [!] **[TODO-5.10](item/TODO-5.10.md)**: Inscription d'une adresse `<nom>.pi-appliance.com`, avec le service d'adresses de TODO-3.5 (spécification 7.1, 10.2). Dépend de : TODO-3.5, TODO-3.20. Bloqué par : service d'adresses pas encore installé (TODO-3.5).






