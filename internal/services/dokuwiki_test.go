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

package services

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gmoulard/pi-appliance/marketplace"
)

// wikiAccounts : PI_COMPTES_DU_PI posé pour le service « wiki ».
func wikiAccounts(t *testing.T, m *Manager) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(m.Dir, "services", "wiki", overrideName))
	if err != nil {
		t.Fatal(err)
	}
	var generated struct {
		Services map[string]struct {
			Environment map[string]string `json:"environment"`
		} `json:"services"`
	}
	if err := json.Unmarshal(data, &generated); err != nil {
		t.Fatal(err)
	}
	return generated.Services["wiki"].Environment["PI_COMPTES_DU_PI"]
}

// Comptes du Pi dans DokuWiki (TODO-2.97) : seulement derrière la vérification
// d'accès de la console, qui pose Remote-User.
func TestDokuWikiAccounts(t *testing.T) {
	catalog, err := marketplace.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	app, ok := catalog.Get(DokuWikiApp)
	if !ok {
		t.Fatal("DokuWiki absent du catalogue")
	}
	if !strings.Contains(string(app.Compose), "authpiappliance") || !strings.Contains(string(app.Compose), "PI_COMPTES_DU_PI") {
		t.Fatal("manifeste de DokuWiki sans le greffon des comptes du Pi")
	}
	m := manager(t, &fakeRunner{})
	if _, err := m.Install(context.Background(), app, "wiki", nil); err != nil {
		t.Fatal(err)
	}
	if got := wikiAccounts(t, m); got != "true" {
		t.Fatalf("utilisateurs connectés : %q", got)
	}
	for access, want := range map[string]string{AccessPublic: "false", AccessHome: "false", AccessUsers: "true"} {
		if _, err := m.SetAccess(context.Background(), "wiki", access); err != nil {
			t.Fatal(err)
		}
		if got := wikiAccounts(t, m); got != want {
			t.Fatalf("%s : %q, attendu %q", access, got, want)
		}
	}
}
