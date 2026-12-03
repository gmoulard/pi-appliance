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

# Cockpit derrière le vrai Traefik (dynamic/cockpit.yml tel que livré) : la
# connexion WebSocket de Cockpit doit arriver avec « X-Forwarded-Proto: https ».
# Cockpit compare l'origine du navigateur (https://<adresse>) à
# <X-Forwarded-Proto>://<Host> ; Traefik y met « wss » sur une connexion
# WebSocket, et Cockpit refusait alors la connexion (« Échec de la connexion »,
# vrai Pi, 2026-12-03). Le faux Cockpit (127.0.0.1:9090) et la fausse console
# (127.0.0.1:8080, forward-cockpit) sont un même petit serveur Python, réseau
# de l'hôte comme sur le Pi. Nécessite Docker et les images Traefik/Python.
set -eu

ROOT=$(CDPATH='' cd -- "$(dirname "$0")/../.." && pwd)
IMAGE=traefik:v3.7.19
PYTHON_IMAGE=python:3.12-alpine
PREFIX=pi-appliance-cockpit-test-$$
PROXY=$PREFIX-traefik
BACKEND=$PREFIX-backend
PORT=${COCKPIT_TEST_PORT:-18443}
TMP=$(mktemp -d)

cleanup() {
	docker rm -f "$PROXY" "$BACKEND" >/dev/null 2>&1 || true
	rm -rf "$TMP"
}
trap cleanup 0 HUP INT TERM

# Image déjà là : pas de nouveau téléchargement (limite de Docker Hub).
for image in "$IMAGE" "$PYTHON_IMAGE"; do
	docker image inspect "$image" >/dev/null 2>&1 || docker pull -q "$image" >/dev/null
done

mkdir -p "$TMP/dynamic"
# Sans les pages d'erreur de la console (dynamic/console.yml) : hors sujet ici.
sed 's/middlewares: \[pi-appliance-errors, pi-appliance-cockpit\]/middlewares: [pi-appliance-cockpit]/' \
	"$ROOT/system/etc/pi-appliance/traefik/dynamic/cockpit.yml" >"$TMP/dynamic/cockpit.yml"
grep -q 'middlewares: \[pi-appliance-cockpit\]' "$TMP/dynamic/cockpit.yml"

cat >"$TMP/traefik.yml" <<EOF
entryPoints:
  websecure:
    address: "127.0.0.1:$PORT"
providers:
  file:
    directory: /etc/traefik/dynamic
log:
  level: ERROR
EOF

# Fausse console (forward-cockpit : compte de Cockpit) et faux Cockpit, qui
# renvoie dans l'en-tête X-Cockpit-Seen les en-têtes X-Forwarded-Proto et
# Authorization reçus (101 pour une connexion WebSocket, comme Cockpit).
cat >"$TMP/backend.py" <<'EOF'
import http.server
import threading


class Console(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.send_header("Authorization", "Basic Y29tcHRlOm1vdC1kZS1wYXNzZQ==")
        self.send_header("X-Superuser", "any")
        self.end_headers()

    def log_message(self, *args):
        pass


class Cockpit(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def do_GET(self):
        seen = "%s %s" % (
            self.headers.get("X-Forwarded-Proto", "-"),
            self.headers.get("Authorization", "-"),
        )
        if self.headers.get("Upgrade", "").lower() == "websocket":
            self.send_response(101)
            self.send_header("Upgrade", "websocket")
            self.send_header("Connection", "Upgrade")
            self.send_header("Sec-WebSocket-Accept", "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=")
        else:
            self.send_response(200)
            self.send_header("Content-Length", "0")
        self.send_header("X-Cockpit-Seen", seen)
        self.end_headers()
        self.close_connection = True

    def log_message(self, *args):
        pass


console = http.server.ThreadingHTTPServer(("127.0.0.1", 8080), Console)
threading.Thread(target=console.serve_forever, daemon=True).start()
http.server.ThreadingHTTPServer(("127.0.0.1", 9090), Cockpit).serve_forever()
EOF

cat >"$TMP/request.py" <<'EOF'
import socket
import ssl
import sys

port, upgrade = int(sys.argv[1]), sys.argv[2] == "websocket"
headers = "Host: pi.test\r\nConnection: close\r\n"
if upgrade:
    headers = ("Host: pi.test\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n"
               "Sec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n"
               "Origin: https://pi.test\r\n")
context = ssl._create_unverified_context()
with socket.create_connection(("127.0.0.1", port), timeout=10) as raw:
    with context.wrap_socket(raw, server_hostname="pi.test") as tls:
        tls.sendall(("GET /cockpit/cockpit/socket HTTP/1.1\r\n" + headers + "\r\n").encode())
        data = b""
        while b"\r\n\r\n" not in data:
            chunk = tls.recv(4096)
            if not chunk:
                break
            data += chunk
for line in data.decode(errors="replace").split("\r\n"):
    if line.lower().startswith("x-cockpit-seen:"):
        print(line.split(":", 1)[1].strip())
EOF

docker run -d --name "$BACKEND" --network host -v "$TMP/backend.py:/backend.py:ro" \
	"$PYTHON_IMAGE" python /backend.py >/dev/null
docker run -d --name "$PROXY" --network host \
	-v "$TMP/traefik.yml:/etc/traefik/traefik.yml:ro" -v "$TMP/dynamic:/etc/traefik/dynamic:ro" \
	"$IMAGE" >/dev/null

fail=0
# check <nom> <websocket|http> : Cockpit doit recevoir https et le compte.
check() {
	i=0
	while :; do
		got=$(docker run --rm --network host -v "$TMP/request.py:/request.py:ro" \
			"$PYTHON_IMAGE" python /request.py "$PORT" "$2" 2>/dev/null || true)
		case "$got" in https\ *) break ;; esac
		i=$((i + 1))
		[ "$i" -lt 20 ] || break
		sleep 1
	done
	case "$got" in
	"https Basic Y29tcHRlOm1vdC1kZS1wYXNzZQ==") echo "ok   $1 : $got" ;;
	*)
		echo "ÉCHEC $1 : reçu « $got », attendu « https … Basic … »"
		fail=1
		;;
	esac
}

check "demande ordinaire" http
check "connexion WebSocket" websocket
if [ "$fail" -ne 0 ]; then
	docker logs "$PROXY" 2>&1 | tail -20
	exit 1
fi
echo "Cockpit derrière Traefik : X-Forwarded-Proto https, connexion WebSocket comprise."
