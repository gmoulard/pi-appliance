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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublicAddress(t *testing.T) {
	domain := ""
	m := &Manager{Domain: "salon.local", PublicDomain: func() string { return domain }}
	www := Instance{Name: "www", Address: "www-salon.local"}
	if got := m.PublicAddress(www); got != "" {
		t.Fatalf("sans adresse réservée : %q", got)
	}
	domain = "Maison.pi-appliance.com."
	if got := m.PublicAddress(www); got != "www.maison.pi-appliance.com" {
		t.Fatalf("adresse : %q", got)
	}
	for _, instance := range []Instance{
		{Name: "vpn", NoWebPage: true},
		{Name: "cockpit", Address: "cockpit-salon.local"},
		// -domain déjà égal à l'adresse réservée : pas de second routeur.
		{Name: "www", Address: "www.maison.pi-appliance.com"},
		{Name: strings.Repeat("a", 64), Address: "x-salon.local"},
	} {
		if got := m.PublicAddress(instance); got != "" {
			t.Errorf("%s : %q", instance.Name, got)
		}
	}
	domain = "salon.local"
	if got := m.PublicAddress(www); got != "" {
		t.Fatalf("domaine local : %q", got)
	}
	if got := (&Manager{}).PublicAddress(www); got != "" {
		t.Fatalf("sans PublicDomain : %q", got)
	}
}

// Nextcloud reçoit l'adresse réservée dans trusted_domains, une fois, et la
// perd à la libération.
func TestNextcloudPublicAddress(t *testing.T) {
	runner := &occRunner{installed: true}
	domain := ""
	m := &Manager{Dir: t.TempDir(), Domain: "salon.local", Runner: runner, PublicDomain: func() string { return domain }}
	instance := Instance{Name: "cloud", App: NextcloudApp, Address: "cloud-salon.local"}
	if err := os.MkdirAll(m.serviceDir("cloud"), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := m.trustPublicAddress(ctx, instance); err != nil || len(runner.occCalls()) != 0 {
		t.Fatalf("sans adresse : %v", err)
	}
	domain = "maison.pi-appliance.com"
	if err := m.trustPublicAddress(ctx, instance); err != nil {
		t.Fatal(err)
	}
	if calls := runner.occCalls(); len(calls) != 1 || calls[0] != "config:system:set trusted_domains 2 --value=cloud.maison.pi-appliance.com" {
		t.Fatalf("ajout : %v", calls)
	}
	if err := m.trustPublicAddress(ctx, instance); err != nil || len(runner.occCalls()) != 0 {
		t.Fatalf("refait sans changement : %v", err)
	}
	domain = ""
	if err := m.trustPublicAddress(ctx, instance); err != nil {
		t.Fatal(err)
	}
	if calls := runner.occCalls(); len(calls) != 1 || calls[0] != "config:system:delete trusted_domains 2" {
		t.Fatalf("retrait : %v", calls)
	}
	if _, err := os.Stat(filepath.Join(m.serviceDir("cloud"), nextcloudPublicMarker)); !os.IsNotExist(err) {
		t.Fatalf("marque restée : %v", err)
	}
}
