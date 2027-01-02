# TODO-3.18 — Domaine de redirection : un nom de domaine personnel (par exemple `nautilink.moulard.org`) qui pointe vers le Pi, pour lequel Traefik obtient un certificat Let's Encrypt et renvoie …

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-12
- **Dépend de** : TODO-3.1, TODO-3.17. Réalisé le 2026-11-25 (spécification 6.4, `internal/console/services_internet.go`) : jusqu'à 4 domaines par service, redirection 301 par Traefik, chemin gardé ; à vérifier sur un vrai Pi

## Objectif

Domaine de redirection : un nom de domaine personnel (par exemple `nautilink.moulard.org`) qui pointe vers le Pi, pour lequel Traefik obtient un certificat Let's Encrypt et renvoie (redirection permanente) vers le chemin d'un service (`https://vdl.moulard.org/nautilink/`), chemin de la demande gardé ; réglé depuis la fiche du service. Demande une version de la console.

## Critères d'acceptation

sur un vrai Pi, `https://nautilink.moulard.org/x` ouvert depuis un téléphone en 5G arrive à `https://vdl.moulard.org/nautilink/x` avec un certificat valide.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
