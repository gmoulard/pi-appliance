# TODO-2.11 — quand tout est bien setup, bouton Test WIFI

- **Section du TODO** : 2. Étape 1 — Local / Image système (4)
- **Lot** : LOT-3
- **Dépend de** : TODO-2.14

## Objectif

quand tout est bien setup, bouton Test WIFI. Réalisé (spécification 5.1) : « Tester le Wi-Fi » (ou le câble), `POST api/network/test` → `network.sh test`, sans couper le point d'accès (même puce, TODO-2.14) : relié, adresse, box, internet, nom en `.local`, réglage gardé après un redémarrage ; test sans Pi `system/tests/network-test.sh`. À vérifier sur un vrai Pi.

## Critères d'acceptation

essai réussi sur un vrai Pi : « Tester le Wi-Fi » et le câble donnent le bon résultat (relié, adresse, box, internet, nom en `.local`) sans couper le point d'accès.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
