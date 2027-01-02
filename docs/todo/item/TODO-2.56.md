# TODO-2.56 — Nom d'hôte inattendu `pi3b-plus` (nom DHCP `pi3b-plus.home`) au lieu de `pi-appliance-<4 derniers caractères de la MAC>` donné par `name.sh boot` …

- **Section du TODO** : 2. Étape 1 — Local / Console (5)
- **Lot** : LOT-2
- **Dépend de** : aucune

## Objectif

Nom d'hôte inattendu `pi3b-plus` (nom DHCP `pi3b-plus.home`) au lieu de `pi-appliance-<4 derniers caractères de la MAC>` donné par `name.sh boot`, sans réglage dans Raspberry Pi Imager d'après l'utilisateur (même essai). À comprendre : contenu de `/var/lib/pi-appliance/system/name`, nom changé dans la console, réglages d'Imager appliqués malgré tout (`/boot/firmware/firstrun.sh` ou `custom.toml`), ordre entre `name.sh boot` et le premier démarrage de Raspberry Pi OS. Cause probable trouvée : pi-gen `2026-10-06-raspios-trixie-arm64` installe cloud-init (`ENABLE_CLOUD_INIT=1` par défaut), qui applique à chaque démarrage le nom d'hôte du fichier `user-data` écrit par Raspberry Pi Imager quand des réglages sont enregistrés (Imager les réutilise sans le redemander). Corrigé (spécification 4) : `preserve_hostname: true` dans `/etc/cloud/cloud.cfg.d/99-pi-appliance.cfg`, vérifié par `01-check`.

## Critères d'acceptation

essai réussi sur un vrai Pi : carte flashée avec des réglages d'Imager, nom `pi-appliance-XXXX` gardé après plusieurs redémarrages.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Sous-points

- [ ] À vérifier sur le Pi 3B+ : `/boot/firmware/user-data` (ligne `hostname:`), `cloud-init status`, puis nom `pi-appliance-XXXX` gardé avec une image corrigée.
- [~] Couper aussi les autres réglages d'Imager (compte, SSH, Wi-Fi, appliqués par cloud-init et netplan) ? Décision de l'utilisateur (2026-11-20) : « ne pas couper SSH ». Réalisé (spécification 4) : Wi-Fi d'Imager ignoré (`network: {config: disabled}` dans `99-pi-appliance.cfg`, vérifié par `01-check` : pas de netplan qui gênerait le Wi-Fi de configuration), `/etc/hosts` laissé à `name.sh` (`manage_etc_hosts: false`) ; compte et SSH d'Imager gardés (SSH demande un compte), fuseau horaire et clavier aussi. À vérifier sur un vrai Pi : carte flashée avec Wi-Fi, compte et SSH dans Imager, puis Wi-Fi de configuration ouvert, pas de `/etc/netplan/50-cloud-init.yaml`, connexion SSH possible.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
