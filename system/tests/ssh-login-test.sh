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

# Tests de la connexion SSH avec son compte de la console (ssh-login.sh), sans
# Pi : de faux useradd, usermod, gpasswd, chpasswd, systemctl, sshd… notent ce
# qui leur est demandé. sh system/tests/ssh-login-test.sh

# Corps des faux programmes entre apostrophes : développés quand ils tournent.
# shellcheck disable=SC2016
set -eu

SCRIPT=$(cd "$(dirname "$0")/../usr/local/lib/pi-appliance" && pwd)/ssh-login.sh
failures=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
bin=$work/bin
fake=$work/fake
mkdir -p "$bin" "$fake/users" "$fake/comments"

# fake <commande> <corps du script>
fake() {
	printf '#!/bin/sh\nFAKE=%s\n%s\n' "$fake" "$2" >"$bin/$1"
	chmod +x "$bin/$1"
}
fake systemctl 'echo "systemctl $*" >>"$FAKE/calls"
case "$1" in is-active | is-enabled) [ -e "$FAKE/ssh-on" ] ;; enable) touch "$FAKE/ssh-on" ;; *) exit 0 ;; esac'
fake sshd 'case "$1" in
-t) [ ! -e "$FAKE/sshd-refuses" ] ;;
*) [ -e "$FAKE/no-password" ] && echo "passwordauthentication no" || echo "passwordauthentication yes" ;;
esac'
# Comptes du Pi : un fichier par compte dans $FAKE/users, avec ses groupes.
fake id 'case "$1" in
-u) [ -e "$FAKE/users/$2" ] ;;
-nG) [ -e "$FAKE/users/$2" ] && cat "$FAKE/users/$2" ;;
*) exit 1 ;;
esac'
fake useradd 'echo "useradd $*" >>"$FAKE/calls"
groups=""; comment=""
while [ $# -gt 1 ]; do
	case "$1" in
	--groups) groups=$(echo "$2" | tr , " "); shift ;;
	--comment) comment=$2; shift ;;
	esac
	shift
done
echo "$1 $groups" >"$FAKE/users/$1"; echo "$comment" >"$FAKE/comments/$1"'
fake usermod 'echo "usermod $*" >>"$FAKE/calls"
for name; do :; done
grep -qw "$3" "$FAKE/users/$name" || echo "$(cat "$FAKE/users/$name") $3" >"$FAKE/users/$name"'
fake gpasswd 'echo "gpasswd $*" >>"$FAKE/calls"
sed -i "s/ $3\$//; s/ $3 / /" "$FAKE/users/$2"'
fake userdel 'echo "userdel $*" >>"$FAKE/calls"
for name; do :; done
rm -f "$FAKE/users/$name" "$FAKE/comments/$name"'
fake getent 'case "$1" in
group)
	[ -e "$FAKE/group" ] || exit 2
	list=$(grep -lw "$2" "$FAKE"/users/* 2>/dev/null | xargs -n1 basename 2>/dev/null | sort | paste -sd, -)
	echo "$2:x:999:$list" ;;
passwd)
	[ -e "$FAKE/users/$2" ] || exit 2
	echo "$2:x:1000:1000:$(cat "$FAKE/comments/$2" 2>/dev/null):$FAKE/home/$2:/bin/bash" ;;
esac'
fake groupadd 'echo "groupadd $*" >>"$FAKE/calls"; touch "$FAKE/group"'
fake loginctl 'exit 0'
fake chpasswd 'cat >>"$FAKE/chpasswd"'
fake ssh-keygen 'echo "ssh-keygen $*" >>"$FAKE/calls"
[ "$1" != -l ] || ! grep -q abimee'
# runuser -u <compte> -- <commande…> : noté, puis lancé tel quel.
fake runuser 'echo "runuser $2" >>"$FAKE/calls"; shift 3; exec "$@"'

mkdir -p "$work/sshd_config.d"
printf '# Raspberry Pi OS\nBanner /usr/share/userconf-pi/sshd_banner\n' >"$work/sshd_config.d/rename_user.conf"
export PATH="$bin:$PATH" PI_STATE="$work/state" SSHD_CONF="$work/sshd_config.d/zz-pi-appliance-ssh-login.conf" \
	SSHD_BANNER_CONF="$work/sshd_config.d/rename_user.conf"

# check <nom> <valeur> <attendu>
check() {
	if [ "$2" != "$3" ]; then
		echo "ÉCHEC $1 : $2, attendu $3"
		failures=$((failures + 1))
	fi
}

run() {
	sh "$SCRIPT" "$@" || true
}

# run_enable : « run enable », que shellcheck prendrait pour la commande enable de bash.
run_enable() {
	sh "$SCRIPT" enable || true
}

check "rien d'ouvert" "$(run status | jq -c '[.installed, .active, .password_auth, .accounts]')" '[true,false,true,{}]'

# Compte du Pi du même nom (Raspberry Pi Imager), et compte de Cockpit.
echo "guillaume guillaume sudo" >"$fake/users/guillaume"
echo "marie sudo pia-cockpit" >"$fake/users/marie"
echo "marie (Cockpit, pi-appliance)" >"$fake/comments/marie"

check "administrateur" "$(printf 'alice 1 une phrase de passe \n' | run_enable | jq -c '[.ok, .user]')" '[true,"alice"]'
check "mot de passe tel quel" "$(cat "$fake/chpasswd")" "alice:une phrase de passe "
check "groupes de l'administrateur" "$(cat "$fake/users/alice")" "alice pia-ssh sudo"
check "SSH allumé" "$(grep -c '^systemctl enable --now ssh$' "$fake/calls")" 1
check "clés d'hôte" "$(grep -c '^ssh-keygen -A$' "$fake/calls")" 1
check "beaucoup de clés avant le mot de passe" "$(grep -A1 '^Match Group pia-ssh$' "$SSHD_CONF" | tail -1 | tr -d '\t')" "MaxAuthTries 30"
check "bannière de Raspberry Pi OS retirée" "$([ -e "$SSHD_BANNER_CONF" ] && echo gardée || echo retirée)" retirée
check "groupe créé" "$(grep -c '^groupadd --system pia-ssh$' "$fake/calls")" 1
check "nom pris sur le Pi" "$(printf 'guillaume 0 motdepasse\n' | run_enable | jq -r .user)" pia-guillaume
check "compte du Pi intact" "$(cat "$fake/users/guillaume")" "guillaume guillaume sudo"
check "utilisateur sans sudo" "$(cat "$fake/users/pia-guillaume")" "pia-guillaume pia-ssh"
check "compte de Cockpit intact" "$(printf 'marie 0 motdepasse\n' | run_enable | jq -r .user)" pia-marie
check "comptes listés" "$(run status | jq -c '[.active, .accounts]')" \
	'[true,{"alice":"alice","guillaume":"pia-guillaume","marie":"pia-marie"}]'
check "réglage inchangé : SSH pas relancé" "$(grep -c '^systemctl try-reload-or-restart ssh$' "$fake/calls")" 0
check "réactivé : même compte" "$(printf 'alice 1 autre-motdepasse\n' | run_enable | jq -r .user)" alice
check "un seul alice créé" "$(grep -c '^useradd .* alice$' "$fake/calls")" 1

: >"$fake/chpasswd"
check "nouveau mot de passe" "$(printf 'guillaume nouveau-motdepasse\n' | run password | jq -r .user)" pia-guillaume
check "nouveau mot de passe transmis" "$(cat "$fake/chpasswd")" "pia-guillaume:nouveau-motdepasse"
check "sans SSH, rien à changer" "$(printf 'paul nouveau-motdepasse\n' | run password | jq -c '[.ok, .user]')" '[true,""]'

check "nom refusé" "$(printf 'x;rm 0 motdepasse\n' | run_enable | jq -r .error)" invalid
check "mot de passe trop court" "$(printf 'alice 1 court\n' | run_enable | jq -r .error)" invalid
check "mot de passe absent" "$(printf 'alice 1\n' | run_enable | jq -r .error)" invalid

# Clés publiques : remplacent authorized_keys, lancé avec les droits du compte.
ed=ssh-ed25519\ AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl
mkdir -p "$fake/home/pia-guillaume"
check "clés enregistrées" "$(printf 'guillaume\n%s guillaume@pc\r\n\n# commentaire\n  ssh-rsa AAAAB3NzaC1yc2E= \n' "$ed" | run keys | jq -c '[.ok, .count]')" '[true,2]'
check "fichier des clés" "$(cat "$fake/home/pia-guillaume/.ssh/authorized_keys")" "$(printf '%s guillaume@pc\nssh-rsa AAAAB3NzaC1yc2E=' "$ed")"
check "avec les droits du compte" "$(tail -1 "$fake/calls")" "runuser pia-guillaume"
check "clés dans l'état" "$(run status | jq -c '.keys.guillaume | length')" 2
check "option refusée" "$(printf 'guillaume\ncommand="rm -rf /" %s\n' "$ed" | run keys | jq -r .error)" invalid
check "clé abîmée" "$(printf 'guillaume\nssh-ed25519 abimee\n' | run keys | jq -r .error)" invalid
check "clés gardées après un refus" "$(grep -c . "$fake/home/pia-guillaume/.ssh/authorized_keys")" 2
check "sans SSH, pas de clé" "$(printf 'paul\n%s\n' "$ed" | run keys | jq -r .error)" invalid
check "clés retirées" "$(printf 'guillaume\n' | run keys | jq -c .count)" 0
check "plus de clé" "$(run status | jq -c .keys.guillaume)" '[]'

# alice devient simple utilisatrice, marie est supprimée de la console.
check "synchronisation" "$(printf 'alice 0\nguillaume 1\n' | run sync | jq -c .removed)" '["pia-marie"]'
rm -f "$SSHD_CONF"
printf 'alice 0\nguillaume 1\n' | run sync >/dev/null
check "Pi mis à jour : réglage remis" "$(grep -c MaxAuthTries "$SSHD_CONF")" 1
check "Pi mis à jour : SSH relit son réglage" "$(grep -c '^systemctl try-reload-or-restart ssh$' "$fake/calls")" 1
check "sudo retiré" "$(cat "$fake/users/alice")" "alice pia-ssh"
check "sudo donné" "$(cat "$fake/users/pia-guillaume")" "pia-guillaume pia-ssh sudo"
check "Cockpit intact" "$(cat "$fake/users/marie")" "marie sudo pia-cockpit"

check "désactivé" "$(run disable alice | jq -c .ok)" true
check "compte supprimé" "$(grep -c '^userdel --remove alice$' "$fake/calls")" 1
check "désactiver un inconnu" "$(run disable paul | jq -c .ok)" true
check "désactiver sans nom" "$(run disable | jq -r .error)" invalid

# Bannière qui dit autre chose, réglage refusé par sshd -t.
printf 'Banner /etc/issue.net\n' >"$SSHD_BANNER_CONF"
rm -f "$SSHD_CONF"
touch "$fake/sshd-refuses"
check "réglage refusé : compte quand même" "$(printf 'alice 1 motdepasse\n' | run_enable | jq -r .ok)" true
check "réglage refusé : retiré" "$([ -e "$SSHD_CONF" ] && echo gardé || echo retiré)" retiré
check "autre bannière gardée" "$([ -e "$SSHD_BANNER_CONF" ] && echo gardée || echo retirée)" gardée
rm -f "$fake/sshd-refuses"

touch "$fake/no-password"
check "mots de passe refusés par SSH" "$(run status | jq -c .password_auth)" false
check "mot de passe gardé hors des journaux" "$(grep -rl motdepasse "$PI_STATE" || true)" ""

if [ "$failures" -ne 0 ]; then
	echo "$failures échec(s)"
	exit 1
fi
echo "ssh-login.sh : tout est bon"
