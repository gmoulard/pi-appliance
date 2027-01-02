# TODO-3.4 — Shell Linux : le terminal de Cockpit (TODO-2.50) suffit (choix de l'utilisateur du 2026-11-22)

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-13
- **Dépend de** : TODO-2.50, TODO-3.12. **Fait le 2026-11-24** (spécification 6.4, « Ouvert plus largement ») : deux cases sur la carte de Cockpit, « Ouvrir aussi depuis internet » (routeur `pi-appliance-cockpit-internet` dans `console-internet.yml`, seulement si la console est ouverte sur internet, mêmes middlewares qu'à la maison, double authentification non exigée) et « Ouvrir aussi aux utilisateurs de la console » (pas les invités ; compte système avec sudo ; carte dans « Mes services ») ; avertissement à chaque case cochée ; ouvrir depuis la maison seulement, refermer partout ; 12 langues ; tests Go (`TestCockpitAccess`, `TestTraefikInternet`) ; essayé dans Chromium avec un faux `cockpit.sh`. Reste : essai sur un vrai Pi avec Cockpit installé (depuis internet par l'adresse de la console, terminal avec sudo pour un utilisateur, retrait de son compte système après fermeture)

## Objectif

Shell Linux : le terminal de Cockpit (TODO-2.50) suffit (choix de l'utilisateur du 2026-11-22). À faire : Cockpit ouvert aussi sur internet, **sans exiger la double authentification** (décision de l'utilisateur du 2026-11-24, comme la console sur internet depuis le 2026-11-22 : conseillée, exigible compte par compte par l'administrateur ; fermé par défaut, ouvert par un administrateur, TODO-3.12), et aussi aux utilisateurs de la console, tous avec sudo (choix de l'utilisateur, malgré le risque : un utilisateur aurait tous les droits sur le Pi), avec un avertissement clair à l'administrateur qui l'active.

## Critères d'acceptation

depuis un téléphone en 4G, un compte connecté à la console (avec ou sans double authentification, sauf si l'administrateur l'exige pour ce compte) ouvre le terminal de Cockpit et lance une commande avec sudo ; refusé sans connexion et quand l'ouverture sur internet est coupée ; un utilisateur (non administrateur) y entre aussi, après l'avertissement accepté par l'administrateur ; spécification 6.4 et 8.3 mises à jour ; essai sur un vrai Pi.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
