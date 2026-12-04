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
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gmoulard/pi-appliance/internal/addresses"
	"github.com/gmoulard/pi-appliance/internal/addresses/service"
	"github.com/gmoulard/pi-appliance/internal/auth"
	"github.com/gmoulard/pi-appliance/internal/services"
	"github.com/gmoulard/pi-appliance/marketplace"
)

// publicDomainFixture : Pi « salon » (services en <service>-salon.local),
// relié à un vrai service d'adresses (OVH en mémoire), avec
// services-internet.yml dans un dossier de test.
func publicDomainFixture(t *testing.T) (fixture, Config, string) {
	t.Helper()
	dir := t.TempDir()
	registry, err := service.Open(filepath.Join(dir, "registry.json"), memoryDNS{})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(registry.Handler())
	t.Cleanup(server.Close)
	catalog, err := marketplace.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	accounts, err := auth.Open(filepath.Join(dir, "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	key, err := addresses.LoadOrCreateKey(filepath.Join(dir, "address-key"))
	if err != nil {
		t.Fatal(err)
	}
	client, err := addresses.OpenClient(filepath.Join(dir, "address.json"), key)
	if err != nil {
		t.Fatal(err)
	}
	client.URLs = []string{server.URL}
	client.PublicIP = func(context.Context) (string, error) { return boxIP, nil }
	manager := &services.Manager{Dir: dir, Domain: "salon.local", Runner: okRunner{}, PublicDomain: func() string { return client.Status().Hostname }}
	dynamic := filepath.Join(dir, "dynamic")
	if err := os.MkdirAll(dynamic, 0o755); err != nil {
		t.Fatal(err)
	}
	config := Config{
		Version:              "1.2.3",
		Catalog:              catalog,
		Services:             manager,
		Accounts:             accounts,
		Address:              client,
		InternetFile:         filepath.Join(dir, "internet-console.json"),
		TraefikInternetFile:  filepath.Join(dynamic, "console-internet.yml"),
		ServicesInternetFile: filepath.Join(dynamic, "services-internet.yml"),
	}
	return fixture{handler: Handler(config), accounts: accounts, manager: manager}, config, config.ServicesInternetFile
}

// localApp déclare un service installé à son adresse de la maison.
func localApp(t *testing.T, f fixture, name, app, access string) {
	t.Helper()
	dir := filepath.Join(f.manager.Dir, "services", name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(services.Instance{Name: name, App: app, Address: name + "-salon.local", Access: access})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "instance.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "compose.yaml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

// Adresse réservée, domaine des services sur internet (TODO-5.10) : chaque
// service publié a sa propre adresse <service>.<nom>.pi-appliance.com, avec
// son routeur Traefik et un certificat Let's Encrypt, sans perdre son adresse
// à la maison ; mêmes règles d'accès que sous un chemin ; retirée à la
// libération de l'adresse.
func TestServicesOnReservedDomain(t *testing.T) {
	f, config, file := publicDomainFixture(t)
	admin := f.admin(t)
	localApp(t, f, "www", "site-web", services.AccessPublic)
	localApp(t, f, "cloud", "nextcloud", services.AccessPublic)
	localApp(t, f, "wiki", "site-web", services.AccessUsers)
	localApp(t, f, "prive", "site-web", services.AccessHome)

	// Sans adresse réservée : rien sur internet.
	if views := internetViews(t, f, admin); views["www"].InternetAddress != "" || views["www"].InternetReason != reasonNoAddress {
		t.Fatalf("sans adresse : %+v", views["www"])
	}
	if response := f.do(http.MethodPost, "/pi-appliance/api/address", "application/json", `{"name": "maison"}`, admin); response.Code != http.StatusOK {
		t.Fatalf("réservation : %d %s", response.Code, response.Body.String())
	}
	views := internetViews(t, f, admin)
	want := map[string][2]string{
		"www":   {"https://www.maison.pi-appliance.com/", ""},
		"cloud": {"https://cloud.maison.pi-appliance.com/", ""},
		"wiki":  {"", reasonConsole},
		"prive": {"", reasonHome},
	}
	for name, expected := range want {
		if got := [2]string{views[name].InternetAddress, views[name].InternetReason}; got != expected {
			t.Errorf("%s : %v, attendu %v", name, got, expected)
		}
		if views[name].Address != name+"-salon.local" {
			t.Errorf("%s : adresse à la maison changée : %s", name, views[name].Address)
		}
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for _, expected := range []string{
		"    pi-www-subdomain:\n      entryPoints: [websecure]\n      rule: \"Host(`www.maison.pi-appliance.com`)\"\n      priority: 10\n      middlewares: [pi-appliance-errors@file]\n      service: pi-www@docker\n      tls:\n        certResolver: letsencrypt\n",
		"rule: \"Host(`cloud.maison.pi-appliance.com`)\"",
		// Le chemin sous l'adresse du Pi reste là pour ce qui y marche.
		"rule: \"(Host(`maison.pi-appliance.com`)) && (Path(`/www`) || PathPrefix(`/www/`))\"",
	} {
		if !strings.Contains(content, expected) {
			t.Errorf("services-internet.yml sans %q :\n%s", expected, content)
		}
	}
	for _, absent := range []string{"pi-wiki-", "pi-prive-", "pi-cloud-internet"} {
		if strings.Contains(content, absent) {
			t.Errorf("services-internet.yml publie %s :\n%s", absent, content)
		}
	}
	hosts := InternetHosts(config)
	if !slices.Contains(hosts, "maison.pi-appliance.com") || !slices.Contains(hosts, "www.maison.pi-appliance.com") || slices.Contains(hosts, "wiki.maison.pi-appliance.com") {
		t.Fatalf("certificats surveillés : %v", hosts)
	}

	// Console ouverte : le service des personnes connectées aussi, connexion
	// sur la console à <nom>.pi-appliance.com, code lié à son adresse.
	if response := f.do(http.MethodPut, "/pi-appliance/api/internet-console?enabled=true", "", "", admin); response.Code != http.StatusOK {
		t.Fatalf("ouverture : %d %s", response.Code, response.Body.String())
	}
	data, _ = os.ReadFile(file)
	if !strings.Contains(string(data), "rule: \"Host(`wiki.maison.pi-appliance.com`)\"") || !strings.Contains(string(data), "middlewares: [pi-appliance-errors@file, pi-appliance-auth@file]\n      service: pi-wiki@docker") {
		t.Fatalf("wiki, console ouverte :\n%s", data)
	}
	headers := map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-Host": "wiki.maison.pi-appliance.com", "X-Forwarded-Uri": "/page", "X-Forwarded-Method": "GET", "X-Forwarded-For": "203.0.113.9"}
	location, state := loginRedirect(t, f, "/pi-appliance/api/auth/forward", headers)
	if location.Host != "maison.pi-appliance.com" || location.Query().Get("return") != "https://wiki.maison.pi-appliance.com/page" || state.Path != "/" {
		t.Fatalf("connexion : %s, cookie %+v", location, state)
	}
	body, _ := json.Marshal(ForwardRequest{Return: location.Query().Get("return"), State: state.Value})
	back := returnFrom(f, "maison.pi-appliance.com", string(body), admin)
	target, err := url.Parse(decode[map[string]string](t, back)["url"])
	if back.Code != http.StatusOK || err != nil || target.Host != "wiki.maison.pi-appliance.com" || target.Query().Get(loginParam) == "" {
		t.Fatalf("retour au service : %d %s", back.Code, back.Body.String())
	}
	callback := maps.Clone(headers)
	callback["X-Forwarded-Uri"] = target.RequestURI()
	response := forwardTo(f, "/pi-appliance/api/auth/forward", "127.0.0.1:5000", state, callback)
	forward := cookieNamed(response, forwardCookie)
	if response.Code != http.StatusFound || forward == nil {
		t.Fatalf("échange du code : %d %v", response.Code, response.Header())
	}
	if response := forwardTo(f, "/pi-appliance/api/auth/forward", "127.0.0.1:5000", forward, headers); response.Code != http.StatusOK || response.Header().Get("Remote-User") != "marie" {
		t.Fatalf("avec session déléguée : %d", response.Code)
	}

	// Adresse libérée : plus d'adresse propre, ni de routeur.
	if response := f.do(http.MethodDelete, "/pi-appliance/api/address", "", "", admin); response.Code != http.StatusNoContent {
		t.Fatalf("libération : %d %s", response.Code, response.Body.String())
	}
	if views := internetViews(t, f, admin); views["www"].InternetAddress != "" {
		t.Fatalf("après libération : %+v", views["www"])
	}
	if data, err := os.ReadFile(file); err == nil && strings.Contains(string(data), "subdomain") {
		t.Fatalf("routeurs restés :\n%s", data)
	}
}

// Les comptes limités à certains services (spécification 8.1) restent
// limités sous l'adresse propre d'un service.
func TestServiceOfReservedDomain(t *testing.T) {
	f, config, _ := publicDomainFixture(t)
	admin := f.admin(t)
	localApp(t, f, "www", "site-web", services.AccessPublic)
	if response := f.do(http.MethodPost, "/pi-appliance/api/address", "application/json", `{"name": "maison"}`, admin); response.Code != http.StatusOK {
		t.Fatalf("réservation : %d", response.Code)
	}
	c := &console{Config: config}
	for host, want := range map[string]string{
		"www.maison.pi-appliance.com":     "www",
		"WWW.maison.pi-appliance.com:443": "www",
		"www-salon.local":                 "www",
		"autre.maison.pi-appliance.com":   "",
	} {
		if got := c.serviceOf(host, "/"); got != want {
			t.Errorf("%s : %q, attendu %q", host, got, want)
		}
	}
	if protected, ok := c.serviceHosts()["www.maison.pi-appliance.com"]; !ok || protected {
		t.Fatalf("adresses des services : %v", c.serviceHosts())
	}
}
