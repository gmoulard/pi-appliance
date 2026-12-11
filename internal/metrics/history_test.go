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

package metrics

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gmoulard/pi-appliance/internal/system"
)

func value(v float64) *float64 { return &v }

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newHistory(t *testing.T) (*History, *clock) {
	t.Helper()
	c := &clock{t: time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)}
	return &History{Path: filepath.Join(t.TempDir(), "history.json"), Now: c.now}, c
}

func TestRecordAggregatesByHour(t *testing.T) {
	h, c := newHistory(t)
	samples := []Sample{
		{CPUPercent: value(10), MemoryPercent: value(40), TemperatureC: value(45), DiskPercent: value(20), Received: 1 << 20, Sent: 0, Network: true},
		{CPUPercent: value(30), MemoryPercent: value(60), TemperatureC: value(55), DiskPercent: value(21), Received: 3 << 20, Sent: 1 << 20, Network: true},
		{CPUPercent: nil, TemperatureC: value(50), Received: 4 << 20, Sent: 2 << 20, Network: true},
	}
	for _, sample := range samples {
		if err := h.Record(sample); err != nil {
			t.Fatal(err)
		}
		c.t = c.t.Add(10 * time.Minute)
	}
	if _, err := os.Stat(h.Path); err == nil {
		t.Fatal("historique écrit avant la fin de l'heure")
	}
	points := h.Points()
	if len(points) != 1 {
		t.Fatalf("%d points", len(points))
	}
	p := points[0]
	if *p.CPUPercent != 20 || *p.Memory != 50 || *p.TemperatureC != 55 || *p.Disk != 21 || *p.ReceivedMB != 3 || *p.SentMB != 2 {
		t.Fatalf("%+v", p)
	}
	c.t = c.t.Add(time.Hour)
	if err := h.Record(Sample{CPUPercent: value(5)}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(h.Path); err != nil {
		t.Fatal("historique pas écrit à la fin de l'heure")
	}
	if points := h.Points(); len(points) != 2 || points[1].ReceivedMB != nil {
		t.Fatalf("%+v", points)
	}
}

// Alimentation : une heure est marquée si la sous-tension est vue en ce moment
// ou si le bit « depuis le démarrage » passe à vrai entre deux mesures ; ce bit
// déjà vrai à la première mesure ne compte pas (baisse d'avant la console).
func TestUndervoltageByHour(t *testing.T) {
	h, c := newHistory(t)
	hours := [][]*system.Power{
		{{UndervoltageSinceBoot: true}, {UndervoltageSinceBoot: true}},
		{nil, nil},
		{{}, {}},
		{{}, {UndervoltageSinceBoot: true}},
		{{UndervoltageSinceBoot: true}, {UndervoltageNow: true, UndervoltageSinceBoot: true}},
		{{UndervoltageSinceBoot: true}},
	}
	for _, powers := range hours {
		for _, power := range powers {
			if err := h.Record(Sample{Power: power}); err != nil {
				t.Fatal(err)
			}
			c.t = c.t.Add(20 * time.Minute)
		}
		c.t = c.t.Truncate(time.Hour).Add(time.Hour)
	}
	var got []string
	for _, point := range h.Points() {
		switch {
		case point.Undervoltage == nil:
			got = append(got, "?")
		case *point.Undervoltage:
			got = append(got, "faible")
		default:
			got = append(got, "ok")
		}
	}
	want := []string{"ok", "?", "ok", "faible", "faible", "ok"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("%v, attendu %v", got, want)
	}
}

func TestCounterReset(t *testing.T) {
	h, _ := newHistory(t)
	h.Record(Sample{Received: 5 << 20, Sent: 5 << 20, Network: true})
	h.Record(Sample{Received: 1 << 20, Sent: 2 << 20, Network: true})
	if p := h.Points()[0]; *p.ReceivedMB != 1 || *p.SentMB != 2 {
		t.Fatalf("%+v", p)
	}
}

func TestSaveLoadAndPrune(t *testing.T) {
	h, c := newHistory(t)
	for range 40 * 24 {
		h.Record(Sample{CPUPercent: value(1)})
		c.t = c.t.Add(time.Hour)
	}
	h.Record(Sample{CPUPercent: value(3)})
	if err := h.Save(); err != nil {
		t.Fatal(err)
	}
	loaded := &History{Path: h.Path, Now: c.now}
	if err := loaded.Load(); err != nil {
		t.Fatal(err)
	}
	points := loaded.Points()
	if len(points) != 30*24 {
		t.Fatalf("%d points gardés, %d attendus", len(points), 30*24)
	}
	if last := points[len(points)-1]; !last.Time.Equal(c.t) || *last.CPUPercent != 3 {
		t.Fatalf("heure en cours perdue : %+v", last)
	}
	// L'heure en cours reprend après un redémarrage de la console.
	loaded.Record(Sample{CPUPercent: value(5)})
	if last := loaded.Points()[len(loaded.Points())-1]; *last.CPUPercent != 4 {
		t.Fatalf("%+v", last)
	}
}

func TestLoadMissing(t *testing.T) {
	h, _ := newHistory(t)
	if err := h.Load(); err != nil || len(h.Points()) != 0 {
		t.Fatal(err)
	}
}

func TestRunSavesOnStop(t *testing.T) {
	h, _ := newHistory(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		h.Run(ctx, time.Hour, func() Sample { return Sample{CPUPercent: value(7)} }, t.Logf)
		close(done)
	}()
	for len(h.Points()) == 0 {
		time.Sleep(time.Millisecond)
	}
	cancel()
	<-done
	if _, err := os.Stat(h.Path); err != nil {
		t.Fatal("historique pas écrit à l'arrêt")
	}
}

func TestClear(t *testing.T) {
	h, c := newHistory(t)
	for range 3 {
		if err := h.Record(Sample{CPUPercent: value(10), Received: 1 << 20, Network: true}); err != nil {
			t.Fatal(err)
		}
		c.t = c.t.Add(time.Hour)
	}
	if _, err := os.Stat(h.Path); err != nil {
		t.Fatal(err)
	}
	if err := h.Clear(); err != nil {
		t.Fatal(err)
	}
	if points := h.Points(); len(points) != 0 {
		t.Fatalf("%d points", len(points))
	}
	if _, err := os.Stat(h.Path); !os.IsNotExist(err) {
		t.Fatalf("fichier gardé : %v", err)
	}
	if err := h.Clear(); err != nil {
		t.Fatalf("deuxième effacement : %v", err)
	}
	reloaded := &History{Path: h.Path, Now: c.now}
	if err := reloaded.Load(); err != nil || len(reloaded.Points()) != 0 {
		t.Fatalf("%v %d", err, len(reloaded.Points()))
	}
}
