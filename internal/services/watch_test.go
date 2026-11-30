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
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// watchRunner : Docker simulé dont « compose ps » et « inspect » (nombre de
// redémarrages) changent d'un relevé à l'autre ; le dernier relevé se répète.
type watchRunner struct {
	fakeRunner
	ps       []string
	restarts []string
	psCalls  int
	inspects int
}

func (w *watchRunner) Run(ctx context.Context, dir string, args ...string) ([]byte, error) {
	output, err := w.fakeRunner.Run(ctx, dir, args...)
	call := strings.Join(args, " ")
	switch {
	case strings.Contains(call, " ps --all --format json"):
		w.psCalls++
		return []byte(pick(w.ps, w.psCalls)), nil
	case args[0] == "inspect" && strings.Contains(call, "RestartCount"):
		w.inspects++
		return []byte(pick(w.restarts, w.inspects)), nil
	}
	return output, err
}

func pick(list []string, call int) string {
	if len(list) == 0 {
		return ""
	}
	return list[min(call, len(list))-1]
}

const (
	webUp   = `{"Name":"pi-cloud-web-1","Service":"web","State":"running","Health":"","ExitCode":0}`
	dbUp    = `{"Name":"pi-cloud-db-1","Service":"db","State":"running","Health":"healthy","ExitCode":0}`
	initOK  = `{"Name":"pi-cloud-init-1","Service":"init","State":"exited","Health":"","ExitCode":0}`
	webLoop = `{"Name":"pi-cloud-web-1","Service":"web","State":"restarting","Health":"","ExitCode":1}`
)

func TestCheckStarted(t *testing.T) {
	cases := map[string]struct {
		ps, restarts []string
		want         string
	}{
		"tout en marche":                {ps: []string{webUp + "\n" + dbUp + "\n" + initOK}, restarts: []string{"/pi-cloud-web-1 0\n/pi-cloud-db-1 0\n/pi-cloud-init-1 0"}},
		"un seul redémarrage admis":     {ps: []string{webUp}, restarts: []string{"/pi-cloud-web-1 0", "/pi-cloud-web-1 1"}},
		"redémarrages comptés":          {ps: []string{webUp}, restarts: []string{"/pi-cloud-web-1 0", "/pi-cloud-web-1 1", "/pi-cloud-web-1 3"}, want: "« web » redémarre en boucle (3 redémarrages"},
		"en train de redémarrer":        {ps: []string{webUp, webLoop}, want: "« web » redémarre en boucle"},
		"arrêté sur une erreur":         {ps: []string{`{"Name":"pi-cloud-web-1","Service":"web","State":"exited","ExitCode":137}`}, want: "« web » s'est arrêté sur une erreur (code 137)"},
		"contrôle de santé raté":        {ps: []string{dbUp + "\n" + `{"Name":"pi-cloud-web-1","Service":"web","State":"running","Health":"unhealthy"}`}, want: "« web » tourne mais échoue à son contrôle de santé"},
		"tableau JSON (ancien Compose)": {ps: []string{"[" + webUp + "," + webLoop + "]"}, want: "redémarre en boucle"},
		"aucun conteneur listé":         {},
		"réponse illisible":             {ps: []string{"{pas du json"}},
	}
	for label, c := range cases {
		t.Run(label, func(t *testing.T) {
			m := installed(t, &watchRunner{ps: c.ps, restarts: c.restarts})
			m.StartupWatch = 50 * time.Millisecond
			err := m.checkStarted(context.Background(), "cloud")
			if c.want == "" && err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Fatalf("erreur %v, attendu %q", err, c.want)
			}
		})
	}
}

// Sans durée d'observation, un seul relevé : pas d'attente.
func TestCheckStartedOneLook(t *testing.T) {
	runner := &watchRunner{ps: []string{webUp}}
	m := installed(t, runner)
	runner.psCalls = 0
	start := time.Now()
	if err := m.checkStarted(context.Background(), "cloud"); err != nil || runner.psCalls != 1 || time.Since(start) > time.Second {
		t.Fatalf("erreur %v, %d relevés", err, runner.psCalls)
	}
}

// Le problème du TODO-2.76 : « up --wait » réussit, mais un conteneur repart
// en boucle ; l'installation doit échouer, service arrêté, sans instance.json.
func TestInstallRefusesRestartLoop(t *testing.T) {
	runner := &watchRunner{ps: []string{webUp}, restarts: []string{"/pi-cloud-web-1 0", "/pi-cloud-web-1 2"}}
	m := &Manager{Dir: t.TempDir(), Domain: "maison.example.org", Runner: runner, StartupWatch: 50 * time.Millisecond}
	_, err := m.Install(context.Background(), nextcloud(t), "cloud", nil)
	if err == nil || !strings.Contains(err.Error(), "n'a pas pu démarrer") || !strings.Contains(err.Error(), "redémarre en boucle") {
		t.Fatalf("installation : %v", err)
	}
	if !runner.called("--file pi-appliance.override.json down") {
		t.Fatalf("service pas arrêté : %v", runner.calls)
	}
	if _, err := os.Stat(filepath.Join(m.serviceDir("cloud"), stateName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("instance.json écrit malgré l'échec : %v", err)
	}
	progress, _ := m.InstallProgress("cloud")
	if progress.Step != StepCheck || !strings.Contains(progress.Error, "redémarre en boucle") {
		t.Fatalf("avancement %+v", progress)
	}
}

func TestControlStartRefusesRestartLoop(t *testing.T) {
	m := installed(t, &watchRunner{ps: []string{webLoop}})
	if err := m.Control(context.Background(), "cloud", Start); err == nil || !strings.Contains(err.Error(), "redémarre en boucle") {
		t.Fatalf("démarrage : %v", err)
	}
	if err := m.Control(context.Background(), "cloud", Stop); err != nil {
		t.Fatalf("arrêt : %v", err)
	}
}
