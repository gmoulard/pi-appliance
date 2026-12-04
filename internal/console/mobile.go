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

// Application mobile (spécification 5.2, TODO-5.16) : la demande api/hello,
// sans connexion, et le lien d'ajout du Pi avec son code QR, pour
// l'administrateur. Ni l'une ni l'autre ne porte de secret : nom du Pi,
// version, empreinte de la clé publique, adresses des services.

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

const (
	// MobileApp : page de l'application mobile (application Flutter, dossier
	// mobile/, TODO-5.31) sur le site, docs/app/ ; le lien d'ajout y mène
	// quand l'application n'est pas installée.
	MobileApp = "https://www.pi-appliance.com/app"
	// webApp : adresse de l'ancienne application web (dépôt pi-appliance-pwa,
	// abandonnée le 2026-11-30), encore admise pour ses formulaires et pour
	// le CORS de api/hello jusqu'à leur retrait (TODO-5.31).
	webApp = "https://app.pi-appliance.com"
	// mobileAdd : début du lien qui ajoute ce Pi à l'application.
	mobileAdd = MobileApp + "/#add?"
)

// Hello : réponse de GET api/hello, lue par l'application mobile. Rien d'autre
// n'y entre : ni état du système, ni comptes.
type Hello struct {
	Name     string         `json:"name"`
	Version  string         `json:"version"`
	ID       string         `json:"id"`
	Services []HelloService `json:"services"`
	Internet string         `json:"internet,omitempty"`
	// LocalIP : adresse IPv4 du Pi sur le réseau de la maison, donnée aux
	// seules demandes venues de la maison ; l'application mobile la garde
	// pour joindre le Pi quand le téléphone ne résout pas <nom>.local.
	LocalIP string `json:"local_ip,omitempty"`
}

// HelloService : un service qui a une page web, et son adresse complète.
type HelloService struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	// Internet : adresse du service depuis internet, s'il s'y ouvre (comme
	// internet_address de GET api/services) ; l'application mobile la prend
	// quand la maison ne répond pas (téléphone loin de chez soi).
	Internet string `json:"internet,omitempty"`
}

// MobileLink : lien d'ajout du Pi à l'application et son code QR (PNG en adresse data:).
type MobileLink struct {
	Link string `json:"link"`
	QR   string `json:"qr"`
}

// DeviceID : identifiant stable et non secret du Pi, les 16 premiers
// caractères hexadécimaux du SHA-256 des 32 octets de sa clé publique Ed25519
// (device.pub, PEM « PUBLIC KEY », créée par secrets.sh avec device.key).
// Vide si la clé manque ou est illisible.
func DeviceID(path string) string {
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return ""
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return ""
	}
	public, ok := key.(ed25519.PublicKey)
	if !ok {
		return ""
	}
	sum := sha256.Sum256(public)
	return hex.EncodeToString(sum[:])[:16]
}

// piName : nom du Pi sur le réseau (<nom>.local), celui que name.sh donne au système.
func (c *console) piName() string {
	hostname := c.Hostname
	if hostname == nil {
		hostname = os.Hostname
	}
	name, err := hostname()
	name = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(name), ".local"))
	if err != nil || name == "" || name == "localhost" {
		return "pi-appliance"
	}
	return name
}

// internetHost : adresse du Pi sur internet, s'il en a une : l'adresse
// personnelle de la console, sinon <nom>.pi-appliance.com réservée, sinon le
// domaine personnel des services.
func (c *console) internetHost() string {
	if domain := c.internetSettings().Domain; domain != "" {
		return domain
	}
	if c.Address != nil {
		if host := c.Address.Status().Hostname; host != "" {
			return host
		}
	}
	if c.Services != nil {
		domain := strings.TrimSuffix(strings.ToLower(c.Services.CurrentDomain()), ".")
		if domain != "" && !strings.HasSuffix(domain, ".local") && strings.Contains(domain, ".") {
			return domain
		}
	}
	return ""
}

// helloServices : services qui ont une page web, par ordre alphabétique.
func (c *console) helloServices() []HelloService {
	list := []HelloService{}
	instances, err := c.Services.List()
	if err != nil {
		log.Printf("liste des services : %v", err)
		return list
	}
	published := c.publications()
	for _, instance := range instances {
		if instance.NoWebPage || instance.Address == "" {
			continue
		}
		list = append(list, HelloService{Name: instance.Name, Address: "https://" + strings.ToLower(instance.Address), Internet: published[instance.Name].InternetAddress()})
	}
	slices.SortFunc(list, func(a, b HelloService) int { return strings.Compare(a.Name, b.Name) })
	return list
}

// hello : fromHome, demande venue de la maison (adresse IP du Pi donnée).
func (c *console) hello(fromHome bool) Hello {
	hello := Hello{Name: c.piName(), Version: c.Version, ID: DeviceID(c.DevicePublicKey), Services: c.helloServices()}
	if host := c.internetHost(); host != "" && c.internetEnabled() {
		hello.Internet = "https://" + host + BasePath
	}
	if fromHome {
		hello.LocalIP = localIPv4()
	}
	return hello
}

// NE PAS élargir : api/hello est ouverte à tous, sans connexion, et sur
// internet (Traefik, console.yml) ; elle ne dit que le nom, la version,
// l'empreinte de la clé publique et les adresses des services (à la maison,
// et sur internet pour ceux qui y sont déjà ouverts), plus l'adresse IP du Pi
// dans la maison aux seules demandes venues de la maison. CORS pour
// l'application mobile seulement (mobileOrigins : adresse définitive et
// adresse provisoire de GitHub Pages), sans cookie ; une autre origine reçoit
// l'adresse définitive, que le navigateur refuse.
func helloHeaders(w http.ResponseWriter, r *http.Request) {
	origin := webApp
	if o := r.Header.Get("Origin"); slices.Contains(mobileOrigins, o) {
		origin = o
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Vary", "Origin")
	w.Header().Set("Cache-Control", "no-store")
}

func (c *console) helloGet(w http.ResponseWriter, r *http.Request) {
	helloHeaders(w, r)
	writeJSON(w, http.StatusOK, c.hello(!c.fromInternet(r)))
}

// helloPreflight : demande préalable du navigateur ; Access-Control-Allow-Private-Network
// pour Chrome, qui la demande avant qu'une page d'internet joigne le réseau de la maison.
func (c *console) helloPreflight(w http.ResponseWriter, r *http.Request) {
	helloHeaders(w, r)
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Private-Network", "true")
	w.Header().Set("Access-Control-Max-Age", "600")
	w.WriteHeader(http.StatusNoContent)
}

// mobileLink : https://www.pi-appliance.com/app/#add?id=…&l=…&n=…&s=…&s=…&w=…
// (spécification 5.2) ; un paramètre s par service, « <nom>,<adresse> ».
func (c *console) mobileLink() string {
	hello := c.hello(false)
	values := url.Values{}
	values.Set("n", hello.Name)
	values.Set("l", "https://"+hello.Name+".local"+BasePath)
	if host := c.internetHost(); host != "" {
		values.Set("w", "https://"+host+BasePath)
	}
	if hello.ID != "" {
		values.Set("id", hello.ID)
	}
	for _, service := range hello.Services {
		values.Add("s", service.Name+","+service.Address)
	}
	return mobileAdd + values.Encode()
}

// mobile : le lien à partager, sans code d'appairage, et le code QR, qui
// ajoute le code d'appairage c de l'administrateur connecté (spécification 8.1).
func (c *console) mobile(w http.ResponseWriter, r *http.Request) {
	link := c.mobileLink()
	scanned := link
	if account, ok := c.account(r); ok && DeviceID(c.DevicePublicKey) != "" {
		code, _ := c.Accounts.PairingCode(account.Name)
		scanned += "&c=" + url.QueryEscape(code)
	}
	png, err := qrcode.Encode(scanned, qrcode.Medium, 512)
	if err != nil {
		log.Printf("code QR de l'application mobile : %v", err)
		writeError(w, http.StatusInternalServerError, "Le code à scanner n'a pas pu être dessiné.")
		return
	}
	writeJSON(w, http.StatusOK, MobileLink{Link: link, QR: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)})
}
