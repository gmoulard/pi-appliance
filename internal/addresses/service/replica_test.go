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
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gmoulard/pi-appliance/internal/addresses"
)

// towers : deux tours de contrôle (TODO-3.23), même horloge, mêmes clés OVH.
func towers(t *testing.T) (*fixture, *fixture) {
	t.Helper()
	a, b := newFixture(t), newFixture(t)
	b.service.Now = a.clock.Now
	secret := ReplicaSecret(Credentials{ApplicationKey: "k", ApplicationSecret: "s", ConsumerKey: "c"})
	for _, f := range []*fixture{a, b} {
		f.service.Secret = secret
		f.service.Peers = []string{a.server.URL, b.server.URL}
	}
	return a, b
}

func names(f *fixture) map[string]entry {
	f.service.mu.Lock()
	defer f.service.mu.Unlock()
	result := map[string]entry{}
	for name, e := range f.service.data.Names {
		result[name] = *e
	}
	return result
}

func TestReplicaAndFailover(t *testing.T) {
	a, b := towers(t)
	ctx := context.Background()
	client := a.appliance(t, "maison", "203.0.113.10", "93.184.216.34")
	client.URLs = []string{a.server.URL, b.server.URL}
	if _, err := client.Reserve(ctx, "maison"); err != nil {
		t.Fatal(err)
	}
	a.service.push(ctx)
	if got := names(b)["maison"]; got.IP != "93.184.216.34" || got.Key == "" {
		t.Fatalf("registre de l'autre tour : %+v", got)
	}
	if b.dns.get("maison.pi-appliance.com") != "" {
		t.Fatal("adresse réécrite chez OVH par l'autre tour")
	}
	if !a.service.self[a.server.URL] || a.service.self[b.server.URL] {
		t.Fatalf("tour elle-même mal reconnue : %v", a.service.self)
	}

	// Première tour arrêtée : la console passe à l'autre, qui écrit chez OVH.
	a.server.Close()
	a.clock.add(time.Hour)
	client.PublicIP = func(context.Context) (string, error) { return "93.184.216.35", nil }
	if err := client.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	if b.dns.get("maison.pi-appliance.com") != "93.184.216.35" {
		t.Fatal("nouvelle adresse IP non écrite par l'autre tour")
	}
	// Tour relancée : elle rattrape le registre de l'autre.
	a.service.pull(ctx)
	if got := names(a)["maison"]; got.IP != "93.184.216.35" || !got.LastSeen.Equal(a.clock.Now()) {
		t.Fatalf("registre rattrapé : %+v", got)
	}
	if a.dns.get("maison.pi-appliance.com") != "93.184.216.34" {
		t.Fatal("même appliance : rien à réécrire chez OVH")
	}

	// Libération par une tour, recopiée chez l'autre.
	a.clock.add(time.Minute)
	if err := client.Release(ctx); err != nil {
		t.Fatal(err)
	}
	b.service.pull(ctx)
	b.service.push(ctx)
	if _, found := names(b)["maison"]; found {
		t.Fatal("adresse libérée encore réservée")
	}
	if _, found := b.service.data.Released["maison"]; !found {
		t.Fatal("libération non gardée")
	}
}

// Coupure entre les tours : le même nom réservé des deux côtés pour deux
// appliances va à la première réservation, et la tour qui avait l'autre
// réécrit l'adresse chez OVH.
func TestReplicaConflict(t *testing.T) {
	a, b := towers(t)
	ctx := context.Background()
	first := a.appliance(t, "premier", "203.0.113.10", "93.184.216.34")
	if _, err := first.Reserve(ctx, "maison"); err != nil {
		t.Fatal(err)
	}
	a.clock.add(time.Second)
	second := b.appliance(t, "second", "203.0.113.11", "93.184.216.99")
	if _, err := second.Reserve(ctx, "maison"); err != nil {
		t.Fatal(err)
	}
	a.service.pull(ctx)
	b.service.pull(ctx)
	if names(a)["maison"].IP != "93.184.216.34" || names(b)["maison"].IP != "93.184.216.34" {
		t.Fatalf("registres : %+v / %+v", names(a)["maison"], names(b)["maison"])
	}
	if b.dns.get("maison.pi-appliance.com") != "93.184.216.34" {
		t.Fatal("adresse de la première réservation non réécrite chez OVH")
	}
	refusal(t, second.Sync(ctx), http.StatusForbidden, "autre appliance")
}

func TestReplicaRefusals(t *testing.T) {
	a, b := towers(t)
	ctx := context.Background()
	request, _ := http.NewRequest(http.MethodGet, a.server.URL+replicaPath, nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("demande sans signature : %d", response.StatusCode)
	}
	// Autres clés OVH : pas de recopie.
	b.service.Secret = ReplicaSecret(Credentials{ApplicationKey: "k", ApplicationSecret: "autre", ConsumerKey: "c"})
	client := a.appliance(t, "maison", "203.0.113.10", "93.184.216.34")
	if _, err := client.Reserve(ctx, "maison"); err != nil {
		t.Fatal(err)
	}
	a.service.push(ctx)
	if len(names(b)) != 0 {
		t.Fatal("registre accepté avec d'autres clés")
	}
	var logs []string
	a.service.Logf = func(format string, args ...any) { logs = append(logs, format) }
	a.service.pull(ctx)
	a.service.pull(ctx)
	if len(logs) != 0 {
		t.Fatalf("échec déjà journalisé, journalisé encore : %v", logs)
	}
	// Adresse sans signe de vie depuis plus que Expiry : pas reprise.
	stale := registry{Names: map[string]*entry{"vieux": {Key: "cle", IP: "93.184.216.1", Reserved: a.clock.Now().Add(-100 * 24 * time.Hour), LastSeen: a.clock.Now().Add(-addresses.Expiry)}}}
	a.service.Merge(ctx, stale)
	if _, found := names(a)["vieux"]; found {
		t.Fatal("adresse périmée reprise")
	}
}

// Réponse perdue puis même réservation envoyée à l'autre tour : même réponse.
func TestReserveTwice(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	client := f.appliance(t, "maison", "203.0.113.10", "93.184.216.34")
	if _, err := client.Reserve(ctx, "maison"); err != nil {
		t.Fatal(err)
	}
	state, err := client.Reserve(ctx, "maison")
	if err != nil || state.Hostname != "maison.pi-appliance.com" {
		t.Fatalf("deuxième réservation : %+v, %v", state, err)
	}
	if _, err := client.Reserve(ctx, "autre"); err == nil || !strings.Contains(err.Error(), "libérez-la d'abord") {
		t.Fatalf("autre nom : %v", err)
	}
}
