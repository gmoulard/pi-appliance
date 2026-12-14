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

# Disque d'échange, pour la console (spécification 4, TODO-2.110) : un disque
# USB en exFAT (ou FAT32), lisible par Windows et Mac, autre que le disque des
# données et celui des sauvegardes, monté sur EXCHANGE_MOUNT et ouvert dans le
# service Partage réseau. Un disque déjà en exFAT, FAT32 ou NTFS est gardé tel quel,
# avec ses fichiers ; sinon la console propose de le formater en exFAT, avec
# accord. Les écritures vont tout de suite sur le disque (option sync) : un
# débranchement direct ne perd pas un fichier déjà copié. Toujours un objet
# JSON sur la sortie standard ; code de retour 0 si la demande a réussi, 1
# sinon (champs « error » et « message »).
#
#   exchange-disk.sh status              disques USB proposés, disque d'échange
#   exchange-disk.sh use /dev/sdb1       utiliser cette partition exFAT, FAT32 ou NTFS
#   exchange-disk.sh format /dev/sdb     effacer le disque, une partition exFAT, puis « use »
#   exchange-disk.sh eject               démonter pour débrancher ; remonté au rebranchement
#   exchange-disk.sh forget              ne plus utiliser ce disque, sans rien y effacer
#   exchange-disk.sh plugged <UUID>      (udev) disque branché : monter s'il est connu
#   exchange-disk.sh unplugged           (udev) disque débranché : démonter ce qui a disparu

# shellcheck source-path=SCRIPTDIR
set -eu

EXCHANGE_DIR=${EXCHANGE_DIR:-/mnt/pi-appliance-echange}
EXCHANGE_MOUNT=$EXCHANGE_DIR/disque
# Compte « partage » du service Partage réseau (UID_partage de son manifeste).
EXCHANGE_UID=${EXCHANGE_UID:-1000}

# Fonctions des disques des données et des sauvegardes : usb_disks, fail,
# data_disk, backup_device, first_partition, BACKUP_MOUNT, FSTAB.
BACKUP_LIB_ONLY=1
# shellcheck source=backup-disk.sh
. "${PI_LIB:-$(dirname "$0")}/backup-disk.sh"

# Partition montée comme disque d'échange ; vide sinon.
exchange_device() {
	findmnt -n -o SOURCE --mountpoint "$EXCHANGE_MOUNT" 2>/dev/null || true
}

# fstab_field <point de montage> <numéro de champ> : champ de la ligne de /etc/fstab.
fstab_field() {
	awk -v mount="$1" -v field="$2" '$2 == mount { print $field; exit }' "$FSTAB" 2>/dev/null || true
}

# Disque (chemin complet) d'une partition montée ; vide sinon.
disk_of() {
	if [ -n "$1" ]; then
		lsblk -n -p -o PKNAME "$1" 2>/dev/null | head -n 1
	fi
}

# Liste des disques USB sans le disque des données ni celui des sauvegardes.
proposed_disks() {
	usb_disks | jq --arg data "$(data_disk)" --arg backup "$(disk_of "$(backup_device)")" \
		'[.[] | select(.device != $data and .device != $backup)]'
}

status() {
	uuid=$(fstab_field "$EXCHANGE_MOUNT" 1 | sed 's/^UUID=//')
	proposed_disks | jq --arg device "$(exchange_device)" --arg uuid "$uuid" \
		--arg fstype "$(fstab_field "$EXCHANGE_MOUNT" 3)" --arg mount "$EXCHANGE_MOUNT" \
		'{disks: ., target: (if $uuid == "" then null else
			{uuid: $uuid, fstype: $fstype, device: (if $device == "" then null else $device end),
			 mounted: ($device != ""), mountpoint: $mount} end)}'
}

# check_device <périphérique> <champ> : un disque USB proposé, et pas encore
# de disque d'échange.
check_device() {
	case "$1" in
	/dev/[a-z]*) ;;
	*) fail invalid "Périphérique inconnu." ;;
	esac
	if ! proposed_disks | jq -e --arg dev "$1" --arg field "$2" 'any(.[]; .[$field] == $dev)' >/dev/null; then
		fail not-usb "Ce disque n'est pas un disque USB branché au Pi, ou il porte déjà les données des services ou les sauvegardes."
	fi
	if [ -n "$(fstab_field "$EXCHANGE_MOUNT" 1)" ]; then
		fail already "Un disque d'échange est déjà choisi."
	fi
}

# mount_options <type> : fichiers au compte « partage », écrits tout de suite.
# NE PAS retirer sync : sans lui, un disque débranché sans « Retirer le
# disque » perd les fichiers encore en mémoire du Pi (choix du 2026-12-11).
mount_options() {
	echo "noatime,sync,uid=$EXCHANGE_UID,gid=$EXCHANGE_UID,umask=0002"
}

use_partition() {
	part=$1
	fstype=$(lsblk -n -o FSTYPE "$part" 2>/dev/null | head -n 1)
	case "$fstype" in
	exfat | vfat) kind=$fstype ;;
	ntfs) kind=ntfs3 ;;
	*) fail not-exfat "Ce disque n'est pas lisible par Windows et Mac : il doit d'abord être formaté." ;;
	esac
	uuid=$(blkid -s UUID -o value "$part")
	if [ -z "$uuid" ]; then
		fail invalid "Ce disque n'a pas d'identifiant : formatez-le."
	fi
	mkdir -p "$EXCHANGE_MOUNT"
	# NE PAS ajouter l'option force de ntfs3 : un NTFS mal retiré de Windows
	# (ou en démarrage rapide) s'abîmerait en écrivant dessus.
	if ! mount -t "$kind" -o "$(mount_options)" "$part" "$EXCHANGE_MOUNT"; then
		if [ "$kind" = ntfs3 ]; then
			fail mount-failed "Le disque n'a pas pu être ouvert : il n'a sans doute pas été retiré proprement de Windows. Branchez-le sur un ordinateur Windows, faites « Éjecter », puis réessayez."
		fi
		fail mount-failed "Le disque n'a pas pu être ouvert."
	fi
	# nofail : le Pi démarre sans le disque ; il est remonté au rebranchement (udev).
	sed -i "\\# $EXCHANGE_MOUNT #d" "$FSTAB"
	echo "UUID=$uuid $EXCHANGE_MOUNT $kind $(mount_options),nofail 0 0" >>"$FSTAB"
	systemctl daemon-reload || true
	jq -n '{ok: true}'
}

format_disk() {
	disk=$1
	if usb_disks | jq -e --arg dev "$disk" 'any(.[]; .device == $dev and .mounted)' >/dev/null; then
		fail mounted "Ce disque est utilisé : débranchez-le et rebranchez-le, puis réessayez."
	fi
	wipefs --all --quiet "$disk"
	# Table MBR et type 7 : reconnue par toutes les versions de Windows et de macOS.
	printf 'label: dos\n,,7\n' | sfdisk --quiet "$disk"
	udevadm settle
	part=$(first_partition "$disk")
	if [ -z "$part" ]; then
		fail format-failed "Le formatage du disque a échoué."
	fi
	if ! mkfs.exfat -L PI-ECHANGE "$part" >/dev/null; then
		fail format-failed "Le formatage du disque a échoué."
	fi
	udevadm settle
	use_partition "$part"
}

# release <point de montage> : écrit ce qui reste, puis démonte.
release() {
	if findmnt -n --mountpoint "$1" >/dev/null 2>&1; then
		sync
		if ! umount "$1" 2>/dev/null; then
			fail busy "Le disque est en cours d'utilisation (copie ou partage réseau ouvert) : réessayez dans un moment."
		fi
	fi
}

eject() {
	if [ -z "$(exchange_device)" ]; then
		fail not-mounted "Le disque d'échange n'est pas branché."
	fi
	release "$EXCHANGE_MOUNT"
	jq -n '{ok: true}'
}

# NE PAS appeler wipefs, mkfs ni rm ici : les fichiers du disque
# appartiennent à l'utilisateur.
forget_disk() {
	release "$EXCHANGE_MOUNT"
	sed -i "\\# $EXCHANGE_MOUNT #d" "$FSTAB"
	systemctl daemon-reload || true
	jq -n '{ok: true}'
}

# Points de montage que udev remonte au rebranchement : disque d'échange et
# disque des sauvegardes (jamais celui des données : Docker doit être relancé).
replug_mounts() {
	echo "$EXCHANGE_MOUNT"
	echo "$BACKUP_MOUNT"
}

plugged() {
	case "${1:-}" in
	'' | *[!0-9A-Fa-f-]*) fail invalid "Identifiant de disque inconnu." ;;
	esac
	for mount in $(replug_mounts); do
		if [ "$(fstab_field "$mount" 1)" = "UUID=$1" ] && ! findmnt -n --mountpoint "$mount" >/dev/null 2>&1; then
			mkdir -p "$mount"
			if ! mount "$mount"; then
				fail mount-failed "Le disque rebranché n'a pas pu être ouvert."
			fi
		fi
	done
	jq -n '{ok: true}'
}

# Débranché sans « Retirer le disque » : le montage reste sur un périphérique
# disparu ; démonté (umount -l), il sera remonté au rebranchement.
unplugged() {
	for mount in $(replug_mounts); do
		source=$(findmnt -n -o SOURCE --mountpoint "$mount" 2>/dev/null || true)
		if [ -n "$source" ] && [ ! -b "$source" ]; then
			umount -l "$mount" || true
		fi
	done
	jq -n '{ok: true}'
}

# Lu par « . » depuis les tests : les fonctions seulement.
# shellcheck disable=SC2317
if [ "${EXCHANGE_LIB_ONLY:-}" = 1 ]; then return 0 2>/dev/null || exit 0; fi

case "${1:-}" in
status)
	status
	;;
use)
	check_device "${2:-}" partition
	use_partition "$2"
	;;
format)
	check_device "${2:-}" device
	format_disk "$2"
	;;
eject)
	eject
	;;
forget)
	forget_disk
	;;
plugged)
	plugged "${2:-}"
	;;
unplugged)
	unplugged
	;;
*)
	fail invalid "usage : exchange-disk.sh status | use <partition> | format <disque> | eject | forget | plugged <UUID> | unplugged"
	;;
esac
