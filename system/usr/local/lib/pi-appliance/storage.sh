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
# services) et de containerd (images et couches des conteneurs) sur le disque,
# sur un autre disque ou de retour sur la carte SD, formatage en ext4 avec
# accord. Toujours un objet JSON sur la sortie
# standard ; code de retour 0 si la demande a réussi, 1 sinon (champs « error »
# et « message »).
#
#   storage.sh status              disques USB, disque des données, déplacement en cours
#   storage.sh use /dev/sda1       placer les données sur cette partition ext4
#                                  (depuis la carte SD, ou depuis un autre disque USB)
#   storage.sh format /dev/sda     effacer le disque, une partition ext4, puis « use »
#   storage.sh sd                  remettre les données sur la carte SD
#   storage.sh containerd          données déjà sur le disque USB : y placer aussi
#                                  containerd (Pi installés avant la 0.5.3)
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
# NE PAS oublier containerd : depuis Docker 29, les images et les couches des
# conteneurs sont rangées par containerd, hors du data-root de Docker (carte SD
# pleine avec un disque USB presque vide, Pi du 2026-12-05).
CONTAINERD_ROOT=${CONTAINERD_ROOT:-/var/lib/containerd}
CONTAINERD_DROPIN=${CONTAINERD_DROPIN:-/etc/systemd/system/containerd.service.d/pi-appliance-data.conf}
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
# autre que le disque des données et le disque d'échange. Le disque des
# sauvegardes peut aussi recevoir les données (demande de l'utilisateur du
# 2026-12-14, TODO-2.114), sans être formaté : sa partition ext4 est montée une
# seconde fois sur DATA_MOUNT. Données déjà sur un disque USB : changement de
# disque (KIND=change).
check_device() {
	case "$1" in
	/dev/[a-z]*) ;;
	*) fail invalid "Périphérique inconnu." ;;
	esac
	if ! usb_disks | jq -e --arg dev "$1" --arg field "$2" 'any(.[]; .[$field] == $dev)' >/dev/null; then
		fail not-usb "Ce disque n'est pas un disque USB branché au Pi."
	fi
	if on_mount "$1" "$2" "${EXCHANGE_MOUNT:-/mnt/pi-appliance-echange/disque}"; then
		fail other-role "Ce disque sert d'échange avec un ordinateur."
	fi
	# NE PAS formater le disque des sauvegardes : les sauvegardes y sont.
	if on_mount "$1" "$2" "${BACKUP_MOUNT:-/mnt/pi-appliance-backup}"; then
		if [ "$2" != partition ]; then
			fail backup-disk "Ce disque porte les sauvegardes : il ne sera pas effacé."
		fi
		if [ "$(lsblk -n -o FSTYPE "$1" 2>/dev/null | head -n 1)" != ext4 ]; then
			fail not-ext4 "Ce disque porte les sauvegardes mais n'est pas réservé au Pi (ext4) : il ne peut pas recevoir les données des services."
		fi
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

# on_mount <périphérique> <champ> <point de montage> : le périphérique est le
# disque (ou la partition) monté sur ce point de montage.
on_mount() {
	part=$(findmnt -n -o SOURCE --mountpoint "$3" 2>/dev/null || true)
	[ -n "$part" ] && usb_disks | jq -e --arg dev "$1" --arg field "$2" --arg part "$part" \
		'any(.[]; .[$field] == $dev and .partition == $part)' >/dev/null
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

# enough_space <dossier de destination> <dossier source>… : ce que les
# sources présentes occupent, plus 10 %, doit tenir dans la place libre de la
# destination.
enough_space() {
	dest=$1
	shift
	need=0
	for source in "$@"; do
		if [ -e "$source" ]; then need=$((need + $(du -sxk "$source" | cut -f1))); fi
	done
	free=$(df -Pk "$dest" | awk 'NR == 2 { print $4 }')
	[ $((need + need / 10)) -le "$free" ]
}

# stop_docker, start_docker : tout ce qui écrit dans les données. NE PAS
# retirer le minuteur de vérification de Traefik : il relancerait Docker (et
# containerd, sur l'ancien dossier) pendant la copie.
stop_docker() {
	systemctl stop pi-appliance-traefik-check.timer pi-appliance-traefik.service docker.service docker.socket containerd.service
}
start_docker() {
	systemctl start containerd.service docker.service pi-appliance-traefik.service || return 1
	systemctl start pi-appliance-traefik-check.timer || true
}

# write_containerd_dropin : containerd range ses données sur le disque et ne
# démarre pas sans lui.
write_containerd_dropin() {
	mkdir -p "$(dirname "$CONTAINERD_DROPIN")"
	printf '[Unit]\nRequiresMountsFor=%s\n\n[Service]\nExecStart=\nExecStart=/usr/bin/containerd --root %s\n' \
		"$DATA_MOUNT" "$DATA_MOUNT/containerd" >"$CONTAINERD_DROPIN"
}

# fstab_line <uuid> : ligne du disque des données dans /etc/fstab.
fstab_line() {
	echo "UUID=$1 $DATA_MOUNT ext4 defaults,noatime,nofail 0 2"
}

# copy_or_create <source> <destination> : copie du dossier, ou dossier vide
# s'il n'existe pas.
copy_or_create() {
	if [ -e "$1" ]; then cp -a "$1" "$2"; else mkdir -p "$2"; fi
}

# Retour à la carte SD après un échec : ancienne configuration de Docker.
restore() {
	if [ -f "$DAEMON_JSON.before-usb" ]; then mv "$DAEMON_JSON.before-usb" "$DAEMON_JSON"; fi
	rm -f "$DOCKER_DROPIN" "$CONTAINERD_DROPIN"
	sed -i "\\# $DATA_MOUNT #d" "$FSTAB"
	systemctl daemon-reload
	rm -rf "${DATA_MOUNT:?}/docker" "${DATA_MOUNT:?}/containerd"
	umount "$DATA_MOUNT" 2>/dev/null || true
	start_docker || true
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
	# Place : ce que Docker et containerd occupent sur la carte SD, plus 10 %.
	if ! enough_space "$DATA_MOUNT" "$DOCKER_ROOT" "$CONTAINERD_ROOT"; then
		umount "$DATA_MOUNT" || true
		set_move failed not-enough-space "Le disque USB n'a pas assez de place libre pour les données des services."
		fail not-enough-space "Le disque USB n'a pas assez de place libre pour les données des services."
	fi
	# Un ancien dossier docker sur le disque (autre Pi, essai précédent) est mis de côté.
	set_aside "$DATA_MOUNT/docker"
	set_aside "$DATA_MOUNT/containerd"
	UNDO=restore
	sed -i "\\# $DATA_MOUNT #d" "$FSTAB"
	fstab_line "$uuid" >>"$FSTAB"
	stop_docker
	if ! cp -a "$DOCKER_ROOT" "$DATA_MOUNT/docker" || ! copy_or_create "$CONTAINERD_ROOT" "$DATA_MOUNT/containerd"; then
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
	write_containerd_dropin
	systemctl daemon-reload
	if ! start_docker; then
		stop_docker || true
		restore
		set_move failed start-failed "Docker n'a pas démarré sur le disque USB : les données restent sur la carte SD."
		fail start-failed "Docker n'a pas démarré sur le disque USB : les données restent sur la carte SD."
	fi
	rm -f "$DAEMON_JSON.before-usb"
	# Place rendue sur la carte SD.
	rm -rf "${DOCKER_ROOT:?}" "${CONTAINERD_ROOT:?}"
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
# garde le même data-root ($DATA_MOUNT/docker), containerd le même dossier
# ($DATA_MOUNT/containerd, copié s'il existe). En cas d'échec, retour à
# l'ancien disque ; l'ancien disque n'est jamais effacé.
undo_change() {
	stop_docker 2>/dev/null || true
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
		rm -rf "${NEW_MOUNT:?}/docker.partial" "${NEW_MOUNT:?}/containerd.partial"
		if [ "${new_copied:-}" = 1 ]; then rm -rf "${NEW_MOUNT:?}/docker" "${NEW_MOUNT:?}/containerd"; fi
		umount "$NEW_MOUNT" 2>/dev/null || true
	fi
	systemctl daemon-reload
	start_docker || true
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
	rm -rf "${NEW_MOUNT:?}/docker.partial" "${NEW_MOUNT:?}/containerd.partial"
	if ! enough_space "$NEW_MOUNT" "$DATA_MOUNT/docker" "$DATA_MOUNT/containerd"; then
		umount "$NEW_MOUNT" || true
		UNDO=
		set_move failed not-enough-space "Le nouveau disque USB n'a pas assez de place libre pour les données des services."
		fail not-enough-space "Le nouveau disque USB n'a pas assez de place libre pour les données des services."
	fi
	stop_docker
	if ! cp -a "$DATA_MOUNT/docker" "$NEW_MOUNT/docker.partial" ||
		{ [ -e "$DATA_MOUNT/containerd" ] && ! cp -a "$DATA_MOUNT/containerd" "$NEW_MOUNT/containerd.partial"; }; then
		undo_change
		fail_move copy-failed "La copie sur le nouveau disque USB a échoué"
	fi
	set_aside "$NEW_MOUNT/docker"
	set_aside "$NEW_MOUNT/containerd"
	mv "$NEW_MOUNT/docker.partial" "$NEW_MOUNT/docker"
	if [ -e "$NEW_MOUNT/containerd.partial" ]; then mv "$NEW_MOUNT/containerd.partial" "$NEW_MOUNT/containerd"; fi
	new_copied=1
	# Bascule : le nouveau disque prend la place de l'ancien.
	sed -i "\\# $DATA_MOUNT #d" "$FSTAB"
	fstab_line "$uuid" >>"$FSTAB"
	systemctl daemon-reload
	umount "$NEW_MOUNT"
	umount "$DATA_MOUNT"
	mount -o noatime "$part" "$DATA_MOUNT"
	if ! start_docker; then
		undo_change
		fail_move start-failed "Docker n'a pas démarré sur le nouveau disque USB"
	fi
	UNDO=
	# L'ancien disque, démonté, peut être débranché ; ses fichiers sont gardés.
	set_move "done"
	jq -n '{ok: true}'
}

# Retour sur la carte SD (KIND=sd) : copie du disque des données vers
# $DOCKER_ROOT (et $CONTAINERD_ROOT si containerd était sur le disque),
# data-root retiré de daemon.json, plus de dépendance au disque,
# disque démonté et retiré de /etc/fstab. En cas d'échec, retour au disque
# USB ; le disque USB n'est jamais effacé.
undo_sd() {
	stop_docker 2>/dev/null || true
	if [ -f "$DAEMON_JSON.before-sd" ]; then mv "$DAEMON_JSON.before-sd" "$DAEMON_JSON"; fi
	if [ -n "${old_dropin:-}" ]; then
		mkdir -p "$(dirname "$DOCKER_DROPIN")"
		printf '%s\n' "$old_dropin" >"$DOCKER_DROPIN"
	fi
	if [ -n "${old_containerd_dropin:-}" ]; then
		mkdir -p "$(dirname "$CONTAINERD_DROPIN")"
		printf '%s\n' "$old_containerd_dropin" >"$CONTAINERD_DROPIN"
	fi
	if [ -n "${old_fstab:-}" ] && ! grep -q " $DATA_MOUNT " "$FSTAB"; then
		echo "$old_fstab" >>"$FSTAB"
	fi
	systemctl daemon-reload
	if [ -z "$(data_device)" ]; then
		mount -o noatime "$old_part" "$DATA_MOUNT" || true
	fi
	# Copie faite par ce retour, pas encore utilisée : effacée.
	rm -rf "${DOCKER_ROOT:?}.partial" "${CONTAINERD_ROOT:?}.partial"
	if [ "${sd_copied:-}" = 1 ]; then rm -rf "${DOCKER_ROOT:?}"; fi
	if [ "${sd_copied:-}" = 1 ] && [ -n "${old_containerd_dropin:-}" ]; then rm -rf "${CONTAINERD_ROOT:?}"; fi
	start_docker || true
}

to_sd() {
	old_part=$(data_device)
	old_uuid=$(blkid -s UUID -o value "$old_part")
	old_fstab=$(grep " $DATA_MOUNT " "$FSTAB" || fstab_line "$old_uuid")
	old_dropin=$(cat "$DOCKER_DROPIN" 2>/dev/null || true)
	# Sans drop-in, containerd est resté sur la carte SD (Pi d'avant la 0.5.3).
	old_containerd_dropin=$(cat "$CONTAINERD_DROPIN" 2>/dev/null || true)
	containerd_data=
	if [ -n "$old_containerd_dropin" ]; then containerd_data=$DATA_MOUNT/containerd; fi
	sd_copied=
	set_move copying
	mkdir -p "$(dirname "$DOCKER_ROOT")"
	rm -rf "${DOCKER_ROOT:?}.partial" "${CONTAINERD_ROOT:?}.partial"
	# Place : ce que Docker et containerd occupent sur le disque USB, plus 10 %, sur la carte SD.
	if ! enough_space "$(dirname "$DOCKER_ROOT")" "$DATA_MOUNT/docker" ${containerd_data:+"$containerd_data"}; then
		set_move failed not-enough-space "La carte SD n'a pas assez de place libre pour les données des services : elles restent sur le disque USB."
		fail not-enough-space "La carte SD n'a pas assez de place libre pour les données des services : elles restent sur le disque USB."
	fi
	UNDO=undo_sd
	stop_docker
	if ! cp -a "$DATA_MOUNT/docker" "$DOCKER_ROOT.partial" ||
		{ [ -n "$containerd_data" ] && ! copy_or_create "$containerd_data" "$CONTAINERD_ROOT.partial"; }; then
		undo_sd
		fail_move copy-failed "La copie sur la carte SD a échoué"
	fi
	set_aside "$DOCKER_ROOT"
	mv "$DOCKER_ROOT.partial" "$DOCKER_ROOT"
	if [ -n "$containerd_data" ]; then
		set_aside "$CONTAINERD_ROOT"
		mv "$CONTAINERD_ROOT.partial" "$CONTAINERD_ROOT"
	fi
	sd_copied=1
	cp "$DAEMON_JSON" "$DAEMON_JSON.before-sd"
	jq 'del(."data-root")' "$DAEMON_JSON.before-sd" >"$DAEMON_JSON.tmp"
	mv "$DAEMON_JSON.tmp" "$DAEMON_JSON"
	rm -f "$DOCKER_DROPIN" "$CONTAINERD_DROPIN"
	sed -i "\\# $DATA_MOUNT #d" "$FSTAB"
	systemctl daemon-reload
	umount "$DATA_MOUNT"
	if ! start_docker; then
		undo_sd
		fail_move start-failed "Docker n'a pas démarré sur la carte SD"
	fi
	UNDO=
	rm -f "$DAEMON_JSON.before-sd"
	# Le disque USB, démonté, peut être débranché ; ses fichiers sont gardés.
	set_move "done"
	jq -n '{ok: true}'
}

# Rattrapage (commande « containerd », lancée par install.sh --update) : les
# données sont sur le disque USB mais containerd est resté sur la carte SD.
# Copie de $CONTAINERD_ROOT sur le disque, drop-in de containerd, carte SD
# libérée ; en cas d'échec, containerd reste sur la carte SD. Rien à faire
# (réponse « skipped ») sans disque des données, si containerd y est déjà ou
# si un déplacement est en cours.
undo_containerd() {
	stop_docker 2>/dev/null || true
	rm -f "$CONTAINERD_DROPIN"
	systemctl daemon-reload
	rm -rf "${DATA_MOUNT:?}/containerd.partial"
	if [ "${containerd_copied:-}" = 1 ]; then rm -rf "${DATA_MOUNT:?}/containerd"; fi
	start_docker || true
}

containerd_to_disk() {
	if [ -z "$(data_device)" ] || [ -s "$CONTAINERD_DROPIN" ]; then
		jq -n '{ok: true, skipped: true}'
		return 0
	fi
	case "$(jq -r '.state // ""' "$MOVE_FILE" 2>/dev/null || true)" in
	starting | formatting | copying)
		jq -n '{ok: true, skipped: true}'
		return 0
		;;
	esac
	KIND=use
	containerd_copied=
	set_move copying
	rm -rf "${DATA_MOUNT:?}/containerd.partial"
	if ! enough_space "$DATA_MOUNT" "$CONTAINERD_ROOT"; then
		set_move failed not-enough-space "Le disque USB n'a pas assez de place libre pour les images des services : elles restent sur la carte SD."
		fail not-enough-space "Le disque USB n'a pas assez de place libre pour les images des services : elles restent sur la carte SD."
	fi
	UNDO=undo_containerd
	stop_docker
	if ! copy_or_create "$CONTAINERD_ROOT" "$DATA_MOUNT/containerd.partial"; then
		undo_containerd
		UNDO=
		set_move failed copy-failed "La copie des images des services sur le disque USB a échoué : elles restent sur la carte SD."
		fail copy-failed "La copie des images des services sur le disque USB a échoué : elles restent sur la carte SD."
	fi
	set_aside "$DATA_MOUNT/containerd"
	mv "$DATA_MOUNT/containerd.partial" "$DATA_MOUNT/containerd"
	containerd_copied=1
	write_containerd_dropin
	systemctl daemon-reload
	if ! start_docker; then
		undo_containerd
		UNDO=
		set_move failed start-failed "Docker n'a pas démarré avec les images sur le disque USB : elles restent sur la carte SD."
		fail start-failed "Docker n'a pas démarré avec les images sur le disque USB : elles restent sur la carte SD."
	fi
	UNDO=
	rm -rf "${CONTAINERD_ROOT:?}"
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
containerd)
	containerd_to_disk
	;;
*)
	fail invalid "usage : storage.sh status | use <partition> | format <disque> | sd | containerd"
	;;
esac
