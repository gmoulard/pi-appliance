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
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gmoulard/pi-appliance/internal/loadtime"
	"github.com/gmoulard/pi-appliance/marketplace"
)

// Temps de chargement (TODO-0.10, demande de l'utilisateur du 2026-12-07) :
// chaque page de la console s'ouvre en moins de 2 secondes dans un vrai
// navigateur, cache vide, processeur ralenti comme celui d'un téléphone. Le
// workflow « Image » exige ce test avant toute publication (loadtime.Env=1) ;
// ailleurs, sans navigateur, il est sauté.
func TestPageLoadTime(t *testing.T) {
	browser := loadtime.Browser()
	if browser == "" {
		if loadtime.Required() {
			t.Fatalf("%s=1 : aucun navigateur Chromium ou Chrome trouvé", loadtime.Env)
		}
		t.Skipf("pas de navigateur Chromium ou Chrome : temps de chargement non mesuré (%s=1 l'exige)", loadtime.Env)
	}
	f := newFixture(t)
	server := httptest.NewServer(f.handler)
	defer server.Close()
	root, cancel, err := loadtime.Start(browser)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()

	visible := func(id string) string {
		return fmt.Sprintf(`(() => { const node = document.getElementById(%q); return Boolean(node) && !node.hidden; })()`, id)
	}
	const goPage = `document.querySelector("footer") !== null`
	const answered = `document.getElementById("statusDot").className === "dot ok"`
	type pageCase struct {
		name, path, ready string
		signedIn          bool
	}
	measure := func(c pageCase, cookie *http.Cookie) {
		t.Helper()
		took, err := loadtime.Measure(root, loadtime.Page{URL: server.URL + c.path, Ready: c.ready, Cookie: cookie})
		if err != nil {
			t.Errorf("%s (%s) : %v", c.name, c.path, err)
			return
		}
		t.Logf("%-40s %5d ms", c.name, took.Milliseconds())
		if took > loadtime.Limit {
			t.Errorf("%s (%s) : chargée en %d ms, plus de %d ms", c.name, c.path, took.Milliseconds(), loadtime.Limit.Milliseconds())
		}
	}

	measure(pageCase{name: "Création du compte", path: "/pi-appliance/", ready: visible("auth")}, nil)

	cookie := f.admin(t)
	catalog, err := marketplace.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	app, _ := catalog.Get("site-web")
	if _, err := f.manager.Install(context.Background(), app, "www", nil); err != nil {
		t.Fatal(err)
	}
	for _, c := range []pageCase{
		{name: "Connexion", path: "/pi-appliance/", ready: visible("auth")},
		{name: "Console de l'administrateur", path: "/pi-appliance/", ready: visible("accountSection") + " && " + visible("servicesSection") + " && " + visible("catalogSection"), signedIn: true},
		{name: "Diagnostic", path: "/pi-appliance/diagnostic", ready: answered},
		{name: "Remise à zéro", path: "/pi-appliance/reset-to-factory", ready: visible("factorySection")},
		{name: "Page introuvable", path: "/pi-appliance/erreur/404", ready: goPage},
		{name: "Service indisponible", path: "/pi-appliance/erreur/502", ready: goPage},
	} {
		var sent *http.Cookie
		if c.signedIn {
			sent = cookie
		}
		measure(c, sent)
	}
}
