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

package console

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gmoulard/pi-appliance/internal/addresses"
	"github.com/gmoulard/pi-appliance/internal/alerts"
	"github.com/gmoulard/pi-appliance/internal/auth"
	"github.com/gmoulard/pi-appliance/internal/backup"
	"github.com/gmoulard/pi-appliance/internal/catalog"
	"github.com/gmoulard/pi-appliance/internal/cockpit"
	"github.com/gmoulard/pi-appliance/internal/copies"
	"github.com/gmoulard/pi-appliance/internal/diagnostic"
	"github.com/gmoulard/pi-appliance/internal/mail"
	"github.com/gmoulard/pi-appliance/internal/metrics"
	"github.com/gmoulard/pi-appliance/internal/network"
	"github.com/gmoulard/pi-appliance/internal/oidc"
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

const (
	BasePath     = "/pi-appliance"
	maxBodyBytes = 64 << 10
	cookieName   = "pi_session"
)

//go:embed web
var webFiles embed.FS

// Health : état de la console, et de quoi écrire son pied de page (TODO-5.21) :
// version (vide pour une version de développement, ReleaseVersion), commit
// complet et sa date (RFC 3339 ; AAAA-MM-JJ avant la 0.5.16), gravés dans le binaire à la construction.
type Health struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	Release bool   `json:"release"`
	Commit  string `json:"commit,omitempty"`
	Date    string `json:"date,omitempty"`
}

type InstallRequest struct {
	App        string            `json:"app"`
	Name       string            `json:"name"`
	Parameters map[string]string `json:"parameters"`
	// Access : qui ouvre le service (public, users, home) ; vide : valeur du manifeste.
	Access string `json:"access,omitempty"`
	// ConfirmRisks : l'administrateur a confirmé qu'une application qui a la
	// main sur tout le Pi (Portainer) s'installe.
	ConfirmRisks bool `json:"confirm_risks"`
}

type SetupRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Lang     string `json:"lang"`
}

// LoginRequest : Code, code de vérification ou code de secours quand la double
// authentification est activée.
type LoginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
	Code     string `json:"code"`
	// Lang : langue de la console, gardée pour les e-mails du compte.
	Lang string `json:"lang"`
}

type ResetRequest struct {
	Password string `json:"password"`
}

type CountryRequest struct {
	Country string `json:"country"`
}

// NameRequest : nouveau nom du Pi sur le réseau (<nom>.local, Wi-Fi de configuration).
type NameRequest struct {
	Name string `json:"name"`
}

// AdvancedRequest : nouveaux réglages avancés d'un service (spécification 6.4) ;
// ConfirmRisks confirme les options dangereuses signalées.
type AdvancedRequest struct {
	Settings     services.Advanced `json:"settings"`
	ConfirmRisks bool              `json:"confirm_risks"`
}

// ComposeRequest : un fichier Docker Compose libre à installer (spécification 6.4).
type ComposeRequest struct {
	Name         string `json:"name"`
	Compose      string `json:"compose"`
	Service      string `json:"service"`
	Port         int    `json:"port"`
	ConfirmRisks bool   `json:"confirm_risks"`
	// SourceURL : adresse où le fichier a été lu (api/compose/fetch) ;
	// SourceEdited : modifié dans la console avant l'installation.
	SourceURL    string `json:"source_url"`
	SourceEdited bool   `json:"source_edited"`
	Env          string `json:"env"`
}

// StorageUseRequest : placer les données des services sur cette partition ext4.
type StorageUseRequest struct {
	Partition string `json:"partition"`
}

// StorageFormatRequest : effacer ce disque USB ; Erase confirme que son contenu sera perdu.
type StorageFormatRequest struct {
	Disk  string `json:"disk"`
	Erase bool   `json:"erase"`
}

// SessionState dit à l'interface quoi afficher : création du compte administrateur,
// réinitialisation par le fichier reset, connexion, assistant de premier démarrage
// (administrateur seulement) ou console.
type SessionState struct {
	Setup   bool         `json:"setup"`
	Reset   bool         `json:"reset"`
	Wizard  bool         `json:"wizard"`
	Account *auth.Public `json:"account"`
	// WizardUpdated : la mise à jour du premier démarrage a été faite (ou
	// tentée) par l'assistant (spécification 5.1).
	WizardUpdated bool `json:"wizard_updated"`
	// Internet : la demande vient d'internet (connexion avec double authentification seulement).
	Internet bool `json:"internet"`
	// RecoveryEmail : « mot de passe oublié » par e-mail possible sur ce Pi.
	RecoveryEmail bool `json:"recovery_email"`
	// EmailCodes : le Pi sait envoyer des codes par e-mail (SMTP réglé) :
	// vérification de l'adresse et double authentification par e-mail.
	EmailCodes bool `json:"email_codes"`
}

// Config rassemble ce dont la console a besoin.
// Catalog : le catalogue de la marketplace, intégré (marketplace.Catalog) ou
// tenu à jour en ligne (catalog.Source).
type Catalog interface {
	Apps() []marketplace.App
	Get(id string) (marketplace.App, bool)
}

type Config struct {
	Version string
	// Commit : commit complet du code de la console ; Date : sa date, RFC 3339 (AAAA-MM-JJ avant la 0.5.16).
	// Vides : inconnus (pied de page sans commit).
	Commit   string
	Date     string
	Catalog  Catalog
	Services *services.Manager
	Accounts *auth.Store
	// Network peut être nil (poste de développement) : les écrans du réseau
	// disent alors que le réseau ne se règle pas ici.
	Network *network.Client
	// Storage peut être nil (poste de développement) : pas de disque USB.
	Storage *storage.Client
	// Exchange : disque d'échange lisible par Windows et Mac (TODO-2.110) ; nil : pas réglable ici.
	Exchange *storage.Exchange
	// Copies : copies de dossiers par rsync (TODO-2.111) ; nil : pas de copies ici.
	Copies *copies.Manager
	SDCard *sdcard.Manager
	// Resources lit l'état du Pi ; nil : jauges absentes.
	Resources func() system.Resources
	// History : historique des graphiques sur 30 jours ; nil : pas de graphiques.
	History *metrics.History
	// Address : adresse <nom>.pi-appliance.com auprès du service d'adresses (spécification 7.1) ;
	// nil : seules les règles des noms sont vérifiées.
	Address *addresses.Client
	// Backups : sauvegardes (spécification 9.1) ; nil : pas de sauvegardes ici.
	Backups *backup.Manager
	// Updates propose les mises à jour (spécification 9.2) ; nil : pas d'écran des mises à jour.
	Updates *updates.Checker
	// Cockpit : administration du système (spécification 6.4) ; nil : non installable ici.
	Cockpit *cockpit.Client
	// CockpitLogins : comptes système de Cockpit, un par administrateur
	// (connexion unique) ; nil : pas de connexion unique.
	CockpitLogins *cockpit.Logins
	// CockpitAccess : qui ouvre Cockpit (aussi depuis internet, aussi les
	// utilisateurs ; TODO-3.4) ; nil : administrateurs, maison seulement.
	CockpitAccess *cockpit.AccessFile
	// SSHLogin : connexion SSH avec son compte de la console (« Mon compte ») ;
	// nil : pas réglable ici.
	SSHLogin *sshlogin.Client
	// Stats : statistiques anonymes (spécification 8.4) ; nil : non réglables ici.
	Stats *stats.Reporter
	// Diagnostic : état du système et journaux (spécification 8.5) ; nil : pas de diagnostic ici.
	Diagnostic *diagnostic.Client
	// DiagnosticWindow : page de diagnostic ouverte par le fichier diagnostic ; nil : pas de fichier.
	DiagnosticWindow *diagnostic.Window
	// WizardFile marque la fin de l'assistant de premier démarrage ; vide : pas d'assistant.
	WizardFile string
	// WizardUpdateFile marque la mise à jour du premier démarrage faite (ou
	// tentée) par l'assistant, une seule fois (spécification 5.1) ; vide : pas de marque.
	WizardUpdateFile string
	ACMEEmailFile    string
	// Mailer : expéditeur à la place du SMTP du Pi, pour les essais seulement
	// (nil en service). Sans e-mail, le lien d'invitation est montré à
	// l'administrateur, et pas de récupération par e-mail (fichier reset seulement).
	Mailer auth.Mailer
	// SMTP : envoi des e-mails par le serveur SMTP réglé dans la console
	// (spécification 10.2) ; nil : réglage absent de la console.
	SMTP *mail.SMTP
	// OIDC : la console fournisseur OpenID Connect pour les services
	// (spécification 8.1) ; nil : pas de fournisseur ici.
	OIDC *oidc.Provider
	// Alerts : alertes par e-mail aux administrateurs (spécification 8.6) ;
	// nil : pas d'alertes ici.
	Alerts *alerts.Monitor
	// DevicePublicKey : clé publique du Pi (device.pub), d'où vient son
	// identifiant pour l'application mobile ; vide : pas d'identifiant.
	DevicePublicKey string
	// Hostname : nom du Pi sur le réseau ; nil : nom du système (os.Hostname).
	Hostname func() (string, error)
	// InternetFile : réglage de la console sur internet (spécification 8.3) ;
	// vide : console jamais ouverte sur internet.
	InternetFile string
	// TraefikInternetFile : configuration dynamique de Traefik écrite quand la
	// console est ouverte sur internet ; vide : Traefik pas réglé par la console.
	TraefikInternetFile string
	// ServicesInternetFile : configuration dynamique de Traefik des services
	// ouverts sur internet, sous un chemin de l'adresse internet du Pi
	// (services_internet.go) ; vide : aucun service publié ainsi.
	ServicesInternetFile string
	HomeRelayFile        string
	HomeRelayTraefikFile string
	HomeRelayKey         RelaySigner
	HomeRelayHTTP        *http.Client
	// CLIToken : jeton de la ligne de commande du Pi (pi-appliance <commande>),
	// tiré à chaque démarrage et gardé dans un fichier lisible par root seul ;
	// vide : pas de ligne de commande.
	CLIToken string
	// PortMapper : ouverture automatique des ports de la box par UPnP
	// (spécification 7.2) ; nil : ports à ouvrir à la main seulement.
	PortMapper *upnp.Manager
	// PublicIP : adresse publique de la box vue d'internet ; nil : inconnue.
	PublicIP func(context.Context) (string, error)
	// LookupHost : résolution des adresses internet du Pi ; nil : résolveur du système.
	LookupHost func(context.Context, string) ([]string, error)
	Restart    func()
}

type console struct {
	Config
	restoring      atomic.Bool
	diagnosticFile diagnosticFile
}

func Handler(config Config) http.Handler {
	web, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err)
	}
	c := &console{Config: config}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+BasePath+"/api/health", c.health)
	mux.HandleFunc("GET "+BasePath+"/api/session", c.session)
	mux.HandleFunc("GET "+BasePath+"/api/hello", c.helloGet)
	mux.HandleFunc("OPTIONS "+BasePath+"/api/hello", c.helloPreflight)
	mux.HandleFunc("GET "+BasePath+"/api/mobile", c.adminOnly(c.mobile))
	mux.HandleFunc("GET "+BasePath+"/api/internet-console", c.adminOnly(c.internetStatus))
	mux.HandleFunc("PUT "+BasePath+"/api/internet-console", c.adminOnly(c.internetSave))
	mux.HandleFunc("PUT "+BasePath+"/api/internet-console/domain", c.adminOnly(c.internetDomainSave))
	mux.HandleFunc("POST "+BasePath+"/api/setup", c.setup)
	mux.HandleFunc("POST "+BasePath+"/api/reset", c.reset)
	mux.HandleFunc("POST "+BasePath+"/api/factory-reset", c.factoryReset)
	mux.HandleFunc("POST "+BasePath+"/api/login", c.login)
	mux.HandleFunc("POST "+BasePath+"/api/logout", c.logout)
	mux.HandleFunc("GET "+BasePath+"/api/catalog", c.signedIn(c.listCatalog))
	mux.HandleFunc("POST "+BasePath+"/api/catalog/refresh", c.signedIn(c.refreshCatalog))
	mux.HandleFunc("GET "+BasePath+"/api/services", c.signedIn(c.listServices))
	mux.HandleFunc("POST "+BasePath+"/api/services", c.adminOnly(c.install))
	mux.HandleFunc("DELETE "+BasePath+"/api/services/{name}", c.adminOnly(c.remove))
	mux.HandleFunc("POST "+BasePath+"/api/services/{name}/{action}", c.adminOnly(c.control))
	mux.HandleFunc("GET "+BasePath+"/api/services/{name}/advanced", c.adminOnly(c.advancedSettings))
	mux.HandleFunc("GET "+BasePath+"/api/services/{name}/progress", c.adminOnly(c.installProgress))
	mux.HandleFunc("GET "+BasePath+"/api/services/{name}/cleanup", c.adminOnly(c.cleanupDirs))
	mux.HandleFunc("PUT "+BasePath+"/api/services/{name}/advanced", c.adminOnly(c.setAdvanced))
	mux.HandleFunc("GET "+BasePath+"/api/services/{name}/source", c.adminOnly(c.composeSource))
	mux.HandleFunc("GET "+BasePath+"/api/services/{name}/env", c.adminOnly(c.envFile))
	mux.HandleFunc("GET "+BasePath+"/api/services/{name}/passwords", c.adminOnly(c.servicePasswords))
	mux.HandleFunc("PUT "+BasePath+"/api/services/{name}/passwords", c.adminOnly(c.setServicePassword))
	mux.HandleFunc("PUT "+BasePath+"/api/services/{name}/env", c.adminOnly(c.setEnvFile))
	mux.HandleFunc("GET "+BasePath+"/api/compose/env", c.adminOnly(c.keptEnvFile))
	mux.HandleFunc("PUT "+BasePath+"/api/services/{name}/access", c.adminOnly(c.setAccess))
	mux.HandleFunc("PUT "+BasePath+"/api/services/{name}/subpath", c.adminOnly(c.setSubPath))
	mux.HandleFunc("PUT "+BasePath+"/api/services/{name}/mail", c.adminOnly(c.setMail))
	mux.HandleFunc("PUT "+BasePath+"/api/services/{name}/redirects", c.adminOnly(c.setRedirects))
	mux.HandleFunc("POST "+BasePath+"/api/services/{name}/database", c.adminOnly(c.createDatabase))
	mux.HandleFunc("POST "+BasePath+"/api/compose", c.adminOnly(c.installCompose))
	mux.HandleFunc("POST "+BasePath+"/api/compose/fetch", c.adminOnly(c.fetchCompose))
	mux.HandleFunc("GET "+BasePath+"/api/services/{name}/wireguard", c.adminOnly(c.wireGuard))
	mux.HandleFunc("POST "+BasePath+"/api/services/{name}/wireguard/devices", c.adminOnly(c.addDevice))
	mux.HandleFunc("DELETE "+BasePath+"/api/services/{name}/wireguard/devices/{id}", c.adminOnly(c.removeDevice))
	mux.HandleFunc("GET "+BasePath+"/api/network", c.adminOnly(c.networkStatus))
	mux.HandleFunc("GET "+BasePath+"/api/network/wifi", c.adminOnly(c.wifiList))
	mux.HandleFunc("POST "+BasePath+"/api/network/wifi/scan", c.adminOnly(c.wifiScan))
	mux.HandleFunc("POST "+BasePath+"/api/network/wifi", c.adminOnly(c.wifiJoin))
	mux.HandleFunc("POST "+BasePath+"/api/network/wifi/wps", c.adminOnly(c.wifiWPS))
	mux.HandleFunc("POST "+BasePath+"/api/network/wired", c.adminOnly(c.wired))
	mux.HandleFunc("POST "+BasePath+"/api/network/country", c.adminOnly(c.country))
	mux.HandleFunc("POST "+BasePath+"/api/network/name", c.adminOnly(c.setName))
	mux.HandleFunc("POST "+BasePath+"/api/network/test", c.adminOnly(c.networkTest))
	mux.HandleFunc("POST "+BasePath+"/api/system/reboot", c.adminOnly(c.reboot))
	mux.HandleFunc("GET "+BasePath+"/api/system", c.adminOnly(c.resources))
	mux.HandleFunc("GET "+BasePath+"/api/system/history", c.adminOnly(c.history))
	mux.HandleFunc("GET "+BasePath+"/api/address", c.adminOnly(c.addressStatus))
	mux.HandleFunc("POST "+BasePath+"/api/address", c.adminOnly(c.addressReserve))
	mux.HandleFunc("DELETE "+BasePath+"/api/address", c.adminOnly(c.addressRelease))
	mux.HandleFunc("GET "+BasePath+"/api/address/check", c.adminOnly(c.addressCheck))
	mux.HandleFunc("GET "+BasePath+"/api/address/service", c.adminOnly(c.addressService))
	mux.HandleFunc("GET "+BasePath+"/api/internet-access", c.adminOnly(c.accessStatus))
	mux.HandleFunc("PUT "+BasePath+"/api/internet-access", c.adminOnly(c.accessSave))
	mux.HandleFunc("POST "+BasePath+"/api/internet-access/test", c.adminOnly(c.accessTest))
	mux.HandleFunc("GET "+BasePath+"/api/stats", c.adminOnly(c.statsStatus))
	mux.HandleFunc("PUT "+BasePath+"/api/stats", c.adminOnly(c.statsSave))
	mux.HandleFunc("POST "+BasePath+"/api/wizard", c.adminOnly(c.wizardDone))
	mux.HandleFunc("POST "+BasePath+"/api/wizard/update", c.adminOnly(c.wizardUpdated))
	mux.HandleFunc("GET "+BasePath+"/api/storage", c.adminOnly(c.storageStatus))
	mux.HandleFunc("POST "+BasePath+"/api/storage/use", c.adminOnly(c.storageUse))
	mux.HandleFunc("POST "+BasePath+"/api/storage/format", c.adminOnly(c.storageFormat))
	mux.HandleFunc("POST "+BasePath+"/api/storage/sd", c.adminOnly(c.storageSD))
	mux.HandleFunc("GET "+BasePath+"/api/sdcard", c.adminOnly(c.sdcardStatus))
	mux.HandleFunc("POST "+BasePath+"/api/sdcard/write", c.adminOnly(c.sdcardWrite))
	mux.HandleFunc("POST "+BasePath+"/api/sdcard/cancel", c.adminOnly(c.sdcardCancel))
	c.accountRoutes(mux)
	c.sshLoginRoutes(mux)
	c.restoreRoutes(mux)
	c.mailRoutes(mux)
	c.alertRoutes(mux)
	c.oidcRoutes(mux)
	c.deviceRoutes(mux)
	c.homeRelayRoutes(mux)
	c.exchangeRoutes(mux)
	if c.Copies != nil {
		c.Copies.Routes(mux, BasePath+"/api/copies", c.adminOnly)
	}
	if c.Backups != nil {
		if c.Backups.Addresses == nil {
			c.Backups.Addresses = c.internetHosts
		}
		c.Backups.Routes(mux, BasePath, c.adminOnly)
	}
	if c.Updates != nil {
		c.Updates.Routes(mux, BasePath+"/api/updates", c.adminOnly)
	}
	if c.Cockpit != nil {
		c.Cockpit.Routes(mux, BasePath+"/api/cockpit", c.adminOnly, func(r *http.Request) string {
			account, ok := c.account(r)
			if !ok || c.CockpitLogins == nil {
				return ""
			}
			return c.CockpitLogins.User(account.Name)
		})
	}
	if c.Cockpit != nil {
		c.cockpitAccessRoutes(mux)
	}
	if c.Diagnostic != nil {
		mux.HandleFunc("GET "+BasePath+"/api/diagnostic", c.diagnosticStatus)
		mux.HandleFunc("GET "+BasePath+"/api/diagnostic/logs", c.diagnosticLogs)
		mux.HandleFunc("DELETE "+BasePath+"/api/diagnostic", c.diagnosticClose)
	}
	// Pages d'erreur de Traefik (pages.go) ; GET seul croiserait « GET /pi-appliance/ ».
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"} {
		mux.HandleFunc(method+" "+BasePath+"/erreur/{code}", c.errorPage)
	}
	for _, page := range []string{"/reset-to-factory", "/diagnostic"} {
		mux.HandleFunc("GET "+BasePath+page, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, web, "index.html")
		})
	}
	// NE PAS laisser le navigateur garder ces fichiers sans demander : après une
	// mise à jour, un ancien app.js resterait en service (0.3.9 à 0.4.0,
	// « catalogDate is not defined »). no-cache : revérifiés à chaque ouverture.
	files := http.StripPrefix(BasePath, http.FileServerFS(web))
	mux.HandleFunc("GET "+BasePath+"/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
	mux.Handle("GET "+BasePath, http.RedirectHandler(BasePath+"/", http.StatusMovedPermanently))
	return c.internetGuard(apiHeaderGuard(frameGuard(mux)))
}

// apiHeader : en-tête exigé sur chaque demande de l'API qui modifie (POST,
// PUT, PATCH, DELETE), posé par la console (app.js, api()) et par la ligne de
// commande. Un formulaire HTML ne sait pas le poser : une page d'un autre site,
// ou d'un service ouvert sous l'adresse internet du Pi
// (https://<adresse>/<service>/, même origine que la console), ne peut pas
// faire agir la console par un simple formulaire.
// NE PAS y voir plus : un script de la même origine (page d'un service sous
// l'adresse internet du Pi) pose cet en-tête comme la console (risque accepté
// par l'utilisateur, spécification 8.3).
const apiHeader = "X-Pi-Appliance"

func apiHeaderGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if strings.HasPrefix(r.URL.Path, BasePath+"/api/") && r.Header.Get(apiHeader) == "" {
				writeError(w, http.StatusForbidden, "Demande refusée : elle ne vient pas de la console.")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// frameGuard : la console ne s'affiche dans aucun cadre (iframe), même d'une
// page de la même adresse (service sous l'adresse internet du Pi) : pas de
// clic piégé sur ses boutons.
func frameGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if w.Header().Get("Content-Security-Policy") == "" {
			w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
		}
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func (c *console) account(r *http.Request) (auth.Account, bool) {
	if account, ok := c.cliAccount(r); ok {
		return account, true
	}
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return auth.Account{}, false
	}
	// Depuis internet, la double authentification n'est plus obligatoire
	// (décision de l'utilisateur du 2026-11-22, spécification 8.3) : elle reste
	// conseillée, et exigible compte par compte par l'administrateur.
	return c.Accounts.Session(cookie.Value)
}

// CLIAccount : compte de la ligne de commande du Pi, administrateur.
const CLIAccount = "ligne-de-commande"

// NE PAS relâcher : la ligne de commande vaut un administrateur ; son jeton
// n'est lisible que par root sur le Pi, et n'est accepté qu'en direct sur la
// boucle locale, jamais à travers Traefik (qui pose X-Forwarded-For).
func (c *console) cliAccount(r *http.Request) (auth.Account, bool) {
	header := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || c.CLIToken == "" || token == "" || r.Header.Get("X-Forwarded-For") != "" {
		return auth.Account{}, false
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
		return auth.Account{}, false
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(c.CLIToken)) != 1 {
		return auth.Account{}, false
	}
	return auth.Account{Name: CLIAccount, Role: auth.RoleAdmin}, true
}

// NE PAS relâcher : tant que la double authentification exigée par l'administrateur
// n'est pas activée, le compte ne peut que l'activer (ownAccount).
func (c *console) signedIn(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		account, ok := c.account(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Connectez-vous pour continuer.")
			return
		}
		if account.NeedsTwoFactorSetup() {
			writeError(w, http.StatusForbidden, "Activez d'abord la double authentification, exigée pour ce compte.")
			return
		}
		next(w, r)
	}
}

// NE PAS relâcher : les actions d'administration (installer, désinstaller) exigent une session d'administrateur.
func (c *console) adminOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		account, ok := c.account(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Connectez-vous pour continuer.")
			return
		}
		if account.Role != auth.RoleAdmin {
			writeError(w, http.StatusForbidden, "Seul un administrateur peut faire cela.")
			return
		}
		if account.NeedsTwoFactorSetup() {
			writeError(w, http.StatusForbidden, "Activez d'abord la double authentification, exigée pour ce compte.")
			return
		}
		next(w, r)
	}
}

func (c *console) session(w http.ResponseWriter, r *http.Request) {
	state := SessionState{Setup: c.Accounts.SetupNeeded(), Reset: c.Accounts.ResetPending(), Internet: c.fromInternet(r), RecoveryEmail: c.mailer() != nil, EmailCodes: c.codeMailer() != nil}
	if account, ok := c.account(r); ok {
		public := account.Public()
		state.Account = &public
		state.Wizard = account.Role == auth.RoleAdmin && c.wizardPending()
		if state.Wizard && c.WizardUpdateFile != "" {
			_, err := os.Stat(c.WizardUpdateFile)
			state.WizardUpdated = err == nil
		}
		if c.Address != nil {
			// Chargement de la console : l'adresse IP de la box part au service
			// d'adresses (décision du 2026-11-26, un envoi par minute au plus).
			c.Address.WakeUp()
		}
	}
	writeJSON(w, http.StatusOK, state)
}

func (c *console) setup(w http.ResponseWriter, r *http.Request) {
	var request SetupRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	// NE PAS retirer : un compte créé pendant la restauration de l'appliance écraserait les comptes remis.
	if c.restoring.Load() {
		writeError(w, http.StatusConflict, "Une sauvegarde est en train d'être remise : ses comptes reviennent, attendez la fin.")
		return
	}
	account, err := c.Accounts.CreateAdmin(request.Name, request.Email, request.Password)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	c.Accounts.SetLanguage(account.Name, request.Lang)
	// Premier administrateur : pas de proposition de double authentification
	// pendant la mise en route (décision de l'utilisateur du 2026-12-04,
	// spécification 8.1) ; elle reste possible dans « Mon compte ».
	if offered, err := c.Accounts.DismissTwoFactorOffer(account.Name); err == nil {
		account = offered
	} else {
		log.Printf("proposition de double authentification : %v", err)
	}
	if err := c.saveACMEEmail(account.Email); err != nil {
		log.Printf("adresse de contact Let's Encrypt : %v", err)
		writeError(w, http.StatusInternalServerError, "Le compte est créé, mais l'adresse de contact ACME n'a pas pu être enregistrée. Corrigez le problème puis reconnectez-vous.")
		return
	}
	c.protectBackups(request.Password, false)
	openSession(w, r, c.Accounts.StartSession(account.Name))
	writeJSON(w, http.StatusCreated, account.Public())
}

func (c *console) reset(w http.ResponseWriter, r *http.Request) {
	var request ResetRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	account, err := c.Accounts.ResetAdmin(request.Password)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	c.notify(alerts.Event{Type: alerts.Password, Name: account.Name, Email: account.Email, Lang: account.Lang, Way: alerts.ByResetFile})
	c.protectBackups(request.Password, false)
	c.sshPasswordChanged(account.Name, request.Password)
	openSession(w, r, c.Accounts.StartSession(account.Name))
	writeJSON(w, http.StatusOK, account.Public())
}

func (c *console) login(w http.ResponseWriter, r *http.Request) {
	var request LoginRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	token, account, err := c.Accounts.Login(request.Name, request.Password, request.Code, clientIP(r))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	c.Accounts.SetLanguage(account.Name, request.Lang)
	if account.Role == auth.RoleAdmin {
		if err := c.saveACMEEmail(account.Email); err != nil {
			log.Printf("adresse de contact Let's Encrypt : %v", err)
			writeError(w, http.StatusInternalServerError, "L'adresse de contact ACME n'a pas pu être enregistrée.")
			return
		}
		if c.Accounts.FirstAdmin(account.Name) {
			c.protectBackups(request.Password, true)
		}
	}
	openSession(w, r, token)
	writeJSON(w, http.StatusOK, account.Public())
}

// protectBackups (re)chiffre la clé des sauvegardes par le mot de passe du
// premier administrateur (spécification 9.1) : à la création du compte, à la
// réinitialisation et au changement du mot de passe ; à la connexion, seulement
// si ce n'est pas encore fait.
func (c *console) protectBackups(password string, ifMissing bool) {
	if c.Backups == nil {
		return
	}
	protect := c.Backups.Protect
	if ifMissing {
		protect = c.Backups.ProtectIfMissing
	}
	if err := protect(password); err != nil {
		log.Printf("clé des sauvegardes : %v", err)
	}
}

func (c *console) saveACMEEmail(email string) error {
	if c.ACMEEmailFile == "" {
		return nil
	}
	if strings.ContainsAny(email, "\r\n") {
		return errors.New("adresse e-mail invalide pour la configuration ACME")
	}
	if err := os.MkdirAll(filepath.Dir(c.ACMEEmailFile), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(c.ACMEEmailFile, []byte(email+"\n"), 0o600); err != nil {
		return err
	}
	return os.Chmod(c.ACMEEmailFile, 0o600)
}

func (c *console) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		c.Accounts.Logout(cookie.Value)
	}
	clearForwardCookie(w, r)
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: BasePath, MaxAge: -1, HttpOnly: true, Secure: secure(r), SameSite: http.SameSiteStrictMode})
	w.WriteHeader(http.StatusNoContent)
}

func openSession(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     BasePath,
		MaxAge:   int(auth.SessionLifetime / time.Second),
		HttpOnly: true,
		Secure:   secure(r),
		SameSite: http.SameSiteStrictMode,
	})
}

// secure : le cookie n'est envoyé qu'en HTTPS, servi par Traefik devant la console (spécification 8.4).
func secure(r *http.Request) bool {
	return r.TLS != nil || (trustedProxy(r) && r.Header.Get("X-Forwarded-Proto") == "https")
}

// clientIP sert à limiter les tentatives de connexion par client : derrière Traefik
// (adresse de bouclage ou réseau Docker), la vraie adresse est la dernière de X-Forwarded-For.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if trustedProxy(r) {
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			hops := strings.Split(forwarded, ",")
			if ip := net.ParseIP(strings.TrimSpace(hops[len(hops)-1])); ip != nil {
				return ip.String()
			}
		}
	}
	return host
}

var dockerNetworks = func() *net.IPNet {
	_, network, err := net.ParseCIDR("172.16.0.0/12")
	if err != nil {
		panic(err)
	}
	return network
}()

func trustedProxy(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || dockerNetworks.Contains(ip))
}

func decodeJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Requête attendue en JSON.")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		writeError(w, http.StatusBadRequest, "Requête illisible.")
		return false
	}
	return true
}

func writeAuthError(w http.ResponseWriter, err error) {
	var tooMany auth.TooManyError
	if accountError(w, err) {
		return
	}
	switch {
	case errors.As(err, &tooMany):
		w.Header().Set("Retry-After", fmt.Sprint(int((tooMany.Wait+time.Second-1)/time.Second)))
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf("Trop de tentatives : réessayez dans %s.", waitText(tooMany.Wait)))
	case errors.Is(err, auth.ErrCredentials):
		writeError(w, http.StatusUnauthorized, "Identifiant ou mot de passe incorrect.")
	case errors.Is(err, auth.ErrInvalid):
		writeError(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), auth.ErrInvalid.Error()+" : "))
	case errors.Is(err, auth.ErrSetupDone):
		writeError(w, http.StatusConflict, "Le compte administrateur existe déjà : connectez-vous.")
	case errors.Is(err, auth.ErrNoReset):
		writeError(w, http.StatusConflict, "Aucune réinitialisation n'est en cours.")
	default:
		log.Printf("comptes : %v", err)
		writeError(w, http.StatusInternalServerError, "Les comptes sont illisibles.")
	}
}

func waitText(wait time.Duration) string {
	if minutes := int((wait + time.Minute - 1) / time.Minute); minutes > 1 {
		return fmt.Sprintf("%d minutes", minutes)
	}
	return "une minute"
}

// wizardPending : l'assistant de premier démarrage n'est pas encore terminé (spécification 5.1).
func (c *console) wizardPending() bool {
	if c.WizardFile == "" {
		return false
	}
	_, err := os.Stat(c.WizardFile)
	return errors.Is(err, fs.ErrNotExist)
}

func (c *console) wizardDone(w http.ResponseWriter, _ *http.Request) {
	if c.WizardFile != "" {
		if err := os.WriteFile(c.WizardFile, []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0o600); err != nil {
			log.Printf("assistant : %v", err)
			writeError(w, http.StatusInternalServerError, "Impossible d'enregistrer la fin de l'assistant.")
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// wizardUpdated note que l'assistant a fait (ou tenté) la mise à jour du
// premier démarrage : elle ne se fait qu'une fois, et l'assistant reprend
// après le redémarrage de la console avec sa nouvelle version (spécification 5.1).
func (c *console) wizardUpdated(w http.ResponseWriter, _ *http.Request) {
	if c.WizardUpdateFile != "" {
		if err := os.WriteFile(c.WizardUpdateFile, []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0o600); err != nil {
			log.Printf("assistant, mise à jour : %v", err)
			writeError(w, http.StatusInternalServerError, "Impossible d'enregistrer la mise à jour du Pi.")
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// resources : jauges de la mémoire et du disque du Pi (spécification 6.2).
func (c *console) resources(w http.ResponseWriter, _ *http.Request) {
	var resources system.Resources
	if c.Resources != nil {
		resources = c.Resources()
	}
	writeJSON(w, http.StatusOK, resources)
}

// history : points horaires des 30 derniers jours, pour les graphiques du tableau de bord (spécification 5.2).
func (c *console) history(w http.ResponseWriter, _ *http.Request) {
	points := []metrics.Point{}
	if c.History != nil {
		points = c.History.Points()
	}
	writeJSON(w, http.StatusOK, map[string]any{"step_seconds": int(metrics.Step / time.Second), "points": points})
}

func (c *console) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, Health{Status: "ok", Version: c.Version, Release: ReleaseVersion(c.Version), Commit: c.Commit, Date: c.Date})
}

// CatalogApp : une application de la marketplace ; Reserved : réservée à un
// autre compte (owners), son installation est refusée à celui qui lit.
type CatalogApp struct {
	marketplace.App
	Reserved bool `json:"reserved,omitempty"`
}

func (c *console) listCatalog(w http.ResponseWriter, r *http.Request) {
	account, _ := c.account(r)
	apps := []CatalogApp{}
	for _, app := range c.Catalog.Apps() {
		apps = append(apps, CatalogApp{App: app, Reserved: !app.MayInstall(account.Email, account.EmailVerified)})
	}
	body := map[string]any{"apps": apps}
	if source, ok := c.Catalog.(interface{ Status() catalog.Status }); ok {
		body["source"] = source.Status()
	}
	writeJSON(w, http.StatusOK, body)
}

// refreshCatalog relit le catalogue en ligne (bouton Marketplace) : une
// lecture par minute au plus, catalogue inchangé non retéléchargé (catalog.Source).
// Changed dit à la page de recharger la marketplace et les services.
func (c *console) refreshCatalog(w http.ResponseWriter, r *http.Request) {
	source, ok := c.Catalog.(interface {
		RefreshNow(context.Context) (bool, error)
		Status() catalog.Status
	})
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"changed": false})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	// Une lecture ratée garde le catalogue précédent : l'erreur est dans source.
	changed, _ := source.RefreshNow(ctx)
	writeJSON(w, http.StatusOK, map[string]any{"changed": changed, "source": source.Status()})
}

// ServiceView est un service installé avec son état vert, orange ou rouge.
type ServiceView struct {
	services.Instance
	Status          services.Status     `json:"status"`
	UpdateAvailable bool                `json:"update_available"`
	Images          []marketplace.Image `json:"images,omitempty"`
	NewImages       []marketplace.Image `json:"new_images,omitempty"`
	// InternetAddress : adresse du service depuis internet, sous un chemin de
	// l'adresse internet du Pi (https://<adresse>/<nom>/) ; vide sinon, avec
	// InternetReason : home, console, no_address, subpath, update ou reserved
	// (services_internet.go).
	InternetAddress string `json:"internet_address,omitempty"`
	InternetReason  string `json:"internet_reason,omitempty"`
	// UsesDatabase : le service se servirait d'une base du PostgreSQL partagé
	// (services.UsesDatabase) ; sinon la console ne la propose pas (TODO-2.84).
	UsesDatabase bool `json:"uses_database,omitempty"`
	// Passwords : le manifeste tire des mots de passe au hasard, que
	// l'administrateur peut revoir sur la fiche (servicePasswords, TODO-2.86).
	Passwords bool `json:"passwords,omitempty"`
	// NE PAS lire les étiquettes dans instance.json : seulement celles du catalogue (TODO-5.28).
	Tags     []string `json:"tags,omitempty"`
	Category string   `json:"category,omitempty"`
}

func (c *console) listServices(w http.ResponseWriter, r *http.Request) {
	instances, err := c.Services.List()
	if err != nil {
		log.Printf("liste des services : %v", err)
		writeError(w, http.StatusInternalServerError, "La liste des services est illisible.")
		return
	}
	views := make([]ServiceView, 0, len(instances))
	published := c.publications()
	for _, instance := range instances {
		status, err := c.Services.Status(r.Context(), instance.Name)
		if err != nil {
			status = services.Status{Color: services.Orange, Message: "État inconnu."}
		}
		view := ServiceView{Instance: instance, Status: status, UsesDatabase: c.Services.UsesDatabase(instance.Name), Images: c.Services.InstalledImages(instance.Name)}
		view.InternetAddress, view.InternetReason = published[instance.Name].InternetAddress(), published[instance.Name].Reason
		if published[instance.Name].Subdomain != "" || len(published[instance.Name].Relayed) > 0 {
			view.InternetReason = ""
		}
		if app, ok := c.Catalog.Get(instance.App); ok {
			view.UpdateAvailable = c.Services.UpdateAvailable(app, instance.Name)
			if view.UpdateAvailable && !slices.Equal(app.Images, view.Images) {
				view.NewImages = app.Images
			}
			view.Tags = app.Tags
			if app.Status != "" {
				view.Tags = append(slices.Clone(app.Tags), app.Status)
			}
			view.Category = app.Category
			view.Passwords = services.HasPasswords(app)
		}
		if instance.App == services.CustomApp {
			view.Tags, view.Category = []string{services.CustomTag, services.CustomStatus}, services.CustomCategory
		}
		views = append(views, view)
	}
	// internet : la demande vient d'internet (« Ouvrir » mène à internet_address).
	writeJSON(w, http.StatusOK, map[string]any{"services": views, "internet": c.fromInternet(r), "pi": c.piName(), "system": c.systemAddresses(r)})
}

// SystemAddress : la console et Cockpit, qui ne sont pas des services de la
// marketplace, dans le tableau de la page d'accueil (TODO-3.28).
type SystemAddress struct {
	Name     string `json:"name"`
	Home     string `json:"home"`
	Internet string `json:"internet,omitempty"`
}

// systemAddresses : à la maison, l'adresse par laquelle la console a été
// ouverte ; depuis internet, <nom>.local. Cockpit seulement pour un compte qui
// peut l'ouvrir, une fois installé.
func (c *console) systemAddresses(r *http.Request) []SystemAddress {
	homeHost := r.Host
	if c.fromInternet(r) || homeHost == "" {
		homeHost = c.piName() + ".local"
	}
	internetHost := ""
	if c.internetEnabled() {
		internetHost = c.internetHost()
	}
	address := func(name, host, path string) SystemAddress {
		row := SystemAddress{Name: name, Home: "https://" + homeHost + path}
		if host != "" {
			row.Internet = "https://" + host + path
		}
		return row
	}
	list := []SystemAddress{address("pi-appliance", internetHost, BasePath+"/")}
	account, _ := c.account(r)
	if c.Cockpit == nil || c.CockpitAccess == nil || !c.cockpitAccountAllowed(account) {
		return list
	}
	status, err := c.Cockpit.Status(r.Context())
	if err != nil || !status.Installed {
		return list
	}
	path := status.Path
	if path == "" {
		path = "/cockpit/"
	}
	if !c.cockpitOnInternet() {
		internetHost = ""
	}
	return append(list, address("cockpit", internetHost, path))
}

func (c *console) control(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	switch r.PathValue("action") {
	case "update":
		c.update(w, r, name)
		return
	case "rebuild":
		c.rebuild(w, r, name)
		return
	}
	action := services.Action(r.PathValue("action"))
	if err := c.Services.Control(r.Context(), name, action); err != nil {
		writeServiceError(w, err)
		return
	}
	if c.Alerts != nil {
		// Arrêté exprès dans la console : pas d'alerte « service arrêté ».
		c.Alerts.SetStopped(name, action == services.Stop)
	}
	status, err := c.Services.Status(r.Context(), name)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (c *console) install(w http.ResponseWriter, r *http.Request) {
	var request InstallRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	app, ok := c.Catalog.Get(request.App)
	if !ok {
		writeError(w, http.StatusNotFound, "Cette application n'est pas dans la marketplace.")
		return
	}
	if account, _ := c.account(r); !app.MayInstall(account.Email, account.EmailVerified) {
		writeError(w, http.StatusForbidden, app.Name+" est réservé au projet pi-appliance : il ne s'installe qu'avec le compte de son responsable, dont l'adresse e-mail est vérifiée.")
		return
	}
	if request.Name == "" {
		request.Name = app.Subdomain
	}
	// Nom tapé librement (« Mon blog ») : ramené au format d'une adresse ; un
	// nom sans lettre ni chiffre reste vide et est refusé par Install.
	request.Name = marketplace.NormalizeLabel(request.Name)
	if request.Access != "" && request.Access != app.Access {
		// NE PAS laisser changer l'accès d'un service sans page web : « home »
		// y ferme ses ports hors de la maison (pare-feu du Pi, 6.4).
		if !app.Web {
			writeError(w, http.StatusBadRequest, app.Name+" n'a pas de page web : qui peut le joindre est fixé par l'application.")
			return
		}
		if app.Access == services.AccessAdmins {
			writeError(w, http.StatusBadRequest, app.Name+" a la main sur tout le Pi : il reste réservé aux administrateurs, à la maison.")
			return
		}
		if !services.ValidAccess(request.Access) {
			writeError(w, http.StatusBadRequest, "Choisissez qui ouvre le service : tout le monde, les personnes connectées ou la maison seulement.")
			return
		}
		app.Access = request.Access
	}
	risks, err := services.MarketplaceRisks(app)
	if err == nil {
		risks = append(risks, c.memoryRisks(app)...)
	}
	if err == nil && len(risks) > 0 && !request.ConfirmRisks {
		err = services.RisksError{Risks: risks}
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	result, err := c.Services.Install(r.Context(), app, request.Name, request.Parameters)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	c.syncTraefikNow()
	c.wakePorts()
	writeJSON(w, http.StatusCreated, result)
}

// memoryRisks : le service demande plus de mémoire qu'il n'en reste de libre
// sur le Pi (jauge rouge, spécification 6.2) : installation à confirmer, pas refusée.
func (c *console) memoryRisks(app marketplace.App) []services.Risk {
	if c.Resources == nil {
		return nil
	}
	memory := c.Resources().Memory
	if memory == nil || int64(app.MemoryMB) <= memory.FreeMB {
		return nil
	}
	return []services.Risk{{Service: app.ID, Code: services.MemoryRisk, Message: fmt.Sprintf("Il reste %d Mo de mémoire libre sur le Pi et %s en demande %d Mo : il risque d'être lent, et les autres services aussi.", memory.FreeMB, app.Name, app.MemoryMB)}}
}

// installProgress : avancement de l'installation lancée par POST api/services
// ou api/compose, lu pendant qu'elle se fait (spécification 6.2).
func (c *console) installProgress(w http.ResponseWriter, r *http.Request) {
	progress, ok := c.Services.InstallProgress(r.PathValue("name"))
	if !ok {
		writeError(w, http.StatusNotFound, "Aucune installation en cours pour ce service.")
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

func (c *console) remove(w http.ResponseWriter, r *http.Request) {
	var keepData bool
	switch r.URL.Query().Get("data") {
	case "keep":
		keepData = true
	case "delete":
	default:
		writeError(w, http.StatusBadRequest, "Dites s'il faut garder (data=keep) ou supprimer (data=delete) les données du service.")
		return
	}
	if err := c.Services.Remove(r.Context(), r.PathValue("name"), keepData); err != nil {
		writeServiceError(w, err)
		return
	}
	if c.Alerts != nil {
		c.Alerts.SetStopped(r.PathValue("name"), false)
	}
	c.forgetServiceIdentity(r.PathValue("name"))
	if err := c.Accounts.RevokeServiceShares(r.PathValue("name")); err != nil {
		log.Printf("liens de partage de %s : %v", r.PathValue("name"), err)
	}
	c.syncTraefikNow()
	c.wakePorts()
	w.WriteHeader(http.StatusNoContent)
}

// update met un service à jour depuis le catalogue, avec retour arrière automatique en cas d'échec.
func (c *console) update(w http.ResponseWriter, r *http.Request, name string) {
	instances, err := c.Services.List()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	for _, instance := range instances {
		if instance.Name != name {
			continue
		}
		app, ok := c.Catalog.Get(instance.App)
		if !ok {
			if instance.App == services.CustomApp {
				writeError(w, http.StatusBadRequest, "Un service Docker Compose libre ne se met pas à jour depuis la marketplace : changez les versions des images dans son fichier et réinstallez-le.")
				return
			}
			writeError(w, http.StatusNotFound, "Cette application n'est plus dans la marketplace : pas de mise à jour possible.")
			return
		}
		result, err := c.Services.Update(r.Context(), app, name)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		if c.Alerts != nil {
			c.Alerts.SetStopped(name, false)
		}
		c.syncTraefikNow()
		writeJSON(w, http.StatusOK, result)
		return
	}
	writeServiceError(w, fmt.Errorf("%w : %s", services.ErrNotFound, name))
}

// rebuild retélécharge les images d'un Docker Compose libre et le recrée,
// données gardées (data=keep) ou effacées (data=delete, « Rebuild cleanup »).
func (c *console) rebuild(w http.ResponseWriter, r *http.Request, name string) {
	var cleanup bool
	switch r.URL.Query().Get("data") {
	case "keep":
	case "delete":
		cleanup = true
	default:
		writeError(w, http.StatusBadRequest, "Dites s'il faut garder (data=keep) ou supprimer (data=delete) les données du service.")
		return
	}
	var dropEnv bool
	switch r.URL.Query().Get("env") {
	case "", "keep":
	case "delete":
		dropEnv = cleanup
	default:
		writeError(w, http.StatusBadRequest, "Dites s'il faut garder (env=keep) ou effacer (env=delete) le fichier .env du service.")
		return
	}
	result, err := c.Services.Rebuild(r.Context(), name, cleanup, dropEnv)
	if errors.Is(err, services.ErrRebuildRolledBack) {
		c.syncTraefikNow()
		writeJSON(w, http.StatusConflict, map[string]any{"error": "La reconstruction n'a pas marché : le service tourne de nouveau avec ses images d'avant. " + strings.TrimPrefix(err.Error(), services.ErrRebuildRolledBack.Error()+" : "), "rolled_back": true})
		return
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if c.Alerts != nil {
		c.Alerts.SetStopped(name, false)
	}
	c.syncTraefikNow()
	writeJSON(w, http.StatusOK, result)
}

// cleanupDirs : dossiers du Pi que « Rebuild cleanup » videra et prises
// laissées telles quelles, à montrer dans sa confirmation ; 400 si un dossier
// est protégé.
func (c *console) cleanupDirs(w http.ResponseWriter, r *http.Request) {
	dirs, kept, err := c.Services.CleanupDirs(r.PathValue("name"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	env, err := c.Services.EnvFile(r.PathValue("name"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dirs": dirs, "kept": kept, "env": env != ""})
}

func (c *console) envFile(w http.ResponseWriter, r *http.Request) {
	env, err := c.Services.EnvFile(r.PathValue("name"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"env": env})
}

// servicePasswords : mots de passe tirés au hasard à l'installation (FileBrowser,
// WordPress…), montrés de nouveau à l'administrateur sur la fiche (TODO-2.86).
// Depuis internet, il confirme avec le mot de passe de son compte (et son code
// de double authentification s'il l'a activée), comme pour l'envoi des e-mails.
func (c *console) servicePasswords(w http.ResponseWriter, r *http.Request) {
	if !c.confirmMailFromInternet(w, r, MailConfirm{}) {
		return
	}
	passwords, err := c.Services.Passwords(r.PathValue("name"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"passwords": passwords})
}

// setServicePassword : nouveau mot de passe d'un compte d'application qui le
// reprend à chaque démarrage (FileBrowser, n8n, Etherpad ; TODO-2.86).
func (c *console) setServicePassword(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	if !c.confirmMailFromInternet(w, r, MailConfirm{}) {
		return
	}
	if err := c.Services.SetPassword(r.Context(), r.PathValue("name"), request.Name, request.Value); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *console) setEnvFile(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Env string `json:"env"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	if err := c.Services.SetEnvFile(r.Context(), r.PathValue("name"), request.Env); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *console) keptEnvFile(w http.ResponseWriter, r *http.Request) {
	env, err := c.Services.KeptEnvFile(marketplace.NormalizeLabel(r.URL.Query().Get("name")))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"env": env})
}

// Réglages avancés et Docker Compose libre (spécification 6.4), réservés à l'administrateur.

func (c *console) advancedSettings(w http.ResponseWriter, r *http.Request) {
	settings, names, err := c.Services.AdvancedSettings(r.PathValue("name"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": settings, "services": names})
}

func (c *console) setAdvanced(w http.ResponseWriter, r *http.Request) {
	var request AdvancedRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	risks, err := c.Services.SetAdvanced(r.Context(), r.PathValue("name"), request.Settings, request.ConfirmRisks)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"risks": nonNil(risks)})
}

// VPN WireGuard (spécification 6.3), réservé à l'administrateur : la
// configuration d'un appareil (clé privée comprise) n'est rendue qu'une fois.

func (c *console) wireGuard(w http.ResponseWriter, r *http.Request) {
	status, err := c.Services.WireGuard(r.PathValue("name"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (c *console) addDevice(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	device, err := c.Services.AddDevice(r.Context(), r.PathValue("name"), request.Name)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, device)
}

func (c *console) removeDevice(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "Appareil inconnu.")
		return
	}
	if err := c.Services.RemoveDevice(r.Context(), r.PathValue("name"), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// composeSource : fichier d'un Docker Compose libre tel qu'installé (TODO-2.82) ;
// il peut contenir des mots de passe : administrateur seulement, pas de cache.
func (c *console) composeSource(w http.ResponseWriter, r *http.Request) {
	source, err := c.Services.ComposeSource(r.PathValue("name"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, source)
}

func (c *console) installCompose(w http.ResponseWriter, r *http.Request) {
	var request ComposeRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	result, err := c.Services.InstallCustom(r.Context(), services.CustomRequest{
		Name:         marketplace.NormalizeLabel(request.Name),
		Compose:      []byte(request.Compose),
		Service:      request.Service,
		Port:         request.Port,
		ConfirmRisks: request.ConfirmRisks,
		SourceURL:    request.SourceURL,
		SourceEdited: request.SourceEdited,
		Env:          request.Env,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func nonNil(risks []services.Risk) []services.Risk {
	if risks == nil {
		return []services.Risk{}
	}
	return risks
}

func writeServiceError(w http.ResponseWriter, err error) {
	var risks services.RisksError
	switch {
	case errors.As(err, &risks):
		// À confirmer, pas bloqué (spécification 6.4) : la console redemande avec confirm_risks.
		message := "Ces options donnent la main sur tout le Pi : confirmez pour continuer."
		if !slices.ContainsFunc(risks.Risks, func(risk services.Risk) bool { return risk.Code != services.MemoryRisk }) {
			message = "Le Pi n'a pas assez de mémoire libre pour ce service : confirmez pour l'installer quand même."
		}
		writeJSON(w, http.StatusConflict, map[string]any{"error": message, "risks": risks.Risks})
	case errors.Is(err, services.ErrEnvRestored):
		writeError(w, http.StatusConflict, "Avec ce fichier .env, le service ne démarre pas : l'ancien fichier .env est remis. "+strings.TrimPrefix(err.Error(), services.ErrEnvRestored.Error()+" : "))
	case errors.Is(err, services.ErrSettingsRestored):
		writeError(w, http.StatusConflict, "Avec ces réglages, le service ne démarre pas : les réglages d'avant sont remis. "+strings.TrimPrefix(err.Error(), services.ErrSettingsRestored.Error()+" : "))
	case errors.Is(err, services.ErrPasswordKept):
		writeError(w, http.StatusConflict, "Le mot de passe n'a pas pu être changé : l'ancien reste. "+strings.TrimPrefix(err.Error(), services.ErrPasswordKept.Error()+" : "))
	case errors.Is(err, services.ErrNoSpace):
		writeError(w, http.StatusConflict, strings.TrimPrefix(err.Error(), services.ErrNoSpace.Error()+" : ")+".")
	case errors.Is(err, services.ErrRolledBack):
		writeError(w, http.StatusConflict, "La mise à jour n'a pas marché : le service est revenu à sa version précédente. "+strings.TrimPrefix(err.Error(), services.ErrRolledBack.Error()+" : "))
	case errors.Is(err, services.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrExists):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, services.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		log.Printf("service : %v", err)
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

// Adresse <nom>.pi-appliance.com (spécification 7.1), réservée à l'administrateur.

// AddressCheck : réponse de GET api/address/check. Valid : le nom suit les
// règles (vérifiées sur le Pi) ; Available : le service d'adresses le dit libre.
type AddressCheck struct {
	Name      string `json:"name"`
	Hostname  string `json:"hostname,omitempty"`
	Valid     bool   `json:"valid"`
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

// AddressStatus : réponse de GET api/address.
type AddressStatus struct {
	addresses.State
	// Service : false si la console ne parle pas au service d'adresses.
	Service bool `json:"service"`
}

func (c *console) addressStatus(w http.ResponseWriter, _ *http.Request) {
	status := AddressStatus{Service: c.Address != nil}
	if c.Address != nil {
		status.State = c.Address.Status()
	}
	writeJSON(w, http.StatusOK, status)
}

func (c *console) addressCheck(w http.ResponseWriter, r *http.Request) {
	name := addresses.Normalize(r.URL.Query().Get("name"))
	result := AddressCheck{Name: name}
	if err := addresses.Check(name); err != nil {
		result.Reason = strings.TrimPrefix(err.Error(), addresses.ErrInvalid.Error()+" : ")
		writeJSON(w, http.StatusOK, result)
		return
	}
	result.Valid = true
	result.Hostname = addresses.Hostname(name)
	if c.Address == nil {
		writeJSON(w, http.StatusOK, result)
		return
	}
	availability, err := c.Address.Check(r.Context(), name)
	if err != nil {
		addressError(w, err)
		return
	}
	result.Available = availability.Available
	result.Reason = availability.Reason
	writeJSON(w, http.StatusOK, result)
}

func (c *console) addressReady(w http.ResponseWriter) bool {
	if c.Address == nil {
		writeError(w, http.StatusServiceUnavailable, "Cette console ne peut pas réserver d'adresse pi-appliance.com.")
		return false
	}
	return true
}

func (c *console) addressReserve(w http.ResponseWriter, r *http.Request) {
	if !c.addressReady(w) {
		return
	}
	var request struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	state, err := c.Address.Reserve(r.Context(), request.Name)
	if err != nil {
		addressError(w, err)
		return
	}
	c.addressChanged()
	writeJSON(w, http.StatusOK, AddressStatus{State: state, Service: true})
}

func (c *console) addressRelease(w http.ResponseWriter, r *http.Request) {
	if !c.addressReady(w) {
		return
	}
	if err := c.Address.Release(r.Context()); err != nil {
		addressError(w, err)
		return
	}
	c.addressChanged()
	w.WriteHeader(http.StatusNoContent)
}

// addressChanged : adresse pi-appliance.com réservée ou libérée, donc domaine
// des services sur internet changé (TODO-5.10) : routeurs Traefik réécrits
// tout de suite (sinon à la vérification de chaque minute, RunInternet), et
// adresse donnée à Nextcloud (trusted_domains).
func (c *console) addressChanged() {
	c.syncTraefikNow()
	if c.Services != nil {
		c.Services.WakeNextcloud()
	}
}

// addressError traduit une erreur du service d'adresses en réponse, phrase en langage courant.
func addressError(w http.ResponseWriter, err error) {
	var refused *addresses.ServiceError
	sentence := func(text string) string {
		text = strings.TrimPrefix(text, addresses.ErrInvalid.Error()+" : ")
		if text == "" {
			return text
		}
		return strings.ToUpper(text[:1]) + text[1:] + "."
	}
	switch {
	case errors.As(err, &refused):
		status := refused.Status
		if status == http.StatusUnauthorized {
			// Seule cause attendue : l'horloge du Pi n'est pas à l'heure.
			status = http.StatusBadGateway
		}
		writeError(w, status, sentence(refused.Message))
	case errors.Is(err, addresses.ErrInvalid):
		writeError(w, http.StatusBadRequest, sentence(err.Error()))
	case errors.Is(err, addresses.ErrNotReserved):
		writeError(w, http.StatusConflict, sentence(err.Error()))
	case errors.Is(err, addresses.ErrUnreachable), errors.Is(err, addresses.ErrNoIP):
		writeError(w, http.StatusServiceUnavailable, sentence(err.Error()))
	default:
		log.Printf("adresse : %v", err)
		writeError(w, http.StatusInternalServerError, "Impossible d'enregistrer l'adresse sur le Pi.")
	}
}

// Réseau du Pi (spécification, section 4), réservé à l'administrateur : le
// portail de configuration crée d'abord son compte, puis choisit le réseau.

func (c *console) networkCall(w http.ResponseWriter, r *http.Request, call func(*network.Client, context.Context) (json.RawMessage, error)) {
	if c.Network == nil {
		writeError(w, http.StatusServiceUnavailable, "Le réseau ne se règle pas depuis cette console.")
		return
	}
	out, err := call(c.Network, r.Context())
	if err != nil {
		writeNetworkError(w, err)
		return
	}
	writeRaw(w, http.StatusOK, out)
}

func (c *console) networkStatus(w http.ResponseWriter, r *http.Request) {
	c.networkCall(w, r, (*network.Client).Status)
}

func (c *console) wifiList(w http.ResponseWriter, r *http.Request) {
	c.networkCall(w, r, (*network.Client).WifiList)
}

func (c *console) wifiScan(w http.ResponseWriter, r *http.Request) {
	c.networkCall(w, r, (*network.Client).WifiScan)
}

func (c *console) wired(w http.ResponseWriter, r *http.Request) {
	c.networkCall(w, r, (*network.Client).Wired)
}

func (c *console) networkTest(w http.ResponseWriter, r *http.Request) {
	c.networkCall(w, r, (*network.Client).Test)
}

// reboot redémarre le Pi à la fin de la mise en route (spécification 5.1),
// pour vérifier qu'il retrouve seul le réseau de la maison.
func (c *console) reboot(w http.ResponseWriter, r *http.Request) {
	c.networkCall(w, r, func(n *network.Client, ctx context.Context) (json.RawMessage, error) {
		out, err := n.Reboot(ctx)
		if err == nil {
			log.Printf("redémarrage du Pi demandé par l'administrateur")
		}
		return out, err
	})
}

func (c *console) country(w http.ResponseWriter, r *http.Request) {
	var request CountryRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	c.networkCall(w, r, func(n *network.Client, ctx context.Context) (json.RawMessage, error) {
		return n.SetCountry(ctx, request.Country)
	})
}

// setName change le nom du Pi (spécification 4) : la console devient
// https://<nom>.local/pi-appliance, Traefik redémarre après la réponse, et
// les services passent à <service>-<nom>.local (Relocate).
func (c *console) setName(w http.ResponseWriter, r *http.Request) {
	var request NameRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	c.networkCall(w, r, func(n *network.Client, ctx context.Context) (json.RawMessage, error) {
		out, err := n.SetName(ctx, request.Name)
		if err == nil {
			var renamed struct {
				Name string `json:"name"`
			}
			if json.Unmarshal(out, &renamed) == nil && renamed.Name != "" {
				c.Services.Renamed(renamed.Name)
				go c.Services.Relocate(context.WithoutCancel(ctx), log.Printf)
			}
		}
		return out, err
	})
}

// wifiJoin répond 202 avant de lancer la connexion : le point d'accès va se
// fermer et le téléphone perdre la réponse.
func (c *console) wifiJoin(w http.ResponseWriter, r *http.Request) {
	if c.Network == nil {
		writeError(w, http.StatusServiceUnavailable, "Le réseau ne se règle pas depuis cette console.")
		return
	}
	var request network.JoinRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if err := c.Network.Join(request); err != nil {
		writeNetworkError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"ssid": request.SSID})
}

// wifiWPS répond 202 avant de lancer l'association par le bouton WPS de la box,
// pour la même raison que wifiJoin.
func (c *console) wifiWPS(w http.ResponseWriter, r *http.Request) {
	if c.Network == nil {
		writeError(w, http.StatusServiceUnavailable, "Le réseau ne se règle pas depuis cette console.")
		return
	}
	c.Network.WPS()
	writeJSON(w, http.StatusAccepted, map[string]bool{"started": true})
}

func writeNetworkError(w http.ResponseWriter, err error) {
	var failure network.Failure
	switch {
	case errors.As(err, &failure):
		writeJSON(w, http.StatusConflict, map[string]string{"error": failure.Message, "code": failure.Code})
	case errors.Is(err, network.ErrInvalid):
		writeError(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), network.ErrInvalid.Error()+" : ")+".")
	default:
		log.Printf("réseau : %v", err)
		writeError(w, http.StatusInternalServerError, "Le réseau du Pi ne répond pas.")
	}
}

// Disque USB des données des services (spécification 4), réservé à l'administrateur.

func (c *console) storageStatus(w http.ResponseWriter, r *http.Request) {
	if c.Storage == nil {
		writeError(w, http.StatusServiceUnavailable, "Le disque USB ne se règle pas depuis cette console.")
		return
	}
	status, err := c.Storage.Status(r.Context())
	if err != nil {
		writeStorageError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (c *console) storageUse(w http.ResponseWriter, r *http.Request) {
	var request StorageUseRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	c.storageStart(w, r, func(ctx context.Context) error { return c.Storage.Use(ctx, request.Partition) })
}

func (c *console) storageFormat(w http.ResponseWriter, r *http.Request) {
	var request StorageFormatRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if !request.Erase {
		writeError(w, http.StatusBadRequest, "Confirmez que le contenu du disque sera effacé.")
		return
	}
	c.storageStart(w, r, func(ctx context.Context) error { return c.Storage.Format(ctx, request.Disk) })
}

// storageSD remet les données des services sur la carte SD ; le disque USB
// n'est pas effacé.
func (c *console) storageSD(w http.ResponseWriter, r *http.Request) {
	c.storageStart(w, r, func(ctx context.Context) error { return c.Storage.ToSD(ctx) })
}

// storageStart lance le déplacement, qui se poursuit après la réponse : Docker
// s'arrête pendant la copie, donc Traefik et l'accès à la console avec lui.
func (c *console) storageStart(w http.ResponseWriter, r *http.Request, start func(context.Context) error) {
	if c.Storage == nil {
		writeError(w, http.StatusServiceUnavailable, "Le disque USB ne se règle pas depuis cette console.")
		return
	}
	if err := start(r.Context()); err != nil {
		writeStorageError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]bool{"started": true})
}

func writeStorageError(w http.ResponseWriter, err error) {
	var failure storage.Failure
	switch {
	case errors.As(err, &failure):
		writeJSON(w, http.StatusConflict, map[string]string{"error": failure.Message, "code": failure.Code})
	case errors.Is(err, storage.ErrInvalid):
		writeError(w, http.StatusBadRequest, "Ce disque est inconnu.")
	default:
		log.Printf("disque USB : %v", err)
		writeError(w, http.StatusInternalServerError, "Les disques du Pi ne répondent pas.")
	}
}

func writeRaw(w http.ResponseWriter, status int, body json.RawMessage) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(append(body, '\n')); err != nil {
		log.Printf("réponse JSON : %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("réponse JSON : %v", err)
	}
}
