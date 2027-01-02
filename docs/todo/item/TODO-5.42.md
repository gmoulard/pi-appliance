# TODO-5.42 — Application mobile : installation d'un Pi et adresses gardées (demandes de l'utilisateur du 2026-12-04) : bouton « Installer un nouveau Pi » en framboise ; plus de bouton « Appairer ce téléphone » …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-29
- **Dépend de** : TODO-5.31

## Objectif

Application mobile : installation d'un Pi et adresses gardées (demandes de l'utilisateur du 2026-12-04) : bouton « Installer un nouveau Pi » en framboise ; plus de bouton « Appairer ce téléphone » ; le Pi installé par son Wi-Fi de configuration est dans « Mes Pi » au retour, sans le rechercher ni retaper son compte ; bogue : l'application doit garder le nom et l'adresse IP du Pi dans la maison et sur internet, et essayer une autre adresse quand l'une ne répond pas. **Fait le 2026-12-04** (spécification 5.2 `api/hello` et 8.1 « Application installée », `mobile/README.md`) : « Installer un nouveau Pi » en bouton principal framboise (« Mes Pi » vide et « Ajouter un Pi ») ; appairage automatique dès qu'une session est ouverte par mot de passe dans la vue web (cookie regardé après chaque page et toutes les 3 secondes, sans fenêtre ni rechargement ; refus silencieux, nouvel essai à la page suivante), Pi gardé dans « Mes Pi » avec son identifiant et son adresse `<nom>.local` dès le compte créé, même si l'appairage échoue ; `api/hello` rend `local_ip` aux demandes venues de la maison (`internal/console/mobile.go`, test `TestHelloLocalIP`) ; Pi gardé avec `local_ip` et `internet_ip` (lecture des Pi gardés avant), essais dans l'ordre nom dans la maison, IP dans la maison, mDNS (Pi renommé reconnu à son identifiant), nom sur internet ; l'IP sur internet est seulement notée (la console sur internet ne s'ouvre que par son nom). Corrigé en passant : « Désappairer » ne retirait pas l'appairage gardé sur le téléphone (`PiStore.put`). `flutter analyze` et `flutter test` (Flutter 3.44.0), `go vet ./... && go test ./...` réussis. Demande une nouvelle version de la console (`local_ip`) et de l'application mobile.

## Critères d'acceptation

sur un vrai téléphone Android et un iPhone, installation d'un nouveau Pi par l'application : après la création du compte, message « Téléphone appairé », puis au retour dans « Mes Pi » le Pi y est et s'ouvre sans mot de passe ; un Pi dont `<nom>.local` ne se résout pas (Android) s'ouvre par son adresse IP gardée ; loin de la maison, il s'ouvre par son adresse internet ; le bouton « Installer un nouveau Pi » est framboise.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
