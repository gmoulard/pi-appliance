# TODO-3.17 — Services ouverts sur internet sous un chemin de l'adresse internet du Pi, `https://<adresse>/<service>/` (par exemple `https://vdl.moulard.org/hugo/`), sans entrée DNS (7, 8.2, 8.3) …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-12
- **Dépend de** : TODO-3.12

## Objectif

Services ouverts sur internet sous un chemin de l'adresse internet du Pi, `https://<adresse>/<service>/` (par exemple `https://vdl.moulard.org/hugo/`), sans entrée DNS (7, 8.2, 8.3 ; choix de l'utilisateur du 2026-11-22, après le bouton « Ouvrir » de Hugo qui menait à `hugo-pi3b-plus-2.local` depuis la 5G ; risque de même origine que la console accepté). Réalisé : `services-internet.yml` écrit par la console (option `-traefik-services`), routeur par service publié (public toujours, connectés seulement console ouverte, jamais maison ni administrateurs), `stripPrefix` et redirection vers `/<nom>/`, mêmes middlewares que le routeur Docker ; noms `pi-appliance` et `cockpit` refusés ; applications sous un chemin : Site web, MkDocs, WordPress vers Markdown, Hugo et Jekyll (seconde construction pour le chemin, mise à jour nécessaire), FileBrowser Quantum (chemin de base `/<nom>/` pour ses deux adresses, sans `stripPrefix`, mise à jour nécessaire ; TODO-2.68), les autres restent à la maison et la fiche le dit ; connexion par la console à la même adresse, code lié à `<adresse>/<nom>`, cookie `pi_forward` limité à `/<nom>` ; `internet_address` et `internet_reason` dans `GET api/services`, « Ouvrir » vers l'adresse internet depuis internet (grisé avec la raison sinon), avertissement de sécurité sur la fiche, 12 langues ; atténuations : en-tête `X-Pi-Appliance` exigé sur ce qui modifie l'API, console jamais dans un cadre. Tests Go, test Traefik relu (pas lancé ici, sans Docker), écran essayé dans Chromium.

## Critères d'acceptation

sur un vrai Pi avec `vdl.moulard.org`, depuis un téléphone en 5G : Hugo (mis à jour) s'ouvre à `https://vdl.moulard.org/hugo/` avec un certificat valide, pages, styles et liens compris ; un service « connectés » (Site web) demande la connexion de la console puis s'ouvre ; un service « maison seulement » ne s'ouvre pas ; dans la console ouverte depuis internet, « Ouvrir » mène à ces adresses ; test `system/tests/traefik-console-test.sh` réussi en CI ; Jekyll essayé avec un thème qui utilise `relative_url`.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
