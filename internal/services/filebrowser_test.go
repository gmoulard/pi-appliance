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
	"slices"
	"strings"
	"testing"
)

// runningRunner : faux Docker dont les services sont en marche.
type runningRunner struct{ fakeRunner }

func (r *runningRunner) Run(ctx context.Context, dir string, args ...string) ([]byte, error) {
	output, err := r.fakeRunner.Run(ctx, dir, args...)
	if slices.Contains(args, "ps") {
		return []byte(`{"Name":"fichiers","Service":"filebrowser","State":"running"}`), nil
	}
	return output, err
}

func fileBrowserService(t *testing.T, m *Manager, name string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(m.serviceDir(name), overrideName))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Services map[string]map[string]any `json:"services"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	return doc.Services["filebrowser"]
}

func siteVolume(m *Manager, site string) string {
	return filepath.Join(m.serviceDir(site), siteDir) + ":/home/filebrowser/data/sites/" + site
}

// FileBrowser Quantum installé après un site : le site est dans sa source
// « Sites », il écrit avec le groupe www-data ; la liste donne le chemin sur
// le Pi et le dossier dans FileBrowser.
func TestFileBrowserInstalledAfterSite(t *testing.T) {
	m := manager(t, &fakeRunner{})
	ctx := context.Background()
	if _, err := m.Install(ctx, builtinApp(t, "jekyll"), "blog", nil); err != nil {
		t.Fatal(err)
	}
	instances, err := m.List()
	if err != nil {
		t.Fatal(err)
	}
	if instances[0].FileBrowserFolder != "" || !filepath.IsAbs(instances[0].SiteDir) || instances[0].SiteDir != filepath.Join(m.serviceDir("blog"), siteDir) {
		t.Fatalf("sans FileBrowser : %+v", instances[0])
	}
	if _, err := m.Install(ctx, builtinApp(t, "filebrowser"), "fichiers", nil); err != nil {
		t.Fatal(err)
	}
	service := fileBrowserService(t, m, "fichiers")
	if got, _ := json.Marshal(service["group_add"]); string(got) != `["33"]` {
		t.Errorf("group_add %s", got)
	}
	if got, _ := json.Marshal(service["volumes"]); string(got) != `["`+strings.ReplaceAll(siteVolume(m, "blog"), `\`, `\`)+`"]` {
		t.Errorf("volumes %s", got)
	}
	instances, err = m.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, instance := range instances {
		if instance.Name == "blog" && instance.FileBrowserFolder != "Sites/blog" {
			t.Errorf("dossier FileBrowser %q", instance.FileBrowserFolder)
		}
		if instance.Name == "fichiers" && (instance.SiteDir != "" || instance.FileBrowserFolder != "") {
			t.Errorf("FileBrowser n'est pas un site : %+v", instance)
		}
	}
}

// Un site installé ou retiré après FileBrowser Quantum : l'override suit et
// FileBrowser en marche est recréé, une fois, pas à chaque passage.
func TestLinkFileBrowser(t *testing.T) {
	runner := &runningRunner{}
	m := &Manager{Dir: t.TempDir(), Domain: "maison.example.org", Runner: runner, MemoryMB: func() int { return 4096 }}
	ctx := context.Background()
	if _, err := m.Install(ctx, builtinApp(t, "filebrowser"), "fichiers", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Install(ctx, builtinApp(t, "site-web"), "vitrine", nil); err != nil {
		t.Fatal(err)
	}
	ups := func() int {
		count := 0
		for _, call := range runner.calls {
			if strings.Contains(call, "pi-fichiers") && strings.HasSuffix(call, "up --detach") {
				count++
			}
		}
		runner.calls = nil
		return count
	}
	ups()
	if err := m.LinkFileBrowser(ctx); err != nil {
		t.Fatal(err)
	}
	if got := ups(); got != 1 {
		t.Errorf("%d redémarrages, attendu 1", got)
	}
	volumes, _ := fileBrowserService(t, m, "fichiers")["volumes"].([]any)
	if len(volumes) != 1 || volumes[0] != siteVolume(m, "vitrine") {
		t.Fatalf("volumes %v", volumes)
	}
	if err := m.LinkFileBrowser(ctx); err != nil {
		t.Fatal(err)
	}
	if got := ups(); got != 0 {
		t.Errorf("%d redémarrages sans changement", got)
	}
	if err := m.Remove(ctx, "vitrine", false); err != nil {
		t.Fatal(err)
	}
	if err := m.LinkFileBrowser(ctx); err != nil {
		t.Fatal(err)
	}
	service := fileBrowserService(t, m, "fichiers")
	if _, ok := service["volumes"]; ok || ups() != 1 {
		t.Errorf("site retiré : %v", service)
	}
	if got, _ := json.Marshal(service["group_add"]); string(got) != `["33"]` {
		t.Errorf("group_add %s", got)
	}
}

// FileBrowser Quantum arrêté : l'override change, il n'est pas démarré.
func TestLinkFileBrowserStopped(t *testing.T) {
	runner := &fakeRunner{}
	m := manager(t, runner)
	ctx := context.Background()
	if _, err := m.Install(ctx, builtinApp(t, "filebrowser"), "fichiers", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Install(ctx, builtinApp(t, "hugo"), "blog", nil); err != nil {
		t.Fatal(err)
	}
	runner.calls = nil
	if err := m.LinkFileBrowser(ctx); err != nil {
		t.Fatal(err)
	}
	if runner.called("up --detach") {
		t.Errorf("FileBrowser arrêté démarré : %v", runner.calls)
	}
	if volumes, _ := fileBrowserService(t, m, "fichiers")["volumes"].([]any); len(volumes) != 1 {
		t.Errorf("volumes %v", volumes)
	}
}
