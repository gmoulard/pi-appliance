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

package loadtime

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// SiteDirEnv : dossier du site www.pi-appliance.com construit par Jekyll
// (_site) ; sans lui, le test du site est sauté.
const SiteDirEnv = "PI_APPLIANCE_SITE_DIR"

// pagesHandler sert le site comme GitHub Pages : /page sert page.html,
// /dossier/ sert dossier/index.html, une adresse inconnue 404.html.
func pagesHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Join(dir, filepath.FromSlash(path.Clean("/"+r.URL.Path)))
		if _, err := os.Stat(name); err != nil {
			if _, err := os.Stat(name + ".html"); err == nil {
				r.URL.Path += ".html"
			} else if page, err := os.ReadFile(filepath.Join(dir, "404.html")); err == nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write(page)
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}

// Temps de chargement du site (TODO-0.11, demande de l'utilisateur du
// 2026-12-07) : chaque page HTML du site construit s'ouvre en moins de
// 2 secondes, cache vide, processeur ralenti et réseau d'un téléphone en 4G.
// Le workflow « Site » le passe avant de publier le site.
func TestSiteLoadTime(t *testing.T) {
	dir := os.Getenv(SiteDirEnv)
	if dir == "" {
		t.Skipf("%s vide : site non construit, temps de chargement non mesuré", SiteDirEnv)
	}
	browser := Browser()
	if browser == "" {
		if Required() {
			t.Fatalf("%s=1 : aucun navigateur Chromium ou Chrome trouvé", Env)
		}
		t.Skipf("pas de navigateur Chromium ou Chrome : temps de chargement non mesuré (%s=1 l'exige)", Env)
	}
	var pages []string
	err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".html") {
			return err
		}
		rel, err := filepath.Rel(dir, name)
		pages = append(pages, "/"+strings.TrimSuffix(filepath.ToSlash(rel), "index.html"))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) == 0 {
		t.Fatalf("aucune page HTML dans %s", dir)
	}
	slices.Sort(pages)
	server := httptest.NewServer(pagesHandler(dir))
	defer server.Close()
	root, cancel, err := Start(browser)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	slowest := make(map[string]time.Duration, len(pages))
	for _, page := range pages {
		took, err := Measure(root, Page{URL: server.URL + page, Network: Mobile})
		if err != nil {
			t.Errorf("%s : %v", page, err)
			continue
		}
		slowest[page] = took
		if took > Limit {
			t.Errorf("%s : chargée en %d ms, plus de %d ms", page, took.Milliseconds(), Limit.Milliseconds())
		}
	}
	slices.SortFunc(pages, func(a, b string) int { return int(slowest[b] - slowest[a]) })
	for _, page := range pages[:min(10, len(pages))] {
		t.Logf("%5d ms  %s", slowest[page].Milliseconds(), page)
	}
	t.Logf("%d pages mesurées", len(slowest))
}
