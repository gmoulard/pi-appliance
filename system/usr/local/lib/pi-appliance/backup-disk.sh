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

# Disque USB des sauvegardes, pour la console (spécification 9.1) : un disque
# USB autre que le disque d'échange, monté sur BACKUP_MOUNT ; le disque des
# données peut aussi les recevoir (TODO-2.114, sa partition ext4 montée une
# seconde fois). Un disque déjà en ext4, en exFAT ou en FAT32 (lisibles par
# Windows et Mac, TODO-2.110) est utilisé tel quel, sans rien effacer ; sinon la console propose de le
# formater en ext4 ou en exFAT, avec accord. Toujours un objet JSON sur la sortie standard ; code de retour 0 si
# la demande a réussi, 1 sinon (champs « error » et « message »).
#
#   backup-disk.sh status              disques USB proposés, disque de sauvegarde
#   backup-disk.sh use /dev/sdb1       sauvegarder sur cette partition ext4, exFAT ou FAT32
#   backup-disk.sh format /dev/sdb [exfat]
#                                      effacer le disque, une partition ext4 (ou exFAT), puis « use »
#   backup-disk.sh forget              ne plus sauvegarder sur ce disque (remise à zéro), sans rien y effacer

# shellcheck source-path=SCRIPTDIR
set -eu

BACKUP_MOUNT=${BACKUP_MOUNT:-/mnt/pi-appliance-backup}
FSTAB=${FSTAB:-/etc/fstab}
EXCHANGE_MOUNT=${EXCHANGE_MOUNT:-/mnt/pi-appliance-echange/disque}

# Fonctions du disque des données : usb_disks, data_device, fail.
STORAGE_LIB_ONLY=1
# shellcheck source=storage.sh
. "${PI_LIB:-$(dirname "$0")}/storage.sh"

# Disque (chemin complet) qui porte les données des services ; vide sur la carte SD.
data_disk() {
	data=$(data_device)
	if [ -n "$data" ]; then
		lsblk -n -p -o PKNAME "$data" 2>/dev/null | head -n 1
	fi
}

# Partition montée comme disque de sauvegarde ; vide sinon.
backup_device() {
	findmnt -n -o SOURCE --mountpoint "$BACKUP_MOUNT" 2>/dev/null || true
}

# Liste des disques USB (usb_disks_json) sans le disque d'échange, s'il est donné.
without_exchange_disk() {
	jq --arg exchange "$1" '[.[] | select(.device != $exchange)]'
}

# Disque (chemin complet) qui porte le disque d'échange ; vide sinon.
exchange_disk() {
	part=$(findmnt -n -o SOURCE --mountpoint "$EXCHANGE_MOUNT" 2>/dev/null || true)
	if [ -n "$part" ]; then
		lsblk -n -p -o PKNAME "$part" 2>/dev/null | head -n 1
	fi
}

status() {
	target=$(backup_device)
	usb_disks | without_exchange_disk "$(exchange_disk)" | jq --arg target "$target" --arg mount "$BACKUP_MOUNT" \
		'{disks: ., target: (if $target == "" then null else {device: $target, mountpoint: $mount} end)}'
}

# check_device <périphérique> <champ> : un disque USB de la liste, pas le
# disque d'échange ; le disque des données n'est jamais formaté.
check_device() {
	case "$1" in
	/dev/[a-z]*) ;;
	*) fail invalid "Périphérique inconnu." ;;
	esac
	if ! usb_disks | without_exchange_disk "$(exchange_disk)" | jq -e --arg dev "$1" --arg field "$2" 'any(.[]; .[$field] == $dev)' >/dev/null; then
		fail not-usb "Ce disque n'est pas un disque USB branché au Pi, ou il sert d'échange avec un ordinateur."
	fi
	# NE PAS formater le disque des données : les services y sont.
	if [ "$2" = device ] && [ "$1" = "$(data_disk)" ]; then
		fail data-disk "Ce disque porte les données des services : il ne sera pas effacé."
	fi
	if [ -n "$(backup_device)" ]; then
		fail already "Un disque de sauvegarde est déjà utilisé."
	fi
}

# backup_options <type> : options de montage. exFAT et FAT32 n'ont ni
# propriétaire ni droits : tout appartient à root, lisible par lui seul (comme
# le chmod 0700 de l'ext4).
backup_options() {
	case "$1" in
	exfat | vfat) echo "noatime,uid=0,gid=0,fmask=0177,dmask=0077" ;;
	*) echo "defaults,noatime" ;;
	esac
}

use_partition() {
	part=$1
	fstype=$(lsblk -n -o FSTYPE "$part" 2>/dev/null | head -n 1)
	case "$fstype" in
	ext4 | exfat | vfat) ;;
	*) fail not-ext4 "Ce disque doit d'abord être formaté." ;;
	esac
	uuid=$(blkid -s UUID -o value "$part")
	mkdir -p "$BACKUP_MOUNT"
	if ! mount -t "$fstype" -o "$(backup_options "$fstype")" "$part" "$BACKUP_MOUNT"; then
		fail mount-failed "Le disque n'a pas pu être ouvert."
	fi
	mkdir -p "$BACKUP_MOUNT/pi-appliance-backups"
	if [ "$fstype" = ext4 ]; then
		chmod 0700 "$BACKUP_MOUNT/pi-appliance-backups"
	fi
	# nofail : le Pi démarre sans le disque ; les sauvegardes attendent qu'on le
	# rebranche (remonté par udev, exchange-disk.sh plugged).
	sed -i "\\# $BACKUP_MOUNT #d" "$FSTAB"
	passno=2
	if [ "$fstype" != ext4 ]; then passno=0; fi
	echo "UUID=$uuid $BACKUP_MOUNT $fstype $(backup_options "$fstype"),nofail 0 $passno" >>"$FSTAB"
	systemctl daemon-reload || true
	jq -n '{ok: true}'
}

# NE PAS appeler wipefs, mkfs ni rm ici : les sauvegardes du disque
# appartiennent à l'utilisateur (remise à zéro, spécification 8.5).
forget_disk() {
	sed -i "\\# $BACKUP_MOUNT #d" "$FSTAB"
	if [ -n "$(backup_device)" ]; then
		sync
		if ! umount "$BACKUP_MOUNT" 2>/dev/null && ! umount -l "$BACKUP_MOUNT"; then
			fail umount-failed "Le disque de sauvegarde n'a pas pu être libéré : débranchez-le."
		fi
	fi
	systemctl daemon-reload || true
	jq -n '{ok: true}'
}

# first_partition <disque> : première partition du disque. NE PAS retirer -l :
# sans lui, lsblk dessine l'arborescence et rend « └─/dev/sda1 » (essai sur un
# vrai Pi du 2026-12-04 : mkfs.ext4 ne trouvait pas la partition).
first_partition() {
	lsblk -l -n -p -o NAME,TYPE "$1" | awk '$2 == "part" { print $1; exit }'
}

# format_disk <disque> [exfat]
format_disk() {
	disk=$1
	fs=${2:-ext4}
	case "$fs" in
	ext4 | exfat) ;;
	*) fail invalid "Format inconnu." ;;
	esac
	if usb_disks | jq -e --arg dev "$disk" 'any(.[]; .device == $dev and .mounted)' >/dev/null; then
		fail mounted "Ce disque est utilisé : débranchez-le et rebranchez-le, puis réessayez."
	fi
	wipefs --all --quiet "$disk"
	if [ "$fs" = exfat ]; then
		printf 'label: dos\n,,7\n' | sfdisk --quiet "$disk"
	else
		printf 'label: gpt\n,,L\n' | sfdisk --quiet "$disk"
	fi
	udevadm settle
	part=$(first_partition "$disk")
	if [ -z "$part" ]; then
		fail format-failed "Le formatage du disque a échoué."
	fi
	if [ "$fs" = exfat ]; then
		mkfs.exfat -L PI-BACKUP "$part" >/dev/null
	else
		mkfs.ext4 -q -F -L pi-backup "$part"
	fi
	udevadm settle
	use_partition "$part"
}

# Lu par « . » depuis les tests : les fonctions seulement.
# shellcheck disable=SC2317
if [ "${BACKUP_LIB_ONLY:-}" = 1 ]; then return 0 2>/dev/null || exit 0; fi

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
	format_disk "$2" "${3:-}"
	;;
forget)
	forget_disk
	;;
*)
	fail invalid "usage : backup-disk.sh status | use <partition> | format <disque> [exfat] | forget"
	;;
esac
