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
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/gmoulard/pi-appliance/marketplace"
)

// Temps de chargement (TODO-0.10, demande de l'utilisateur du 2026-12-07) :
// chaque page de la console s'ouvre en moins de 2 secondes dans un vrai
// navigateur (Chromium sans fenêtre), cache vide, processeur ralenti comme
// celui d'un téléphone. Le workflow « Image » exige ce test avant toute
// publication (LoadTimeEnv=1) ; ailleurs, sans navigateur, il est sauté.
const (
	pageLoadLimit = 2 * time.Second
	// LoadTimeEnv : « 1 » rend le navigateur obligatoire.
	LoadTimeEnv = "PI_APPLIANCE_LOAD_TIME"
	// cpuSlowdown : processeur 4 fois plus lent (téléphone d'entrée de gamme).
	cpuSlowdown = 4
	// quietPeriod : plus aucune demande à la console pendant ce temps : la page a fini.
	quietPeriod = 300 * time.Millisecond
)

// fetchTracker compte les demandes en cours de la page et note la fin de la dernière.
const fetchTracker = `(() => {
  let pending = 0;
  window.__piLastFetch = 0;
  window.__piPending = () => pending;
  const original = window.fetch;
  window.fetch = (...args) => {
    pending += 1;
    return original(...args).finally(() => {
      pending -= 1;
      window.__piLastFetch = performance.now();
    });
  };
})();`

// loadState : temps écoulés depuis le début de la navigation, en millisecondes.
type loadState struct {
	Ready     bool    `json:"ready"`
	Pending   int     `json:"pending"`
	LastFetch float64 `json:"lastFetch"`
	Loaded    float64 `json:"loaded"`
	Now       float64 `json:"now"`
	Shown     string  `json:"shown"`
}

func browserPath() string {
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "chrome", "headless-shell"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

func TestPageLoadTime(t *testing.T) {
	browser := browserPath()
	if browser == "" {
		if os.Getenv(LoadTimeEnv) == "1" {
			t.Fatalf("%s=1 : aucun navigateur Chromium ou Chrome trouvé", LoadTimeEnv)
		}
		t.Skipf("pas de navigateur Chromium ou Chrome : temps de chargement non mesuré (%s=1 l'exige)", LoadTimeEnv)
	}
	f := newFixture(t)
	server := httptest.NewServer(f.handler)
	defer server.Close()

	options := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(browser), chromedp.NoSandbox)
	allocator, cancelAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	defer cancelAllocator()
	root, cancelRoot := chromedp.NewContext(allocator)
	defer cancelRoot()
	if err := chromedp.Run(root); err != nil {
		t.Fatalf("démarrage du navigateur %s : %v", browser, err)
	}

	visible := func(id string) string {
		return fmt.Sprintf(`(() => { const node = document.getElementById(%q); return Boolean(node) && !node.hidden; })()`, id)
	}
	const goPage = `document.querySelector("footer") !== null`
	answered := `document.getElementById("statusDot").className === "dot ok"`
	type pageCase struct {
		name, path, ready string
		signedIn          bool
	}
	measure := func(c pageCase, cookie *http.Cookie) {
		t.Helper()
		tab, cancelTab := chromedp.NewContext(root)
		defer cancelTab()
		ctx, cancel := context.WithTimeout(tab, 20*time.Second)
		defer cancel()
		actions := []chromedp.Action{
			network.Enable(),
			network.SetCacheDisabled(true),
			emulation.SetCPUThrottlingRate(cpuSlowdown),
			chromedp.ActionFunc(func(ctx context.Context) error {
				_, err := page.AddScriptToEvaluateOnNewDocument(fetchTracker).Do(ctx)
				return err
			}),
		}
		if cookie != nil {
			actions = append(actions, network.SetCookie(cookie.Name, cookie.Value).WithURL(server.URL))
		}
		actions = append(actions, chromedp.Navigate(server.URL+c.path))
		if err := chromedp.Run(ctx, actions...); err != nil {
			t.Errorf("%s : ouverture : %v", c.name, err)
			return
		}
		script := fmt.Sprintf(`({
  ready: document.readyState === "complete" && Boolean(%s),
  pending: window.__piPending ? window.__piPending() : 0,
  lastFetch: window.__piLastFetch || 0,
  loaded: performance.getEntriesByType("navigation")[0].loadEventEnd,
  now: performance.now(),
  shown: [...document.querySelectorAll("main > section")].filter((node) => !node.hidden).map((node) => node.id || node.className).join(" ") + " : " + (document.getElementById("status") || {}).textContent,
})`, c.ready)
		var state loadState
		for {
			if err := chromedp.Run(ctx, chromedp.Evaluate(script, &state)); err != nil {
				t.Errorf("%s : la page ne finit pas de se charger : %v (dernier état %+v)", c.name, err, state)
				return
			}
			if state.Ready && state.Pending == 0 && state.Now-state.LastFetch >= float64(quietPeriod.Milliseconds()) {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		took := time.Duration(max(state.LastFetch, state.Loaded) * float64(time.Millisecond))
		t.Logf("%-40s %5d ms", c.name, took.Milliseconds())
		if took > pageLoadLimit {
			t.Errorf("%s (%s) : chargée en %d ms, plus de %d ms", c.name, c.path, took.Milliseconds(), pageLoadLimit.Milliseconds())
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
