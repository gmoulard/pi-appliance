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

# Tests de traefik.sh check (Traefik arrêté, absent ou redémarré en boucle),
# sans Docker : docker remplacé par un faux.
#   sh system/tests/traefik-repair-test.sh

set -eu

SCRIPT=$(cd "$(dirname "$0")/../usr/local/lib/pi-appliance" && pwd)/traefik.sh
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
failures=0

fail() {
	echo "ÉCHEC $1"
	failures=$((failures + 1))
}

cat >"$TMP/compose.yaml" <<'EOF'
services:
  traefik:
    image: traefik:v3.7.19
EOF
: >"$TMP/archive.tar"
cat >"$TMP/docker" <<'FAKE'
#!/bin/sh
echo "$*" >>"$CALLS"
case "$1" in
info)
	[ ! -f "$DAEMON_DOWN" ]
	;;
inspect)
	[ -f "$COUNT" ] || exit 1
	read -r count status <"$COUNT"
	echo "$count ${status:-running}"
	;;
image)
	[ ! -f "$NO_IMAGE" ]
	;;
load)
	rm -f "$NO_IMAGE"
	: >"$LOADED"
	;;
compose)
	case " $* " in
	*" up "*)
		[ ! -f "$BROKEN_IMAGE" ] || [ -f "$LOADED" ] || exit 1
		echo "0 running" >"$COUNT"
		;;
	*" down "*) rm -f "$COUNT" ;;
	esac
	;;
esac
FAKE
chmod +x "$TMP/docker"

export CALLS="$TMP/calls" COUNT="$TMP/count" SETTLE_SECONDS=0
export DAEMON_DOWN="$TMP/daemon-down" NO_IMAGE="$TMP/no-image" BROKEN_IMAGE="$TMP/broken-image" LOADED="$TMP/loaded"
export DOCKER="$TMP/docker" COMPOSE="$TMP/compose.yaml" ARCHIVE="$TMP/archive.tar"
export RUN_DIR="$TMP/run" REPAIR_FILE="$TMP/state/repaired" ACME_EMAIL_FILE="$TMP/acme-email"

check() {
	: >"$CALLS"
	sh "$SCRIPT" check >"$TMP/out" 2>&1
}

called() { grep -qx -- "$1" "$CALLS"; }
UP="compose -f $COMPOSE up -d --remove-orphans"
RM="rm -f pi-appliance-traefik"

reset() {
	rm -rf "$RUN_DIR" "$TMP/state" "$COUNT" "$DAEMON_DOWN" "$NO_IMAGE" "$BROKEN_IMAGE" "$LOADED"
}

reset
echo "0 exited" >"$COUNT"
check || fail "arrêté avec erreur : $(cat "$TMP/out")"
{ called "$RM" && called "$UP"; } || fail "arrêté avec erreur : pas recréé, $(cat "$CALLS")"
grep -q "^rmi\|^load" "$CALLS" && fail "arrêté avec erreur : image rechargée sans besoin"
[ -s "$REPAIR_FILE" ] || fail "arrêté avec erreur : date de la réparation non gardée"

echo "0 exited" >"$COUNT"
if check; then
	fail "arrêté de nouveau dans l'heure : pas d'erreur"
fi
called "$UP" && fail "arrêté de nouveau dans l'heure : recréé encore"

reset
: >"$BROKEN_IMAGE"
echo "0 exited" >"$COUNT"
check || fail "image abîmée : $(cat "$TMP/out")"
{ called "rmi -f traefik:v3.7.19" && called "load -i $ARCHIVE"; } || fail "image abîmée : pas rechargée, $(cat "$CALLS")"

reset
check || fail "conteneur absent : $(cat "$TMP/out")"
called "$UP" || fail "conteneur absent : pas recréé"

reset
: >"$NO_IMAGE"
check || fail "image absente : $(cat "$TMP/out")"
{ called "load -i $ARCHIVE" && called "$UP"; } || fail "image absente : pas rechargée"

reset
sh "$SCRIPT" stop >"$TMP/out" 2>&1 || fail "stop : $(cat "$TMP/out")"
check || fail "après stop : $(cat "$TMP/out")"
called "$UP" && fail "après stop : Traefik relancé"
sh "$SCRIPT" start >"$TMP/out" 2>&1 || fail "start : $(cat "$TMP/out")"
echo "0 exited" >"$COUNT"
check || fail "arrêté après start : $(cat "$TMP/out")"
called "$UP" || fail "arrêté après start : pas recréé"

reset
: >"$DAEMON_DOWN"
check || fail "Docker arrêté : $(cat "$TMP/out")"
called "$UP" && fail "Docker arrêté : réparation tentée"

reset
echo 4 >"$COUNT"
check || fail "première vérification : $(cat "$TMP/out")"
grep -q "load" "$CALLS" && fail "première vérification : image rechargée sans référence"

echo 6 >"$COUNT"
check || fail "deux redémarrages : $(cat "$TMP/out")"
grep -q "load" "$CALLS" && fail "deux redémarrages : image rechargée"

echo 9 >"$COUNT"
check || fail "boucle : $(cat "$TMP/out")"
for call in "rm -f pi-appliance-traefik" "rmi -f traefik:v3.7.19" "load -i $ARCHIVE" "compose -f $COMPOSE up -d --remove-orphans"; do
	grep -qx -- "$call" "$CALLS" || fail "boucle : appel manquant « $call » dans $(cat "$CALLS")"
done
[ -s "$REPAIR_FILE" ] || fail "boucle : date de la réparation non gardée"

echo 2 >"$COUNT"
check || fail "après réparation : $(cat "$TMP/out")"
echo 8 >"$COUNT"
if check; then
	fail "boucle de nouveau dans l'heure : pas d'erreur"
fi
grep -q "load" "$CALLS" && fail "boucle de nouveau dans l'heure : image rechargée encore"

touch -d "2 hours ago" "$REPAIR_FILE"
echo 2 >"$COUNT"
check || true
echo 8 >"$COUNT"
check || fail "boucle deux heures plus tard : $(cat "$TMP/out")"
grep -q "load" "$CALLS" || fail "boucle deux heures plus tard : image pas rechargée"

rm -f "$ARCHIVE"
echo 2 >"$COUNT"
check || true
echo 8 >"$COUNT"
touch -d "2 hours ago" "$REPAIR_FILE"
if check; then
	fail "archive absente : pas d'erreur"
fi
grep -q "rmi" "$CALLS" && fail "archive absente : image supprimée sans pouvoir la recharger"

if [ "$failures" -gt 0 ]; then
	echo "$failures échec(s)"
	exit 1
fi
echo "traefik.sh check : tous les tests passent"
