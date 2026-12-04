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
	maison := strings.Index(page, `href="https://maison.pi-appliance.com/">maison</a>`)
	zebre := strings.Index(page, `href="https://zebre.pi-appliance.com/">zebre</a>`)
	if maison < 0 || zebre < maison || !strings.Contains(page, "2 Pi enregistrés") || !strings.Contains(page, "20/11/2026") {
		t.Fatalf("liste : %s", page)
	}
	if strings.Contains(page, "90.1.1.") {
		t.Fatalf("adresse IP montrée : %s", page)
	}
}
