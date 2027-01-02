# TODO-2.63 — Mise à jour du premier démarrage dans l'assistant (5.1, choix de l'utilisateur du 2026-11-21) : l'image n'est reconstruite que de loin en loin, le Pi doit donc se mettre à jour une fois, d'office …

- **Section du TODO** : 2. Étape 1 — Local / Image système (4)
- **Lot** : LOT-4
- **Dépend de** : TODO-2.11, TODO-4.5

## Objectif

Mise à jour du premier démarrage dans l'assistant (5.1, choix de l'utilisateur du 2026-11-21) : l'image n'est reconstruite que de loin en loin, le Pi doit donc se mettre à jour une fois, d'office, pendant la mise en route. Réalisé (spécification 5.1 « Mise à jour du premier démarrage », 9.2) ; reste l'essai sur un vrai Pi et la nouvelle image. Tranché le 2026-11-26 : la nouvelle image à flasher sera construite quand ce sera utile, pas maintenant (sur demande de l'utilisateur, case « image » du workflow « Tag »).

## Critères d'acceptation

sur un Pi neuf avec internet, l'assistant installe une fois les correctifs du système puis la dernière version de pi-appliance, reprend après le redémarrage de la console, saute l'étape sans internet, explique un échec ; textes dans les 12 langues ; nouvelle image construite sur demande de l'utilisateur.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [~] Étape « La mise à jour du Pi » après le test du réseau réussi (internet joignable) : système (`api/updates/check`, puis `api/updates/system` avec la jauge en %), puis dernière version de pi-appliance (`api/updates/appliance`), sans bouton à cliquer ; « Continuer » ensuite, le redémarrage de la fin de l'assistant termine les mises à jour du système (noyau). Essayé dans Chromium avec une console simulée ; à vérifier sur un vrai Pi.
- [~] Une seule fois : marque `wizard-update-done` (`POST api/wizard/update`, effacée par la remise à zéro, rendue par la session `wizard_updated`), posée avant l'installation de pi-appliance, à la fin ou après un échec ; reprise après le redémarrage de la console (page rechargée, test du réseau refait seul, puis « Le Pi est à jour »). Test Go ; essayé dans Chromium ; à vérifier sur un vrai Pi.
- [~] Sans internet : étape sautée ; en cas d'échec : message en langage courant avec la raison, mise à jour possible plus tard dans « Mon Pi », mise en route qui continue (redémarrage proposé à la fin). Essayé dans Chromium ; à vérifier sur un vrai Pi.
- [x] Ensuite, plus rien d'automatique : spécification 9.2 et TODO-1.17 complétés par cette seule exception ; textes dans les 12 langues de la console (test `TestTranslations`).
- [ ] Nouvelle image une fois l'étape faite (sur demande expresse de l'utilisateur) : une image plus ancienne a l'ancien assistant et ne se met pas à jour.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
