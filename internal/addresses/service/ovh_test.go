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
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeOVH : zone en mémoire derrière l'API OVH, qui vérifie chaque signature.
type fakeOVH struct {
	t        *testing.T
	creds    Credentials
	server   *httptest.Server
	clock    int64 // heure d'OVH
	mu       sync.Mutex
	next     int64
	records  map[int64]ovhRecord
	dyn      map[int64]dynHostRecord
	logins   map[string]string
	refresh  int
	timeHits int
	nic      []string

	recordsForbidden bool // clé limitée à dynHost/* et refresh
	noWildcard       bool // DynHost « * » refusé
}

type ovhRecord struct {
	ID        int64  `json:"id,omitempty"`
	FieldType string `json:"fieldType,omitempty"`
	SubDomain string `json:"subDomain,omitempty"`
	Target    string `json:"target"`
	TTL       int    `json:"ttl"`
}

func newFakeOVH(t *testing.T) *fakeOVH {
	f := &fakeOVH{t: t, creds: Credentials{ApplicationKey: "ak", ApplicationSecret: "as", ConsumerKey: "ck"}, clock: 1_800_000_000, next: 1, records: map[int64]ovhRecord{}, dyn: map[int64]dynHostRecord{}, logins: map[string]string{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeOVH) add(fieldType, sub, target string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.records[f.next] = ovhRecord{ID: f.next, FieldType: fieldType, SubDomain: sub, Target: target, TTL: 3600}
	f.next++
}

// find : enregistrements de ce sous-domaine, par type.
func (f *fakeOVH) find(sub string) map[string][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	found := map[string][]string{}
	for _, r := range f.records {
		if r.SubDomain == sub {
			found[r.FieldType] = append(found[r.FieldType], r.Target)
		}
	}
	return found
}

// dynIP : adresse de l'entrée DynHost de ce sous-domaine, vide si absente.
func (f *fakeOVH) dynIP(sub string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.dyn {
		if r.SubDomain == sub {
			return r.IP
		}
	}
	return ""
}

func (f *fakeOVH) serveNic(w http.ResponseWriter, r *http.Request) {
	user, password, _ := r.BasicAuth()
	query := r.URL.Query()
	if want, ok := f.logins[user]; !ok || want != password || query.Get("system") != "dyndns" {
		f.nic = append(f.nic, "badauth")
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, "badauth")
		return
	}
	sub, _ := strings.CutSuffix(query.Get("hostname"), ".pi-appliance.com")
	for id, record := range f.dyn {
		if record.SubDomain == sub {
			answer := "nochg"
			if record.IP != query.Get("myip") {
				answer = "good"
			}
			record.IP = query.Get("myip")
			f.dyn[id] = record
			f.nic = append(f.nic, answer)
			io.WriteString(w, answer+" "+record.IP)
			return
		}
	}
	f.nic = append(f.nic, "nohost")
	io.WriteString(w, "nohost")
}

func (f *fakeOVH) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.URL.Path == "/nic/update" {
		f.serveNic(w, r)
		return
	}
	if r.URL.Path == "/1.0/auth/time" {
		f.timeHits++
		io.WriteString(w, strconv.FormatInt(f.clock, 10))
		return
	}
	body, _ := io.ReadAll(r.Body)
	timestamp, _ := strconv.ParseInt(r.Header.Get("X-Ovh-Timestamp"), 10, 64)
	want := ovhSignature(f.creds.ApplicationSecret, f.creds.ConsumerKey, r.Method, f.server.URL+r.URL.RequestURI(), string(body), timestamp)
	if r.Header.Get("X-Ovh-Application") != "ak" || r.Header.Get("X-Ovh-Consumer") != "ck" || r.Header.Get("X-Ovh-Signature") != want || timestamp < f.clock-5 || timestamp > f.clock+5 {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `{"message":"Invalid signature"}`)
		return
	}
	const base = "/1.0/domain/zone/pi-appliance.com/"
	path, found := strings.CutPrefix(r.URL.Path, base)
	if !found {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if f.recordsForbidden && (path == "record" || strings.HasPrefix(path, "record/")) {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `{"message":"This call has not been granted"}`)
		return
	}
	switch {
	case r.Method == http.MethodPost && path == "refresh":
		f.refresh++
	case r.Method == http.MethodGet && path == "dynHost/login":
		logins := []string{}
		for login := range f.logins {
			logins = append(logins, login)
		}
		json.NewEncoder(w).Encode(logins)
	case r.Method == http.MethodPost && path == "dynHost/login":
		var login struct{ LoginSuffix, Password, SubDomain string }
		json.Unmarshal(body, &login)
		if login.SubDomain != "*" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.logins["pi-appliance.com-"+login.LoginSuffix] = login.Password
	case r.Method == http.MethodPost && strings.HasPrefix(path, "dynHost/login/") && strings.HasSuffix(path, "/changePassword"):
		var change struct{ Password string }
		json.Unmarshal(body, &change)
		f.logins[strings.TrimSuffix(strings.TrimPrefix(path, "dynHost/login/"), "/changePassword")] = change.Password
	case r.Method == http.MethodGet && path == "dynHost/record":
		ids := []int64{}
		for id, record := range f.dyn {
			if record.SubDomain == r.URL.Query().Get("subDomain") {
				ids = append(ids, id)
			}
		}
		json.NewEncoder(w).Encode(ids)
	case r.Method == http.MethodPost && path == "dynHost/record":
		var record dynHostRecord
		json.Unmarshal(body, &record)
		if f.noWildcard && strings.HasPrefix(record.SubDomain, "*") {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"message":"Invalid subDomain"}`)
			return
		}
		record.ID = f.next
		f.dyn[f.next] = record
		f.next++
		json.NewEncoder(w).Encode(record)
	case strings.HasPrefix(path, "dynHost/record/"):
		id, _ := strconv.ParseInt(strings.TrimPrefix(path, "dynHost/record/"), 10, 64)
		record, ok := f.dyn[id]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"message":"not found"}`)
			return
		}
		switch r.Method {
		case http.MethodPut:
			var change dynHostRecord
			json.Unmarshal(body, &change)
			record.IP = change.IP
			f.dyn[id] = record
		case http.MethodDelete:
			delete(f.dyn, id)
		}
	case r.Method == http.MethodGet && path == "record":
		ids := []int64{}
		for id, record := range f.records {
			if record.FieldType == r.URL.Query().Get("fieldType") && record.SubDomain == r.URL.Query().Get("subDomain") {
				ids = append(ids, id)
			}
		}
		json.NewEncoder(w).Encode(ids)
	case r.Method == http.MethodPost && path == "record":
		var record ovhRecord
		json.Unmarshal(body, &record)
		record.ID = f.next
		f.records[f.next] = record
		f.next++
		json.NewEncoder(w).Encode(record)
	case strings.HasPrefix(path, "record/"):
		id, _ := strconv.ParseInt(strings.TrimPrefix(path, "record/"), 10, 64)
		record, ok := f.records[id]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"message":"not found"}`)
			return
		}
		switch r.Method {
		case http.MethodPut:
			var change ovhRecord
			json.Unmarshal(body, &change)
			record.Target, record.TTL = change.Target, change.TTL
			f.records[id] = record
		case http.MethodDelete:
			delete(f.records, id)
		}
	default:
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"message":"unexpected"}`)
	}
}

func TestOVHSignature(t *testing.T) {
	// Forme donnée par OVH : "$1$" + SHA-1 de AS+CK+méthode+URL+corps+horodatage, séparés par « + ».
	sum := sha1.Sum([]byte("as+ck+POST+https://eu.api.ovh.com/1.0/domain/zone/pi-appliance.com/refresh++1800000000"))
	want := "$1$" + hex.EncodeToString(sum[:])
	if got := ovhSignature("as", "ck", "POST", "https://eu.api.ovh.com/1.0/domain/zone/pi-appliance.com/refresh", "", 1800000000); got != want {
		t.Fatalf("signature %q, attendu %q", got, want)
	}
}

func TestOVHSetReplaceRemove(t *testing.T) {
	fake := newFakeOVH(t)
	// Anciens enregistrements d'une adresse réservée avant DynHost, et une autre adresse à ne pas toucher.
	fake.add("A", "ancien", "90.5.5.5")
	fake.add("CNAME", "*.ancien", "ancien.pi-appliance.com.")
	fake.add("A", "voisin", "90.9.9.9")
	var logged []string
	ovh := &OVH{Zone: "pi-appliance.com", Credentials: fake.creds, Endpoint: fake.server.URL + "/1.0", DynHostEndpoint: fake.server.URL + "/nic/update",
		Now: func() time.Time { return time.Unix(1_700_000_000, 0) }, Logf: func(format string, args ...any) { logged = append(logged, fmt.Sprintf(format, args...)) }}
	ctx := context.Background()
	both := func(sub, ip string) {
		t.Helper()
		if fake.dynIP(sub) != ip || fake.dynIP("*."+sub) != ip || len(fake.find(sub)) != 0 || len(fake.find("*."+sub)) != 0 {
			t.Fatalf("%s : DynHost %q / %q, enregistrements %v / %v", sub, fake.dynIP(sub), fake.dynIP("*."+sub), fake.find(sub), fake.find("*."+sub))
		}
	}

	// Nom nouveau : identifiant DynHost des tours créé, les deux entrées DynHost écrites par l'API.
	if err := ovh.Set(ctx, "maison.pi-appliance.com", "90.1.1.1"); err != nil {
		t.Fatal(err)
	}
	both("maison", "90.1.1.1")
	if fake.logins["pi-appliance.com-tours"] != ovh.dynPassword() {
		t.Fatalf("identifiant : %v", fake.logins)
	}
	// L'horloge du Pi est décalée de 100 000 000 s : l'heure d'OVH sert, lue une fois.
	if fake.timeHits != 1 || fake.refresh != 1 {
		t.Fatalf("heure lue %d fois, zone rafraîchie %d fois", fake.timeHits, fake.refresh)
	}

	// Nouvelle adresse : par DynHost seulement, sans l'API.
	if err := ovh.Set(ctx, "maison.pi-appliance.com", "90.1.1.2"); err != nil {
		t.Fatal(err)
	}
	both("maison", "90.1.1.2")
	if fake.refresh != 1 || fake.nic[len(fake.nic)-1] != "good" {
		t.Fatalf("mise à jour : refresh %d, nic %v", fake.refresh, fake.nic)
	}

	// Adresse réservée avant DynHost : ses A et CNAME deviennent des entrées DynHost.
	if err := ovh.Set(ctx, "ancien.pi-appliance.com", "90.5.5.6"); err != nil {
		t.Fatal(err)
	}
	both("ancien", "90.5.5.6")

	// Mot de passe changé par ailleurs : la tour remet le sien.
	fake.logins["pi-appliance.com-tours"] = "autre"
	if err := ovh.Set(ctx, "maison.pi-appliance.com", "90.1.1.3"); err != nil {
		t.Fatal(err)
	}
	both("maison", "90.1.1.3")
	if fake.logins["pi-appliance.com-tours"] != ovh.dynPassword() || len(fake.logins) != 1 {
		t.Fatalf("mot de passe remis : %v", fake.logins)
	}

	// Clé limitée à dynHost/* et refresh : la réservation marche.
	fake.recordsForbidden = true
	if err := ovh.Set(ctx, "limite.pi-appliance.com", "90.2.2.2"); err != nil {
		t.Fatal(err)
	}
	both("limite", "90.2.2.2")
	if err := ovh.Remove(ctx, "limite.pi-appliance.com"); err != nil || fake.dynIP("limite") != "" || fake.dynIP("*.limite") != "" {
		t.Fatalf("libération avec la clé limitée : %v, %v", err, fake.dyn)
	}
	fake.recordsForbidden = false

	// DynHost « * » refusé par OVH : le nom est réservé quand même, le refus journalisé.
	fake.noWildcard = true
	if err := ovh.Set(ctx, "seul.pi-appliance.com", "90.3.3.3"); err != nil {
		t.Fatal(err)
	}
	if fake.dynIP("seul") != "90.3.3.3" || len(logged) != 1 || !strings.Contains(logged[0], "*.seul.pi-appliance.com") {
		t.Fatalf("sans *.seul : %v %v", fake.dyn, logged)
	}
	fake.noWildcard = false

	// Libération : les deux entrées retirées ; une deuxième fois, pas d'erreur.
	if err := ovh.Remove(ctx, "maison.pi-appliance.com"); err != nil {
		t.Fatal(err)
	}
	if err := ovh.Remove(ctx, "maison.pi-appliance.com"); err != nil {
		t.Fatal(err)
	}
	if fake.dynIP("maison") != "" || fake.dynIP("*.maison") != "" || len(fake.find("voisin")["A"]) != 1 || fake.dynIP("ancien") == "" {
		t.Fatalf("après libération : %v %v", fake.dyn, fake.records)
	}

	// Enregistrement déjà retiré par l'autre tour de contrôle (TODO-3.23) : pas d'erreur.
	if err := ovh.deleteRecord(ctx, 9999); err != nil {
		t.Fatalf("retrait déjà fait : %v", err)
	}

	// Mauvaises clés : refus d'OVH remonté, sans la clé dans le message.
	ovh.Credentials.ApplicationSecret = "faux"
	err := ovh.Set(ctx, "maison.pi-appliance.com", "90.1.1.1")
	if refused, ok := err.(*OVHError); !ok || refused.Status != http.StatusForbidden || strings.Contains(err.Error(), "faux") {
		t.Fatalf("refus : %v", err)
	}
	if err := ovh.Set(ctx, "autre.example.org", "90.1.1.1"); err == nil {
		t.Fatal("nom hors de la zone accepté")
	}
}

func TestLoadCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ovh")
	os.WriteFile(path, []byte("# clés OVH\nOVH_Application_key=A\nOVH_Application_secret = \"B\"\nOVH_Consumer_Key=C\n"), 0o600)
	if c, err := LoadCredentials(path); err != nil || c.ApplicationKey != "A" || c.ApplicationSecret != "B" || c.ConsumerKey != "C" {
		t.Fatalf("%+v %v", c, err)
	}
	os.WriteFile(path, []byte("OVH_Application_key=A\n"), 0o600)
	if _, err := LoadCredentials(path); err == nil {
		t.Fatal("clés incomplètes acceptées")
	}
}
