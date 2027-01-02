# TODO-3.7 — Domaine personnel : guide OVH, avec étapes DNS chez OVH séparées des réglages dans la console (guide utilisateur)

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-14
- **Dépend de** : TODO-3.5, TODO-3.20

## Objectif

Domaine personnel : guide OVH, avec étapes DNS chez OVH séparées des réglages dans la console ([guide utilisateur](../../guide-utilisateur.md#domaine-personnel-chez-ovh)). Tâche ouverte : le guide signale l'indisponibilité du parcours ; avant de le rendre opérationnel, il faut TODO-3.2 et TODO-3.5 pour fournir l'adresse cible, puis la prise en charge du domaine et de ses certificats dans la console. Fait le 2026-11-21 pour la console seule : adresse personnelle de la console sur internet (spécification 8.3), à vérifier sur un vrai Pi avec `vdl.moulard.org` ; la carte dit l'entrée DNS à créer (CNAME vers pi-appliance.com ou DuckDNS, sinon A ; 0.1.9) ; les services s'ouvrent sous la même adresse, `https://<adresse>/<service>/`, sans autre entrée DNS (TODO-3.17, 2026-11-22). Tranché le 2026-11-26 : l'entrée DNS est un alias vers `<nom>.pi-appliance.com` seulement (sinon `A`), DuckDNS retiré (TODO-3.21). Guide refait le 2026-11-26 : étapes chez OVH (sous-domaine, entrée CNAME vers `<nom>.pi-appliance.com`, sinon A vers l'adresse IP de la box, pas d'entrée par service) séparées des réglages dans la console (adresse personnelle, ports 80 et 443, console sur internet, essai en 4G), avec l'avertissement que les adresses pi-appliance.com ne sont pas encore ouvertes. Reste : le service d'adresses en ligne (TODO-3.5) et l'essai de bout en bout avec `vdl.moulard.org` en suivant le guide seul.

## Critères d'acceptation

un domaine personnel (par exemple `vdl.moulard.org`) relié à la console et aux services, avec certificat Let's Encrypt, en suivant le guide seul.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
