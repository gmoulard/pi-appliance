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

# Tests de storage.sh, sans Pi ni disque : lecture des disques USB, puis
# retour sur la carte SD et changement de disque avec de faux disques (des
# dossiers), de faux montages et un faux systemctl :
# sh system/tests/storage-test.sh

# shellcheck source-path=SCRIPTDIR
# shellcheck disable=SC2030,SC2031 # KIND, FREE, FAIL_START : réglés exprès dans un sous-shell par essai.
set -eu

LIB=$(dirname "$0")/../usr/local/lib/pi-appliance
failures=0

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
PI_STATE=$TMP/state
DATA_MOUNT=$TMP/mnt/data
NEW_MOUNT=$TMP/mnt/data-new
DOCKER_ROOT=$TMP/sd/var/lib/docker
DAEMON_JSON=$TMP/etc/daemon.json
DOCKER_DROPIN=$TMP/etc/docker.service.d/pi-appliance-data.conf
CONTAINERD_ROOT=$TMP/sd/var/lib/containerd
CONTAINERD_DROPIN=$TMP/etc/containerd.service.d/pi-appliance-data.conf
FSTAB=$TMP/etc/fstab
STORAGE_LIB_ONLY=1
# shellcheck source=../usr/local/lib/pi-appliance/storage.sh
. "$LIB/storage.sh"

# expect <nom> <filtre jq> <attendu>
expect() {
	got=$(printf '%s' "$lsblk" | usb_disks_json | jq -c "$2")
	if [ "$got" != "$3" ]; then
		echo "ÉCHEC $1 : $got, attendu $3"
		failures=$((failures + 1))
	fi
}

# Carte SD (mmcblk0, pas USB), disque USB en ext4, clé USB en FAT sans table de
# partitions, disque USB neuf sans partition.
lsblk='{"blockdevices": [
 {"name": "/dev/mmcblk0", "type": "disk", "tran": null, "size": 31914983424, "model": null, "fstype": null, "label": null, "mountpoint": null,
  "children": [{"name": "/dev/mmcblk0p2", "type": "part", "tran": null, "size": 31376000000, "model": null, "fstype": "ext4", "label": "rootfs", "mountpoint": "/"}]},
 {"name": "/dev/sda", "type": "disk", "tran": "usb", "size": 500107862016, "model": "  Samsung SSD T7 ", "fstype": null, "label": null, "mountpoint": null,
  "children": [{"name": "/dev/sda1", "type": "part", "tran": null, "size": 500106813440, "model": null, "fstype": "ext4", "label": "data", "mountpoint": null}]},
 {"name": "/dev/sdb", "type": "disk", "tran": "usb", "size": "16008609792", "model": "Cruzer", "fstype": "vfat", "label": "CLE", "mountpoint": "/media/cle"},
 {"name": "/dev/sdc", "type": "disk", "tran": "usb", "size": 1000204886016, "model": "WD", "fstype": null, "label": null, "mountpoint": null}
]}'

expect "seulement les disques USB" '[.[].device]' '["/dev/sda","/dev/sdb","/dev/sdc"]'
expect "partition ext4" '.[0] | [.model, .sizeMB, .partition, .fstype, .label, .mounted]' '["Samsung SSD T7",476940,"/dev/sda1","ext4","data",false]'
expect "clé sans table de partitions" '.[1] | [.sizeMB, .partition, .fstype, .mounted]' '[15267,"/dev/sdb","vfat",true]'
expect "disque neuf" '.[2] | [.partitions, .partition, .fstype]' '[0,null,""]'

lsblk='{"blockdevices": []}'
expect "aucun disque" '.' '[]'

# --- Déplacements, avec de faux disques : $TMP/disk/<partition> ---

# Faux outils : un montage est un lien du point de montage vers le dossier du
# disque (liste dans $TMP/mounts) ; systemctl note ce qu'on lui demande.
mount() {
	shift 2 # -o noatime
	rm -rf "$2"
	ln -s "$TMP/disk/${1#/dev/}" "$2"
	echo "$2 $1" >>"$TMP/mounts"
}
umount() {
	[ -L "$1" ] || return 1
	rm "$1"
	mkdir -p "$1"
	grep -v "^$1 " "$TMP/mounts" >"$TMP/mounts.tmp" || true
	mv "$TMP/mounts.tmp" "$TMP/mounts"
}
findmnt() {
	point=
	while [ $# -gt 0 ]; do
		if [ "$1" = --mountpoint ]; then point=$2; fi
		shift
	done
	line=$(grep "^$point " "$TMP/mounts" 2>/dev/null) || return 1
	echo "${line#* }"
}
blkid() { eval "echo \"uuid-\${$##/dev/}\""; }
lsblk() { echo ext4; }
du() { printf '100\t%s\n' "$2"; }
df() { printf 'Filesystem 1K-blocks Used Available\nfake 1000 0 %s\n' "${FREE:-1000}"; }
systemctl() {
	echo "$*" >>"$TMP/systemctl"
	if [ "$1" = start ] && [ -n "${FAIL_START:-}" ]; then return 1; fi
	return 0
}
usb_disks() {
	printf '[{"device": "/dev/sda", "partition": "/dev/sda1"}, {"device": "/dev/sdb", "partition": "/dev/sdb1"}]'
}

# setup : données sur sda1 (volumes et images, avec un fichier chacun), sdb1
# avec un ancien dossier docker.
setup() {
	rm -rf "${TMP:?}/disk" "${TMP:?}/mnt" "${TMP:?}/sd" "${TMP:?}/etc" "${TMP:?}/state" "${TMP:?}/mounts" "${TMP:?}/systemctl"
	mkdir -p "$TMP/disk/sda1/docker/volumes" "$TMP/disk/sda1/containerd" "$TMP/disk/sdb1/docker" "$TMP/mnt" "$TMP/sd/var/lib" "$TMP/etc/docker.service.d" "$DATA_MOUNT"
	echo données >"$TMP/disk/sda1/docker/volumes/fichier"
	echo image >"$TMP/disk/sda1/containerd/image"
	echo ancien >"$TMP/disk/sdb1/docker/ancien"
	mount -o noatime /dev/sda1 "$DATA_MOUNT"
	printf '{"log-driver": "local", "data-root": "%s/docker"}\n' "$DATA_MOUNT" >"$DAEMON_JSON"
	printf '[Unit]\nRequiresMountsFor=%s\n' "$DATA_MOUNT" >"$DOCKER_DROPIN"
	write_containerd_dropin
	printf 'PARTUUID=1 / ext4 defaults 0 1\nUUID=uuid-sda1 %s ext4 defaults,noatime,nofail 0 2\n' "$DATA_MOUNT" >"$FSTAB"
}

# setup_old : Pi d'avant la 0.5.3, données sur sda1 mais containerd resté sur
# la carte SD, sans drop-in.
setup_old() {
	setup
	rm -rf "${TMP:?}/disk/sda1/containerd" "$CONTAINERD_DROPIN"
	mkdir -p "$CONTAINERD_ROOT"
	echo image >"$CONTAINERD_ROOT/image"
}

# setup_sd : tout sur la carte SD, aucun disque monté.
setup_sd() {
	setup
	umount "$DATA_MOUNT"
	rm -rf "$CONTAINERD_DROPIN" "$DOCKER_DROPIN"
	mkdir -p "$DOCKER_ROOT/volumes" "$CONTAINERD_ROOT"
	echo données >"$DOCKER_ROOT/volumes/fichier"
	echo image >"$CONTAINERD_ROOT/image"
	printf '{"log-driver": "local"}\n' >"$DAEMON_JSON"
	printf 'PARTUUID=1 / ext4 defaults 0 1\n' >"$FSTAB"
	: >"$TMP/systemctl"
}

# check <nom> <condition…> : la condition (commande test) doit être vraie.
check() {
	name=$1
	shift
	if ! "$@"; then
		echo "ÉCHEC $name : $*"
		failures=$((failures + 1))
	fi
}

move_field() { jq -r ".$1" "$PI_STATE/storage-move.json"; }

# Retour sur la carte SD réussi : copie sur la carte, Docker sans data-root ni
# dépendance au disque, disque démonté et oublié, mais pas effacé.
setup
(KIND=sd; to_sd) >/dev/null || true
check "sd : copie" [ "$(cat "$DOCKER_ROOT/volumes/fichier" 2>/dev/null)" = données ]
check "sd : copie des images" [ "$(cat "$CONTAINERD_ROOT/image" 2>/dev/null)" = image ]
check "sd : containerd sans disque" [ ! -e "$CONTAINERD_DROPIN" ]
check "sd : data-root" [ "$(jq -c . "$DAEMON_JSON")" = '{"log-driver":"local"}' ]
check "sd : dépendance au disque" [ ! -e "$DOCKER_DROPIN" ]
check "sd : fstab" [ "$(cat "$FSTAB")" = "PARTUUID=1 / ext4 defaults 0 1" ]
check "sd : démonté" [ -z "$(findmnt -n -o SOURCE --mountpoint "$DATA_MOUNT" || true)" ]
check "sd : disque gardé" [ "$(cat "$TMP/disk/sda1/docker/volumes/fichier")" = données ]
check "sd : état" [ "$(move_field state) $(move_field kind)" = "done sd" ]

# Docker ne démarre pas sur la carte SD : tout revient comme avant.
setup
(KIND=sd; FAIL_START=1; to_sd) >/dev/null 2>&1 || true
check "sd échec : copie retirée" [ ! -e "$DOCKER_ROOT" ]
check "sd échec : copie des images retirée" [ ! -e "$CONTAINERD_ROOT" ]
check "sd échec : containerd sur le disque" grep -q -- "--root $DATA_MOUNT/containerd" "$CONTAINERD_DROPIN"
check "sd échec : data-root" [ "$(jq -r '."data-root"' "$DAEMON_JSON")" = "$DATA_MOUNT/docker" ]
check "sd échec : dépendance au disque" [ -s "$DOCKER_DROPIN" ]
check "sd échec : fstab" grep -q "^UUID=uuid-sda1 $DATA_MOUNT " "$FSTAB"
check "sd échec : remonté" [ "$(findmnt -n -o SOURCE --mountpoint "$DATA_MOUNT")" = /dev/sda1 ]
check "sd échec : disque gardé" [ "$(cat "$TMP/disk/sda1/docker/volumes/fichier")" = données ]
check "sd échec : état" [ "$(move_field state)" = failed ]
check "sd échec : message" grep -q "restent sur le disque USB" "$PI_STATE/storage-move.json"

# Carte SD trop petite : rien ne bouge, Docker n'est pas arrêté.
setup
(KIND=sd; FREE=50; to_sd) >/dev/null 2>&1 || true
check "sd sans place : état" [ "$(move_field error)" = not-enough-space ]
check "sd sans place : Docker pas arrêté" [ ! -e "$TMP/systemctl" ]
check "sd sans place : data-root" [ "$(jq -r '."data-root"' "$DAEMON_JSON")" = "$DATA_MOUNT/docker" ]

# Changement de disque réussi : sdb1 prend la place de sda1, l'ancien dossier
# docker de sdb1 mis de côté, sda1 gardé tel quel.
setup
(KIND=change; change_partition /dev/sdb1) >/dev/null || true
check "changement : monté" [ "$(findmnt -n -o SOURCE --mountpoint "$DATA_MOUNT")" = /dev/sdb1 ]
check "changement : copie" [ "$(cat "$TMP/disk/sdb1/docker/volumes/fichier" 2>/dev/null)" = données ]
check "changement : copie des images" [ "$(cat "$TMP/disk/sdb1/containerd/image" 2>/dev/null)" = image ]
check "changement : ancien dossier mis de côté" [ "$(cat "$TMP"/disk/sdb1/docker.old-*/ancien 2>/dev/null)" = ancien ]
check "changement : fstab" [ "$(grep -c " $DATA_MOUNT " "$FSTAB")" = 1 ]
check "changement : fstab du nouveau disque" grep -q "^UUID=uuid-sdb1 $DATA_MOUNT " "$FSTAB"
check "changement : ancien disque gardé" [ "$(cat "$TMP/disk/sda1/docker/volumes/fichier")" = données ]
check "changement : data-root" [ "$(jq -r '."data-root"' "$DAEMON_JSON")" = "$DATA_MOUNT/docker" ]
check "changement : nouveau démonté à part" [ -z "$(findmnt -n -o SOURCE --mountpoint "$NEW_MOUNT" || true)" ]
check "changement : état" [ "$(move_field state) $(move_field kind)" = "done change" ]

# Docker ne démarre pas sur le nouveau disque : retour à l'ancien.
setup
(KIND=change; FAIL_START=1; change_partition /dev/sdb1) >/dev/null 2>&1 || true
check "changement échec : remonté" [ "$(findmnt -n -o SOURCE --mountpoint "$DATA_MOUNT")" = /dev/sda1 ]
check "changement échec : fstab" grep -q "^UUID=uuid-sda1 $DATA_MOUNT " "$FSTAB"
check "changement échec : une seule ligne" [ "$(grep -c " $DATA_MOUNT " "$FSTAB")" = 1 ]
check "changement échec : copie retirée" [ ! -e "$TMP/disk/sdb1/docker" ]
check "changement échec : copie des images retirée" [ ! -e "$TMP/disk/sdb1/containerd" ]
check "changement échec : ancien dossier de sdb1 gardé" [ "$(cat "$TMP"/disk/sdb1/docker.old-*/ancien 2>/dev/null)" = ancien ]
check "changement échec : nouveau démonté" [ -z "$(findmnt -n -o SOURCE --mountpoint "$NEW_MOUNT" || true)" ]
check "changement échec : message" grep -q "restent sur l'ancien disque USB" "$PI_STATE/storage-move.json"

# Carte SD vers disque USB : volumes et images copiés, containerd réglé sur le
# disque, carte SD libérée ; Docker, containerd et la vérification de Traefik
# arrêtés pendant la copie.
setup_sd
(KIND=use; use_partition /dev/sdb1) >/dev/null || true
check "disque : copie" [ "$(cat "$TMP/disk/sdb1/docker/volumes/fichier" 2>/dev/null)" = données ]
check "disque : copie des images" [ "$(cat "$TMP/disk/sdb1/containerd/image" 2>/dev/null)" = image ]
check "disque : containerd sur le disque" grep -q -- "ExecStart=/usr/bin/containerd --root $DATA_MOUNT/containerd" "$CONTAINERD_DROPIN"
check "disque : containerd attend le disque" grep -q "^RequiresMountsFor=$DATA_MOUNT$" "$CONTAINERD_DROPIN"
check "disque : carte SD libérée" [ ! -e "$DOCKER_ROOT" ]
check "disque : images retirées de la carte SD" [ ! -e "$CONTAINERD_ROOT" ]
check "disque : arrêts" grep -q "^stop pi-appliance-traefik-check.timer .*containerd.service$" "$TMP/systemctl"
check "disque : état" [ "$(move_field state) $(move_field kind)" = "done use" ]

# Docker ne démarre pas sur le disque : tout reste sur la carte SD.
setup_sd
(KIND=use; FAIL_START=1; use_partition /dev/sdb1) >/dev/null 2>&1 || true
check "disque échec : images gardées" [ "$(cat "$CONTAINERD_ROOT/image" 2>/dev/null)" = image ]
check "disque échec : containerd sur la carte" [ ! -e "$CONTAINERD_DROPIN" ]
check "disque échec : copie des images retirée" [ ! -e "$TMP/disk/sdb1/containerd" ]

# Rattrapage d'un Pi d'avant la 0.5.3 : containerd copié sur le disque.
setup_old
got=$(containerd_to_disk 2>/dev/null || true)
check "rattrapage : réponse" [ "$(echo "$got" | jq -c .)" = '{"ok":true}' ]
check "rattrapage : copie des images" [ "$(cat "$TMP/disk/sda1/containerd/image" 2>/dev/null)" = image ]
check "rattrapage : containerd sur le disque" grep -q -- "--root $DATA_MOUNT/containerd" "$CONTAINERD_DROPIN"
check "rattrapage : carte SD libérée" [ ! -e "$CONTAINERD_ROOT" ]
check "rattrapage : volumes gardés" [ "$(cat "$TMP/disk/sda1/docker/volumes/fichier")" = données ]
check "rattrapage : état" [ "$(move_field state) $(move_field kind)" = "done use" ]

# Rattrapage dont Docker ne redémarre pas : containerd reste sur la carte SD.
setup_old
(FAIL_START=1; containerd_to_disk) >/dev/null 2>&1 || true
check "rattrapage échec : images gardées" [ "$(cat "$CONTAINERD_ROOT/image" 2>/dev/null)" = image ]
check "rattrapage échec : containerd sur la carte" [ ! -e "$CONTAINERD_DROPIN" ]
check "rattrapage échec : copie retirée" [ ! -e "$TMP/disk/sda1/containerd" ]
check "rattrapage échec : message" grep -q "restent sur la carte SD" "$PI_STATE/storage-move.json"

# Rattrapage déjà fait, ou données sur la carte SD : rien à faire.
setup
got=$(containerd_to_disk)
check "rattrapage déjà fait" [ "$(echo "$got" | jq -r .skipped)" = true ]
check "rattrapage déjà fait : Docker pas arrêté" [ ! -e "$TMP/systemctl" ]
setup_sd
got=$(containerd_to_disk)
check "rattrapage sans disque" [ "$(echo "$got" | jq -r .skipped)" = true ]

# Choix du disque : le disque des données est refusé, un autre devient un
# changement de disque ; « sd » sans disque des données est refusé.
setup
got=$( (check_device /dev/sda1 partition) 2>/dev/null || true)
check "même disque refusé" [ "$(echo "$got" | jq -r .error)" = same ]
got=$( (check_device /dev/sdb1 partition; echo "$KIND") 2>/dev/null || true)
check "autre disque : changement" [ "$got" = change ]
umount "$DATA_MOUNT"
got=$( (check_sd) 2>/dev/null || true)
check "sd déjà sur la carte" [ "$(echo "$got" | jq -r .error)" = already ]

# Disque des sauvegardes (TODO-2.114) : en ext4, il reçoit aussi les données,
# sans formatage ; en exFAT, refusé ; jamais formaté.
BACKUP_MOUNT=$TMP/mnt/backup
EXCHANGE_MOUNT=$TMP/mnt/echange
mount -o noatime /dev/sdb1 "$BACKUP_MOUNT"
got=$( (check_device /dev/sdb1 partition; echo "accepté $KIND") 2>/dev/null || true)
check "sauvegardes ext4 : accepté" [ "$got" = "accepté use" ]
got=$( (check_device /dev/sdb device) 2>/dev/null || true)
check "sauvegardes : jamais formaté" [ "$(echo "$got" | jq -r .error)" = backup-disk ]
got=$( (lsblk() { echo exfat; }; check_device /dev/sdb1 partition) 2>/dev/null || true)
check "sauvegardes exFAT : refusé" [ "$(echo "$got" | jq -r .error)" = not-ext4 ]
umount "$BACKUP_MOUNT"
mount -o noatime /dev/sdb1 "$EXCHANGE_MOUNT"
got=$( (check_device /dev/sdb1 partition) 2>/dev/null || true)
check "échange refusé" [ "$(echo "$got" | jq -r .error)" = other-role ]
umount "$EXCHANGE_MOUNT"

# Partition du disque formaté : lsblk dessine l'arborescence sans -l, comme
# sur un vrai Pi (« └─/dev/sda1 »).
tree_lsblk() {
	case " $* " in
	*" -l "*) printf '/dev/sda  disk
/dev/sda1 part
' ;;
	*) printf '/dev/sda    disk
ââ/dev/sda1 part
' ;;
	esac
}
got=$(lsblk() { tree_lsblk "$@"; }; first_partition /dev/sda)
check "partition du disque formaté" [ "$got" = /dev/sda1 ]

if [ "$failures" -gt 0 ]; then
	echo "$failures échec(s)"
	exit 1
fi
echo "storage : tous les tests passent"
