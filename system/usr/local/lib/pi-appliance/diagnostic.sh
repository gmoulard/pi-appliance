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

# Diagnostic du Pi sans écran (spécification 8.5, TODO-2.55), lu par la console
# pour la page /pi-appliance/diagnostic :
#
#   diagnostic.sh status   état des services du système, erreurs récentes,
#                          sous-tensions (objet JSON)
#   diagnostic.sh logs [<sorte> [<période>]]
#                          journaux, secrets et adresses e-mail masqués (texte,
#                          fichier à envoyer à qui aide à réparer, TODO-2.102) ;
#                          sorte : pi-appliance (par défaut), system (tous les
#                          programmes, SSH compris), boots (démarrages
#                          précédents), services (conteneurs Docker), scripts
#                          (journaux des scripts de pi-appliance), settings
#                          (réglages lus) ; période : hour, day, all (par défaut)

set -eu
export LC_ALL=C

HTTPS_URL=${HTTPS_URL:-https://127.0.0.1/pi-appliance/api/health}
CONSOLE=${CONSOLE:-/usr/local/bin/pi-appliance}
MODEL_FILE=${MODEL_FILE:-/proc/device-tree/model}
OS_RELEASE=${OS_RELEASE:-/etc/os-release}
THROTTLED_FILE=${THROTTLED_FILE:-/sys/devices/platform/soc/soc:firmware/get_throttled}
TRAEFIK_CONTAINER=pi-appliance-traefik
ERROR_LINES=${ERROR_LINES:-30}
LOG_LINES=${LOG_LINES:-3000}
SYSTEM_LINES=${SYSTEM_LINES:-20000}
CONTAINER_LINES=${CONTAINER_LINES:-2000}
SCRIPT_LOGS=${SCRIPT_LOGS:-/var/lib/pi-appliance/system}
TRAEFIK_DYNAMIC=${TRAEFIK_DYNAMIC:-/etc/pi-appliance/traefik/dynamic}

# <identifiant pour la console>:<unité systemd>
UNITS="console:pi-appliance.service
traefik:pi-appliance-traefik.service
traefik-check:pi-appliance-traefik-check.timer
docker:docker.service
network:NetworkManager.service
ap:pi-appliance-ap.service
firewall:pi-appliance-firewall.service
avahi:avahi-daemon.service
mdns:pi-appliance-mdns.service
secrets:pi-appliance-secrets.service"

unit_names() {
	printf '%s\n' "$UNITS" | cut -d: -f2
}

# NE PAS retirer un motif sans test : le fichier des journaux est fait pour être
# envoyé à quelqu'un d'autre (forum, proche) ; aucun secret ne doit y rester.
redact() {
	# Les $ des motifs sont voulus, pas des variables.
	# shellcheck disable=SC2016
	sed -E \
		-e '/-----BEGIN [A-Z ]*PRIVATE KEY-----/,/-----END [A-Z ]*PRIVATE KEY-----/c\[clé privée masquée]' \
		-e 's#(://)[^/@[:space:]]+@#\1[masqué]@#g' \
		-e "s/(authorization[\"']?[[:space:]]*[:=][[:space:]]*).*/\\1[masqué]/I" \
		-e 's/(bearer)[[:space:]]+[A-Za-z0-9._~+\/=-]+/\1 [masqué]/Ig' \
		-e "s/((pass(word|wd|phrase)?|psk|secret|token|api[_-]?key|private[_-]?key|cookie|session|invite|otp|totp)[\"']?[[:space:]]*[:=][[:space:]]*[\"']?)[^[:space:]\"',;&]+/\\1[masqué]/Ig" \
		-e 's/\$(apr1|2[aby]|5|6|y|argon2id?)\$[^"'"'"'[:space:],]+/[empreinte masquée]/g' \
		-e 's/[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}/[adresse e-mail]/g'
}

# unit_json <identifiant> <unité> : état d'une unité, en langage de la console
# (ok, starting, restarting, failed, stopped, missing).
unit_json() {
	{ systemctl show "$2" -p LoadState -p ActiveState -p SubState -p Result -p NRestarts -p StateChangeTimestamp 2>/dev/null || true; } |
		jq -R -s -c --arg id "$1" --arg unit "$2" '
			split("\n") | map(select(contains("=")) | {key: .[:index("=")], value: .[index("=") + 1:]}) | from_entries
			| {id: $id, unit: $unit,
				state: (if (.LoadState // "") != "loaded" then "missing"
					elif .ActiveState == "active" or .ActiveState == "reloading" then "ok"
					elif .ActiveState == "activating" and .SubState == "auto-restart" then "restarting"
					elif .ActiveState == "activating" then "starting"
					elif .ActiveState == "failed" then "failed"
					else "stopped" end),
				restarts: ((.NRestarts // "0") | tonumber? // 0),
				since: (.StateChangeTimestamp // "")}'
}

units_json() {
	printf '%s\n' "$UNITS" | while IFS=: read -r id unit; do
		unit_json "$id" "$unit"
	done | jq -s -c .
}

traefik_json() {
	if ! state=$(docker inspect -f '{{.State.Status}} {{.RestartCount}}' "$TRAEFIK_CONTAINER" 2>/dev/null) || [ -z "$state" ]; then
		state="absent 0"
	fi
	code=$(curl -sk --max-time 5 -o /dev/null -w '%{http_code}' "$HTTPS_URL" 2>/dev/null || true)
	printf '%s\n' "$state" | jq -R -c --arg code "$code" '
		split(" ") | {container: .[0], restarts: ((.[1] // "0") | tonumber? // 0), https: ($code == "200")}'
}

# undervoltage <démarrage> : nombre de sous-tensions écrites par le noyau, ou
# null si le journal de ce démarrage n'est pas gardé.
undervoltage() {
	if lines=$(journalctl -k -b "$1" --no-pager -q -o cat 2>/dev/null); then
		printf '%s\n' "$lines" | grep -c 'Undervoltage detected' || true
	else
		echo null
	fi
}

errors_json() {
	{ journalctl -b 0 -p err --no-pager -q -o short-iso -n "$ERROR_LINES" 2>/dev/null || true; } |
		redact | jq -R -s -c 'split("\n") | map(select(length > 0))'
}

failed_json() {
	{ systemctl --failed --plain --no-legend --no-pager 2>/dev/null || true; } |
		awk '{ print $1 }' | jq -R -s -c 'split("\n") | map(select(length > 0))'
}

status() {
	jq -n -c \
		--arg at "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
		--argjson uptime "$(cut -d. -f1 /proc/uptime)" \
		--argjson units "$(units_json)" \
		--argjson traefik "$(traefik_json)" \
		--argjson failed "$(failed_json)" \
		--argjson errors "$(errors_json)" \
		--argjson now "$(undervoltage 0)" \
		--argjson before "$(undervoltage -1)" \
		'{at: $at, uptimeSeconds: $uptime, units: $units, traefik: $traefik, failed: $failed, errors: $errors,
			undervoltage: {thisBoot: $now, previousBoot: $before}}'
}

# section <titre> <commande…> : la commande, ou « indisponible » si elle échoue.
section() {
	printf '\n===== %s =====\n' "$1"
	shift
	"$@" 2>&1 || echo "(indisponible)"
}

journal_units() {
	set --
	for unit in $(unit_names); do
		set -- "$@" -u "$unit"
	done
	# shellcheck disable=SC2086
	journalctl -b "$boot" "$@" $since --no-pager -q -o short-iso -n "$LOG_LINES"
}

header() {
	printf 'pi-appliance : diagnostic du %s (%s, période : %s)\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$kind" "$period"
	printf 'Console : %s\n' "$("$CONSOLE" -version 2>/dev/null || echo inconnue)"
	printf 'Modèle : %s\n' "$(tr -d '\0' 2>/dev/null <"$MODEL_FILE" || echo inconnu)"
	printf 'Système : %s\n' "$(sed -n 's/^PRETTY_NAME=//p' "$OS_RELEASE" 2>/dev/null | tr -d '"')"
	printf 'Allumé depuis : %s secondes\n' "$(cut -d. -f1 /proc/uptime)"
	printf 'Alimentation (get_throttled) : %s\n' "$(cat "$THROTTLED_FILE" 2>/dev/null || echo inconnue)"
}

pi_appliance_logs() {
	# shellcheck disable=SC2046
	section "État des services" systemctl status --no-pager -n 0 $(unit_names)
	section "Services en échec" systemctl --failed --no-pager
	section "Traefik (conteneur)" docker ps -a --filter "name=$TRAEFIK_CONTAINER"
	# shellcheck disable=SC2086
	section "Traefik (journal du conteneur)" docker logs --tail 300 $docker_since "$TRAEFIK_CONTAINER"
	section "Disques" df -h
	section "Mémoire" free -m
	boot=0
	section "Journal des services de pi-appliance, ce démarrage" journal_units
	# shellcheck disable=SC2086
	section "Noyau, ce démarrage" journalctl -k -b 0 $since --no-pager -q -o short-iso -n 500
	boot=-1
	section "Journal des services de pi-appliance, démarrage précédent" journal_units
	# shellcheck disable=SC2086
	section "Noyau, démarrage précédent" journalctl -k -b -1 $since --no-pager -q -o short-iso -n 300
}

# Tous les programmes du Pi, pas seulement ceux de pi-appliance.
system_logs() {
	# shellcheck disable=SC2086
	section "SSH (connexions, refus)" journalctl -b 0 -u ssh.service -u sshd.service $since --no-pager -q -o short-iso -n "$LOG_LINES"
	# shellcheck disable=SC2086
	section "Journal complet du système, ce démarrage" journalctl -b 0 $since --no-pager -q -o short-iso -n "$SYSTEM_LINES"
}

# Les démarrages précédents : utile quand le Pi redémarre tout seul.
boots_logs() {
	section "Démarrages gardés" journalctl --list-boots --no-pager -q
	for boot in -1 -2 -3 -4; do
		section "Journal des services de pi-appliance, démarrage $boot" journal_units
		section "Noyau, démarrage $boot" journalctl -k -b "$boot" --no-pager -q -o short-iso -n 300
		section "Erreurs, démarrage $boot" journalctl -b "$boot" -p err --no-pager -q -o short-iso -n 300
	done
}

# Chaque conteneur, dont ceux qui redémarrent en boucle.
services_logs() {
	section "Conteneurs" docker ps -a --format '{{.Names}}\t{{.Status}}\t{{.Image}}'
	for name in $(docker ps -a --format '{{.Names}}' 2>/dev/null || true); do
		restarts=$(docker inspect -f '{{.RestartCount}}' "$name" 2>/dev/null || echo "?")
		# shellcheck disable=SC2086
		section "Conteneur $name (redémarrages : $restarts)" docker logs --tail "$CONTAINER_LINES" --timestamps $docker_since "$name"
	done
}

# Journaux des scripts lancés par la console (mises à jour, SSH, Cockpit, réseau).
scripts_logs() {
	found=0
	for file in "$SCRIPT_LOGS"/*.log; do
		[ -f "$file" ] || continue
		found=1
		section "$(basename "$file")" tail -n "$LOG_LINES" "$file"
	done
	[ "$found" -eq 1 ] || printf '\n(aucun journal de script dans %s)\n' "$SCRIPT_LOGS"
}

# Réglages lus, sans mot de passe (masqués comme le reste).
settings_logs() {
	section "SSH (sshd -T)" sshd -T
	section "Réseau (NetworkManager)" nmcli general status
	section "Connexions (NetworkManager, sans secret)" nmcli -f NAME,TYPE,DEVICE,AUTOCONNECT connection show
	section "Adresses" ip -br addr
	section "Routes" ip route
	for file in "$TRAEFIK_DYNAMIC"/*.yml "$TRAEFIK_DYNAMIC"/*.yaml; do
		[ -f "$file" ] || continue
		section "Traefik : $(basename "$file")" cat "$file"
	done
}

logs() {
	kind=${1:-pi-appliance}
	period=${2:-all}
	case "$period" in
	hour) since=--since=-1h docker_since=--since=1h ;;
	day) since=--since=-24h docker_since=--since=24h ;;
	all) since="" docker_since="" ;;
	*)
		echo "période inconnue : $period (hour, day, all)" >&2
		exit 2
		;;
	esac
	case "$kind" in
	pi-appliance | system | boots | services | scripts | settings) ;;
	*)
		echo "sorte de journaux inconnue : $kind" >&2
		exit 2
		;;
	esac
	{
		header
		"$(printf '%s' "$kind" | tr - _)_logs"
	} | redact
}

case "${1:-}" in
status) status ;;
logs)
	shift
	logs "$@"
	;;
*)
	echo "usage : diagnostic.sh status | logs [<sorte> [<période>]]" >&2
	exit 2
	;;
esac
