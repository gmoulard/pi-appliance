// This file is part of pi-appliance <https://github.com/gmoulard/pi-appliance>.
// Copyright (c) 2026 Guillaume Moulard.
//
// Licensed under the Creative Commons Attribution-NonCommercial-NoDerivatives
// 4.0 International License (CC BY-NC-ND 4.0), with the additional permissions
// of the LICENSE file at the root of the project: this file may be shared and
// integrated into another project unmodified, keeping this notice and a link to
// the project; modified versions may only be published to propose them to the
// official repository. Commercial use requires a separate licence from the
// author: guillaume@moulard.org.
//
// See <https://creativecommons.org/licenses/by-nc-nd/4.0/> and the LICENSE file.

// pi-appliance-addresses : tour de contrôle pi-appliance, service d'adresses du
// projet (spécification 7.1, 10.2), sur deux Pi du projet (TODO-3.23), derrière
// leur reverse proxy (pi-manager.pi-appliance.com et
// pi-manager2.pi-appliance.com, journal des accès coupé) : service de la
// marketplace réservé au compte du projet (marketplace/pi-manager). Il réserve
// les noms <nom>.pi-appliance.com, écrit chez OVH l'adresse IP de chaque
// appliance et recopie son registre avec l'autre tour.
package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/gmoulard/pi-appliance/internal/addresses"
	"github.com/gmoulard/pi-appliance/internal/addresses/service"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8092", "adresse d'écoute")
	data := flag.String("data", "/var/lib/pi-appliance-addresses", "dossier du registre des adresses")
	zone := flag.String("zone", "pi-appliance.com", "zone DNS chez OVH")
	credentialsFile := flag.String("ovh-credentials", "/etc/pi-appliance-addresses/ovh", "clés de l'API OVH (lignes OVH_Application_key=, OVH_Application_secret=, OVH_Consumer_Key=), droits 600, jamais dans le dépôt ; vide : variables d'environnement de ces noms")
	endpoint := flag.String("ovh-endpoint", service.DefaultOVHEndpoint, "API OVH")
	behindProxy := flag.Bool("behind-proxy", true, "lire l'adresse du client dans X-Real-IP, posé par le reverse proxy")
	towers := flag.String("towers", strings.Join(addresses.ServiceURLs, ","), "tours de contrôle avec qui recopier le registre, séparées par des virgules, celle-ci comprise (vide : une seule tour)")
	flag.Parse()
	credentials, err := service.CredentialsFromEnv(os.Getenv)
	if *credentialsFile != "" {
		credentials, err = service.LoadCredentials(*credentialsFile)
	}
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*data, 0o700); err != nil {
		log.Fatal(err)
	}
	tower, err := service.Open(*data+"/registry.json", &service.OVH{Zone: *zone, Credentials: credentials, Endpoint: *endpoint, Logf: log.Printf})
	if err != nil {
		log.Fatal(err)
	}
	tower.Logf = log.Printf
	tower.BehindProxy = *behindProxy
	tower.Peers = addresses.SplitURLs(*towers)
	tower.Secret = service.ReplicaSecret(credentials)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go tower.Run(ctx)
	// NE PAS journaliser les erreurs de net/http : elles donnent l'adresse du client.
	server := &http.Server{Addr: *addr, Handler: tower.Handler(), ErrorLog: log.New(io.Discard, "", 0), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(shutdown)
	}()
	log.Printf("tour de contrôle sur %s, registre dans %s, %d tours", *addr, *data, len(tower.Peers))
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
