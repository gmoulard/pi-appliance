# TODO-5.20 — Mode `-force` pour `pia`, pour ne plus avoir à confirmer la commande

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-7
- **Dépend de** : TODO-5.17. **Fait le 2026-11-24** : option `-force` (ou `--force`, `--forcer`), à toute place de la ligne, gardée par la relance sudo ; toutes les questions valent oui (`--oui`, `--yes`, et aussi `--confirmer` des options à risque de `installer`, choix fait seul) ; aide de `pia` et de `pia user`, spécification 5.2, guide ; test `TestForce`. Reste : essai sur un vrai Pi (`pia -force desinstaller …` par SSH, sans root)

## Objectif

Mode `-force` pour `pia`, pour ne plus avoir à confirmer la commande.

## Critères d'acceptation

`pia -force <commande>` (ou `pia <commande> -force`) fait l'action sans question ; aide et guide le disent ; tests Go.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
