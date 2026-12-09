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

package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// newSettingsPi : faux Pi avec un Docker Compose libre « pgadmin » (conteneurs pgadmin et vpn).
func newSettingsPi(t *testing.T, input string) *fakePi {
	pi := newFakePi(t, input)
	pi.routes = map[string]func(http.ResponseWriter, []byte){
		"GET services": func(w http.ResponseWriter, _ []byte) {
			io.WriteString(w, `{"services": [{"name": "pgadmin", "app": "compose-libre", "access": "users", "internet_address": "https://pi-issy1.pi-appliance.com/pgadmin/"},
				{"name": "notes", "app": "compose-libre", "access": "home", "internet_reason": "home"}]}`)
		},
		"PUT services/pgadmin/access": func(w http.ResponseWriter, body []byte) {
			var request map[string]string
			json.Unmarshal(body, &request)
			io.WriteString(w, `{"name": "pgadmin", "access": "`+request["access"]+`"}`)
		},
		"PUT services/notes/subpath": func(w http.ResponseWriter, _ []byte) { io.WriteString(w, `{"name": "notes"}`) },
		"PUT services/pgadmin/subpath": func(w http.ResponseWriter, _ []byte) {
			io.WriteString(w, `{"name": "pgadmin", "sub_path": true}`)
		},
		"GET services/pgadmin/advanced": func(w http.ResponseWriter, _ []byte) {
			io.WriteString(w, `{"settings": {"service": "pgadmin", "environment": {"TZ": "Europe/Paris", "VIEUX": "1"},
				"ports": [{"host": 5051, "container": 5050, "protocol": "tcp"}, {"host": 5353, "container": 53, "protocol": "udp"}],
				"volumes": [{"source": "donnees", "target": "/var/lib/pgadmin", "read_only": false}]}, "services": ["pgadmin", "vpn"]}`)
		},
		"PUT services/pgadmin/advanced": func(w http.ResponseWriter, body []byte) {
			var request struct {
				Settings struct {
					Volumes []struct {
						Source string `json:"source"`
					} `json:"volumes"`
				} `json:"settings"`
				Confirm bool `json:"confirm_risks"`
			}
			json.Unmarshal(body, &request)
			for _, volume := range request.Settings.Volumes {
				if strings.HasPrefix(volume.Source, "/") && !request.Confirm {
					w.WriteHeader(http.StatusConflict)
					io.WriteString(w, `{"error": "À confirmer.", "risks": [{"service": "pgadmin", "code": "mount", "message": "dossier du Pi `+volume.Source+`"}]}`)
					return
				}
			}
			io.WriteString(w, `{"risks": []}`)
		},
	}
	return pi
}

func TestAccess(t *testing.T) {
	pi := newSettingsPi(t, "")
	if code := pi.run("acces", "pgadmin", "users-2fa"); code != 0 {
		t.Fatalf("code %d : %s", code, pi.err.String())
	}
	if body := lastRequest(pi, "PUT /pi-appliance/api/services/pgadmin/access"); body["access"] != "users-2fa" {
		t.Fatalf("demande %v", body)
	}
	wantOut(t, pi.out.String(), "Le service redémarre", "accès changé", "sur internet, avec un compte et la double authentification",
		"Depuis internet : https://pi-issy1.pi-appliance.com/pgadmin/")
	// Alias anglais, majuscules ; niveau inconnu ou manquant : aide.
	if code := pi.run("access", "pgadmin", "USERS"); code != 0 {
		t.Fatalf("access : code %d : %s", code, pi.err.String())
	}
	for _, args := range [][]string{{"acces", "pgadmin"}, {"acces", "pgadmin", "admins"}, {"acces", "pgadmin", "tous"}} {
		if code := pi.run(args...); code != 2 {
			t.Fatalf("%v : code %d", args, code)
		}
	}
	// Erreur de la console (service inconnu) rendue telle quelle.
	pi.err.Reset()
	if code := pi.run("acces", "inconnu", "home"); code != 1 || !strings.Contains(pi.err.String(), "Ce service n'existe pas.") {
		t.Fatalf("inconnu : code %d : %s", code, pi.err.String())
	}
}

func TestSubPath(t *testing.T) {
	pi := newSettingsPi(t, "")
	if code := pi.run("chemin", "pgadmin", "on"); code != 0 {
		t.Fatalf("code %d : %s", code, pi.err.String())
	}
	if body := lastRequest(pi, "PUT /pi-appliance/api/services/pgadmin/subpath"); body["sub_path"] != true {
		t.Fatalf("demande %v", body)
	}
	wantOut(t, pi.out.String(), "pgadmin marche sous le chemin /pgadmin/", "Depuis internet : https://pi-issy1.pi-appliance.com/pgadmin/")
	pi.out.Reset()
	if code := pi.run("subpath", "notes", "off"); code != 0 {
		t.Fatalf("off : code %d : %s", code, pi.err.String())
	}
	if body := lastRequest(pi, "PUT /pi-appliance/api/services/notes/subpath"); body["sub_path"] != false {
		t.Fatalf("demande %v", body)
	}
	wantOut(t, pi.out.String(), "notes n'est plus publié sous le chemin /notes/", "ne s'ouvre qu'à la maison")
	for _, args := range [][]string{{"chemin", "pgadmin"}, {"chemin", "pgadmin", "peut-etre"}} {
		if code := pi.run(args...); code != 2 {
			t.Fatalf("%v : code %d", args, code)
		}
	}
}

func TestAdvancedShow(t *testing.T) {
	pi := newSettingsPi(t, "")
	if code := pi.run("reglages", "pgadmin"); code != 0 {
		t.Fatalf("code %d : %s", code, pi.err.String())
	}
	wantOut(t, pi.out.String(), "Conteneur concerné : pgadmin (conteneurs du service : pgadmin, vpn",
		"  TZ=Europe/Paris\n  VIEUX=1\n", "  5051:5050\n  5353:53/udp\n", "  donnees:/var/lib/pgadmin\n")
	if countRequests(pi, "PUT /pi-appliance/api/services/pgadmin/advanced") != 0 {
		t.Fatal("affichage : réglages réécrits")
	}
}

func TestAdvancedMerge(t *testing.T) {
	pi := newSettingsPi(t, "")
	if code := pi.run("advanced", "pgadmin", "--var", "SCRIPT_NAME=/pgadmin", "--var=TZ=UTC", "--retirer-var", "VIEUX",
		"--port", "5051:80", "--retirer-port", "5353/udp", "--port", "6000:60/UDP", "--volume", "config:/config:ro", "--conteneur", "vpn"); code != 0 {
		t.Fatalf("code %d : %s", code, pi.err.String())
	}
	var body struct {
		Settings advancedSettings `json:"settings"`
		Confirm  bool             `json:"confirm_risks"`
	}
	pi.mu.Lock()
	for _, request := range pi.requests {
		if strings.HasPrefix(request, "PUT /pi-appliance/api/services/pgadmin/advanced ") {
			json.Unmarshal([]byte(strings.SplitN(request, " ", 3)[2]), &body)
		}
	}
	pi.mu.Unlock()
	got := body.Settings
	if got.Service != "vpn" || len(got.Environment) != 2 || got.Environment["SCRIPT_NAME"] != "/pgadmin" || got.Environment["TZ"] != "UTC" || body.Confirm {
		t.Fatalf("réglages %+v", body)
	}
	if len(got.Ports) != 2 || got.Ports[0] != (advancedPort{5051, 80, "tcp"}) || got.Ports[1] != (advancedPort{6000, 60, "udp"}) {
		t.Fatalf("ports %+v", got.Ports)
	}
	if len(got.Volumes) != 2 || got.Volumes[0].Source != "donnees" || got.Volumes[1] != (advancedMount{"config", "/config", true}) {
		t.Fatalf("volumes %+v", got.Volumes)
	}
	wantOut(t, pi.out.String(), "Le service redémarre", "Les réglages de pgadmin sont appliqués.", "  SCRIPT_NAME=/pgadmin\n")
	// Mauvaises écritures : aide ; conteneur ou réglage absent : erreur.
	for _, args := range [][]string{{"reglages"}, {"reglages", "pgadmin", "--var", "1A=x"}, {"reglages", "pgadmin", "--port", "80"},
		{"reglages", "pgadmin", "--volume", "a:/b:rw"}, {"reglages", "pgadmin", "--inconnue", "x"}} {
		if code := pi.run(args...); code != 2 {
			t.Fatalf("%v : code %d", args, code)
		}
	}
	for _, args := range [][]string{{"reglages", "pgadmin", "--conteneur", "web"}, {"reglages", "pgadmin", "--retirer-var", "ABSENT"},
		{"reglages", "pgadmin", "--retirer-port", "9999"}, {"reglages", "pgadmin", "--retirer-volume", "/rien"}} {
		if code := pi.run(args...); code != 1 {
			t.Fatalf("%v : code %d", args, code)
		}
	}
}

func TestAdvancedRisks(t *testing.T) {
	// Dossier du Pi monté : question, refusée puis acceptée.
	pi := newSettingsPi(t, "non\n")
	if code := pi.run("reglages", "pgadmin", "--volume", "/home/marie:/donnees"); code != 1 || !strings.Contains(pi.err.String(), "Rien n'a été changé.") {
		t.Fatalf("refus : code %d :\n%s%s", code, pi.out.String(), pi.err.String())
	}
	wantOut(t, pi.out.String(), "dossier du Pi /home/marie", "Appliquer quand même ?")
	pi = newSettingsPi(t, "oui\n")
	if code := pi.run("reglages", "pgadmin", "--volume", "/home/marie:/donnees"); code != 0 {
		t.Fatalf("accepté : code %d : %s", code, pi.err.String())
	}
	if body := lastRequest(pi, "PUT /pi-appliance/api/services/pgadmin/advanced"); body["confirm_risks"] != true {
		t.Fatalf("demande %v", body)
	}
	pi = newSettingsPi(t, "")
	if code := pi.run("reglages", "pgadmin", "--volume", "/home/marie:/donnees", "--confirmer"); code != 0 || countRequests(pi, "PUT /pi-appliance/api/services/pgadmin/advanced") != 1 {
		t.Fatalf("--confirmer : code %d : %s", code, pi.err.String())
	}
}
