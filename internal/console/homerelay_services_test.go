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
	"os"
	"testing"
	"time"

	"github.com/gmoulard/pi-appliance/internal/services"
)

func homePiServices(t *testing.T, p relayPair, outside bool, cookie *http.Cookie) map[string]HomePiService {
	t.Helper()
	path := "/pi-appliance/api/home-relay/services"
	response := p.entry.do(http.MethodGet, path, "", "", cookie)
	if outside {
		response = p.entry.fromOutside(http.MethodGet, path, "", cookie)
	}
	if response.Code != http.StatusOK {
		t.Fatalf("services des autres Pi : %d %s", response.Code, response.Body.String())
	}
	reply := decode[struct {
		Pis []HomePiServices `json:"pis"`
	}](t, response)
	if len(reply.Pis) != 1 || reply.Pis[0].Name != "pi-issy2" || reply.Pis[0].Unknown || reply.Pis[0].Stale {
		t.Fatalf("Pi publiés : %+v", reply.Pis)
	}
	list := map[string]HomePiService{}
	for _, service := range reply.Pis[0].Services {
		list[service.Name] = service
	}
	return list
}

func TestHomeRelayServices(t *testing.T) {
	p := newRelayPair(t)
	localApp(t, p.relayed, "services1", "site-web", services.AccessPublic)
	localApp(t, p.relayed, "membres", "site-web", services.AccessUsers)
	localApp(t, p.relayed, "maison", "site-web", services.AccessHome)
	localApp(t, p.relayed, "outils", "site-web", services.AccessAdmins)
	if response := p.join(p.code(t).Code); response.Code != http.StatusOK {
		t.Fatalf("jumelage : %d %s", response.Code, response.Body.String())
	}

	if response := p.entry.do(http.MethodGet, "/pi-appliance/api/home-relay/services", "", "", nil); response.Code != http.StatusUnauthorized {
		t.Fatalf("sans compte : %d %s", response.Code, response.Body.String())
	}
	admin := homePiServices(t, p, false, p.entryAdmin)
	if len(admin) != 4 || admin["services1"].Address != "https://services1-salon.local/" || admin["services1"].Account || !admin["membres"].Account || !admin["outils"].Account {
		t.Fatalf("administrateur à la maison : %+v", admin)
	}

	token := p.entry.invite(t, p.entryAdmin, `{"name": "paul", "email": "paul@example.org", "role": "user"}`)
	accept := p.entry.do(http.MethodPost, "/pi-appliance/api/invitation", "application/json", `{"token": "`+token+`", "password": "huit car"}`, nil)
	if accept.Code != http.StatusOK {
		t.Fatalf("invitation : %d %s", accept.Code, accept.Body.String())
	}
	paul := sessionCookie(t, accept)
	if home := homePiServices(t, p, false, paul); len(home) != 3 || home["outils"].Name != "" || home["maison"].Address != "https://maison-salon.local/" {
		t.Fatalf("utilisateur à la maison : %+v", home)
	}

	if err := os.WriteFile(p.entryConfig.InternetFile, []byte(`{"enabled": true, "domain": "issy.moulard.org"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if outside := homePiServices(t, p, true, paul); len(outside) != 1 || outside["services1"].Address != "https://services1.pi-issy2.issy.moulard.org/" ||
		outside["services1"].Internet != outside["services1"].Address || outside["services1"].Home != "https://services1-salon.local/" {
		t.Fatalf("utilisateur depuis internet, console de pi-issy2 fermée : %+v", outside)
	}

	if err := os.WriteFile(p.relayedConfig.InternetFile, []byte(`{"enabled": true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	localApp(t, p.relayed, "nouveau", "site-web", services.AccessPublic)
	relayed := &console{Config: p.relayedConfig}
	relayed.refreshEntry(context.Background())
	outside := homePiServices(t, p, true, paul)
	if len(outside) != 3 || outside["nouveau"].Address != "https://nouveau.pi-issy2.issy.moulard.org/" || !outside["membres"].Account || outside["maison"].Name != "" {
		t.Fatalf("après le suivi, console de pi-issy2 ouverte : %+v", outside)
	}

	entry := &console{Config: p.entryConfig}
	state := entry.relayState()
	state.Pis[0].Services = []relayService{
		{Name: "piege", App: "x", Access: services.AccessPublic, Address: "piege-salon.local", Internet: "javascript:alert(1)"},
		{Name: "maison2", App: "x", Access: services.AccessHome, Address: "maison2-salon.local", Internet: "https://maison2.example.org/"},
		{Name: "../x", App: "x", Access: services.AccessPublic, Address: "x-salon.local"},
	}
	state.Pis[0].LastSeen = time.Now().Add(-3 * time.Hour)
	if err := entry.saveRelayState(state); err != nil {
		t.Fatal(err)
	}
	response := p.entry.fromOutside(http.MethodGet, "/pi-appliance/api/home-relay/services", "", paul)
	reply := decode[struct {
		Pis []HomePiServices `json:"pis"`
	}](t, response)
	if len(reply.Pis) != 1 || !reply.Pis[0].Stale || len(reply.Pis[0].Services) != 0 {
		t.Fatalf("liste piégée, Pi silencieux : %+v", reply.Pis)
	}

	state.Pis[0].Services = nil
	if err := entry.saveRelayState(state); err != nil {
		t.Fatal(err)
	}
	reply = decode[struct {
		Pis []HomePiServices `json:"pis"`
	}](t, p.entry.do(http.MethodGet, "/pi-appliance/api/home-relay/services", "", "", paul))
	if len(reply.Pis) != 1 || !reply.Pis[0].Unknown {
		t.Fatalf("Pi d'une version sans liste : %+v", reply.Pis)
	}
}
