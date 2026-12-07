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

// Package loadtime mesure le temps de chargement d'une page dans un vrai
// navigateur (Chromium sans fenêtre, chromedp) : tests des pages de la console
// et du site www.pi-appliance.com, exigés avant chaque mise en production
// (TODO-0.10, TODO-0.11).
package loadtime

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

const (
	// Limit : temps de chargement maximal d'une page.
	Limit = 2 * time.Second
	// Env : « 1 » rend le navigateur obligatoire (workflows « Go », « Image » et « Site »).
	Env = "PI_APPLIANCE_LOAD_TIME"
	// cpuSlowdown : processeur 4 fois plus lent (téléphone d'entrée de gamme).
	cpuSlowdown = 4
	// quietPeriod : plus aucune demande de la page pendant ce temps : elle a fini.
	quietPeriod = 300 * time.Millisecond
	// pageTimeout : au-delà, la page ne finit jamais de se charger.
	pageTimeout = 20 * time.Second
)

// Mobile : réseau d'un téléphone en 4G (40 ms, 9 Mbit/s descendants, 3 montants).
var Mobile = &network.Conditions{Latency: 40, DownloadThroughput: 9e6 / 8, UploadThroughput: 3e6 / 8}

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

// state : temps écoulés depuis le début de la navigation, en millisecondes.
type state struct {
	Ready     bool    `json:"ready"`
	Pending   int     `json:"pending"`
	LastFetch float64 `json:"lastFetch"`
	Loaded    float64 `json:"loaded"`
	Now       float64 `json:"now"`
	Shown     string  `json:"shown"`
}

// Page : une page à mesurer. Ready : expression JavaScript vraie quand la
// page est à l'écran (vide : chargement du document seul). Network : réseau
// simulé (nil : aucun ralentissement, la console sur le réseau de la maison).
type Page struct {
	URL     string
	Ready   string
	Cookie  *http.Cookie
	Network *network.Conditions
}

// Browser : navigateur Chromium ou Chrome trouvé, ou "".
func Browser() string {
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "chrome", "headless-shell"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// Required : le navigateur est exigé (Env=1).
func Required() bool {
	return os.Getenv(Env) == "1"
}

// Start lance le navigateur sans fenêtre.
func Start(browser string) (context.Context, context.CancelFunc, error) {
	options := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(browser), chromedp.NoSandbox)
	allocator, cancelAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	root, cancelRoot := chromedp.NewContext(allocator)
	cancel := func() {
		cancelRoot()
		cancelAllocator()
	}
	if err := chromedp.Run(root); err != nil {
		cancel()
		return nil, nil, fmt.Errorf("démarrage du navigateur %s : %w", browser, err)
	}
	return root, cancel, nil
}

// Measure ouvre la page dans un nouvel onglet, cache vide, processeur ralenti,
// et rend son temps de chargement : fin du document et de ses ressources, ou
// de la dernière demande de la page (fetch) si elle est plus tardive.
func Measure(root context.Context, p Page) (time.Duration, error) {
	tab, cancelTab := chromedp.NewContext(root)
	defer cancelTab()
	ctx, cancel := context.WithTimeout(tab, pageTimeout)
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
	if p.Network != nil {
		actions = append(actions, chromedp.ActionFunc(func(ctx context.Context) error {
			_, err := network.EmulateNetworkConditionsByRule([]*network.Conditions{p.Network}).Do(ctx)
			return err
		}))
	}
	if p.Cookie != nil {
		actions = append(actions, network.SetCookie(p.Cookie.Name, p.Cookie.Value).WithURL(p.URL))
	}
	actions = append(actions, chromedp.Navigate(p.URL))
	if err := chromedp.Run(ctx, actions...); err != nil {
		return 0, fmt.Errorf("ouverture : %w", err)
	}
	ready := p.Ready
	if ready == "" {
		ready = "true"
	}
	script := fmt.Sprintf(`({
  ready: document.readyState === "complete" && Boolean(%s),
  pending: window.__piPending ? window.__piPending() : 0,
  lastFetch: window.__piLastFetch || 0,
  loaded: performance.getEntriesByType("navigation")[0].loadEventEnd,
  now: performance.now(),
  shown: [...document.querySelectorAll("main > section")].filter((node) => !node.hidden).map((node) => node.id || node.className).join(" "),
})`, ready)
	var s state
	for {
		if err := chromedp.Run(ctx, chromedp.Evaluate(script, &s)); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				return 0, fmt.Errorf("la page ne finit pas de se charger en %s (sections à l'écran : %q)", pageTimeout, s.Shown)
			}
			return 0, err
		}
		if s.Ready && s.Pending == 0 && s.Loaded > 0 && s.Now-s.LastFetch >= float64(quietPeriod.Milliseconds()) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	return time.Duration(max(s.LastFetch, s.Loaded) * float64(time.Millisecond)), nil
}
