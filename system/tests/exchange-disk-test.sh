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

# Tests du disque d'échange (exchange-disk.sh), sans Pi ni disque :
# sh system/tests/exchange-disk-test.sh

# shellcheck source-path=SCRIPTDIR
set -eu

PI_LIB=$(dirname "$0")/../usr/local/lib/pi-appliance
failures=0
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
FSTAB=$TMP/fstab

EXCHANGE_LIB_ONLY=1
# shellcheck source=../usr/local/lib/pi-appliance/exchange-disk.sh
. "$PI_LIB/exchange-disk.sh"

# check <nom> <obtenu> <attendu>
check() {
	if [ "$2" != "$3" ]; then
		echo "ÉCHEC $1 : $2, attendu $3"
		failures=$((failures + 1))
	fi
}

lsblk_json='{"blockdevices": [
 {"name": "/dev/sda", "type": "disk", "tran": "usb", "size": 500107862016, "model": "SSD", "fstype": null, "label": null, "mountpoint": null,
  "children": [{"name": "/dev/sda1", "type": "part", "size": 500106813440, "fstype": "ext4", "label": "data", "mountpoint": "/mnt/pi-appliance-data"}]},
 {"name": "/dev/sdb", "type": "disk", "tran": "usb", "size": 1000204886016, "model": "WD", "fstype": null, "label": null, "mountpoint": null,
  "children": [{"name": "/dev/sdb1", "type": "part", "size": 1000203837440, "fstype": "ext4", "label": "pi-backup", "mountpoint": "/mnt/pi-appliance-backup"}]},
 {"name": "/dev/sdc", "type": "disk", "tran": "usb", "size": 64023257088, "model": "Cle", "fstype": null, "label": null, "mountpoint": null,
  "children": [{"name": "/dev/sdc1", "type": "part", "size": 64022208512, "fstype": "exfat", "label": "PHOTOS", "mountpoint": null}]}
]}'
usb_disks() { printf '%s' "$lsblk_json" | usb_disks_json; }
data_disk() { echo /dev/sda; }
backup_device() { echo /dev/sdb1; }
disk_of() { echo "${1%1}"; }

check "sans le disque des données ni celui des sauvegardes" "$(proposed_disks | jq -c '[.[].device]')" '["/dev/sdc"]'
check "disque des sauvegardes refusé" "$( (check_device /dev/sdb device) | jq -r .error)" not-usb

# use : un disque exFAT gardé tel quel, monté avec écritures immédiates.
lsblk() { echo exfat; }
blkid() { echo 1A2B-3C4D; }
mount() { echo "$*" >"$TMP/mount"; }
systemctl() { :; }
mkdir() { :; }
wipefs() { echo wipefs >>"$TMP/forbidden"; }
printf 'PARTUUID=1 / ext4 defaults 0 1\n' >"$FSTAB"
check "use exFAT" "$(use_partition /dev/sdc1 | jq -c .)" '{"ok":true}'
check "ligne de fstab" "$(grep "$EXCHANGE_MOUNT" "$FSTAB")" "UUID=1A2B-3C4D $EXCHANGE_MOUNT exfat noatime,sync,uid=1000,gid=1000,umask=0002,nofail 0 0"
check "montage" "$(cat "$TMP/mount")" "-t exfat -o noatime,sync,uid=1000,gid=1000,umask=0002 /dev/sdc1 $EXCHANGE_MOUNT"
check "déjà choisi" "$( (check_device /dev/sdc device) | jq -r .error)" already

# use : un disque NTFS gardé tel quel, par le pilote ntfs3 (TODO-2.115).
sed -i "\\# $EXCHANGE_MOUNT #d" "$FSTAB"
lsblk() { echo ntfs; }
blkid() { echo 0123456789ABCDEF; }
check "use NTFS" "$(use_partition /dev/sdc1 | jq -c .)" '{"ok":true}'
check "ligne de fstab NTFS" "$(grep "$EXCHANGE_MOUNT" "$FSTAB")" "UUID=0123456789ABCDEF $EXCHANGE_MOUNT ntfs3 noatime,sync,uid=1000,gid=1000,umask=0002,nofail 0 0"
check "montage NTFS" "$(cat "$TMP/mount")" "-t ntfs3 -o noatime,sync,uid=1000,gid=1000,umask=0002 /dev/sdc1 $EXCHANGE_MOUNT"
sed -i "\\# $EXCHANGE_MOUNT #d" "$FSTAB"
mount() { return 32; }
check "NTFS mal retiré de Windows" "$( (use_partition /dev/sdc1) | jq -r .error)" mount-failed
check "rien dans fstab" "$(grep -c "$EXCHANGE_MOUNT" "$FSTAB")" 0
mount() { echo "$*" >"$TMP/mount"; }
blkid() { echo 1A2B-3C4D; }
lsblk() { echo exfat; }
use_partition /dev/sdc1 >/dev/null

# use : un disque ext4 n'est pas lisible par Windows : formatage demandé.
lsblk() { echo ext4; }
check "ext4 refusé" "$( (use_partition /dev/sdc1) | jq -r .error)" not-exfat

# status : disque choisi mais débranché.
exchange_device() { :; }
check "status débranché" "$(status | jq -c '.target | {uuid, mounted, device}')" '{"uuid":"1A2B-3C4D","mounted":false,"device":null}'

# plugged : seul un disque connu est monté, par sa ligne de fstab.
findmnt() { return 1; }
rm -f "$TMP/mount"
plugged 1A2B-3C4D >/dev/null
check "rebranché" "$(cat "$TMP/mount")" "$EXCHANGE_MOUNT"
rm -f "$TMP/mount"
plugged FFFF-0000 >/dev/null
check "disque inconnu pas monté" "$(cat "$TMP/mount" 2>/dev/null || echo rien)" rien
check "identifiant invalide" "$( (plugged '../x') | jq -r .error)" invalid

# unplugged : montage sur un périphérique disparu démonté, rien d'autre.
findmnt() {
	case "$*" in
	*"$EXCHANGE_MOUNT"*) echo /dev/sdz1 ;;
	*) ;;
	esac
}
umount() { echo "$*" >>"$TMP/umount"; }
unplugged >/dev/null
check "débranché" "$(cat "$TMP/umount")" "-l $EXCHANGE_MOUNT"

# forget : disque oublié (fstab, démontage), jamais effacé.
rm -f "$TMP/umount"
sync() { :; }
findmnt() { return 0; }
check "oubli" "$(forget_disk | jq -c .)" '{"ok":true}'
check "fstab après oubli" "$(cat "$FSTAB")" 'PARTUUID=1 / ext4 defaults 0 1'
check "démontage" "$(cat "$TMP/umount")" "$EXCHANGE_MOUNT"
if [ -e "$TMP/forbidden" ]; then
	echo "ÉCHEC oubli : disque effacé"
	failures=$((failures + 1))
fi

if [ "$failures" -gt 0 ]; then
	echo "$failures échec(s)"
	exit 1
fi
echo "exchange-disk : tous les tests passent"
