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

	"github.com/gmoulard/pi-appliance/internal/copies"
	"github.com/gmoulard/pi-appliance/internal/storage"
)

func TestExchange(t *testing.T) {
	fake := &fakeStorage{}
	f := newConfigFixture(t, func(_ string, config *Config) {
		config.Exchange = &storage.Exchange{Runner: fake}
	})
	if response := f.do(http.MethodGet, "/pi-appliance/api/exchange", "", "", nil); response.Code != http.StatusUnauthorized {
		t.Fatalf("sans session : code %d", response.Code)
	}
	cookie := f.admin(t)
	for _, call := range []struct{ path, body string }{
		{"use", `{"partition": "/dev/sda1"}`},
		{"format", `{"disk": "/dev/sda", "erase": true}`},
		{"eject", ""},
		{"forget", ""},
	} {
		if response := f.do(http.MethodPost, "/pi-appliance/api/exchange/"+call.path, "application/json", call.body, cookie); response.Code != http.StatusNoContent {
			t.Fatalf("%s : code %d : %s", call.path, response.Code, response.Body.String())
		}
	}
	if response := f.do(http.MethodPost, "/pi-appliance/api/exchange/format", "application/json", `{"disk": "/dev/sda"}`, cookie); response.Code != http.StatusBadRequest {
		t.Fatalf("formatage sans accord : code %d", response.Code)
	}
	if got := strings.Join(fake.calls, ","); got != "use /dev/sda1,format /dev/sda,eject,forget" {
		t.Fatalf("commandes %s", got)
	}
	fake.fail = true
	if response := f.do(http.MethodPost, "/pi-appliance/api/exchange/use", "application/json", `{"partition": "/dev/sdb1"}`, cookie); response.Code != http.StatusConflict {
		t.Fatalf("refus : code %d", response.Code)
	}
}

func TestExchangeUnavailable(t *testing.T) {
	f := newConfigFixture(t, nil)
	if response := f.do(http.MethodGet, "/pi-appliance/api/exchange", "", "", f.admin(t)); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("code %d", response.Code)
	}
}

func TestCopiesAdminOnly(t *testing.T) {
	f := newConfigFixture(t, func(dir string, config *Config) {
		manager := &copies.Manager{File: filepath.Join(dir, "copies.json"), Hour: 4}
		if err := manager.Load(); err != nil {
			t.Fatal(err)
		}
		config.Copies = manager
	})
	if response := f.do(http.MethodGet, "/pi-appliance/api/copies", "", "", nil); response.Code != http.StatusUnauthorized {
		t.Fatalf("sans session : code %d", response.Code)
	}
	if response := f.do(http.MethodGet, "/pi-appliance/api/copies/browse?path=/", "", "", nil); response.Code != http.StatusUnauthorized {
		t.Fatalf("parcourir sans session : code %d", response.Code)
	}
	cookie := f.admin(t)
	if response := f.do(http.MethodGet, "/pi-appliance/api/copies", "", "", cookie); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"hour":4`) {
		t.Fatalf("code %d : %s", response.Code, response.Body.String())
	}
	if response := f.do(http.MethodPost, "/pi-appliance/api/copies", "application/json", `{"source": "/proc", "destination": "/mnt"}`, cookie); response.Code != http.StatusBadRequest {
		t.Fatalf("dossier du noyau : code %d : %s", response.Code, response.Body.String())
	}
}
