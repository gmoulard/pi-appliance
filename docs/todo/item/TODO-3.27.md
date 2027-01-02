# TODO-3.27 — Informations sur chaque Pi dans la liste publique de la tour de contrôle (demande de l'utilisateur du 2026-12-10) ; tranché le 2026-12-10 : un **résumé visible de tous**, le détail complet …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-28
- **Dépend de** : TODO-3.25

## Objectif

Informations sur chaque Pi dans la liste publique de la tour de contrôle (demande de l'utilisateur du 2026-12-10) ; tranché le 2026-12-10 : un **résumé visible de tous**, le détail complet (adresse IP, liste des services, disques) reste réservé aux personnes connectées (TODO-3.25). **Fait le 2026-12-10** (`internal/addresses/service/home.go`, test `TestHomeListsNames` ; spécification 7.1) : pour chaque Pi, version de pi-appliance, modèle, nombre de services installés, heure du dernier signe de vie (« silencieux » au-delà de 48 heures) et date de la dernière mise à jour DynHost. Les trois premières ne s'affichent qu'une fois l'état envoyé par le Pi (console 0.5.12 et tour avec l'image 0.5.12 ou plus ; le 2026-12-10, les deux tours sont encore sur l'image 0.5.10 et aucun état n'est reçu). Image de la tour 0.5.16 posée dans `marketplace/pi-manager/compose.yaml` le 2026-12-10 (la fiche installait encore la 0.5.10 : liste sans résumé ni lien vers le détail, signalé par l'utilisateur). Le 2026-12-11 (demande de l'utilisateur) : page construite d'après ce que chaque Pi envoie, une carte par Pi au look framboise de la console, pastille « en ligne » / « silencieux », seules les informations reçues montrées (détail compris) ; demande une version (image de la tour). Le même jour, `pi-manager.pi-appliance.com` ne répondait plus : pi-issy1 répond au ping mais ni au web ni à SSH. Reste : la version, « Mettre à jour » pi-manager et pi-manager2 depuis leur fiche, puis l'essai.

## Critères d'acceptation

sur `https://pi-manager.pi-appliance.com/` sans connexion, chaque Pi montre sa version, son modèle, son nombre de services, son dernier signe de vie et sa dernière mise à jour DynHost ; aucune adresse IP ; même chose sur `pi-manager2`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
