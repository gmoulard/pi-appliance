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

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/gmoulard/pi-appliance/internal/addresses"
	"github.com/gmoulard/pi-appliance/internal/alerts"
	"github.com/gmoulard/pi-appliance/internal/auth"
	"github.com/gmoulard/pi-appliance/internal/backup"
	"github.com/gmoulard/pi-appliance/internal/catalog"
	"github.com/gmoulard/pi-appliance/internal/cli"
	"github.com/gmoulard/pi-appliance/internal/cockpit"
	"github.com/gmoulard/pi-appliance/internal/console"
	"github.com/gmoulard/pi-appliance/internal/copies"
	"github.com/gmoulard/pi-appliance/internal/diagnostic"
	"github.com/gmoulard/pi-appliance/internal/mail"
	"github.com/gmoulard/pi-appliance/internal/metrics"
	"github.com/gmoulard/pi-appliance/internal/natpmp"
	"github.com/gmoulard/pi-appliance/internal/network"
	"github.com/gmoulard/pi-appliance/internal/oidc"
	"github.com/gmoulard/pi-appliance/internal/relay"
	"github.com/gmoulard/pi-appliance/internal/sdcard"
	"github.com/gmoulard/pi-appliance/internal/services"
	"github.com/gmoulard/pi-appliance/internal/sshlogin"
	"github.com/gmoulard/pi-appliance/internal/stats"
	"github.com/gmoulard/pi-appliance/internal/storage"
	"github.com/gmoulard/pi-appliance/internal/system"
	"github.com/gmoulard/pi-appliance/internal/updates"
	"github.com/gmoulard/pi-appliance/internal/upnp"
	"github.com/gmoulard/pi-appliance/marketplace"
)

// Version, commit complet et date du commit (RFC 3339, avec l'heure), donnés à la
// construction : go build -ldflags "-X main.version=… -X main.commit=… -X main.date=…"
// (workflows « Image », « Go » et « Système ») ; sans eux, commit et date
// viennent des informations de git gravées par go build (buildCommit).
var (
	version = "dev"
	commit  = ""
	date    = ""
)

// buildCommit : commit et date du binaire, d'après -ldflags, sinon d'après
// vcs.revision et vcs.time ; vides si inconnus (go run, go test).
func buildCommit() (string, string) {
	revision, when := commit, date
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				if revision == "" {
					revision = setting.Value
				}
			case "vcs.time":
				if when == "" {
					when = setting.Value
				}
			}
		}
	}
	return revision, when
}

// piStatus : état du Pi envoyé à la tour de contrôle (spécification 7.1).
func piStatus(manager *services.Manager, resources system.Resources) addresses.PiStatus {
	revision, _ := buildCommit()
	description := system.Describe(time.Now())
	host, _ := os.Hostname()
	status := addresses.PiStatus{Version: version, Commit: revision, Hostname: host, Model: description.Model, System: description.System,
		Kernel: description.Kernel, BootedAt: description.BootedAt, Resources: resources, Services: []addresses.ServiceStatus{}}
	instances, err := manager.List()
	if err != nil {
		log.Printf("état du Pi pour la tour de contrôle : services illisibles : %v", err)
	}
	for _, instance := range instances {
		if len(status.Services) == addresses.MaxStatusServices {
			break
		}
		status.Services = append(status.Services, addresses.ServiceStatus{Name: instance.Name, App: instance.App, AppName: instance.AppName, Access: instance.Access, InstalledAt: instance.InstalledAt})
	}
	return status
}

// defaultDomain : <nom du Pi>.local (name.sh donne à chaque Pi son nom).
func defaultDomain() string {
	if host, err := os.Hostname(); err == nil && host != "" && host != "localhost" {
		return strings.ToLower(host) + ".local"
	}
	return "pi-appliance.local"
}

func main() {
	// pia ou pi-appliance <commande> : ligne de commande du Pi (internal/cli) ; sans
	// commande, ou avec des options seulement, le programme est la console.
	// « pia » (lien posé par install.sh) est toujours la ligne de commande.
	if filepath.Base(os.Args[0]) == cli.ShortName || (len(os.Args) > 1 && (!strings.HasPrefix(os.Args[1], "-") || cli.ForceFlag(os.Args[1]))) {
		os.Exit(cli.Run(os.Args[1:], cli.Defaults(version)))
	}
	addr := flag.String("addr", ":8080", "adresse d'écoute de la console")
	data := flag.String("data", "/var/lib/pi-appliance", "dossier des services installés")
	domain := flag.String("domain", defaultDomain(), "adresse de l'appliance, suffixe de l'adresse de chaque service")
	resetFile := flag.String("reset-file", "/boot/firmware/reset", "fichier déposé sur la carte SD pour réinitialiser le mot de passe administrateur (vide : désactivé)")
	networkScript := flag.String("network-script", network.DefaultScript, "script du réseau du Pi (vide : réseau non réglable depuis la console)")
	statsURL := flag.String("stats-url", stats.DefaultURL, "service de réception des statistiques anonymes, si l'administrateur les accepte")
	storageScript := flag.String("storage-script", storage.DefaultScript, "script du disque USB des données (vide : pas de disque USB)")
	exchangeScript := flag.String("exchange-script", storage.ExchangeScript, "script du disque d'échange lisible par Windows et Mac (vide : pas de disque d'échange)")
	backupScript := flag.String("backup-script", backup.DefaultScript, "script du disque USB des sauvegardes (vide : disque non réglable depuis la console)")
	updatesScript := flag.String("updates-script", updates.DefaultScript, "script des correctifs du système (vide : système non mis à jour depuis la console)")
	diagnosticScript := flag.String("diagnostic-script", diagnostic.DefaultScript, "script du diagnostic du Pi (vide : pas de diagnostic depuis la console)")
	diagnosticFile := flag.String("diagnostic-file", "/boot/firmware/diagnostic", "fichier déposé sur la carte SD pour ouvrir le diagnostic sans compte pendant 24 heures (vide : désactivé)")
	rescueAddr := flag.String("rescue-addr", ":8443", "adresse de la console de secours, ouverte seulement quand Traefik ne répond plus (vide : pas de secours)")
	tlsDir := flag.String("tls-dir", "/var/lib/pi-appliance/system/tls", "dossier du certificat local du Pi (local.crt, local.key), pour la console de secours")
	sshLoginScript := flag.String("ssh-login-script", sshlogin.DefaultScript, "script de la connexion SSH avec son compte de la console (vide : pas réglable depuis la console)")
	cockpitScript := flag.String("cockpit-script", cockpit.DefaultScript, "script de l'administration du système par Cockpit (vide : non installable depuis la console)")
	releaseRepo := flag.String("release-repo", updates.DefaultRepo, "dépôt GitHub des versions publiées de pi-appliance (vide : pas de comparaison)")
	catalogURL := flag.String("catalog-url", catalog.DefaultURL, "index du catalogue de la marketplace publié en ligne, en HTTPS (vide : catalogue intégré seulement)")
	cliTokenFile := flag.String("cli-token-file", cli.DefaultTokenFile, "jeton de la ligne de commande du Pi, lisible par root seul (vide : pas de ligne de commande)")
	traefikServices := flag.String("traefik-services", "/etc/pi-appliance/traefik/dynamic/services-internet.yml", "configuration dynamique de Traefik des services ouverts sur internet, sous un chemin de l'adresse internet du Pi (vide : aucun)")
	traefikHome := flag.String("traefik-home", "/etc/pi-appliance/traefik/dynamic/home.yml", "configuration dynamique de Traefik des plages de la maison (pi-appliance-home), réécrite avec le préfixe IPv6 global de la maison (vide : aucune)")
	traefikHomeRelay := flag.String("traefik-home-relay", "/etc/pi-appliance/traefik/dynamic/home-relay.yml", "configuration dynamique de Traefik des Pi de la maison publiés par ce Pi, ou du Pi publié par un autre (vide : pas de jumelage)")
	traefikInternet := flag.String("traefik-internet", "/etc/pi-appliance/traefik/dynamic/console-internet.yml", "configuration dynamique de Traefik écrite quand la console est ouverte sur internet (vide : jamais ouverte)")
	addressesURL := flag.String("addresses-url", strings.Join(addresses.ServiceURLs, ","), "tours de contrôle du projet (service d'adresses), pour <nom>.pi-appliance.com, séparées par des virgules, essayées dans l'ordre (vide : pas de réservation)")
	upnpEnabled := flag.Bool("upnp", true, "ouverture des ports de la box par UPnP, avec l'accord de l'administrateur (false : à la main seulement)")
	mailRelay := flag.Bool("mail-relay", true, "relais d'e-mails des services, sur l'adresse du Pi vue des conteneurs (false : aucun relais)")
	showVersion := flag.Bool("version", false, "affiche la version et s'arrête")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	builtin, err := marketplace.Builtin()
	if err != nil {
		log.Fatal(err)
	}
	// Catalogue lu en ligne et gardé sur le Pi ; l'intégré tant qu'il n'est pas lu (spécification 6.1).
	market := &catalog.Source{Builtin: builtin, URL: *catalogURL, CacheFile: filepath.Join(*data, "catalog.json"), Version: version, Logf: log.Printf}
	accounts, err := auth.Open(filepath.Join(*data, "accounts.json"))
	if err != nil {
		log.Fatal(err)
	}
	if found, err := accounts.ConsumeResetFile(*resetFile); err != nil {
		log.Printf("fichier reset : %v", err)
	} else if found {
		log.Printf("fichier reset trouvé : réinitialisation du mot de passe administrateur ouverte")
	}
	window := &diagnostic.Window{File: *diagnosticFile, State: filepath.Join(*data, "diagnostic-until")}
	if found, err := window.Consume(); err != nil {
		log.Printf("fichier diagnostic : %v", err)
	} else if found {
		log.Printf("fichier diagnostic trouvé : diagnostic ouvert sans compte pendant 24 heures")
	}
	var diag *diagnostic.Client
	if *diagnosticScript != "" {
		diag = &diagnostic.Client{Runner: network.Script(*diagnosticScript)}
	}
	manager := &services.Manager{Dir: *data, Domain: *domain, Runner: services.Docker{}, StartupWatch: services.DefaultStartupWatch, Images: services.DockerAPI{}, Measure: services.Measure, FollowName: true, LocalCertificate: filepath.Join(*tlsDir, "local.crt"), TraefikHomeFile: *traefikHome}
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "domain" {
			manager.FollowName = false
		}
	})
	// Étiquettes choisies à la main pour un service hors catalogue : effacées
	// à la mise à jour (choix de l'utilisateur du 2026-11-27, TODO-5.28).
	erased, err := manager.EraseTags()
	if len(erased) > 0 {
		log.Printf("étiquettes effacées : %s", strings.Join(erased, ", "))
	}
	if err != nil {
		log.Printf("effacement des étiquettes : %v", err)
	}
	// Pare-feu des ports « maison seulement » (spécification 6.4), déjà chargé au
	// démarrage par pi-appliance-firewall.service : réécrit d'après les services.
	// Avec le préfixe IPv6 global de la maison, lu d'abord (home.yml de Traefik aussi).
	if _, err := manager.RefreshHomeIPv6(context.Background()); err != nil {
		log.Printf("%v", err)
	}
	var net *network.Client
	if *networkScript != "" {
		net = &network.Client{Runner: network.Script(*networkScript), JoinDelay: 3 * time.Second, Logf: log.Printf}
	}
	var disks *storage.Client
	if *storageScript != "" {
		disks = &storage.Client{Runner: network.Script(*storageScript)}
	}
	var exchange *storage.Exchange
	if *exchangeScript != "" {
		exchange = &storage.Exchange{Runner: network.Script(*exchangeScript)}
	}
	// Copies de dossiers par rsync (TODO-2.111), à la demande et la nuit à 4 h.
	folderCopies := &copies.Manager{
		File:   filepath.Join(*data, "copies.json"),
		Mounts: []string{storage.DataMount, backup.DiskMount, storage.ExchangeMount},
		Hour:   4,
		Logf:   log.Printf,
	}
	if err := folderCopies.Load(); err != nil {
		log.Printf("copies de dossiers : %v", err)
	}
	resources := func() system.Resources {
		r := system.Read(*data)
		r.USBDisk = system.MountedDisk(storage.DataMount)
		return r
	}
	history := &metrics.History{Path: filepath.Join(*data, "history.json")}
	if err := history.Load(); err != nil {
		log.Printf("historique illisible, il repart de zéro : %v", err)
	}
	// DuckDNS est retiré (TODO-3.21) : son réglage, avec le jeton, est effacé à
	// la mise à jour ; l'adresse <nom>.pi-appliance.com réservée est gardée.
	if err := os.Remove(filepath.Join(*data, "duckdns.json")); err == nil {
		log.Printf("réglage DuckDNS effacé : l'adresse sur internet est tenue par la tour de contrôle pi-appliance")
	} else if !errors.Is(err, fs.ErrNotExist) {
		log.Printf("réglage DuckDNS : %v", err)
	}
	// Adresse <nom>.pi-appliance.com : clé propre au Pi, tirée au premier démarrage (spécification 7.1).
	var key *addresses.Key
	if *addressesURL != "" {
		key, err = addresses.LoadOrCreateKey(filepath.Join(*data, "address-key"))
		if err != nil {
			log.Fatal(err)
		}
	}
	// Envoi des e-mails par le serveur SMTP réglé dans la console (spécification
	// 10.2) ; sans réglage, aucun e-mail.
	smtpSender, err := mail.OpenSMTP(filepath.Join(*data, "smtp.json"))
	if err != nil {
		log.Fatal(err)
	}
	var address *addresses.Client
	if *addressesURL != "" {
		address, err = addresses.OpenClient(filepath.Join(*data, "address.json"), key)
		if err != nil {
			log.Fatal(err)
		}
		address.URLs = addresses.SplitURLs(*addressesURL)
		address.Logf = log.Printf
		// Adresse réservée : domaine des services sur internet,
		// <service>.<nom>.pi-appliance.com (TODO-5.10), à côté de leur
		// adresse à la maison (ou de celle de -domain).
		manager.PublicDomain = func() string { return address.Status().Hostname }
		address.Report = func() addresses.PiStatus { return piStatus(manager, resources()) }
	}
	// Sauvegardes chaque nuit sur le disque USB de sauvegarde (spécification 9.1).
	host := backup.Hostname()
	backups := &backup.Manager{Dir: *data, Services: manager, Target: backup.DiskTarget(backup.DiskMount, host), Hosted: backup.HostedTarget(backup.DiskMount), Host: host, Logf: log.Printf}
	// Sauvegarde croisée : demandes signées par la clé de l'appliance (spécification 9.1).
	var relayKey *addresses.Key
	if peerKey, err := addresses.LoadOrCreateKey(filepath.Join(*data, "address-key")); err == nil {
		backups.PeerKey = peerKey
		relayKey = peerKey
	} else {
		log.Printf("sauvegarde chez un proche : %v", err)
	}
	if *backupScript != "" {
		backups.Disks = &backup.Disks{Runner: network.Script(*backupScript)}
	}
	// Mises à jour proposées, jamais installées d'office (spécification 9.2).
	checker := &updates.Checker{Version: version, DownloadDir: filepath.Join(*data, "system", "upgrade"), SettingsFile: filepath.Join(*data, "updates.json"), Logf: log.Printf}
	if err := checker.Load(); err != nil {
		log.Printf("canal de version : %v ; canal stable", err)
	}
	if *updatesScript != "" {
		checker.Runner = network.Script(*updatesScript)
	}
	if *releaseRepo != "" {
		checker.Releases = updates.GitHub{Repo: *releaseRepo}
	}
	var cards *sdcard.Manager
	if *releaseRepo != "" && runtime.GOOS == "linux" {
		cards = &sdcard.Manager{
			// NE PAS lire seulement les 30 dernières versions : l'image n'est reconstruite que sur demande, les versions qui en ont une sont anciennes.
			Releases:   updates.GitHub{Repo: *releaseRepo, Pages: 5},
			Lsblk:      sdcard.Lsblk,
			Fstab:      "/etc/fstab",
			Roles:      map[string]string{storage.DataMount: sdcard.RefusedData, backup.DiskMount: sdcard.RefusedBackup, storage.ExchangeMount: sdcard.RefusedExchange},
			Decompress: sdcard.XZ,
			Open:       sdcard.OpenDevice,
			Channel:    checker.Channel,
			Marker:     filepath.Join(*data, "sdcard-copy.json"),
			Logf:       log.Printf,
		}
	}
	// Cockpit, installé à la demande, avec connexion unique (spécification 6.4).
	var admin *cockpit.Client
	var cockpitLogins *cockpit.Logins
	// Qui ouvre Cockpit : aussi depuis internet, aussi les utilisateurs (TODO-3.4).
	cockpitAccess := &cockpit.AccessFile{Path: filepath.Join(*data, "cockpit-access.json"), Logf: log.Printf}
	if *cockpitScript != "" {
		admin = &cockpit.Client{Runner: network.Script(*cockpitScript), Logf: log.Printf}
		// Connexion unique : un compte système par administrateur de la console.
		cockpitLogins = &cockpit.Logins{
			Client: admin,
			File:   filepath.Join(*data, "system", "cockpit-accounts.json"),
			// Un compte système par administrateur, et par utilisateur si l'accès le permet.
			Admins: console.CockpitAccounts(accounts, cockpitAccess),
			Logf:   log.Printf,
		}
		go cockpitLogins.Run(context.Background())
	}
	// Connexion SSH avec son compte de la console (« Mon compte »).
	var sshLogins *sshlogin.Client
	// Script absent (poste de développement) : pas de carte, pas d'essai chaque minute.
	if _, err := os.Stat(*sshLoginScript); *sshLoginScript != "" && err == nil {
		sshLogins = &sshlogin.Client{Runner: network.Script(*sshLoginScript), Logf: log.Printf}
		go sshLogins.Run(context.Background(), console.SSHAccounts(accounts))
	}
	// Statistiques anonymes : désactivées tant que l'administrateur ne les accepte pas.
	reporter, err := stats.Open(filepath.Join(*data, "stats.json"))
	if err != nil {
		log.Fatal(err)
	}
	reporter.RunningFile = filepath.Join(*data, "running")
	reporter.Version = version
	reporter.URL = *statsURL
	reporter.Logf = log.Printf
	reporter.Installed = func() ([]string, func(string) bool, error) {
		instances, err := manager.List()
		apps := make([]string, 0, len(instances))
		for _, instance := range instances {
			apps = append(apps, instance.App)
		}
		known := func(app string) bool { _, found := market.Get(app); return found }
		return apps, known, err
	}
	if err := reporter.Start(); err != nil {
		log.Printf("statistiques : %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go market.Run(ctx)
	measured := make(chan struct{})
	go func() {
		history.Run(ctx, time.Minute, func() metrics.Sample { return metrics.Measure(resources()) }, log.Printf)
		close(measured)
	}()
	if address != nil {
		go address.Run(ctx, addresses.IPCheck)
	}
	// Accès direct : ports de la box ouverts par UPnP une fois l'accord donné (spécification 7.2).
	var portMapper *upnp.Manager
	if *upnpEnabled {
		portMapper, err = upnp.Open(filepath.Join(*data, "upnp.json"))
		if err != nil {
			log.Fatal(err)
		}
		portMapper.Ports = func() []upnp.Mapping { return console.DirectPorts(manager) }
		portMapper.Logf = log.Printf
		// Box sans UPnP : repli par NAT-PMP ou PCP (box Apple, certains routeurs).
		portMapper.Fallback = (&natpmp.Client{NoncePath: filepath.Join(*data, "pcp-nonce")}).Find
		go portMapper.Run(ctx)
	}
	go backups.Run(ctx)
	folderCopies.Context = ctx
	go folderCopies.Loop(ctx)
	if *mailRelay {
		// Relais d'e-mails des services (TODO-2.74), par le SMTP réglé dans la console.
		mailRelayServer := &relay.Server{Services: manager, Sender: smtpSender, Logf: log.Printf}
		go mailRelayServer.Run(ctx, manager.RelayAddress)
	}
	go manager.Relocate(ctx, log.Printf)
	// Nom changé par « name.sh check » au démarrage (nom déjà pris sur le
	// réseau) : vu sans redémarrer la console (TODO-2.61).
	go manager.RunFollowHostname(ctx, 15*time.Second, os.Hostname, log.Printf)
	go manager.RunNextcloud(ctx, 5*time.Minute, log.Printf)
	go manager.RunHomeIPv6(ctx, time.Minute, log.Printf)
	go checker.Run(ctx, 5*time.Minute)
	if stats.Available {
		go reporter.Run(ctx)
	}
	buildRevision, buildDate := buildCommit()
	config := console.Config{
		Version:          version,
		Commit:           buildRevision,
		Date:             buildDate,
		Catalog:          market,
		Services:         manager,
		Accounts:         accounts,
		Network:          net,
		Storage:          disks,
		Exchange:         exchange,
		Copies:           folderCopies,
		SDCard:           cards,
		Resources:        resources,
		History:          history,
		Address:          address,
		Backups:          backups,
		Updates:          checker,
		Cockpit:          admin,
		CockpitLogins:    cockpitLogins,
		CockpitAccess:    cockpitAccess,
		SSHLogin:         sshLogins,
		Stats:            statsConsole(reporter),
		WizardFile:       filepath.Join(*data, "wizard-done"),
		WizardUpdateFile: filepath.Join(*data, "wizard-update-done"),
		ACMEEmailFile:    filepath.Join(*data, "system", "traefik", "acme-email"),
		SMTP:             smtpSender,
		Diagnostic:       diag,
		DiagnosticWindow: window,
		DevicePublicKey:  filepath.Join(*data, "system", "device.pub"),
		PortMapper:       portMapper,
		PublicIP:         func(ctx context.Context) (string, error) { return addresses.LookupPublicIP(ctx, nil, "") },
		Restart: func() {
			log.Printf("appliance restaurée ou remise à zéro : la console redémarre pour relire sa configuration")
			os.Exit(75)
		},
	}
	if *cliTokenFile != "" {
		token, err := cli.WriteToken(*cliTokenFile)
		if err != nil {
			log.Printf("ligne de commande : %v", err)
		} else {
			config.CLIToken = token
		}
	}
	if *traefikInternet != "" {
		config.InternetFile = filepath.Join(*data, "internet-console.json")
		config.TraefikInternetFile = *traefikInternet
	}
	config.ServicesInternetFile = *traefikServices
	if *traefikHomeRelay != "" && relayKey != nil {
		config.HomeRelayFile = filepath.Join(*data, "home-relay.json")
		config.HomeRelayTraefikFile = *traefikHomeRelay
		config.HomeRelayKey = relayKey
	}
	// Alertes par e-mail aux administrateurs (spécification 8.6), par le SMTP du Pi.
	monitor := &alerts.Monitor{
		Path:       filepath.Join(*data, "alerts.json"),
		Recipients: func() []alerts.Recipient { return console.AlertRecipients(accounts) },
		Sender:     smtpSender,
		Link:       func() string { return "https://" + manager.CurrentDomain() + console.BasePath + "/" },
		Logf:       log.Printf,
	}
	monitor.Checks = map[alerts.Type]alerts.Check{
		alerts.Disk:        alerts.DiskCheck(resources),
		alerts.Service:     alerts.ServiceCheck(manager, monitor.Stopped),
		alerts.Power:       alerts.PowerCheck(resources),
		alerts.Backup:      alerts.BackupCheck(backups),
		alerts.Updates:     alerts.UpdatesCheck(checker),
		alerts.Certificate: alerts.CertificateCheck(filepath.Join(*data, "system", "traefik", "acme.json"), func() []string { return console.InternetHosts(config) }),
	}
	config.Alerts = monitor
	// Fournisseur OpenID Connect pour les services (spécification 8.1) : clé de
	// signature et clients enregistrés, en droits 600 à côté des comptes.
	if signer, err := oidc.LoadOrCreateSigner(filepath.Join(*data, "oidc-key.pem")); err != nil {
		log.Printf("OpenID Connect : %v ; fournisseur coupé", err)
	} else {
		config.OIDC = &oidc.Provider{Signer: signer, Clients: &oidc.Clients{Path: filepath.Join(*data, "oidc-clients.json")}}
	}
	go monitor.Run(ctx, 2*time.Minute, alerts.Every)
	if config.TraefikInternetFile != "" || config.ServicesInternetFile != "" || config.HomeRelayTraefikFile != "" {
		go console.RunInternet(ctx, config, time.Minute)
	}
	if config.HomeRelayFile != "" {
		go console.RunHomeRelay(ctx, config, 5*time.Minute)
	}
	handler := console.Handler(config)
	server := &http.Server{
		Addr:              *addr,
		Handler:           reporter.Guard(handler),
		ReadHeaderTimeout: 10 * time.Second,
	}
	// Traefik tombé : la page de diagnostic reste joignable sur le port 8443 (spécification 8.5).
	if *rescueAddr != "" && diag != nil {
		rescue := &diagnostic.Rescue{
			Addr:     *rescueAddr,
			Probe:    "127.0.0.1:443",
			CertFile: filepath.Join(*tlsDir, "local.crt"),
			KeyFile:  filepath.Join(*tlsDir, "local.key"),
			Handler:  reporter.Guard(console.RescueHandler(handler)),
			Logf:     log.Printf,
		}
		go rescue.Run(ctx)
	}
	log.Printf("console pi-appliance %s sur %s%s", version, *addr, console.BasePath)
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(shutdown)
	}()
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	// L'historique est écrit avant de quitter, heure en cours comprise.
	<-measured
	if err := reporter.Stop(); err != nil {
		log.Printf("statistiques : %v", err)
	}
}

// statsConsole donne les statistiques anonymes à la console seulement quand la
// fonction est proposée (stats.Available) : sinon la console cache l'écran.
func statsConsole(reporter *stats.Reporter) *stats.Reporter {
	if !stats.Available {
		return nil
	}
	return reporter
}
