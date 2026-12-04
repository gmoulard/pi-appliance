#!/bin/sh
# This file is part of pi-appliance <https://github.com/gmoulard/pi-appliance>.
# Copyright (c) 2026 Guillaume Moulard.
#
# Licensed under the Creative Commons Attribution-NonCommercial-NoDerivatives
# 4.0 International License (CC BY-NC-ND 4.0), with the additional permissions
# of the LICENSE file at the root of the project: this file may be shared and
# integrated into another project unmodified, keeping this notice and a link to
# the project; modified versions may only be published to propose them to the
# official repository. Commercial use requires a separate licence from the
# author: guillaume@moulard.org.
#
# See <https://creativecommons.org/licenses/by-nc-nd/4.0/> and the LICENSE file.

# Disque USB des données des services, pour la console (spécification 4) :
# disques USB branchés, déplacement des données de Docker (volumes des
# services et images) sur le disque, sur un autre disque ou de retour sur la
# carte SD, formatage en ext4 avec accord. Toujours un objet JSON sur la sortie
# standard ; code de retour 0 si la demande a réussi, 1 sinon (champs « error »
# et « message »).
#
#   storage.sh status              disques USB, disque des données, déplacement en cours
#   storage.sh use /dev/sda1       placer les données sur cette partition ext4
#                                  (depuis la carte SD, ou depuis un autre disque USB)
#   storage.sh format /dev/sda     effacer le disque, une partition ext4, puis « use »
#   storage.sh sd                  remettre les données sur la carte SD
#
# « use », « format » et « sd » durent plusieurs minutes et arrêtent Docker,
# donc Traefik et l'accès à la console : ils se relancent hors du service de la
# console (systemd-run) et répondent tout de suite ; l'avancement se lit dans
# « status » (champ « move », dont « kind » vaut use, change ou sd). L'ancienne
# copie des données (sur l'ancien disque USB) n'est pas effacée.

# shellcheck source-path=SCRIPTDIR
set -eu

PI_STATE=${PI_STATE:-/var/lib/pi-appliance/system}
DATA_MOUNT=${DATA_MOUNT:-/mnt/pi-appliance-data}
DOCKER_ROOT=${DOCKER_ROOT:-/var/lib/docker}
DAEMON_JSON=${DAEMON_JSON:-/etc/docker/daemon.json}
DOCKER_DROPIN=${DOCKER_DROPIN:-/etc/systemd/system/docker.service.d/pi-appliance-data.conf}
NEW_MOUNT=${NEW_MOUNT:-/mnt/pi-appliance-data-new}
FSTAB=${FSTAB:-/etc/fstab}
MOVE_FILE=$PI_STATE/storage-move.json
# Sorte du déplacement en cours : use (carte SD vers disque USB), change (d'un
# disque USB à un autre), sd (disque USB vers carte SD).
KIND=${PI_STORAGE_KIND:-use}
# Retour arrière à faire si le script s'arrête sans prévenir (set -e).
UNDO=

# fail <code> <message>
fail() {
	jq -n --arg error "$1" --arg message "$2" '{ok: false, error: $error, message: $message}'
	exit 1
}

# set_move <état> [code] [message] : état du déplacement, lu par « status ».
set_move() {
	mkdir -p "$PI_STATE"
	jq -n --arg state "$1" --arg error "${2:-}" --arg message "${3:-}" --arg kind "$KIND" \
		--arg at "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
		'{state: $state, kind: $kind, error: $error, message: $message, at: $at}' >"$MOVE_FILE.tmp"
	mv "$MOVE_FILE.tmp" "$MOVE_FILE"
}

# Sortie JSON de lsblk vers la liste des disques USB, une entrée par disque :
# sa première partition (ou le disque lui-même s'il porte un système de
# fichiers sans partition).
usb_disks_json() {
	jq '[.blockdevices[]? | select(.type == "disk" and .tran == "usb")
		| . as $disk
		| ((.children // []) | map(select(.type == "part"))) as $parts
		| ($parts[0] // (if $disk.fstype then $disk else null end)) as $part
		| {
			device: $disk.name,
			model: (($disk.model // "") | gsub("^\\s+|\\s+$"; "")),
			sizeMB: (($disk.size | tonumber) / 1048576 | floor),
			partitions: ($parts | length),
			partition: ($part.name // null),
			fstype: ($part.fstype // ""),
			label: ($part.label // ""),
			mounted: ([$disk, $parts[]] | any(.mountpoint != null and .mountpoint != ""))
		}]'
}

usb_disks() {
	lsblk --json --bytes --paths --output NAME,TYPE,TRAN,SIZE,MODEL,FSTYPE,LABEL,MOUNTPOINT | usb_disks_json
}

# Partition qui porte aujourd'hui les données ; vide si elles sont sur la carte SD.
data_device() {
	findmnt -n -o SOURCE --mountpoint "$DATA_MOUNT" 2>/dev/null || true
}

status() {
	move='null'
	if [ -s "$MOVE_FILE" ]; then
		case "$(jq -r '.state // ""' "$MOVE_FILE")" in
		starting | formatting | copying)
			# Copie interrompue (Pi éteint pendant la copie) : le service n'existe plus.
			if ! systemctl is-active --quiet pi-appliance-storage.service; then
				KIND=$(jq -r '.kind // "use"' "$MOVE_FILE")
				set_move failed interrupted "Le déplacement a été interrompu : $(kept_text)"
			fi
			;;
		esac
		move=$(cat "$MOVE_FILE")
	fi
	usb_disks | jq --arg data "$(data_device)" --arg mount "$DATA_MOUNT" --argjson move "$move" \
		'{disks: ., data: (if $data == "" then null else {device: $data, mountpoint: $mount} end), move: $move}'
}

# kept_text : où restent les données après un échec, selon KIND.
kept_text() {
	case "$KIND" in
	change) echo "les données restent sur l'ancien disque USB." ;;
	sd) echo "les données restent sur le disque USB." ;;
	*) echo "les données restent sur la carte SD." ;;
	esac
}

# fail_move <code> <début du message> : échec du déplacement, avec où restent
# les données.
fail_move() {
	UNDO=
	set_move failed "$1" "$2 : $(kept_text)"
	fail "$1" "$2 : $(kept_text)"
}

# detach <commande> [périphérique] : relance le script hors du service de la console.
detach() {
	if [ "${PI_STORAGE_DETACHED:-}" = 1 ]; then return 0; fi
	case "$(jq -r '.state // ""' "$MOVE_FILE" 2>/dev/null || true)" in
	starting | formatting | copying) fail busy "Une copie des données est déjà en cours." ;;
	esac
	set_move starting
	if ! systemd-run --quiet --collect --unit=pi-appliance-storage \
		--setenv=PI_STORAGE_DETACHED=1 --setenv=PI_STORAGE_KIND="$KIND" "$0" "$@" >/dev/null 2>&1; then
		set_move failed failed "Le déplacement n'a pas pu démarrer."
		fail failed "Le déplacement n'a pas pu démarrer."
	fi
	jq -n '{ok: true, started: true}'
	exit 0
}

# check_device <périphérique> <champ> : le périphérique doit être un disque
# USB de la liste (champ « device ») ou sa partition (champ « partition »),
# autre que le disque des données. Données déjà sur un disque USB : changement
# de disque (KIND=change).
check_device() {
	case "$1" in
	/dev/[a-z]*) ;;
	*) fail invalid "Périphérique inconnu." ;;
	esac
	if ! usb_disks | jq -e --arg dev "$1" --arg field "$2" 'any(.[]; .[$field] == $dev)' >/dev/null; then
		fail not-usb "Ce disque n'est pas un disque USB branché au Pi."
	fi
	data=$(data_device)
	if [ -n "$data" ]; then
		if usb_disks | jq -e --arg dev "$1" --arg field "$2" --arg data "$data" \
			'any(.[]; .[$field] == $dev and .partition == $data)' >/dev/null || [ "$1" = "$data" ]; then
			fail same "Les données sont déjà sur ce disque."
		fi
		KIND=change
	fi
}

# check_sd : « sd » n'a de sens que si les données sont sur un disque USB.
check_sd() {
	if [ -z "$(data_device)" ]; then
		fail already "Les données sont déjà sur la carte SD."
	fi
	KIND=sd
}

# set_aside <dossier> : un ancien dossier docker (autre Pi, essai précédent)
# est mis de côté, jamais effacé.
set_aside() {
	if [ -e "$1" ]; then
		mv "$1" "$1.old-$(date +%Y%m%d%H%M%S)"
	fi
}

# enough_space <dossier source> <dossier de destination> : ce que la source
# occupe, plus 10 %, doit tenir dans la place libre de la destination.
enough_space() {
	need=$(du -sxk "$1" | cut -f1)
	free=$(df -Pk "$2" | awk 'NR == 2 { print $4 }')
	[ $((need + need / 10)) -le "$free" ]
}

# fstab_line <uuid> : ligne du disque des données dans /etc/fstab.
fstab_line() {
	echo "UUID=$1 $DATA_MOUNT ext4 defaults,noatime,nofail 0 2"
}

# Retour à la carte SD après un échec : ancienne configuration de Docker.
restore() {
	if [ -f "$DAEMON_JSON.before-usb" ]; then mv "$DAEMON_JSON.before-usb" "$DAEMON_JSON"; fi
	rm -f "$DOCKER_DROPIN"
	sed -i "\\# $DATA_MOUNT #d" "$FSTAB"
	systemctl daemon-reload
	rm -rf "${DATA_MOUNT:?}/docker"
	umount "$DATA_MOUNT" 2>/dev/null || true
	systemctl start docker.service pi-appliance-traefik.service || true
}

use_partition() {
	part=$1
	if [ "$(lsblk -n -o FSTYPE "$part" 2>/dev/null | head -n 1)" != ext4 ]; then
		set_move failed not-ext4 "Ce disque doit d'abord être formaté."
		fail not-ext4 "Ce disque doit d'abord être formaté."
	fi
	uuid=$(blkid -s UUID -o value "$part")
	set_move copying
	mkdir -p "$DATA_MOUNT"
	if ! findmnt -n --mountpoint "$DATA_MOUNT" >/dev/null 2>&1; then
		mount -o noatime "$part" "$DATA_MOUNT"
	fi
	# Place : ce que Docker occupe sur la carte SD, plus 10 %.
	if ! enough_space "$DOCKER_ROOT" "$DATA_MOUNT"; then
		umount "$DATA_MOUNT" || true
		set_move failed not-enough-space "Le disque USB n'a pas assez de place libre pour les données des services."
		fail not-enough-space "Le disque USB n'a pas assez de place libre pour les données des services."
	fi
	# Un ancien dossier docker sur le disque (autre Pi, essai précédent) est mis de côté.
	set_aside "$DATA_MOUNT/docker"
	UNDO=restore
	sed -i "\\# $DATA_MOUNT #d" "$FSTAB"
	fstab_line "$uuid" >>"$FSTAB"
	systemctl stop pi-appliance-traefik.service docker.service docker.socket
	if ! cp -a "$DOCKER_ROOT" "$DATA_MOUNT/docker"; then
		restore
		set_move failed copy-failed "La copie sur le disque USB a échoué : les données restent sur la carte SD."
		fail copy-failed "La copie sur le disque USB a échoué : les données restent sur la carte SD."
	fi
	cp "$DAEMON_JSON" "$DAEMON_JSON.before-usb"
	jq --arg root "$DATA_MOUNT/docker" '. + {"data-root": $root}' "$DAEMON_JSON.before-usb" >"$DAEMON_JSON.tmp"
	mv "$DAEMON_JSON.tmp" "$DAEMON_JSON"
	# Sans le disque, Docker ne démarre pas : sinon il repartirait à vide sur la carte SD.
	mkdir -p "$(dirname "$DOCKER_DROPIN")"
	printf '[Unit]\nRequiresMountsFor=%s\n' "$DATA_MOUNT" >"$DOCKER_DROPIN"
	systemctl daemon-reload
	if ! systemctl start docker.service pi-appliance-traefik.service; then
		systemctl stop pi-appliance-traefik.service docker.service docker.socket || true
		restore
		set_move failed start-failed "Docker n'a pas démarré sur le disque USB : les données restent sur la carte SD."
		fail start-failed "Docker n'a pas démarré sur le disque USB : les données restent sur la carte SD."
	fi
	rm -f "$DAEMON_JSON.before-usb"
	# Place rendue sur la carte SD.
	rm -rf "${DOCKER_ROOT:?}"
	set_move "done"
	jq -n '{ok: true}'
}

# first_partition <disque> : première partition du disque. NE PAS retirer -l :
# sans lui, lsblk dessine l'arborescence et rend « └─/dev/sda1 » (essai sur un
# vrai Pi du 2026-12-04 : mkfs.ext4 ne trouvait pas la partition).
first_partition() {
	lsblk -l -n -p -o NAME,TYPE "$1" | awk '$2 == "part" { print $1; exit }'
}

format_disk() {
	disk=$1
	if usb_disks | jq -e --arg dev "$disk" 'any(.[]; .device == $dev and .mounted)' >/dev/null; then
		fail mounted "Ce disque est utilisé : débranchez-le et rebranchez-le, puis réessayez."
	fi
	set_move formatting
	wipefs --all --quiet "$disk"
	printf 'label: gpt\n,,L\n' | sfdisk --quiet "$disk"
	udevadm settle
	part=$(first_partition "$disk")
	if [ -z "$part" ]; then
		set_move failed format-failed "Le formatage du disque a échoué."
		fail format-failed "Le formatage du disque a échoué."
	fi
	mkfs.ext4 -q -F -L pi-appliance "$part"
	udevadm settle
	if [ "$KIND" = change ]; then
		change_partition "$part"
	else
		use_partition "$part"
	fi
}

# Changement de disque (KIND=change) : copie du disque des données vers une
# autre partition ext4, montée à part, puis bascule de /etc/fstab ; Docker
# garde le même data-root ($DATA_MOUNT/docker). En cas d'échec, retour à
# l'ancien disque ; l'ancien disque n'est jamais effacé.
undo_change() {
	systemctl stop pi-appliance-traefik.service docker.service docker.socket 2>/dev/null || true
	if [ -n "${old_fstab:-}" ] && ! grep -q "^UUID=$old_uuid " "$FSTAB"; then
		sed -i "\\# $DATA_MOUNT #d" "$FSTAB"
		echo "$old_fstab" >>"$FSTAB"
	fi
	if [ "$(data_device)" != "$old_part" ]; then
		umount "$DATA_MOUNT" 2>/dev/null || true
		mount -o noatime "$old_part" "$DATA_MOUNT" || true
	fi
	# Copie faite par ce changement, pas encore utilisée : effacée.
	if [ "${new_copied:-}" = 1 ] && ! findmnt -n --mountpoint "$NEW_MOUNT" >/dev/null 2>&1; then
		mount -o noatime "$part" "$NEW_MOUNT" || true
	fi
	if findmnt -n --mountpoint "$NEW_MOUNT" >/dev/null 2>&1; then
		rm -rf "${NEW_MOUNT:?}/docker.partial"
		if [ "${new_copied:-}" = 1 ]; then rm -rf "${NEW_MOUNT:?}/docker"; fi
		umount "$NEW_MOUNT" 2>/dev/null || true
	fi
	systemctl daemon-reload
	systemctl start docker.service pi-appliance-traefik.service || true
}

change_partition() {
	part=$1
	if [ "$(lsblk -n -o FSTYPE "$part" 2>/dev/null | head -n 1)" != ext4 ]; then
		set_move failed not-ext4 "Ce disque doit d'abord être formaté."
		fail not-ext4 "Ce disque doit d'abord être formaté."
	fi
	uuid=$(blkid -s UUID -o value "$part")
	old_part=$(data_device)
	old_uuid=$(blkid -s UUID -o value "$old_part")
	old_fstab=$(grep " $DATA_MOUNT " "$FSTAB" || fstab_line "$old_uuid")
	new_copied=
	set_move copying
	mkdir -p "$NEW_MOUNT"
	if ! findmnt -n --mountpoint "$NEW_MOUNT" >/dev/null 2>&1; then
		mount -o noatime "$part" "$NEW_MOUNT"
	fi
	UNDO=undo_change
	# Copie inachevée d'un essai précédent : la nôtre, effacée.
	rm -rf "${NEW_MOUNT:?}/docker.partial"
	if ! enough_space "$DATA_MOUNT/docker" "$NEW_MOUNT"; then
		umount "$NEW_MOUNT" || true
		UNDO=
		set_move failed not-enough-space "Le nouveau disque USB n'a pas assez de place libre pour les données des services."
		fail not-enough-space "Le nouveau disque USB n'a pas assez de place libre pour les données des services."
	fi
	systemctl stop pi-appliance-traefik.service docker.service docker.socket
	if ! cp -a "$DATA_MOUNT/docker" "$NEW_MOUNT/docker.partial"; then
		undo_change
		fail_move copy-failed "La copie sur le nouveau disque USB a échoué"
	fi
	set_aside "$NEW_MOUNT/docker"
	mv "$NEW_MOUNT/docker.partial" "$NEW_MOUNT/docker"
	new_copied=1
	# Bascule : le nouveau disque prend la place de l'ancien.
	sed -i "\\# $DATA_MOUNT #d" "$FSTAB"
	fstab_line "$uuid" >>"$FSTAB"
	systemctl daemon-reload
	umount "$NEW_MOUNT"
	umount "$DATA_MOUNT"
	mount -o noatime "$part" "$DATA_MOUNT"
	if ! systemctl start docker.service pi-appliance-traefik.service; then
		undo_change
		fail_move start-failed "Docker n'a pas démarré sur le nouveau disque USB"
	fi
	UNDO=
	# L'ancien disque, démonté, peut être débranché ; ses fichiers sont gardés.
	set_move "done"
	jq -n '{ok: true}'
}

# Retour sur la carte SD (KIND=sd) : copie du disque des données vers
# $DOCKER_ROOT, data-root retiré de daemon.json, plus de dépendance au disque,
# disque démonté et retiré de /etc/fstab. En cas d'échec, retour au disque
# USB ; le disque USB n'est jamais effacé.
undo_sd() {
	systemctl stop pi-appliance-traefik.service docker.service docker.socket 2>/dev/null || true
	if [ -f "$DAEMON_JSON.before-sd" ]; then mv "$DAEMON_JSON.before-sd" "$DAEMON_JSON"; fi
	if [ -n "${old_dropin:-}" ]; then
		mkdir -p "$(dirname "$DOCKER_DROPIN")"
		printf '%s\n' "$old_dropin" >"$DOCKER_DROPIN"
	fi
	if [ -n "${old_fstab:-}" ] && ! grep -q " $DATA_MOUNT " "$FSTAB"; then
		echo "$old_fstab" >>"$FSTAB"
	fi
	systemctl daemon-reload
	if [ -z "$(data_device)" ]; then
		mount -o noatime "$old_part" "$DATA_MOUNT" || true
	fi
	# Copie faite par ce retour, pas encore utilisée : effacée.
	rm -rf "${DOCKER_ROOT:?}.partial"
	if [ "${sd_copied:-}" = 1 ]; then rm -rf "${DOCKER_ROOT:?}"; fi
	systemctl start docker.service pi-appliance-traefik.service || true
}

to_sd() {
	old_part=$(data_device)
	old_uuid=$(blkid -s UUID -o value "$old_part")
	old_fstab=$(grep " $DATA_MOUNT " "$FSTAB" || fstab_line "$old_uuid")
	old_dropin=$(cat "$DOCKER_DROPIN" 2>/dev/null || true)
	sd_copied=
	set_move copying
	mkdir -p "$(dirname "$DOCKER_ROOT")"
	rm -rf "${DOCKER_ROOT:?}.partial"
	# Place : ce que Docker occupe sur le disque USB, plus 10 %, sur la carte SD.
	if ! enough_space "$DATA_MOUNT/docker" "$(dirname "$DOCKER_ROOT")"; then
		set_move failed not-enough-space "La carte SD n'a pas assez de place libre pour les données des services : elles restent sur le disque USB."
		fail not-enough-space "La carte SD n'a pas assez de place libre pour les données des services : elles restent sur le disque USB."
	fi
	UNDO=undo_sd
	systemctl stop pi-appliance-traefik.service docker.service docker.socket
	if ! cp -a "$DATA_MOUNT/docker" "$DOCKER_ROOT.partial"; then
		undo_sd
		fail_move copy-failed "La copie sur la carte SD a échoué"
	fi
	set_aside "$DOCKER_ROOT"
	mv "$DOCKER_ROOT.partial" "$DOCKER_ROOT"
	sd_copied=1
	cp "$DAEMON_JSON" "$DAEMON_JSON.before-sd"
	jq 'del(."data-root")' "$DAEMON_JSON.before-sd" >"$DAEMON_JSON.tmp"
	mv "$DAEMON_JSON.tmp" "$DAEMON_JSON"
	rm -f "$DOCKER_DROPIN"
	sed -i "\\# $DATA_MOUNT #d" "$FSTAB"
	systemctl daemon-reload
	umount "$DATA_MOUNT"
	if ! systemctl start docker.service pi-appliance-traefik.service; then
		undo_sd
		fail_move start-failed "Docker n'a pas démarré sur la carte SD"
	fi
	UNDO=
	rm -f "$DAEMON_JSON.before-sd"
	# Le disque USB, démonté, peut être débranché ; ses fichiers sont gardés.
	set_move "done"
	jq -n '{ok: true}'
}

# Sortie imprévue (set -e) pendant le déplacement : retour à la carte SD,
# pour ne laisser ni Docker arrêté ni un état « en cours » sans fin.
on_exit() {
	code=$?
	state=$(jq -r '.state // ""' "$MOVE_FILE" 2>/dev/null || true)
	case "$state" in
	starting | formatting | copying)
		if [ "$code" -ne 0 ]; then
			if [ "$state" = copying ] && [ -n "$UNDO" ]; then "$UNDO" || true; fi
			set_move failed failed "Le déplacement a échoué : $(kept_text)"
		fi
		;;
	esac
}

# Lu par « . » depuis les tests : les fonctions seulement.
# shellcheck disable=SC2317
if [ "${STORAGE_LIB_ONLY:-}" = 1 ]; then return 0 2>/dev/null || exit 0; fi

if [ "${PI_STORAGE_DETACHED:-}" = 1 ]; then trap on_exit EXIT; fi

case "${1:-}" in
status)
	status
	;;
use)
	check_device "${2:-}" partition
	detach use "$2"
	if [ "$KIND" = change ]; then
		change_partition "$2"
	else
		use_partition "$2"
	fi
	;;
format)
	check_device "${2:-}" device
	detach format "$2"
	format_disk "$2"
	;;
sd)
	check_sd
	detach sd
	to_sd
	;;
*)
	fail invalid "usage : storage.sh status | use <partition> | format <disque> | sd"
	;;
esac
