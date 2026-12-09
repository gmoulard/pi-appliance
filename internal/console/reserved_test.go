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
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/gmoulard/pi-appliance/internal/services"
)

const piManagerInstall = `{"app": "pi-manager", "name": "pi-manager", "parameters": {"OVH_APPLICATION_KEY": "a", "OVH_APPLICATION_SECRET": "b", "OVH_CONSUMER_KEY": "c"}}`

// reservedFlag : champ reserved de pi-manager dans GET api/catalog.
func reservedFlag(t *testing.T, f fixture, cookie *http.Cookie) bool {
	t.Helper()
	apps := decode[struct {
		Apps []struct {
			ID       string `json:"id"`
			Reserved bool   `json:"reserved"`
		} `json:"apps"`
	}](t, f.do(http.MethodGet, "/pi-appliance/api/catalog", "", "", cookie)).Apps
	for _, app := range apps {
		if app.ID == "pi-manager" {
			return app.Reserved
		}
		if app.Reserved {
			t.Errorf("%s réservé", app.ID)
		}
	}
	t.Fatal("pi-manager absent du catalogue")
	return false
}

// Service d'adresses de la marketplace (pi-manager, owners) : visible de
// tous, installé seulement par le compte gmoulard@gmail.com, adresse e-mail
// vérifiée (choix de l'utilisateur du 2026-12-02).
func TestReservedAppInstall(t *testing.T) {
	f := newFixture(t)
	response := f.do(http.MethodPost, "/pi-appliance/api/setup", "application/json", `{"name": "guillaume", "email": "GMoulard@gmail.com", "password": "`+adminPassword+`"}`, nil)
	if response.Code != http.StatusCreated {
		t.Fatalf("création de l'administrateur : %d %s", response.Code, response.Body.String())
	}
	owner := sessionCookie(t, response)
	if !reservedFlag(t, f, owner) {
		t.Fatal("adresse pas encore vérifiée : pi-manager doit rester réservé")
	}
	if response := f.install(piManagerInstall, owner); response.Code != http.StatusForbidden {
		t.Fatalf("adresse non vérifiée : %d %s", response.Code, response.Body.String())
	}
	_, code, err := f.accounts.VerifyEmailCode("guillaume", "client")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.accounts.ConfirmEmail("guillaume", code, false); err != nil {
		t.Fatal(err)
	}
	if reservedFlag(t, f, owner) {
		t.Fatal("adresse vérifiée : pi-manager installable")
	}
	if response := f.install(piManagerInstall, owner); response.Code != http.StatusCreated {
		t.Fatalf("installation par le responsable : %d %s", response.Code, response.Body.String())
	}
}

func TestReservedAppRefusedToOthers(t *testing.T) {
	f := newFixture(t)
	admin := f.admin(t)
	if !reservedFlag(t, f, admin) {
		t.Fatal("pi-manager installable par un autre compte")
	}
	response := f.install(piManagerInstall, admin)
	if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), "réservé au projet") {
		t.Fatalf("autre compte : %d %s", response.Code, response.Body.String())
	}
	if _, err := os.Stat(f.manager.Dir + "/services/pi-manager"); err == nil {
		t.Fatal("service créé malgré le refus")
	}
}

// Adresse fixe (hostname) : pi-manager.pi-appliance.com, sans adresse
// <nom>.pi-appliance.com réservée, avec son certificat Let's Encrypt.
func TestReservedAppFixedHostname(t *testing.T) {
	f, config, file := publicDomainFixture(t)
	admin := f.admin(t)
	localApp(t, f, "pi-manager", "pi-manager", services.AccessPublic)
	views := internetViews(t, f, admin)
	if views["pi-manager"].InternetAddress != "https://pi-manager.pi-appliance.com/" {
		t.Fatalf("adresse : %+v", views["pi-manager"])
	}
	// Écrit à l'installation (syncTraefikNow), ici sans installation.
	if err := (&console{Config: config}).syncTraefik(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	// Routeur ouvert, Remote-* effacés, sans page d'erreur (503 en JSON gardé) ; détail d'un Pi (/pi/) réservé aux comptes connectés.
	if want := "    pi-pi-manager-subdomain:\n      entryPoints: [websecure]\n      rule: \"Host(`pi-manager.pi-appliance.com`)\"\n      priority: 10\n      middlewares: [pi-appliance-tower@file]\n      service: pi-pi-manager@docker\n      tls:\n        certResolver: letsencrypt\n" +
		"    pi-pi-manager-subdomain-private:\n      entryPoints: [websecure]\n      rule: \"Host(`pi-manager.pi-appliance.com`) && PathPrefix(`/pi/`)\"\n      priority: 100\n      middlewares: [pi-appliance-errors@file, pi-appliance-auth@file]\n      service: pi-pi-manager@docker\n      tls:\n        certResolver: letsencrypt\n"; !strings.Contains(string(data), want) {
		t.Fatalf("services-internet.yml :\n%s", data)
	}
	if hosts := InternetHosts(config); !slices.Contains(hosts, "pi-manager.pi-appliance.com") {
		t.Fatalf("certificats surveillés : %v", hosts)
	}
}

// Deuxième tour de contrôle (TODO-3.23) : installée sous le nom pi-manager2,
// elle répond à pi-manager2.pi-appliance.com.
func TestReservedAppSecondTower(t *testing.T) {
	f, _, _ := publicDomainFixture(t)
	admin := f.admin(t)
	localApp(t, f, "pi-manager2", "pi-manager", services.AccessPublic)
	if got := internetViews(t, f, admin)["pi-manager2"].InternetAddress; got != "https://pi-manager2.pi-appliance.com/" {
		t.Fatalf("adresse : %q", got)
	}
}
