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

# Installe la couche système de pi-appliance sur Raspberry Pi OS Lite 64 bits :
# Docker et Docker Compose, la console, Traefik, le point d'accès Wi-Fi et les
# secrets du premier démarrage. Utilisé par la construction de l'image (pi-gen,
# dans un chroot) ; marche aussi sur un Pi déjà installé, en root :
#
#   sudo sh system/install.sh <binaire pi-appliance arm64> [archive de l'image Traefik]
#
# Mise à jour de pi-appliance sur un Pi installé (updates.sh appliance) :
#
#   sh system/install.sh --update <binaire pi-appliance arm64>
#
# remplace la console et les fichiers de system/ sans réinstaller ni
# redémarrer Docker (les services continuent de tourner) ; seuls Traefik,
# avahi et la console redémarrent. Exception : données sur un disque USB et
# containerd resté sur la carte SD (Pi d'avant la 0.5.3), containerd est
# déplacé sur le disque 5 minutes plus tard (storage.sh containerd), une fois
# la nouvelle version vérifiée par updates.sh ; Docker est alors arrêté le
# temps de la copie.
#
# Sans archive, Traefik est téléchargé au premier démarrage (internet nécessaire).
# N'écrit aucun secret : ils sont créés sur le Pi au démarrage (secrets.sh).

set -eu

update=0
if [ "${1:-}" = --update ]; then
	update=1
	shift
fi
if [ "$(id -u)" -ne 0 ]; then
	echo "à lancer en root (sudo)" >&2
	exit 1
fi
if [ $# -lt 1 ] || [ ! -f "$1" ]; then
	echo "usage : install.sh <binaire pi-appliance arm64> [archive de l'image Traefik]" >&2
	exit 2
fi
binary=$1
archive=${2:-}
here=$(cd "$(dirname "$0")" && pwd)

# Clé du dépôt Docker (https://docs.docker.com/engine/install/debian/), vérifiée.
DOCKER_KEY_FINGERPRINT=9DC858229FC7DD38854AE2D88D81803C0EBFCD88

PACKAGES="ca-certificates curl gnupg jq openssl iw network-manager dnsmasq-base avahi-daemon avahi-utils fdisk e2fsprogs exfatprogs rsync nftables xz-utils man-db"

export DEBIAN_FRONTEND=noninteractive
# NE PAS sauter les paquets à la mise à jour : un paquet ajouté par une nouvelle
# version (avahi-utils en 0.1.3) manquerait sur les Pi mis à jour depuis la console.
if [ "$update" = 1 ]; then
	missing=
	for package in $PACKAGES; do
		if ! dpkg-query -W -f '${Status}' "$package" 2>/dev/null | grep -q 'install ok installed'; then
			missing="$missing $package"
		fi
	done
	if [ -n "$missing" ]; then
		# shellcheck disable=SC2086
		if ! { apt-get update && apt-get install -y --no-install-recommends $missing; }; then
			echo "paquets non installés :$missing" >&2
		fi
	fi
fi
if [ "$update" = 0 ]; then
	apt-get update
	# shellcheck disable=SC2086
	apt-get install -y --no-install-recommends $PACKAGES

	install -m 0755 -d /etc/apt/keyrings
	curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc.tmp
	fingerprints=$(gpg --show-keys --with-colons /etc/apt/keyrings/docker.asc.tmp | awk -F: '$1 == "fpr" { print $10 }')
	if ! printf '%s\n' "$fingerprints" | grep -qx "$DOCKER_KEY_FINGERPRINT"; then
		echo "clé du dépôt Docker inattendue : $fingerprints" >&2
		rm -f /etc/apt/keyrings/docker.asc.tmp
		exit 1
	fi
	mv /etc/apt/keyrings/docker.asc.tmp /etc/apt/keyrings/docker.asc
	chmod 0644 /etc/apt/keyrings/docker.asc
	# shellcheck source=/dev/null
	codename=$(. /etc/os-release && echo "$VERSION_CODENAME")
	echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/debian $codename stable" \
		>/etc/apt/sources.list.d/docker.list
	apt-get update
	apt-get install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin
fi

# Données des services sur un disque USB (storage.sh) : le réglage de Docker
# survit à une réinstallation, sinon Docker repartirait à vide sur la carte SD.
data_root=$(jq -r '."data-root" // empty' /etc/docker/daemon.json 2>/dev/null || true)

# Fichiers de system/, aux mêmes chemins sur le Pi.
for dir in etc usr; do
	(cd "$here/$dir" && find . -type d) | while read -r d; do
		install -d -m 0755 "/$dir/$d"
	done
	(cd "$here/$dir" && find . -type f) | while read -r f; do
		case "$f" in
		*.sh) mode=0755 ;;
		*.nmconnection) mode=0600 ;; # NetworkManager refuse les connexions lisibles par tous
		*) mode=0644 ;;
		esac
		install -m "$mode" "$here/$dir/$f" "/$dir/$f"
	done
done
# Disque d'échange (exchange-disk.sh) : point de montage à root, où le
# compte du Partage réseau ne peut rien écrire tant que le disque est absent
# (sinon les fichiers rempliraient la carte SD).
# NE PAS le faire disque monté : exFAT refuse le changement de droits et la
# mise à jour s'arrêterait.
if ! findmnt -n --mountpoint /mnt/pi-appliance-echange/disque >/dev/null 2>&1; then
	install -d -m 0755 /mnt/pi-appliance-echange/disque
fi
if [ -n "$data_root" ]; then
	jq --arg root "$data_root" '. + {"data-root": $root}' /etc/docker/daemon.json >/etc/docker/daemon.json.tmp
	mv /etc/docker/daemon.json.tmp /etc/docker/daemon.json
fi
install -m 0755 "$binary" /usr/local/bin/pi-appliance
# Ligne de commande du Pi : « pia <commande> » (même programme).
ln -sfn pi-appliance /usr/local/bin/pia
if [ -n "$archive" ]; then
	install -D -m 0644 "$archive" /usr/local/share/pi-appliance/traefik-image.tar
fi

# Annonce mDNS (pi-appliance.local) sur les seules interfaces du Pi : sans
# cela, avahi annonce aussi les adresses internes de Docker, injoignables.
if [ -f /etc/avahi/avahi-daemon.conf ]; then
	sed -i 's/^#\?allow-interfaces=.*/allow-interfaces=eth0,eth1,wlan0/' /etc/avahi/avahi-daemon.conf
fi

systemctl enable docker.service NetworkManager.service avahi-daemon.service \
	pi-appliance-secrets.service pi-appliance-traefik.service \
	pi-appliance-firewall.service pi-appliance-ap.service pi-appliance.service \
	pi-appliance-mdns.service pi-appliance-traefik-check.timer
# Rien n'est mis à jour sans l'accord de l'administrateur (spécification 9.2) :
# pas d'installation automatique par apt, les correctifs passent par la console
# (updates.sh).
systemctl mask apt-daily-upgrade.timer apt-daily-upgrade.service

# Dialogue de premier démarrage de Raspberry Pi OS (renommer le compte « pi ») :
# tout se fait depuis la console (spécification 1.1). NE PAS le laisser actif :
# il attend sans fin une réponse sur l'écran du Pi, et redemande à chaque
# démarrage quel compte renommer dès que la console a créé un compte SSH
# (pi-issy2, 2026-12-06 : démarrage jamais fini, cloud-init en attente).
if systemctl cat userconfig.service >/dev/null 2>&1; then
	systemctl disable userconfig.service
	if [ -d /run/systemd/system ] && ! systemd-detect-virt --chroot >/dev/null 2>&1; then
		systemctl stop userconfig.service || true
	fi
fi

# containerd_later : containerd sur le disque USB des données (storage.sh
# containerd), hors du service de la console et après la vérification de la
# mise à jour.
containerd_later() {
	if findmnt -n --mountpoint /mnt/pi-appliance-data >/dev/null 2>&1 &&
		[ ! -s /etc/systemd/system/containerd.service.d/pi-appliance-data.conf ]; then
		systemd-run --quiet --collect --unit=pi-appliance-storage-containerd --on-active=5min 			--setenv=PI_STORAGE_DETACHED=1 /usr/local/lib/pi-appliance/storage.sh containerd || true
	fi
}

if [ "$update" = 1 ]; then
	systemctl daemon-reload
	udevadm control --reload || true
	systemctl restart avahi-daemon.service || true
	systemctl restart pi-appliance-traefik.service pi-appliance.service pi-appliance-mdns.service
	containerd_later
	echo "pi-appliance mis à jour"
	exit 0
fi

# Sur un Pi en marche (pas dans le chroot de pi-gen) : démarrer tout de suite.
if [ -d /run/systemd/system ] && ! systemd-detect-virt --chroot >/dev/null 2>&1; then
	systemctl daemon-reload
	systemctl reload NetworkManager.service || true
	systemctl restart avahi-daemon.service || true
	systemctl restart docker.service pi-appliance-secrets.service
	systemctl restart pi-appliance-traefik.service pi-appliance.service pi-appliance-ap.service pi-appliance-mdns.service
	containerd_later
fi
echo "pi-appliance installé"
