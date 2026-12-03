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
	"path/filepath"
	"strings"
	"testing"

	"github.com/gmoulard/pi-appliance/internal/auth"
	"github.com/gmoulard/pi-appliance/internal/services"
	"github.com/gmoulard/pi-appliance/internal/system"
	"github.com/gmoulard/pi-appliance/marketplace"
)

// Mémoire libre trop juste (jauge rouge, spécification 6.2) : l'installation
// est à confirmer, puis se fait.
func TestInstallLowMemoryConfirmed(t *testing.T) {
	catalog, err := marketplace.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	accounts, err := auth.Open(filepath.Join(dir, "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{handler: Handler(Config{
		Catalog:  catalog,
		Services: &services.Manager{Dir: dir, Domain: "maison.example.org", Runner: okRunner{}},
		Accounts: accounts,
		Resources: func() system.Resources {
			return system.Resources{Memory: &system.Gauge{TotalMB: 1024, UsedMB: 1000, FreeMB: 24}}
		},
	}), accounts: accounts}
	cookie := f.admin(t)
	response := f.install(`{"app": "dokuwiki"}`, cookie)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), `"code":"memory"`) || !strings.Contains(response.Body.String(), "24 Mo") || !strings.Contains(response.Body.String(), "pas assez de mémoire") {
		t.Fatalf("sans confirmation : code %d : %s", response.Code, response.Body.String())
	}
	if response := f.install(`{"app": "dokuwiki", "confirm_risks": true}`, cookie); response.Code != http.StatusCreated {
		t.Fatalf("confirmée : code %d : %s", response.Code, response.Body.String())
	}
}
