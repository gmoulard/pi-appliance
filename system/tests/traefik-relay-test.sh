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

set -eu

ROOT=$(CDPATH='' cd -- "$(dirname "$0")/../.." && pwd)
IMAGE=traefik:v3.7.19
PYTHON_IMAGE=python:3.12-alpine
PREFIX=pi-appliance-relay-test-$$
NET_HOME=$PREFIX-home
NET_PUBLIC=$PREFIX-public
ENTRY=$PREFIX-entry
RELAYED=$PREFIX-relayed
BACKEND=$PREFIX-backend
TMP=$(mktemp -d)
if command -v cygpath >/dev/null 2>&1; then
	VOLUME_TMP=$(cygpath -m "$TMP")
	export MSYS_NO_PATHCONV=1
else
	VOLUME_TMP=$TMP
fi

cleanup() {
	docker rm -f "$ENTRY" "$RELAYED" "$BACKEND" >/dev/null 2>&1 || true
	docker network rm "$NET_HOME" "$NET_PUBLIC" >/dev/null 2>&1 || true
	rm -rf "$TMP"
}
trap cleanup 0 HUP INT TERM

docker pull -q "$IMAGE" >/dev/null
docker pull -q "$PYTHON_IMAGE" >/dev/null
docker network create --subnet 192.168.246.0/24 "$NET_HOME" >/dev/null
docker network create --subnet 203.0.114.0/24 "$NET_PUBLIC" >/dev/null

mkdir -p "$TMP/entry" "$TMP/relayed"
cp "$ROOT/system/etc/pi-appliance/traefik/traefik.yml" "$TMP/traefik.yml"
cp "$ROOT/system/etc/pi-appliance/traefik/dynamic/home.yml" "$TMP/relayed/home.yml"

cat >"$TMP/relayed/services.yml" <<EOF
http:
  routers:
    test-public:
      entryPoints: [websecure]
      rule: "Host(\`services1.pi-issy2.pi-issy1.test\`)"
      service: test-backend
      tls: {}
    test-home:
      entryPoints: [websecure]
      rule: "Host(\`maison.pi-issy2.pi-issy1.test\`)"
      middlewares: [pi-appliance-home@file]
      service: test-backend
      tls: {}
  services:
    test-backend:
      loadBalancer:
        servers:
          - url: "http://$BACKEND:80"
EOF

cat >"$TMP/client.py" <<'EOF'
import socket
import ssl
import sys

host, name, expected, text = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4]
forged = sys.argv[5] if len(sys.argv) > 5 else ""
raw = socket.create_connection((host, 443), timeout=10)
if forged:
    raw.sendall(forged.encode() + b"\r\n")
context = ssl._create_unverified_context()
connection = context.wrap_socket(raw, server_hostname=name)
connection.sendall(f"GET / HTTP/1.1\r\nHost: {name}\r\nConnection: close\r\n\r\n".encode())
response = b""
while True:
    chunk = connection.recv(65536)
    if not chunk:
        break
    response += chunk
status = int(response.split(b" ", 2)[1])
if status != expected:
    raise SystemExit(f"{name} : HTTP {status}, attendu {expected}\n{response.decode(errors='replace')}")
if text and text.encode() not in response:
    raise SystemExit(f"{name} : réponse sans {text!r}\n{response.decode(errors='replace')}")
print(status)
EOF

docker run -d --name "$BACKEND" --network "$NET_HOME" --network-alias "$BACKEND" "$PYTHON_IMAGE" \
	python -c 'from http.server import BaseHTTPRequestHandler,HTTPServer; H=type("H",(BaseHTTPRequestHandler,),{"do_GET":lambda s:(s.send_response(200),s.end_headers(),s.wfile.write(b"backend real-ip="+(s.headers.get("X-Real-Ip") or "").encode()))}); HTTPServer(("0.0.0.0",80),H).serve_forever()' >/dev/null
docker run -d --name "$RELAYED" --network "$NET_HOME" --network-alias "$RELAYED" --ip 192.168.246.20 \
	-v "$VOLUME_TMP/traefik.yml:/etc/traefik/traefik.yml:ro" \
	-v "$VOLUME_TMP/relayed:/etc/traefik/dynamic:ro" \
	"$IMAGE" --configFile=/etc/traefik/traefik.yml >/dev/null
docker network connect --ip 203.0.114.20 "$NET_PUBLIC" "$RELAYED"

cat >"$TMP/entry/home-relay.yml" <<'EOF'
tcp:
  routers:
    pi-relay-pi-issy2:
      entryPoints: [websecure]
      rule: 'HostSNI(`pi-issy2.pi-issy1.test`) || HostSNIRegexp(`^[a-z0-9-]+\.pi-issy2\.pi-issy1\.test$`)'
      service: pi-relay-pi-issy2
      tls:
        passthrough: true
  services:
    pi-relay-pi-issy2:
      loadBalancer:
        serversTransport: pi-relay-proxy
        servers:
          - address: "192.168.246.20:443"
  serversTransports:
    pi-relay-proxy:
      proxyProtocol:
        version: 2
EOF
cat >"$TMP/entry/own.yml" <<'EOF'
http:
  routers:
    own:
      entryPoints: [websecure]
      rule: "Host(`pi-issy1.test`)"
      service: noop@internal
      tls: {}
EOF
docker run -d --name "$ENTRY" --network "$NET_HOME" --ip 192.168.246.10 \
	-v "$VOLUME_TMP/traefik.yml:/etc/traefik/traefik.yml:ro" \
	-v "$VOLUME_TMP/entry:/etc/traefik/dynamic:ro" \
	"$IMAGE" --configFile=/etc/traefik/traefik.yml >/dev/null
docker network connect --ip 203.0.114.10 "$NET_PUBLIC" "$ENTRY"

client() {
	docker run --rm --network "$1" -v "$VOLUME_TMP/client.py:/client.py:ro" "$PYTHON_IMAGE" \
		python /client.py "$2" "$3" "$4" "${5:-}" "${6:-}"
}

attempt=0
until client "$NET_PUBLIC" 203.0.114.10 services1.pi-issy2.pi-issy1.test 200 >/dev/null 2>&1; do
	attempt=$((attempt + 1))
	if [ "$attempt" -ge 30 ]; then
		docker logs "$ENTRY" >&2 || true
		docker logs "$RELAYED" >&2 || true
		client "$NET_PUBLIC" 203.0.114.10 services1.pi-issy2.pi-issy1.test 200 >&2 || true
		echo "le Pi d'entrée ne fait pas suivre vers le Pi publié" >&2
		exit 1
	fi
	sleep 1
done

client "$NET_PUBLIC" 203.0.114.10 services1.pi-issy2.pi-issy1.test 200 "real-ip=203.0.114." >/dev/null
client "$NET_PUBLIC" 203.0.114.10 maison.pi-issy2.pi-issy1.test 403 >/dev/null
client "$NET_HOME" 192.168.246.20 maison.pi-issy2.pi-issy1.test 200 "real-ip=192.168.246." >/dev/null
client "$NET_PUBLIC" 203.0.114.10 pi-issy1.test 418 >/dev/null
client "$NET_PUBLIC" 203.0.114.10 services1.autre.pi-issy1.test 404 >/dev/null
client "$NET_PUBLIC" 203.0.114.20 maison.pi-issy2.pi-issy1.test 403 "" "PROXY TCP4 192.168.246.99 192.168.246.20 40000 443" >/dev/null
echo "ok"
