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

# Nom du Pi sur le réseau (spécification 4) : nom d'hôte, adresse <nom>.local
# et nom du Wi-Fi de configuration. Propre à chaque Pi, pour que plusieurs
# appliances vivent dans la même maison (TODO-2.48) : pi-appliance-XXXX au
# premier démarrage (fin de l'adresse matérielle, stable d'un démarrage à
# l'autre), modifiable ensuite dans la console.
#
#   name.sh boot        au démarrage, avant NetworkManager et avahi (pi-appliance-secrets.service)
#   name.sh get         nom actuel
#   name.sh set <nom>   nouveau nom, choisi dans la console (par « network.sh name »)
#   name.sh default     nom de départ du Pi (remise à zéro, par « network.sh name-default »)
#   name.sh check       une fois sur le réseau de la maison : si <nom>.local est déjà
#                       pris par un autre appareil, choisit et applique un autre nom ;
#                       seulement tant que le nom n'est pas confirmé (ci-dessous)
#
# Nom confirmé (fichier name-confirmed) : nom choisi dans la console, ou trouvé
# libre (ou choisi) par check. Un nom confirmé n'est plus jamais changé par
# check, ni au démarrage ni après une mise à jour : seul l'administrateur le
# change (Pi renommé en <nom>-2 à chaque démarrage, 2026-12-03). Le nom de
# départ pi-appliance-XXXX n'est pas confirmé avant la première vérification.
#
# Un nom : 1 à 32 caractères, minuscules, chiffres et tirets, ni au début ni à
# la fin (nom d'hôte et nom de Wi-Fi valides).

set -eu

PI_STATE=${PI_STATE:-/var/lib/pi-appliance/system}
PI_LIB=${PI_LIB:-/usr/local/lib/pi-appliance}
NAME_FILE=$PI_STATE/name
CONFIRMED_FILE=$PI_STATE/name-confirmed
AP_KEYFILE=${AP_KEYFILE:-/etc/NetworkManager/system-connections/pi-appliance-ap.nmconnection}
HOSTNAME_FILE=${HOSTNAME_FILE:-/etc/hostname}
HOSTS_FILE=${HOSTS_FILE:-/etc/hosts}
NET_CLASS=${NET_CLASS:-/sys/class/net}
HOSTNAME_CMD=${HOSTNAME_CMD:-hostname}
RESOLVE_TIMEOUT=${RESOLVE_TIMEOUT:-3}
CHECK_DELAY=${CHECK_DELAY:-5}
RECHECK_DELAY=${RECHECK_DELAY:-5}
keep_ap=0

valid_name() {
	printf '%s\n' "$1" | grep -Eqx '[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?'
}

# default_name : « pi-appliance- » et les 4 derniers chiffres de l'adresse
# matérielle du Wi-Fi (ou du câble) ; au hasard sans carte réseau.
default_name() {
	for device in wlan0 eth0 end0; do
		if [ -r "$NET_CLASS/$device/address" ]; then
			suffix=$(tr -d ':\n' <"$NET_CLASS/$device/address" | tr 'A-F' 'a-f' | tail -c 4)
			if printf '%s\n' "$suffix" | grep -Eqx '[0-9a-f]{4}' && [ "$suffix" != 0000 ]; then
				echo "pi-appliance-$suffix"
				return 0
			fi
		fi
	done
	echo "pi-appliance-$(od -An -N2 -tx1 /dev/urandom | tr -d ' \n')"
}

current_name() {
	if [ -s "$NAME_FILE" ] && valid_name "$(cat "$NAME_FILE")"; then
		cat "$NAME_FILE"
	else
		"$HOSTNAME_CMD"
	fi
}

# apply_name <nom> : nom d'hôte, /etc/hosts et nom du Wi-Fi de configuration.
apply_name() {
	printf '%s\n' "$1" >"$HOSTNAME_FILE"
	if grep -q '^127\.0\.1\.1[[:space:]]' "$HOSTS_FILE"; then
		sed -i "s/^127\.0\.1\.1[[:space:]].*/127.0.1.1	$1/" "$HOSTS_FILE"
	else
		printf '127.0.1.1\t%s\n' "$1" >>"$HOSTS_FILE"
	fi
	if [ -f "$AP_KEYFILE" ]; then
		sed -i "s/^ssid=.*/ssid=$1/" "$AP_KEYFILE"
	fi
	"$HOSTNAME_CMD" "$1"
}

save_name() {
	mkdir -p "$PI_STATE"
	printf '%s\n' "$1" >"$NAME_FILE.tmp"
	mv "$NAME_FILE.tmp" "$NAME_FILE"
}

# confirmed : le nom actuel est confirmé. Un Pi d'une version précédente n'a
# pas de fichier : un nom autre que celui de départ y a été choisi par
# l'administrateur ou déjà vérifié par check.
confirmed() {
	name=$(current_name)
	if [ -f "$CONFIRMED_FILE" ]; then
		[ "$(cat "$CONFIRMED_FILE")" = "$name" ]
		return
	fi
	[ "$name" != "$(default_name)" ]
}

confirm_name() {
	mkdir -p "$PI_STATE"
	printf '%s\n' "$1" >"$CONFIRMED_FILE.tmp"
	mv "$CONFIRMED_FILE.tmp" "$CONFIRMED_FILE"
}

boot() {
	if [ -s "$NAME_FILE" ] && valid_name "$(cat "$NAME_FILE")"; then
		name=$(cat "$NAME_FILE")
	else
		name=$(default_name)
		save_name "$name"
	fi
	apply_name "$name"
	echo "nom du Pi : $name"
}

set_name() {
	if ! valid_name "$1"; then
		echo "nom invalide : $1" >&2
		exit 2
	fi
	save_name "$1"
	# Nom choisi (console, ou check) : confirmé ; le nom de départ (remise à
	# zéro) sera vérifié à la prochaine arrivée sur le réseau de la maison.
	if [ "$1" = "$(default_name)" ]; then
		rm -f "$CONFIRMED_FILE"
	else
		confirm_name "$1"
	fi
	apply_name "$1"
	# NetworkManager relit le Wi-Fi de configuration ; s'il est ouvert, il
	# repart sous le nouveau nom (le téléphone doit s'y reconnecter).
	if command -v nmcli >/dev/null 2>&1; then
		nmcli connection reload >/dev/null 2>&1 || true
		if [ "$keep_ap" = 0 ] && nmcli -t -f NAME connection show --active 2>/dev/null | grep -qx pi-appliance-ap; then
			nmcli --wait 30 connection up pi-appliance-ap >/dev/null 2>&1 || true
		fi
	fi
	# Certificat local refait pour le nouveau nom (secrets.sh le voit), puis
	# avahi et Traefik relancés quelques secondes après la réponse à la console.
	"$PI_LIB/secrets.sh" >/dev/null
	if command -v systemd-run >/dev/null 2>&1; then
		systemd-run --quiet --collect --on-active=5 \
			/bin/systemctl restart avahi-daemon.service pi-appliance-traefik.service >/dev/null 2>&1 || true
	fi
	echo "$1"
}

# own_addresses : toutes les adresses du Pi, IPv4 et IPv6, de toutes ses
# interfaces (câble, Wi-Fi, Docker, Wi-Fi de configuration).
own_addresses() {
	{
		ip -o addr show 2>/dev/null | awk '{ sub(/\/.*/, "", $4); print $4 }'
		"$HOSTNAME_CMD" -I 2>/dev/null | tr ' ' '\n'
	} | sed '/^$/d'
}

# own_address <adresse> : adresse du Pi, maintenant ou juste avant. Le Wi-Fi de
# configuration (10.42.0.1), fermé à l'instant où le Pi rejoint la maison, reste
# quelques secondes dans le cache d'avahi : c'est le Pi lui-même.
# NE PAS comparer à la seule adresse sur la maison (hostname -I au moment de la
# réponse) : le Pi se prenait pour un autre appareil et devenait <nom>-2 à
# chaque démarrage (essai du 2026-12-03).
own_address() {
	case "$1" in
	10.42.0.* | 127.* | 169.254.* | ::1 | [Ff][Ee]80:*) return 0 ;;
	esac
	own_addresses | grep -qixF "$1"
}

# resolve_host <nom> : adresse IPv4 qui répond à <nom>.local sur le réseau, ou rien.
resolve_host() {
	timeout "$RESOLVE_TIMEOUT" avahi-resolve-host-name -4 "$1.local" 2>/dev/null | awk 'NR == 1 { print $2 }'
}

# resolve_address <adresse> : nom .local qu'avahi annonce pour cette adresse.
resolve_address() {
	timeout "$RESOLVE_TIMEOUT" avahi-resolve-address "$1" 2>/dev/null | awk 'NR == 1 { print $2 }'
}

# answered_by_other <nom> : <nom>.local répond par une adresse qui n'est pas au Pi.
answered_by_other() {
	answer=$(resolve_host "$1")
	[ -n "$answer" ] && ! own_address "$answer"
}

# name_taken <nom> : un autre appareil répond à <nom>.local, deux fois de suite
# à quelques secondes d'écart (pas une réponse d'un instant du cache d'avahi).
name_taken() {
	answered_by_other "$1" || return 1
	sleep "$RECHECK_DELAY"
	answered_by_other "$1"
}

# announced_name : nom .local qu'avahi annonce pour le Pi, ou rien (avahi pas
# encore prêt).
announced_name() {
	for address in $(own_addresses); do
		case "$address" in
		10.42.0.* | 127.* | ::1) continue ;;
		esac
		announced=$(resolve_address "$address")
		if [ -n "$announced" ]; then
			echo "$announced"
			return 0
		fi
	done
}

restart_avahi() {
	if command -v systemctl >/dev/null 2>&1; then
		systemctl restart avahi-daemon.service >/dev/null 2>&1 || true
	fi
}

# candidate <nom> <n> : <nom>-<n>, raccourci pour rester un nom valide.
candidate() {
	base=$(printf '%s' "$1" | cut -c1-29 | sed 's/-*$//')
	echo "$base-$2"
}

# NE PAS lancer check avant que le Pi soit sur le réseau de la maison : sur le
# seul Wi-Fi de configuration, personne ne répond et tout nom paraît libre.
check() {
	name=$(current_name)
	if confirmed; then
		echo "$name"
		return 0
	fi
	sleep "$CHECK_DELAY"
	# Le Wi-Fi de configuration, s'il est encore ouvert, se ferme de lui-même
	# (Pi relié) : le relancer sous le nouveau nom couperait le téléphone.
	keep_ap=1
	# avahi pas prêt (il démarre, ou se relance) : rien n'est décidé, le nom
	# sera vérifié à la prochaine arrivée sur le réseau de la maison.
	announced=$(announced_name)
	if [ -z "$announced" ]; then
		echo "nom du Pi : avahi ne répond pas, vérification remise à plus tard" >&2
		echo "$name"
		return 0
	fi
	if ! name_taken "$name"; then
		# avahi a pu renommer le Pi en <nom>-2.local en croyant voir un autre
		# appareil (le Pi lui-même, par une autre interface) : personne d'autre
		# n'a le nom, avahi est relancé pour le reprendre.
		if [ "$announced" != "$name.local" ]; then
			echo "nom du Pi : avahi annonçait « $announced », relancé sous « $name.local »" >&2
			restart_avahi
		fi
		confirm_name "$name"
		echo "$name"
		return 0
	fi
	for n in 2 3 4; do
		next=$(candidate "$name" "$n")
		if valid_name "$next" && ! answered_by_other "$next"; then
			echo "nom « $name » déjà pris sur le réseau : le Pi devient « $next »" >&2
			set_name "$next"
			return 0
		fi
	done
	next="pi-appliance-$(od -An -N2 -tx1 /dev/urandom | tr -d ' \n')"
	echo "nom « $name » déjà pris sur le réseau : le Pi devient « $next »" >&2
	set_name "$next"
}

# Lu par « . » depuis les tests : les fonctions seulement.
# shellcheck disable=SC2317
if [ "${NAME_LIB_ONLY:-}" = 1 ]; then return 0 2>/dev/null || exit 0; fi

case "${1:-}" in
boot) boot ;;
get) current_name ;;
set) set_name "${2:-}" ;;
default) default_name ;;
check) check ;;
*)
	echo "usage : name.sh boot | get | set <nom> | default | check" >&2
	exit 2
	;;
esac
