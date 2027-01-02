# TODO-5.16 — **Abandonnée le 2026-11-30 (décision de l'utilisateur), remplacée par l'application installée Flutter (TODO-5.31).** Application mobile pi-appliance (PWA) …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-6
- **Dépend de** : aucune

## Objectif

**Abandonnée le 2026-11-30 (décision de l'utilisateur), remplacée par l'application installée Flutter (TODO-5.31).** Application mobile pi-appliance (PWA), projet à part dans le dépôt GitHub `gmoulard/pi-appliance-pwa`, créé le 2026-11-21 (vide) : la documentation (guide utilisateur, premier démarrage, FAQ) téléchargée sur le téléphone et lisible sans réseau, et un lien direct vers chacun de ses Pi (adresse `<nom>.local`, adresse sur internet). À préciser : nom et hébergement du dépôt, comment l'application connaît les Pi (saisie, code QR affiché par la console, découverte sur le réseau de la maison), mise à jour de la documentation hors ligne. Spécification de l'application dans son dépôt ([specification.md](https://github.com/gmoulard/pi-appliance-pwa/blob/main/docs/specification.md)), demande à pi-appliance dans [demande-pi-appliance.md](https://github.com/gmoulard/pi-appliance-pwa/blob/main/docs/demande-pi-appliance.md).

## Critères d'acceptation

voir le dernier point ci-dessous et le TODO de [pi-appliance-pwa](https://github.com/gmoulard/pi-appliance-pwa/blob/main/TODO.md).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [x] Côté pi-appliance (spécification 5.2, « Application mobile ») : carte « Application mobile » dans « Mon Pi » (administrateur seulement) avec un code QR dessiné par la console et le même lien à copier ou partager (`GET api/mobile`) ; demande `GET api/hello` sans connexion (nom, version, identifiant, services ; CORS pour `https://app.pi-appliance.com` et, depuis la v0.1.10, son adresse provisoire `https://gmoulard.github.io` (l'application ajoute un Pi par sa seule adresse sur internet en lisant `api/hello`), réseau privé de Chrome), seule ouverte depuis internet par Traefik (`pi-appliance-hello`, `system/tests/traefik-console-test.sh`) ; lien « Application mobile » sur le site et dans la console ; textes en 12 langues.
- [x] Workflows « Tag » et « Image » : case « image », décochée pour publier le socle seul, sans image, avec un renvoi vers la dernière image (2026-11-21, v0.1.10, demande de l'utilisateur) ; guide et site le disent.
- [x] Appairage du téléphone, connexion sans mot de passe (spécification 8.1 ; choix A1, B1, C2 du 2026-11-21) : code d'appairage `c` dans le code QR seulement (10 minutes, une fois), `POST appareil/appairer`, `appareil/connexion` et `appareil/retirer` (messages séparés par `|`, ECDSA P-256, empreinte RFC 7638, heure à 5 minutes près, numéro à usage unique, contrôle d'origine, page de passage pour le cookie `SameSite=Strict`), « Mon compte → Appareils » (renommer, retirer), appareils retirés avec le compte et par la remise à zéro ; textes en 12 langues ; parcours essayé dans Chromium.
- [ ] À vérifier sur un vrai Pi : code QR scanné par l'application (iPhone et Android), appairage puis connexion sans mot de passe depuis le téléphone, `api/hello` lue depuis l'application à la maison (alerte du certificat acceptée) et sur internet, identifiant inchangé après un renommage du Pi.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
