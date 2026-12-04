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

# Tests du nom du Pi (name.sh), sans Pi : nom tiré de l'adresse matérielle,
# noms refusés, fichiers écrits dans un dossier temporaire.
#   sh system/tests/name-test.sh

# shellcheck source-path=SCRIPTDIR disable=SC2034
set -eu

LIB=$(cd "$(dirname "$0")/../usr/local/lib/pi-appliance" && pwd)
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
failures=0

fail() {
	echo "ÉCHEC $1"
	failures=$((failures + 1))
}

PI_STATE=$TMP/state
AP_KEYFILE=$TMP/ap.nmconnection
HOSTNAME_FILE=$TMP/hostname
HOSTS_FILE=$TMP/hosts
NET_CLASS=$TMP/net
HOSTNAME_CMD=true
NAME_LIB_ONLY=1
# shellcheck source=../usr/local/lib/pi-appliance/name.sh
. "$LIB/name.sh"

for name in a pi-appliance-3f2a controltower salon2 "$(printf 'a%.0s' $(seq 32))"; do
	valid_name "$name" || fail "nom refusé à tort : $name"
done
for name in "" -salon salon- Salon "le salon" "a.b" "$(printf 'a%.0s' $(seq 33))" "pi_appliance" "x;reboot"; do
	if valid_name "$name"; then fail "nom accepté à tort : « $name »"; fi
done

mkdir -p "$NET_CLASS/wlan0" "$NET_CLASS/eth0"
echo "D8:3A:DD:12:3F:2A" >"$NET_CLASS/wlan0/address"
echo "d8:3a:dd:12:99:01" >"$NET_CLASS/eth0/address"
[ "$(default_name)" = pi-appliance-3f2a ] || fail "nom du Wi-Fi : $(default_name)"
rm -r "$NET_CLASS/wlan0"
[ "$(default_name)" = pi-appliance-9901 ] || fail "nom du câble : $(default_name)"
rm -r "$NET_CLASS/eth0"
default_name | grep -Eqx 'pi-appliance-[0-9a-f]{4}' || fail "nom au hasard : $(default_name)"

# Premier démarrage, puis démarrage suivant : le nom est gardé.
mkdir -p "$NET_CLASS/wlan0"
echo "d8:3a:dd:12:3f:2a" >"$NET_CLASS/wlan0/address"
printf '[wifi]\nmode=ap\nssid=pi-appliance\nchannel=6\n' >"$AP_KEYFILE"
printf '127.0.0.1\tlocalhost\n127.0.1.1\tpi-appliance\n' >"$HOSTS_FILE"
boot >/dev/null
echo "d8:3a:dd:00:00:01" >"$NET_CLASS/wlan0/address"
boot >/dev/null
[ "$(cat "$PI_STATE/name")" = pi-appliance-3f2a ] || fail "nom non gardé : $(cat "$PI_STATE/name")"
[ "$(cat "$HOSTNAME_FILE")" = pi-appliance-3f2a ] || fail "nom d'hôte : $(cat "$HOSTNAME_FILE")"
grep -qx 'ssid=pi-appliance-3f2a' "$AP_KEYFILE" || fail "nom du Wi-Fi de configuration : $(cat "$AP_KEYFILE")"
[ "$(grep -c '^127\.0\.1\.1' "$HOSTS_FILE")" = 1 ] || fail "/etc/hosts : $(cat "$HOSTS_FILE")"
grep -q '^127\.0\.1\.1[[:space:]]pi-appliance-3f2a$' "$HOSTS_FILE" || fail "/etc/hosts : $(cat "$HOSTS_FILE")"
grep -q '^127\.0\.0\.1[[:space:]]localhost$' "$HOSTS_FILE" || fail "/etc/hosts abîmé : $(cat "$HOSTS_FILE")"

# Nom choisi dans la console (sans nmcli, secrets.sh ni systemd-run ici).
apply_name controltower
save_name controltower
[ "$(current_name)" = controltower ] || fail "nom actuel : $(current_name)"
grep -qx 'ssid=controltower' "$AP_KEYFILE" || fail "Wi-Fi après changement : $(cat "$AP_KEYFILE")"

# Un fichier /etc/hosts sans ligne 127.0.1.1 en reçoit une.
printf '127.0.0.1\tlocalhost\n' >"$HOSTS_FILE"
apply_name salon
grep -q '^127\.0\.1\.1[[:space:]]salon$' "$HOSTS_FILE" || fail "ligne 127.0.1.1 ajoutée : $(cat "$HOSTS_FILE")"

# Nom déjà pris sur le réseau de la maison (name.sh check) : avahi simulé.
# Le Pi a 192.168.1.20 en Wi-Fi, 192.168.1.21 par le câble, 172.17.0.1 pour
# Docker et une adresse IPv6 ; « hostname -I » n'en donne qu'une partie.
CHECK_DELAY=0
RECHECK_DELAY=0
taken=""
flaky=""
renamed=""
renamed_to=""
avahi_down=0
avahi_restarted=0
ip() {
	printf '1: lo    inet 127.0.0.1/8 scope host lo\n'
	printf '2: eth0    inet 192.168.1.21/24 brd 192.168.1.255 scope global eth0\n'
	printf '3: wlan0    inet 192.168.1.20/24 brd 192.168.1.255 scope global wlan0\n'
	printf '3: wlan0    inet6 2a01:cb00:1:2::20/64 scope global\n'
	printf '4: docker0    inet 172.17.0.1/16 brd 172.17.255.255 scope global docker0\n'
}
fake_hostname() { if [ "${1:-}" = -I ]; then echo "192.168.1.20 "; fi; }
HOSTNAME_CMD=fake_hostname
self_answer=192.168.1.20
# Nombre de questions dans un fichier : resolve_host tourne dans un sous-shell.
resolve_host() {
	answers=$(($(cat "$TMP/answers" 2>/dev/null || echo 0) + 1))
	echo "$answers" >"$TMP/answers"
	case " $taken " in
	*" $1 "*) echo 192.168.1.50 ;;
	*)
		case " $flaky " in
		*" $1 "*) if [ "$answers" = 1 ]; then echo 192.168.1.50; fi ;;
		*) if [ "$1" = "$(current_name)" ]; then echo "$self_answer"; fi ;;
		esac
		;;
	esac
}
resolve_address() {
	if [ "$avahi_down" = 0 ]; then echo "${renamed:-$(current_name)}.local"; fi
}
restart_avahi() { avahi_restarted=1; }
set_name() { save_name "$1"; confirm_name "$1"; renamed_to=$1; }
# unconfirmed <nom> : nom pas encore vérifié (premier arrivée sur la maison).
unconfirmed() {
	save_name "$1"
	echo autre-nom >"$CONFIRMED_FILE"
	renamed_to=""
	rm -f "$TMP/answers"
}

unconfirmed salon
[ "$(check)" = salon ] || fail "nom libre changé"
[ -z "$renamed_to" ] || fail "nom libre renommé en $renamed_to"
check >/dev/null
[ "$(cat "$CONFIRMED_FILE")" = salon ] || fail "nom libre non confirmé : $(cat "$CONFIRMED_FILE")"

unconfirmed salon
taken="salon"
check >/dev/null 2>&1
[ "$renamed_to" = salon-2 ] || fail "nom pris : $renamed_to au lieu de salon-2"
[ "$(cat "$CONFIRMED_FILE")" = salon-2 ] || fail "nouveau nom non confirmé : $(cat "$CONFIRMED_FILE")"

unconfirmed salon
taken="salon salon-2 salon-3"
check >/dev/null 2>&1
[ "$renamed_to" = salon-4 ] || fail "suffixe suivant : $renamed_to au lieu de salon-4"

unconfirmed salon
taken="salon salon-2 salon-3 salon-4"
check >/dev/null 2>&1
printf '%s\n' "$renamed_to" | grep -Eqx 'pi-appliance-[0-9a-f]{4}' || fail "nom au hasard : $renamed_to"
taken=""

# Le Pi répond lui-même à <nom>.local par une autre de ses adresses (câble,
# Docker, IPv6, Wi-Fi de configuration à peine fermé, 2026-12-03) : pas de
# changement de nom.
for self_answer in 192.168.1.21 172.17.0.1 10.42.0.1 2a01:cb00:1:2::20 169.254.3.4; do
	unconfirmed pi-issy1
	check >/dev/null 2>&1
	[ -z "$renamed_to" ] || fail "Pi pris pour un autre appareil ($self_answer) : renommé en $renamed_to"
done
self_answer=192.168.1.20

# Réponse d'un instant (cache d'avahi), absente à la seconde question : gardé.
unconfirmed salon
flaky="salon"
check >/dev/null 2>&1
[ -z "$renamed_to" ] || fail "réponse d'un instant : renommé en $renamed_to"
flaky=""

# avahi pas encore prêt : rien n'est décidé, ni changé ni confirmé.
unconfirmed salon
taken="salon"
avahi_down=1
check >/dev/null 2>&1
[ -z "$renamed_to" ] || fail "avahi pas prêt : renommé en $renamed_to"
[ "$(cat "$CONFIRMED_FILE")" = autre-nom ] || fail "avahi pas prêt : nom confirmé"
avahi_down=0
taken=""

# avahi a renommé le Pi en salon-2.local alors que personne d'autre n'a le nom
# (le Pi s'est vu lui-même) : avahi relancé, le nom reste.
unconfirmed salon
renamed="salon-2"
check >/dev/null 2>&1
[ -z "$renamed_to" ] || fail "renommage d'avahi : renommé en $renamed_to"
[ "$avahi_restarted" = 1 ] || fail "renommage d'avahi : avahi non relancé"
renamed=""

# Nom confirmé (choisi dans la console, ou déjà vérifié) : jamais changé au
# démarrage ni après une mise à jour, même si un autre appareil répond.
save_name pi-issy1
confirm_name pi-issy1
renamed_to=""
taken="pi-issy1"
[ "$(check 2>/dev/null)" = pi-issy1 ] || fail "nom confirmé changé"
[ -z "$renamed_to" ] || fail "nom confirmé renommé en $renamed_to"

# Pi d'une version précédente (sans fichier de confirmation) : un nom autre que
# celui de départ est gardé ; le nom de départ est vérifié.
rm -f "$CONFIRMED_FILE"
check >/dev/null 2>&1
[ -z "$renamed_to" ] || fail "nom choisi avant la mise à jour renommé en $renamed_to"
save_name "$(default_name)"
taken="$(default_name)"
check >/dev/null 2>&1
[ "$renamed_to" = "$(default_name)-2" ] || fail "nom de départ non vérifié : $renamed_to"
taken=""

long="$(printf 'a%.0s' $(seq 32))"
valid_name "$(candidate "$long" 4)" || fail "nom suivant trop long : $(candidate "$long" 4)"
[ "$(candidate pi-appliance-3f2a 2)" = pi-appliance-3f2a-2 ] || fail "nom suivant : $(candidate pi-appliance-3f2a 2)"

if [ "$failures" -gt 0 ]; then
	echo "$failures échec(s)"
	exit 1
fi
echo "nom du Pi : tous les tests passent"
