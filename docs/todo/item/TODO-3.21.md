# TODO-3.21 — Retirer DuckDNS (demande de l'utilisateur du 2026-11-26), remplacé par l'adresse `<nom>.pi-appliance.com` tenue à jour chez OVH (TODO-3.20) : paquet `internal/ddns`, API `api/duckdns` …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-21
- **Dépend de** : TODO-3.20. **Fait le 2026-11-26** (spécification 7.1, 8.3) : `internal/ddns`, `api/duckdns`, la carte DuckDNS et ses 16 phrases dans les 12 langues retirés ; écran « Adresse sur internet » (`#internetAddressSection`), assistant, test d'accès, diagnostic et page de remise à zéro sans DuckDNS (textes en 12 langues) ; adresse publique du test d'accès lue par `addresses.LookupPublicIP` ; domaine personnel : alias conseillé vers `<nom>.pi-appliance.com` seulement (sinon `A`) ; `<données>/duckdns.json` effacé au démarrage de la console ; spécification, guide utilisateur, essais avec plusieurs Pi et README sans DuckDNS ; tests Go. `grep -rni duckdns` trouve encore, à dessein : l'effacement de `duckdns.json` (`cmd/pi-appliance/main.go`), le retrait des anciens `CNAME` vers DuckDNS chez OVH (`ovh.go`), la marque interdite dans les noms (`names.go`), des tests de reprise, l'historique (CHANGELOG, Todo-done, TODO, spécification). Reste : essai sur un vrai Pi (adresse gardée après la mise à jour, enregistrée en `A`). **Écran essayé dans Chromium le 2026-12-04** (`sh system/tests/console-cards-test.sh`, Playwright) : « Adresse sur internet » (`#internetAddressSection`) affichée dans « Mon Pi », sans DuckDNS ; le test passe en entier depuis la correction de sa vérification par thème (TODO-5.46). Tranché le 2026-11-26 : la version qui retire DuckDNS sort tout de suite (0.2.7), sans attendre le service d'adresses (TODO-3.5) ; l'utilisateur accepte que les Pi qui passaient par DuckDNS n'aient plus d'adresse sur internet (sauf adresse personnelle) jusqu'à l'installation du service d'adresses

## Objectif

Retirer DuckDNS (demande de l'utilisateur du 2026-11-26), remplacé par l'adresse `<nom>.pi-appliance.com` tenue à jour chez OVH (TODO-3.20) : paquet `internal/ddns`, API `api/duckdns`, carte DuckDNS de l'écran « Adresse sur internet » et ses textes dans les 12 langues, adresse DuckDNS de l'assistant (TODO-2.22), cible DuckDNS de la réservation ; mentions dans la spécification, le guide utilisateur, [Essais avec plusieurs Pi](../../essais-plusieurs-pi.md) et le README ; `<données>/duckdns.json` effacé à la mise à jour. Le domaine personnel (TODO-3.7) devient un alias vers `<nom>.pi-appliance.com`. Demande une version de la console.

## Critères d'acceptation

`grep -rni duckdns` ne trouve plus que l'historique (CHANGELOG, Todo-done) ; tests Go ; sur un vrai Pi, une adresse réservée avec DuckDNS est gardée après la mise à jour, enregistrée en `A` chez OVH.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
