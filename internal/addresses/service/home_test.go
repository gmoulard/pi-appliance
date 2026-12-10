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

package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gmoulard/pi-appliance/internal/addresses"
	"github.com/gmoulard/pi-appliance/internal/system"
)

func homeText(t *testing.T, f *fixture) string {
	t.Helper()
	response, err := http.Get(f.server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	if response.StatusCode != http.StatusOK || !strings.HasPrefix(response.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("page d'accueil : %d %s", response.StatusCode, response.Header.Get("Content-Type"))
	}
	return string(body)
}

func TestHomeListsNames(t *testing.T) {
	f := newFixture(t)
	if page := homeText(t, f); !strings.Contains(page, "Aucun Pi enregistré") {
		t.Fatalf("registre vide : %s", page)
	}
	ctx := context.Background()
	if _, err := f.appliance(t, "bob", "203.0.113.2", "90.1.1.3").Reserve(ctx, "zebre"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.appliance(t, "alice", "203.0.113.1", "90.1.1.1").Reserve(ctx, "maison"); err != nil {
		t.Fatal(err)
	}
	page := homeText(t, f)
	maison := strings.Index(page, `href="/pi/maison">maison</a>`)
	zebre := strings.Index(page, `href="/pi/zebre">zebre</a>`)
	if !strings.Contains(page, `href="https://maison.pi-appliance.com/">maison.pi-appliance.com</a>`) {
		t.Fatalf("lien de l'adresse : %s", page)
	}
	if maison < 0 || zebre < maison || !strings.Contains(page, "2 Pi enregistrés") || !strings.Contains(page, "20/11/2026") {
		t.Fatalf("liste : %s", page)
	}
	if strings.Contains(page, "90.1.1.") {
		t.Fatalf("adresse IP montrée : %s", page)
	}
	if strings.Contains(page, "<dt>Version</dt>") || !strings.Contains(page, "<dt>Dernier signe de vie</dt><dd>20/11/2026 à 11:00</dd>") || !strings.Contains(page, "<dt>Adresse chez OVH</dt><dd>20/11/2026 à 11:00</dd>") || !strings.Contains(page, "2 en ligne") {
		t.Fatalf("résumé avant l'état : %s", page)
	}

	// Résumé public après l'état envoyé : version, modèle, nombre de services ;
	// ni adresse IP, ni noms des services, ni disques.
	alice := f.appliance(t, "alice", "203.0.113.1", "90.1.1.1")
	alice.Report = func() addresses.PiStatus {
		return addresses.PiStatus{Version: "0.5.12", Model: "Raspberry Pi 4 Model B Rev 1.1",
			Resources: system.Resources{Disk: &system.Gauge{TotalMB: 30000, FreeMB: 20480}},
			Services:  []addresses.ServiceStatus{{Name: "nuage", App: "nextcloud"}, {Name: "blog", App: "wordpress"}}}
	}
	if err := alice.SendStatus(ctx); err != nil {
		t.Fatal(err)
	}
	page = homeText(t, f)
	if !strings.Contains(page, "<dt>Version</dt><dd>0.5.12</dd>\n<dt>Modèle</dt><dd>Raspberry Pi 4 Model B Rev 1.1</dd>\n<dt>Services</dt><dd>2 installés</dd>") || strings.Contains(page, "silencieux") || strings.Contains(page, "<dt>Système</dt>") {
		t.Fatalf("résumé après l'état : %s", page)
	}
	for _, hidden := range []string{"90.1.1.", "nuage", "nextcloud", "Go libres"} {
		if strings.Contains(page, hidden) {
			t.Fatalf("« %s » montré sur la page publique : %s", hidden, page)
		}
	}

	// Plus de 48 heures sans signe de vie : silencieux.
	f.clock.add(49 * time.Hour)
	if page := homeText(t, f); !strings.Contains(page, `<dd class="error">20/11/2026 à 11:00</dd>`) || !strings.Contains(page, `<span class="pill silent">silencieux</span>`) || !strings.Contains(page, "2 silencieux") {
		t.Fatalf("Pi silencieux : %s", page)
	}
}

// piText : page de détail de name, avec le compte user (vide : sans compte).
func piText(t *testing.T, f *fixture, name, user string) (int, string) {
	t.Helper()
	request, _ := http.NewRequest(http.MethodGet, f.server.URL+"/pi/"+name, nil)
	if user != "" {
		request.Header.Set(RemoteUserHeader, user)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	return response.StatusCode, string(body)
}

func TestPiPageStatusAndDynHost(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	alice := f.appliance(t, "alice", "203.0.113.1", "90.1.1.1")
	if _, err := alice.Reserve(ctx, "maison"); err != nil {
		t.Fatal(err)
	}

	// Sans compte connecté : refusé, sans rien du Pi.
	if status, page := piText(t, f, "maison", ""); status != http.StatusUnauthorized || strings.Contains(page, "90.1.1.1") {
		t.Fatalf("sans compte : %d %s", status, page)
	}

	// Avant l'envoi de son état : adresse et DynHost seulement.
	status, page := piText(t, f, "maison", "gmoulard")
	if status != http.StatusOK || !strings.Contains(page, "90.1.1.1") || !strings.Contains(page, "Dernière mise à jour DynHost</th><td>20/11/2026 à 11:00") || !strings.Contains(page, "pas encore envoyé sa configuration") || !strings.Contains(page, "connecté : gmoulard") {
		t.Fatalf("avant l'état : %d %s", status, page)
	}

	// État envoyé par le Pi : gardé, montré, et signe de vie.
	temperature := 48.0
	f.clock.add(time.Hour)
	alice.Report = func() addresses.PiStatus {
		return addresses.PiStatus{Version: "0.5.12", Commit: "0123456789abcdef", Hostname: "pi-issy1", Model: "Raspberry Pi 4 Model B Rev 1.1", System: "Debian GNU/Linux 13 (trixie)",
			Kernel: "6.18.60-v8", BootedAt: time.Date(2026, 11, 19, 8, 0, 0, 0, time.UTC),
			Resources: system.Resources{Disk: &system.Gauge{TotalMB: 30000, FreeMB: 20480}, TemperatureC: &temperature},
			Services:  []addresses.ServiceStatus{{Name: "nextcloud", App: "nextcloud", AppName: "Nextcloud", Access: "users", InstalledAt: time.Date(2026, 11, 19, 9, 0, 0, 0, time.UTC)}}}
	}
	if err := alice.SendStatus(ctx); err != nil {
		t.Fatal(err)
	}
	_, page = piText(t, f, "maison", "gmoulard")
	for _, want := range []string{"0.5.12 (commit 0123456)", "pi-issy1", "Raspberry Pi 4 Model B Rev 1.1", "Debian GNU/Linux 13 (trixie)", "6.18.60-v8",
		"19/11/2026 à 09:00", "20,0 Go libres sur 29,3 Go", "48 °C", "Nextcloud (nextcloud)", "Reçue le</th><td>20/11/2026 à 12:00", "Dernier signe de vie</th><td>20/11/2026 à 12:00"} {
		if !strings.Contains(page, want) {
			t.Fatalf("« %s » absent : %s", want, page)
		}
	}

	// Nouvelle adresse IP refusée par OVH : le refus est montré, la date DynHost reste.
	f.dns.fail = true
	f.clock.add(time.Hour)
	bob := f.appliance(t, "alice", "203.0.113.1", "90.1.1.9")
	if err := bob.Sync(ctx); err == nil {
		t.Fatal("refus d'OVH non remonté")
	}
	_, page = piText(t, f, "maison", "gmoulard")
	if !strings.Contains(page, "Dernier refus d&#39;OVH</th><td class=\"error\">20/11/2026 à 13:00 : panne") || !strings.Contains(page, "DynHost</th><td>20/11/2026 à 11:00") {
		t.Fatalf("refus : %s", page)
	}
	// Accepté ensuite : date DynHost avancée, refus effacé.
	f.dns.fail = false
	f.clock.add(time.Hour)
	if err := bob.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	_, page = piText(t, f, "maison", "gmoulard")
	if strings.Contains(page, "refus d&#39;OVH") || !strings.Contains(page, "DynHost</th><td>20/11/2026 à 14:00") || !strings.Contains(page, "90.1.1.9") {
		t.Fatalf("après le refus : %s", page)
	}

	// Nom inconnu ; état d'un Pi sans adresse ; état trop gros ou sans version.
	if _, page := piText(t, f, "absent", "gmoulard"); !strings.Contains(page, "pas enregistré") {
		t.Fatalf("absent : %s", page)
	}
	carol := f.appliance(t, "carol", "203.0.113.3", "90.1.1.3")
	carol.Report = alice.Report
	refusal(t, carol.SendStatus(ctx), http.StatusNotFound, "aucune adresse")
	alice.Report = func() addresses.PiStatus { return addresses.PiStatus{} }
	refusal(t, alice.SendStatus(ctx), http.StatusBadRequest, "version")
	alice.Report = func() addresses.PiStatus {
		return addresses.PiStatus{Version: "0.5.12", Services: make([]addresses.ServiceStatus, addresses.MaxStatusServices+1)}
	}
	refusal(t, alice.SendStatus(ctx), http.StatusBadRequest, "trop de services")
}
