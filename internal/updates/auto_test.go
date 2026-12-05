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

package updates

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// Abonnement aux mises à jour automatiques de pi-appliance (spécification 9.2).

func TestAutoSavedWithChannel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "updates.json")
	checker := &Checker{SettingsFile: path}
	if checker.Auto() {
		t.Fatal("abonné par défaut")
	}
	if err := checker.SetChannel(Beta); err != nil {
		t.Fatal(err)
	}
	if err := checker.SetAuto(true); err != nil {
		t.Fatal(err)
	}
	again := &Checker{SettingsFile: path}
	if err := again.Load(); err != nil {
		t.Fatal(err)
	}
	if !again.Auto() || again.Channel() != Beta {
		t.Fatalf("relu : auto %t, canal %s", again.Auto(), again.Channel())
	}
	if err := again.SetChannel(Stable); err != nil || !again.Auto() {
		t.Fatalf("abonnement perdu en changeant de canal : %t, %v", again.Auto(), err)
	}
	if status := again.Status(context.Background()); !status.Appliance.Auto {
		t.Fatalf("état : %+v", status.Appliance)
	}
	if err := again.SetAuto(false); err != nil {
		t.Fatal(err)
	}
	third := &Checker{SettingsFile: path}
	if err := third.Load(); err != nil || third.Auto() || third.Channel() != Stable {
		t.Fatalf("relu : auto %t, canal %s, %v", third.Auto(), third.Channel(), err)
	}
	if err := (&Checker{}).SetAuto(true); err == nil {
		t.Fatal("abonnement sans fichier de réglages")
	}
}

func TestAutoInstallAfterCheck(t *testing.T) {
	release, client := publishedRelease(t, "")
	checker, script := applianceChecker(t, release, client, twoPackages)
	if script.called("appliance " + filepath.Join(checker.DownloadDir, ArchiveName("v1.1.0")) + " v1.1.0") {
		t.Fatal("installée sans abonnement")
	}
	checker.SettingsFile = filepath.Join(t.TempDir(), "updates.json")
	if err := checker.SetAuto(true); err != nil {
		t.Fatal(err)
	}
	checker.Check(context.Background())
	waitDownload(t, checker)
	if !script.called("appliance " + filepath.Join(checker.DownloadDir, ArchiveName("v1.1.0")) + " v1.1.0") {
		t.Fatalf("abonné, version non installée : %v", script.calls)
	}
}

func TestAutoInstallSkipped(t *testing.T) {
	release, client := publishedRelease(t, "")
	failed := `{"packages": [], "apply": null, "upgrade": {"state": "failed", "version": "v1.1.0", "rolled_back": true}, "reboot_required": false}`
	applying := `{"packages": [], "apply": {"state": "running", "percent": 10}, "upgrade": null, "reboot_required": false}`
	for name, status := range map[string]string{"échec": failed, "système": applying} {
		t.Run(name, func(t *testing.T) {
			checker, _ := applianceChecker(t, release, client, status)
			checker.SettingsFile = filepath.Join(t.TempDir(), "updates.json")
			if err := checker.SetAuto(true); err != nil {
				t.Fatal(err)
			}
			if version := checker.AutoInstall(context.Background()); version != "" {
				t.Fatalf("installée : %s", version)
			}
		})
	}
}

func TestServeAuto(t *testing.T) {
	checker := &Checker{SettingsFile: filepath.Join(t.TempDir(), "updates.json")}
	mux := http.NewServeMux()
	checker.Routes(mux, "/api/updates", func(h http.HandlerFunc) http.HandlerFunc { return h })
	put := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/api/updates/auto", strings.NewReader(body)))
		return w
	}
	if w := put(`{}`); w.Code != http.StatusBadRequest {
		t.Fatalf("sans réglage : %d", w.Code)
	}
	w := put(`{"auto": true}`)
	var reply struct{ Auto bool }
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &reply) != nil || !reply.Auto || !checker.Auto() {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
