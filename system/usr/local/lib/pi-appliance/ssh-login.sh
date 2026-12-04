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

# Connexion SSH avec son compte de la console (« Mon compte », spécification
# 8.1) : un compte système au nom de la personne, avec le même mot de passe
# que la console. Toujours un objet JSON sur la sortie standard ; code de
# retour 0 si la demande a réussi, 1 sinon (champs « error » et « message »).
#
#   ssh-login.sh status           SSH en marche, mots de passe acceptés,
#                                 comptes ouverts (« accounts » : nom de la
#                                 console → compte système ; « keys » : nom
#                                 → clés publiques)
#   ssh-login.sh enable           entrée standard : « <nom> <admin 0|1> <mot
#                                 de passe> » ; crée ou met à jour le compte
#                                 système, allume SSH ; répond « user »
#   ssh-login.sh password         entrée standard : « <nom> <mot de passe> » ;
#                                 nouveau mot de passe, si le compte existe
#   ssh-login.sh keys             entrée standard : « <nom> » sur la première
#                                 ligne, puis ses clés publiques, une par
#                                 ligne (aucune : clés retirées) ; elles
#                                 remplacent ~/.ssh/authorized_keys du compte
#   ssh-login.sh sync             entrée standard : « <nom> <admin 0|1> » par
#                                 compte de la console qui peut garder SSH ;
#                                 les autres comptes système sont supprimés,
#                                 sudo suit le rôle
#   ssh-login.sh disable <nom>    supprime le compte système et son dossier
#
# Réglage de sshd (enable) : un ordinateur qui présente beaucoup de clés avant
# le mot de passe (agent SSH chargé, Windows) était coupé par « Too many
# authentication failures » sans que le mot de passe soit demandé : pour les
# comptes de pia-ssh, MaxAuthTries passe de 6 à 30. La bannière de Raspberry
# Pi OS « SSH may not work until a valid user has been set up » (fausse une
# fois un compte créé) est retirée.
#
# Seuls les comptes du groupe pia-ssh, créés ici, sont modifiés ou supprimés :
# jamais un compte du Pi qui porte le même nom (celui de Raspberry Pi Imager),
# ni un compte de Cockpit (groupe pia-cockpit). Le mot de passe n'est écrit
# que dans /etc/shadow (chpasswd), jamais dans un fichier ni un journal.

# shellcheck source-path=SCRIPTDIR
set -eu

PI_STATE=${PI_STATE:-/var/lib/pi-appliance/system}
LOG=$PI_STATE/ssh-login.log
SSH_GROUP=${SSH_GROUP:-pia-ssh}
COMMENT_SUFFIX=' (SSH, pi-appliance)'
PASSWORD_MIN=8
PASSWORD_MAX=256
KEYS_MAX=20
KEY_MAX=16384
SSHD_CONF=${SSHD_CONF:-/etc/ssh/sshd_config.d/zz-pi-appliance-ssh-login.conf}
SSHD_BANNER_CONF=${SSHD_BANNER_CONF:-/etc/ssh/sshd_config.d/rename_user.conf}
MAX_AUTH_TRIES=30

export LC_ALL=C

# fail <code> <message>
fail() {
	jq -n --arg error "$1" --arg message "$2" '{ok: false, error: $error, message: $message}'
	exit 1
}

user_exists() {
	id -u "$1" >/dev/null 2>&1
}

# ours <compte> : compte créé par ce script (membre du groupe pia-ssh).
ours() {
	id -nG "$1" 2>/dev/null | tr ' ' '\n' | grep -qx "$SSH_GROUP"
}

# members : comptes système créés ici, un par ligne.
members() {
	getent group "$SSH_GROUP" | cut -d: -f4 | tr ',' '\n' | grep -v '^$' || true
}

# console_name <compte> : nom du compte de la console, d'après le commentaire.
console_name() {
	getent passwd "$1" | cut -d: -f5 | sed "s/ (SSH, pi-appliance)\$//"
}

# check_name <nom> : nom d'un compte de la console (auth.validName).
check_name() {
	case "$1" in
	'' | *[!a-z0-9._-]* | [!a-z0-9]*) fail invalid "Nom de compte refusé." ;;
	esac
}

check_password() {
	if [ "${#1}" -lt "$PASSWORD_MIN" ] || [ "${#1}" -gt "$PASSWORD_MAX" ]; then
		fail invalid "Mot de passe refusé."
	fi
}

# unix_name <nom> : son nom s'il est libre sur le Pi ou déjà à nous ; sinon
# « pia-<nom> » ; vide si aucun ne convient.
unix_name() {
	for candidate in "$1" "pia-$1"; do
		case "$candidate" in
		[a-z_]*) ;;
		*) continue ;;
		esac
		if [ "${#candidate}" -gt 32 ]; then continue; fi
		if ! user_exists "$candidate" || { ours "$candidate" && [ "$(console_name "$candidate")" = "$1" ]; }; then
			printf '%s' "$candidate"
			return 0
		fi
	done
}

# account_of <nom> : compte système déjà créé pour ce compte de la console.
account_of() {
	for unix in $(members); do
		if [ "$(console_name "$unix")" = "$1" ]; then
			printf '%s' "$unix"
			return 0
		fi
	done
}

# set_sudo <compte> <admin 0|1> : sudo pour les administrateurs seulement.
set_sudo() {
	if [ "$2" = 1 ]; then
		usermod --append --groups sudo "$1" >>"$LOG" 2>&1 || true
	elif id -nG "$1" 2>/dev/null | tr ' ' '\n' | grep -qx sudo; then
		gpasswd --delete "$1" sudo >>"$LOG" 2>&1 || true
	fi
}

# drop_user <compte> : ferme ses sessions et supprime le compte et son dossier.
drop_user() {
	loginctl terminate-user "$1" >>"$LOG" 2>&1 || true
	userdel --remove "$1" >>"$LOG" 2>&1
}

# sshd_settings : MaxAuthTries des comptes de pia-ssh, bannière de Raspberry Pi
# OS retirée ; rien n'est fait si c'est déjà en place (sync, chaque minute).
# Réglage refusé par « sshd -t » : retiré, SSH garde l'ancien. SSH en marche
# relit son réglage.
sshd_settings() {
	wanted=$(printf '# pi-appliance : comptes SSH de la console (ssh-login.sh). Un ordinateur qui\n# présente beaucoup de clés avant le mot de passe peut encore taper le mot de passe.\nMatch Group %s\n\tMaxAuthTries %s' \
		"$SSH_GROUP" "$MAX_AUTH_TRIES")
	changed=false
	if [ "$(cat "$SSHD_CONF" 2>/dev/null || true)" != "$wanted" ]; then
		mkdir -p "$(dirname "$SSHD_CONF")"
		printf '%s\n' "$wanted" >"$SSHD_CONF"
		changed=true
	fi
	if [ -f "$SSHD_BANNER_CONF" ] && ! grep -v '^[[:space:]]*\(#\|$\)' "$SSHD_BANNER_CONF" | grep -qvi '^[[:space:]]*banner[[:space:]].*userconf'; then
		rm -f "$SSHD_BANNER_CONF"
		changed=true
	fi
	if [ "$changed" = false ]; then return 0; fi
	if ! sshd -t >>"$LOG" 2>&1; then
		rm -f "$SSHD_CONF"
		return 0
	fi
	if systemctl is-active --quiet ssh; then
		systemctl try-reload-or-restart ssh >>"$LOG" 2>&1 || true
	fi
}

# home_of <compte> : son dossier.
home_of() {
	getent passwd "$1" | cut -d: -f6
}

# as_user <compte> <commande…> : lancée avec les droits du compte, jamais root :
# un lien posé dans son dossier (~/.ssh vers /etc/shadow) ne mène nulle part.
as_user() {
	as_unix=$1
	shift
	runuser -u "$as_unix" -- "$@"
}

# keys_of <compte> : ses clés publiques, en tableau JSON.
keys_of() {
	home=$(home_of "$1")
	{ as_user "$1" cat "$home/.ssh/authorized_keys" 2>/dev/null || true; } |
		grep -v '^[[:space:]]*\(#\|$\)' | jq -R . | jq -sc .
}

ssh_state() {
	active=false
	enabled=false
	password_auth=true
	installed=false
	if command -v sshd >/dev/null 2>&1; then
		installed=true
		if systemctl is-active --quiet ssh; then active=true; fi
		if systemctl is-enabled --quiet ssh; then enabled=true; fi
		if sshd -T 2>/dev/null | grep -qix 'passwordauthentication no'; then password_auth=false; fi
	fi
}

status() {
	ssh_state
	accounts='{}'
	keys='{}'
	for unix in $(members); do
		name=$(console_name "$unix")
		accounts=$(printf '%s' "$accounts" | jq -c --arg name "$name" --arg unix "$unix" '. + {($name): $unix}')
		keys=$(printf '%s' "$keys" | jq -c --arg name "$name" --argjson list "$(keys_of "$unix")" '. + {($name): $list}')
	done
	jq -n --argjson installed "$installed" --argjson active "$active" --argjson enabled "$enabled" \
		--argjson password_auth "$password_auth" --argjson accounts "$accounts" --argjson keys "$keys" \
		'{ok: true, installed: $installed, active: $active, enabled: $enabled, password_auth: $password_auth, accounts: $accounts, keys: $keys}'
}

# Mot de passe en fin de ligne, gardé tel quel (espaces compris).
enable_login() {
	IFS= read -r line || true
	name=${line%% *}
	rest=${line#* }
	admin=${rest%% *}
	password=${rest#* }
	if [ "$rest" = "$line" ] || [ "$password" = "$rest" ]; then password=; fi
	check_name "$name"
	check_password "$password"
	mkdir -p "$PI_STATE"
	if ! command -v sshd >/dev/null 2>&1; then
		fail no-ssh "SSH n'est pas installé sur ce Pi."
	fi
	if ! getent group "$SSH_GROUP" >/dev/null 2>&1; then
		if ! groupadd --system "$SSH_GROUP" >>"$LOG" 2>&1; then
			fail failed "Le groupe des comptes SSH n'a pas pu être créé."
		fi
	fi
	unix=$(account_of "$name")
	if [ -z "$unix" ]; then
		unix=$(unix_name "$name")
	fi
	if [ -z "$unix" ]; then
		fail taken "Votre nom et pia-$name sont déjà pris par d'autres comptes du Pi."
	fi
	if ! user_exists "$unix"; then
		if ! useradd --create-home --shell /bin/bash --groups "$SSH_GROUP" \
			--comment "$name$COMMENT_SUFFIX" "$unix" >>"$LOG" 2>&1; then
			fail failed "Le compte n'a pas pu être créé sur le Pi."
		fi
	fi
	set_sudo "$unix" "$admin"
	if ! printf '%s:%s\n' "$unix" "$password" | chpasswd >/dev/null 2>&1; then
		fail failed "Le mot de passe n'a pas pu être enregistré sur le Pi."
	fi
	# Clés d'hôte absentes (SSH jamais allumé sur cette carte) : sshd refuserait de démarrer.
	if command -v ssh-keygen >/dev/null 2>&1; then ssh-keygen -A >>"$LOG" 2>&1 || true; fi
	sshd_settings
	if ! systemctl enable --now ssh >>"$LOG" 2>&1; then
		fail failed "Le compte est prêt, mais SSH ne démarre pas."
	fi
	jq -n --arg user "$unix" '{ok: true, user: $user}'
}

set_password() {
	IFS= read -r line || true
	name=${line%% *}
	password=${line#* }
	if [ "$password" = "$line" ]; then password=; fi
	check_name "$name"
	check_password "$password"
	unix=$(account_of "$name")
	if [ -n "$unix" ] && ! printf '%s:%s\n' "$unix" "$password" | chpasswd >/dev/null 2>&1; then
		fail failed "Le mot de passe n'a pas pu être enregistré sur le Pi."
	fi
	jq -n --arg user "$unix" '{ok: true, user: $user}'
}

# check_key <ligne> : une clé publique seule (type, clé, commentaire), sans
# option d'authorized_keys (command=, from=…), reconnue par ssh-keygen.
check_key() {
	if [ "${#1}" -gt "$KEY_MAX" ]; then fail invalid "Cette clé publique est trop longue."; fi
	case "$1" in
	ssh-ed25519\ * | ssh-rsa\ * | ecdsa-sha2-nistp256\ * | ecdsa-sha2-nistp384\ * | ecdsa-sha2-nistp521\ * | \
		sk-ssh-ed25519@openssh.com\ * | sk-ecdsa-sha2-nistp256@openssh.com\ *) ;;
	*) fail invalid "Ce n'est pas une clé publique SSH : collez le contenu du fichier .pub (il commence par ssh-ed25519, ssh-rsa ou ecdsa-sha2-…)." ;;
	esac
	if ! printf '%s\n' "$1" | ssh-keygen -l -f /dev/stdin >/dev/null 2>&1; then
		fail invalid "Cette clé publique SSH est abîmée : recopiez tout le contenu du fichier .pub."
	fi
}

set_keys() {
	IFS= read -r name || true
	check_name "$name"
	unix=$(account_of "$name")
	if [ -z "$unix" ]; then fail invalid "Autorisez d'abord SSH pour votre compte."; fi
	list=$(mktemp)
	trap 'rm -f "$list"' EXIT
	count=0
	while IFS= read -r key || [ -n "$key" ]; do
		key=$(printf '%s' "$key" | tr -d '\r' | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')
		case "$key" in '' | '#'*) continue ;; esac
		check_key "$key"
		count=$((count + 1))
		if [ "$count" -gt "$KEYS_MAX" ]; then fail invalid "$KEYS_MAX clés publiques au plus."; fi
		printf '%s\n' "$key" >>"$list"
	done
	home=$(home_of "$unix")
	# shellcheck disable=SC2016 # développé par le sh du compte, d'après $1.
	if ! as_user "$unix" sh -c 'umask 077 && mkdir -p "$1/.ssh" && cat >"$1/.ssh/authorized_keys.new" && mv -f "$1/.ssh/authorized_keys.new" "$1/.ssh/authorized_keys"' \
		sh "$home" <"$list" >>"$LOG" 2>&1; then
		fail failed "Les clés publiques n'ont pas pu être enregistrées sur le Pi."
	fi
	jq -n --arg user "$unix" --argjson count "$count" '{ok: true, user: $user, count: $count}'
}

sync_accounts() {
	keep=$(mktemp)
	while IFS=' ' read -r name admin; do
		[ -n "$name" ] || continue
		printf '%s %s\n' "$name" "$admin" >>"$keep"
	done
	removed='[]'
	for unix in $(members); do
		name=$(console_name "$unix")
		admin=$(awk -v name="$name" '$1 == name { print $2; exit }' "$keep")
		if [ -z "$admin" ]; then
			if drop_user "$unix"; then
				removed=$(printf '%s' "$removed" | jq -c --arg unix "$unix" '. + [$unix]')
			fi
		else
			set_sudo "$unix" "$admin"
		fi
	done
	rm -f "$keep"
	# Pi mis à jour après « Autoriser SSH » : le réglage de sshd suit.
	if [ -n "$(members)" ]; then sshd_settings; fi
	jq -n --argjson removed "$removed" '{ok: true, removed: $removed}'
}

disable_login() {
	check_name "${1:-}"
	unix=$(account_of "$1")
	if [ -n "$unix" ] && ! drop_user "$unix"; then
		fail failed "Le compte n'a pas pu être supprimé du Pi. Déconnectez-vous de SSH et réessayez."
	fi
	jq -n '{ok: true}'
}

# Lu par « . » depuis les tests : les fonctions seulement.
# shellcheck disable=SC2317
if [ "${SSH_LOGIN_LIB_ONLY:-}" = 1 ]; then return 0 2>/dev/null || exit 0; fi

mkdir -p "$PI_STATE"
case "${1:-}" in
status) status ;;
enable) enable_login ;;
password) set_password ;;
keys) set_keys ;;
sync) sync_accounts ;;
disable) disable_login "${2:-}" ;;
*) fail invalid "usage : ssh-login.sh status | enable | password | keys | sync | disable <nom>" ;;
esac
