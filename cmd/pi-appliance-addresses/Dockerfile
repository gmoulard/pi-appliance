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

# Image du service d'adresses (marketplace/pi-manager), construite depuis la
# racine du dépôt par le workflow « pi-manager » :
#   docker build -f cmd/pi-appliance-addresses/Dockerfile .
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY marketplace ./marketplace
RUN CGO_ENABLED=0 go build -trimpath -o /out/pi-appliance-addresses ./cmd/pi-appliance-addresses \
 && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/pi-appliance-addresses /usr/local/bin/pi-appliance-addresses
COPY --from=build --chown=65532:65532 /out/data /data
USER 65532
EXPOSE 8092
# NE PAS lire de fichier de clés : elles viennent du fichier .env du service.
ENTRYPOINT ["/usr/local/bin/pi-appliance-addresses", "-addr", ":8092", "-data", "/data", "-ovh-credentials", ""]
