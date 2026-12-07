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
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	// PisEnv : Pi à mesurer, « nom=https://adresse » séparés par des virgules.
	PisEnv = "PI_APPLIANCE_PIS"
	// PerfFileEnv : tableau des performances où ajouter les lignes, relatif à la racine du dépôt.
	PerfFileEnv = "PI_APPLIANCE_PERF_FILE"
)

// piVersion : version de la console du Pi (api/health), ou la raison de l'échec.
func piVersion(base string) (string, error) {
	client := http.Client{Timeout: 10 * time.Second}
	response, err := client.Get(base + "/pi-appliance/api/health")
	if err != nil {
		var unknown x509.UnknownAuthorityError
		if errors.As(err, &unknown) || strings.Contains(err.Error(), "certificate") {
			return "", errors.New("certificat du Pi non reconnu (certificat local auto-signé)")
		}
		return "", fmt.Errorf("Pi injoignable : %v", err)
	}
	defer response.Body.Close()
	var health struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(response.Body).Decode(&health); err != nil {
		return "", fmt.Errorf("réponse illisible : %v", err)
	}
	return health.Version, nil
}

// Temps de chargement sur les vrais Pi (TODO-0.12, demande de l'utilisateur
// du 2026-12-07) : les pages ouvertes sans connexion, dans les mêmes
// conditions que le test avant publication ; chaque passage ajoute ses lignes
// au tableau de PerfFileEnv.
func TestPiLoadTime(t *testing.T) {
	list := os.Getenv(PisEnv)
	if list == "" {
		t.Skipf("%s vide : aucun Pi à mesurer", PisEnv)
	}
	browser := Browser()
	if browser == "" {
		t.Fatal("aucun navigateur Chromium ou Chrome trouvé")
	}
	root, cancel, err := Start(browser)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	const answered = `document.getElementById("statusDot").className === "dot ok"`
	const goPage = `document.querySelector("footer") !== null`
	pages := []struct{ name, path, ready string }{
		{"Connexion", "/pi-appliance/", answered},
		{"Page introuvable", "/pi-appliance/erreur/404", goPage},
	}
	date := time.Now().Format("2006-01-02 15:04")
	var rows []string
	for _, item := range strings.Split(list, ",") {
		name, base, ok := strings.Cut(strings.TrimSpace(item), "=")
		if !ok {
			t.Fatalf("%s : %q n'est pas nom=adresse", PisEnv, item)
		}
		base = strings.TrimSuffix(base, "/")
		version, err := piVersion(base)
		if err != nil {
			t.Logf("%s : %v", name, err)
			rows = append(rows, fmt.Sprintf("| %s | %s | %s | — | — | non mesuré : %v |", date, name, base, err))
			continue
		}
		for _, p := range pages {
			took, err := Measure(root, Page{URL: base + p.path, Ready: p.ready})
			result := fmt.Sprintf("%d ms", took.Milliseconds())
			switch {
			case err != nil:
				result = fmt.Sprintf("échec : %v", err)
				t.Errorf("%s %s : %v", name, p.name, err)
			case took > Limit:
				result += " (plus de 2 s)"
				t.Errorf("%s %s : %d ms, plus de %d ms", name, p.name, took.Milliseconds(), Limit.Milliseconds())
			}
			t.Logf("%-10s %-18s %s", name, p.name, result)
			rows = append(rows, fmt.Sprintf("| %s | %s | %s | %s | %s | %s |", date, name, base, version, p.name, result))
		}
	}
	path := os.Getenv(PerfFileEnv)
	if path == "" {
		return
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join("..", "..", path)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(strings.Join(rows, "\n") + "\n"); err != nil {
		t.Fatal(err)
	}
}
