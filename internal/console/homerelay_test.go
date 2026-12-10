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
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gmoulard/pi-appliance/internal/addresses"
	"github.com/gmoulard/pi-appliance/internal/auth"
	"github.com/gmoulard/pi-appliance/internal/services"
	"github.com/gmoulard/pi-appliance/marketplace"
)

type relayPair struct {
	entry, relayed             fixture
	entryConfig, relayedConfig Config
	entryAdmin, relayedAdmin   *http.Cookie
	server                     *httptest.Server
	relayedIP                  *atomic.Value
}

func newRelayPair(t *testing.T) relayPair {
	t.Helper()
	entry, entryConfig, _ := publicDomainFixture(t)
	dir := filepath.Dir(entryConfig.ServicesInternetFile)
	entryConfig.Hostname = func() (string, error) { return "pi-issy1", nil }
	entryConfig.HomeRelayFile = filepath.Join(dir, "..", "home-relay.json")
	entryConfig.HomeRelayTraefikFile = filepath.Join(dir, "home-relay.yml")
	if err := os.WriteFile(entryConfig.InternetFile, []byte(`{"enabled": false, "domain": "issy.moulard.org"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	entry.handler = Handler(entryConfig)
	pair := relayPair{entry: entry, entryConfig: entryConfig, relayedIP: &atomic.Value{}}
	pair.relayedIP.Store("192.168.1.50")
	pair.entryAdmin = entry.admin(t)
	if response := entry.do(http.MethodPost, "/pi-appliance/api/address", "application/json", `{"name": "pi-issy1"}`, pair.entryAdmin); response.Code != http.StatusOK {
		t.Fatalf("réservation : %d %s", response.Code, response.Body.String())
	}
	pair.server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("X-Forwarded-For", pair.relayedIP.Load().(string))
		entry.handler.ServeHTTP(w, r)
	}))
	t.Cleanup(pair.server.Close)

	relayedDir := t.TempDir()
	catalog, err := marketplace.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	accounts, err := auth.Open(filepath.Join(relayedDir, "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	key, err := addresses.LoadOrCreateKey(filepath.Join(relayedDir, "address-key"))
	if err != nil {
		t.Fatal(err)
	}
	manager := &services.Manager{Dir: relayedDir, Domain: "salon.local", Runner: okRunner{}}
	pair.relayedConfig = Config{
		Version:              "1.2.3",
		Catalog:              catalog,
		Services:             manager,
		Accounts:             accounts,
		Hostname:             func() (string, error) { return "pi-issy2", nil },
		InternetFile:         filepath.Join(relayedDir, "internet-console.json"),
		TraefikInternetFile:  filepath.Join(relayedDir, "console-internet.yml"),
		ServicesInternetFile: filepath.Join(relayedDir, "services-internet.yml"),
		HomeRelayFile:        filepath.Join(relayedDir, "home-relay.json"),
		HomeRelayTraefikFile: filepath.Join(relayedDir, "home-relay.yml"),
		HomeRelayKey:         key,
		HomeRelayHTTP:        pair.server.Client(),
	}
	pair.relayed = fixture{handler: Handler(pair.relayedConfig), accounts: accounts, manager: manager}
	pair.relayedAdmin = pair.relayed.admin(t)
	return pair
}

func (p relayPair) code(t *testing.T) RelayCode {
	t.Helper()
	response := p.entry.do(http.MethodPost, "/pi-appliance/api/home-relay/code", "", "", p.entryAdmin)
	if response.Code != http.StatusOK {
		t.Fatalf("code : %d %s", response.Code, response.Body.String())
	}
	return decode[RelayCode](t, response)
}

func (p relayPair) join(code string) *httptest.ResponseRecorder {
	address := strings.TrimPrefix(p.server.URL, "https://")
	return p.relayed.do(http.MethodPut, "/pi-appliance/api/home-relay/entry", "application/json", `{"address": "`+address+`", "code": "`+code+`"}`, p.relayedAdmin)
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data)
}

func TestHomeRelay(t *testing.T) {
	p := newRelayPair(t)
	localApp(t, p.relayed, "services1", "site-web", services.AccessPublic)
	localApp(t, p.relayed, "maison", "site-web", services.AccessHome)

	code := p.code(t)
	if len(code.Code) != 11 || code.Code[5] != '-' {
		t.Fatalf("code : %q", code.Code)
	}
	if response := p.join("AAAAA-AAAAA"); response.Code != http.StatusBadGateway || !strings.Contains(response.Body.String(), "Code incorrect") {
		t.Fatalf("code faux : %d %s", response.Code, response.Body.String())
	}
	response := p.join(strings.ToLower(code.Code))
	if response.Code != http.StatusOK {
		t.Fatalf("jumelage : %d %s", response.Code, response.Body.String())
	}
	status := decode[HomeRelayStatus](t, response)
	want := []string{"pi-issy2.issy.moulard.org", "pi-issy2.pi-issy1.pi-appliance.com"}
	if status.Entry == nil || status.Entry.Name != "pi-issy1" || !slices.Equal(status.Entry.Domains, want) {
		t.Fatalf("Pi publié : %+v", status.Entry)
	}
	if response := p.join(code.Code); response.Code != http.StatusBadGateway {
		t.Fatalf("code resservi : %d %s", response.Code, response.Body.String())
	}

	entryFile := readFile(t, p.entryConfig.HomeRelayTraefikFile)
	for _, expected := range []string{
		"HostSNI(`pi-issy2.pi-issy1.pi-appliance.com`) || HostSNIRegexp(`^[a-z0-9-]+\\.pi-issy2\\.pi-issy1\\.pi-appliance\\.com$`)",
		"HostSNI(`pi-issy2.issy.moulard.org`)",
		"passthrough: true",
		"- address: \"192.168.1.50:443\"",
		"proxyProtocol:\n        version: 2",
	} {
		if !strings.Contains(entryFile, expected) {
			t.Errorf("home-relay.yml du Pi d'entrée sans %q :\n%s", expected, entryFile)
		}
	}

	relayedFile := readFile(t, p.relayedConfig.HomeRelayTraefikFile)
	for _, expected := range []string{
		"rule: \"Host(`services1.pi-issy2.issy.moulard.org`)\"",
		"rule: \"Host(`services1.pi-issy2.pi-issy1.pi-appliance.com`)\"\n      priority: 10\n      middlewares: [pi-appliance-errors@file]\n      service: pi-services1@docker\n      tls:\n        certResolver: letsencryptalpn\n",
	} {
		if !strings.Contains(relayedFile, expected) {
			t.Errorf("home-relay.yml du Pi publié sans %q :\n%s", expected, relayedFile)
		}
	}
	if strings.Contains(relayedFile, "maison.pi-issy2") || strings.Contains(relayedFile, "pi-appliance-console-relayed") {
		t.Errorf("service « maison seulement » ou console fermée publiés :\n%s", relayedFile)
	}
	if views := internetViews(t, p.relayed, p.relayedAdmin); views["services1"].InternetAddress != "https://services1.pi-issy2.issy.moulard.org/" || views["services1"].InternetReason != "" || views["maison"].InternetAddress != "" {
		t.Fatalf("adresses des services : %+v / %+v", views["services1"], views["maison"])
	}
	if hosts := InternetHosts(p.relayedConfig); !slices.Contains(hosts, "services1.pi-issy2.pi-issy1.pi-appliance.com") {
		t.Fatalf("certificats surveillés : %v", hosts)
	}

	if err := os.WriteFile(p.relayedConfig.InternetFile, []byte(`{"enabled": true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	(&console{Config: p.relayedConfig}).syncTraefikNow()
	if relayedFile := readFile(t, p.relayedConfig.HomeRelayTraefikFile); !strings.Contains(relayedFile, "rule: \"Host(`pi-issy2.pi-issy1.pi-appliance.com`) && PathPrefix(`/pi-appliance`) && !PathPrefix(`/pi-appliance/api/auth/forward`)\"") {
		t.Errorf("console du Pi publié :\n%s", relayedFile)
	}

	entryStatus := decode[HomeRelayStatus](t, p.entry.do(http.MethodGet, "/pi-appliance/api/home-relay", "", "", p.entryAdmin))
	if len(entryStatus.Pis) != 1 || entryStatus.Pis[0].Name != "pi-issy2" || entryStatus.Pis[0].IP != "192.168.1.50" {
		t.Fatalf("Pi d'entrée : %+v", entryStatus)
	}
	if response := p.entry.do(http.MethodPut, "/pi-appliance/api/home-relay/entry", "application/json", `{"address": "192.168.1.9", "code": "X"}`, p.entryAdmin); response.Code != http.StatusConflict {
		t.Fatalf("Pi d'entrée publié : %d %s", response.Code, response.Body.String())
	}
	if response := p.relayed.do(http.MethodPost, "/pi-appliance/api/home-relay/code", "", "", p.relayedAdmin); response.Code != http.StatusConflict {
		t.Fatalf("code sur le Pi publié : %d %s", response.Code, response.Body.String())
	}

	p.relayedIP.Store("192.168.1.51")
	relayed := &console{Config: p.relayedConfig}
	relayed.refreshEntry(context.Background())
	if entry := relayed.relayState().Entry; entry.Error != "" || len(entry.Domains) != 2 {
		t.Fatalf("après la demande : %+v", entry)
	}
	if entryFile := readFile(t, p.entryConfig.HomeRelayTraefikFile); !strings.Contains(entryFile, "- address: \"192.168.1.51:443\"") {
		t.Fatalf("nouvelle adresse :\n%s", entryFile)
	}
	state := relayed.relayState()
	state.Entry.Secret = "faux"
	if err := relayed.saveRelayState(state); err != nil {
		t.Fatal(err)
	}
	relayed.refreshEntry(context.Background())
	if entry := relayed.relayState().Entry; !strings.Contains(entry.Error, "pas reconnue") || len(entry.Domains) != 2 {
		t.Fatalf("secret faux : %+v", entry)
	}

	if response := p.entry.do(http.MethodDelete, "/pi-appliance/api/home-relay/pis/pi-issy2", "", "", p.entryAdmin); response.Code != http.StatusOK {
		t.Fatalf("retrait : %d %s", response.Code, response.Body.String())
	}
	if entryFile := readFile(t, p.entryConfig.HomeRelayTraefikFile); entryFile != "" {
		t.Fatalf("home-relay.yml gardé :\n%s", entryFile)
	}
	relayed.refreshEntry(context.Background())
	if entry := relayed.relayState().Entry; len(entry.Domains) != 0 || !strings.Contains(entry.Error, "refaites le jumelage") {
		t.Fatalf("après le retrait : %+v", entry)
	}
	if relayedFile := readFile(t, p.relayedConfig.HomeRelayTraefikFile); relayedFile != "" {
		t.Fatalf("routeurs gardés sur le Pi publié :\n%s", relayedFile)
	}
}

func TestHomeRelayLeave(t *testing.T) {
	p := newRelayPair(t)
	if response := p.join(p.code(t).Code); response.Code != http.StatusOK {
		t.Fatalf("jumelage : %d %s", response.Code, response.Body.String())
	}
	response := p.relayed.do(http.MethodDelete, "/pi-appliance/api/home-relay/entry", "", "", p.relayedAdmin)
	if response.Code != http.StatusOK || decode[HomeRelayStatus](t, response).Entry != nil {
		t.Fatalf("fin : %d %s", response.Code, response.Body.String())
	}
	if pis := (&console{Config: p.entryConfig}).relayState().Pis; len(pis) != 0 {
		t.Fatalf("Pi d'entrée pas prévenu : %+v", pis)
	}
}

func TestHomeRelayCodeTries(t *testing.T) {
	p := newRelayPair(t)
	code := p.code(t)
	for range relayCodeTries {
		if response := p.join("BBBBB-BBBBB"); response.Code != http.StatusBadGateway {
			t.Fatalf("code faux : %d %s", response.Code, response.Body.String())
		}
	}
	if response := p.join(code.Code); response.Code != http.StatusBadGateway {
		t.Fatalf("code après 5 essais : %d %s", response.Code, response.Body.String())
	}
}

func TestHomeRelayRefusals(t *testing.T) {
	p := newRelayPair(t)
	code := p.code(t)
	p.relayedIP.Store("203.0.113.9")
	if response := p.join(code.Code); response.Code != http.StatusBadGateway {
		t.Fatalf("depuis internet : %d %s", response.Code, response.Body.String())
	}
	p.relayedIP.Store("192.168.1.50")
	localApp(t, p.entry, "pi-issy2", "site-web", services.AccessPublic)
	if response := p.join(code.Code); response.Code != http.StatusBadGateway || !strings.Contains(response.Body.String(), "Un service de ce Pi") {
		t.Fatalf("nom pris : %d %s", response.Code, response.Body.String())
	}
	response := p.relayed.do(http.MethodPut, "/pi-appliance/api/home-relay/entry", "application/json", `{"address": "8.8.8.8", "code": "`+code.Code+`"}`, p.relayedAdmin)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("adresse publique : %d %s", response.Code, response.Body.String())
	}
}

func TestTraefikEntrySkipsUnsafe(t *testing.T) {
	content := traefikEntry([]relayedPi{{Name: "bad'name", IP: "192.168.1.5"}, {Name: "ok", IP: "8.8.8.8"}}, []string{"pi-issy1.pi-appliance.com"})
	if content != "" {
		t.Fatalf("fichier écrit :\n%s", content)
	}
}

func TestHomeRelayOwnAddress(t *testing.T) {
	p := newRelayPair(t)
	dir := filepath.Dir(p.relayedConfig.HomeRelayFile)
	addressFile := filepath.Join(dir, "address.json")
	if err := os.WriteFile(addressFile, []byte(`{"name": "issy2", "hostname": "issy2.pi-appliance.com"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	key, err := addresses.LoadOrCreateKey(filepath.Join(dir, "address-key"))
	if err != nil {
		t.Fatal(err)
	}
	client, err := addresses.OpenClient(addressFile, key)
	if err != nil {
		t.Fatal(err)
	}
	p.relayedConfig.Address = client
	p.relayed.manager.PublicDomain = func() string { return client.Status().Hostname }
	p.relayed.handler = Handler(p.relayedConfig)
	localApp(t, p.relayed, "cloud", "site-web", services.AccessPublic)

	if response := p.join(p.code(t).Code); response.Code != http.StatusOK {
		t.Fatalf("jumelage : %d %s", response.Code, response.Body.String())
	}
	entryFile := readFile(t, p.entryConfig.HomeRelayTraefikFile)
	if !strings.Contains(entryFile, "HostSNI(`issy2.pi-appliance.com`) || HostSNIRegexp(`^[a-z0-9-]+\\.issy2\\.pi-appliance\\.com$`)") {
		t.Fatalf("adresse propre du Pi publié pas suivie :\n%s", entryFile)
	}

	relayed := &console{Config: p.relayedConfig}
	relayed.syncTraefikNow()
	servicesFile := readFile(t, p.relayedConfig.ServicesInternetFile)
	if !strings.Contains(servicesFile, "Host(`cloud.issy2.pi-appliance.com`)") || !strings.Contains(servicesFile, "certResolver: letsencryptalpn\n") || strings.Contains(servicesFile, "certResolver: letsencrypt\n") {
		t.Fatalf("certificats du Pi publié par le défi HTTP :\n%s", servicesFile)
	}

	entry := &console{Config: p.entryConfig}
	state := entry.relayState()
	for _, refused := range []string{"pi-issy1.pi-appliance.com", "x.pi-issy1.pi-appliance.com", "issy.moulard.org", "pi-appliance.com", "bad'name.pi-appliance.com"} {
		if address := entry.relayAddress(state, refused, "autre-cle"); address != "" {
			t.Errorf("adresse %q acceptée", refused)
		}
	}
	if address := entry.relayAddress(state, "issy2.pi-appliance.com", "autre-cle"); address != "" {
		t.Errorf("adresse d'un autre Pi publié acceptée")
	}

	if err := os.WriteFile(addressFile, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	client, err = addresses.OpenClient(addressFile, key)
	if err != nil {
		t.Fatal(err)
	}
	relayed.Address = client
	relayed.refreshEntry(context.Background())
	if entryFile := readFile(t, p.entryConfig.HomeRelayTraefikFile); strings.Contains(entryFile, "issy2.pi-appliance.com") {
		t.Fatalf("adresse libérée gardée :\n%s", entryFile)
	}
}
