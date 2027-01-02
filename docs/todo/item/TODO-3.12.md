# TODO-3.12 — Console ouverte sur internet avec double authentification (8.3)

- **Section du TODO** : 3. Étape 2 — Internet (7)
- **Lot** : LOT-13
- **Dépend de** : TODO-3.8

## Objectif

Console ouverte sur internet avec double authentification (8.3). Fait : carte « Console sur internet » (fermée par défaut, ouverte par un administrateur qui a la double authentification), routeur Traefik `console-internet.yml` écrit par la console pour les adresses internet du Pi avec certificat Let's Encrypt, refus depuis internet des comptes sans double authentification, actions sensibles réservées à la maison ; tests Go et Traefik. Double authentification plus obligatoire depuis le 2026-11-22 (décision de l'utilisateur, 8.3). Depuis internet (choix de l'utilisateur du 2026-11-25) : tout ce qu'un compte fait à la maison, les actions sensibles confirmées par mot de passe et code dans une fenêtre commune ; restent à la maison la création du premier compte et la réinitialisation par fichier `reset` (spécification 8.3).

## Critères d'acceptation

voir le point ci-dessous.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [ ] À vérifier sur un vrai Pi : ports 80 et 443 redirigés par la box, certificat Let's Encrypt obtenu pour l'adresse pi-appliance.com ou personnelle, connexion depuis un téléphone en 4G, fermeture.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
