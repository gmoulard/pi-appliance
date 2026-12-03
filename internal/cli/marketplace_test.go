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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const marketCatalog = `{"apps": [
	{"id": "nextcloud", "name": "Nextcloud", "description": "Vos fichiers. Partout.", "category": "Fichiers et documents", "tags": ["fichiers", "collaboration"], "status": "beta", "license": "AGPL-3.0", "subdomain": "cloud", "access": "public", "web": true, "memory_mb": 512, "disk_mb": 2048,
	 "parameters": [{"name": "admin_password", "label": "Mot de passe de l'administrateur", "generate": true}, {"name": "admin_email", "label": "Adresse de l'administrateur"}]},
	{"id": "filebrowser", "name": "File Browser", "description": "Vos fichiers dans le navigateur.", "category": "Fichiers et documents", "tags": ["fichiers"], "status": "valide", "license": "Apache-2.0", "subdomain": "fichiers", "access": "users", "web": true},
	{"id": "pi-manager", "name": "Pi Manager", "description": "Réservé.", "category": "Administration", "tags": ["administration"], "status": "beta", "subdomain": "manager", "access": "admins", "web": true, "reserved": true},
	{"id": "wireguard", "name": "WireGuard", "description": "VPN.", "category": "Réseau", "tags": ["reseau"], "status": "valide", "subdomain": "vpn", "access": "home", "host_ports": [{"port": 51820, "protocol": "udp"}]},
	{"id": "camera", "name": "Caméra et timelapse", "description": "Caméra.", "category": "Maison", "tags": ["maison"], "status": "beta", "subdomain": "camera", "access": "home", "web": true}],
	"source": {"online": true, "updated_at": "2026-12-03T10:00:00Z", "refused": ["nouveau-service"]}}`

func newMarketPi(t *testing.T, input string) *fakePi {
	pi := newFakePi(t, input)
	pi.routes = map[string]func(http.ResponseWriter, []byte){
		"GET catalog": func(w http.ResponseWriter, _ []byte) { io.WriteString(w, marketCatalog) },
	}
	return pi
}

func lastRequest(pi *fakePi, prefix string) map[string]any {
	pi.t.Helper()
	pi.mu.Lock()
	defer pi.mu.Unlock()
	for i := len(pi.requests) - 1; i >= 0; i-- {
		if strings.HasPrefix(pi.requests[i], prefix+" ") {
			var body map[string]any
			json.Unmarshal([]byte(strings.SplitN(pi.requests[i], " ", 3)[2]), &body)
			return body
		}
	}
	pi.t.Fatalf("pas de demande %s", prefix)
	return nil
}

func countRequests(pi *fakePi, prefix string) int {
	pi.mu.Lock()
	defer pi.mu.Unlock()
	count := 0
	for _, request := range pi.requests {
		if strings.HasPrefix(request, prefix+" ") {
			count++
		}
	}
	return count
}

func wantOut(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("sans %q :\n%s", want, out)
		}
	}
}

func TestCatalogueSourceAndFilters(t *testing.T) {
	pi := newMarketPi(t, "")
	if code := pi.run("catalogue"); code != 0 {
		t.Fatalf("code %d : %s", code, pi.err.String())
	}
	wantOut(t, pi.out.String(), "Catalogue mis à jour en ligne le 03/12/2026", "Pas encore disponibles sur cette console : nouveau-service", "bêta", "validé", "réservé", "pia compose")
	for _, test := range []struct {
		args       []string
		want, skip []string
	}{
		{[]string{"--etiquette", "reseau"}, []string{"wireguard"}, []string{"nextcloud", "filebrowser"}},
		{[]string{"--etiquette", "Maison", "--etiquette=reseau"}, []string{"wireguard", "camera"}, []string{"nextcloud"}},
		{[]string{"--statut", "validé"}, []string{"filebrowser", "wireguard"}, []string{"nextcloud", "camera"}},
		{[]string{"--etiquette", "beta"}, []string{"nextcloud", "camera"}, []string{"filebrowser"}},
		{[]string{"--categorie", "fichiers et documents"}, []string{"nextcloud", "filebrowser"}, []string{"wireguard"}},
		{[]string{"--installables"}, []string{"nextcloud"}, []string{"pi-manager"}},
	} {
		pi.out.Reset()
		if code := pi.run(append([]string{"catalogue"}, test.args...)...); code != 0 {
			t.Fatalf("%v : code %d : %s", test.args, code, pi.err.String())
		}
		lines := pi.out.String()
		for _, want := range test.want {
			if !strings.Contains(lines, "\n"+want+" ") {
				t.Errorf("%v : sans %s :\n%s", test.args, want, lines)
			}
		}
		for _, skip := range test.skip {
			if strings.Contains(lines, "\n"+skip+" ") {
				t.Errorf("%v : %s affiché :\n%s", test.args, skip, lines)
			}
		}
	}
	if code := pi.run("catalogue", "--statut", "stable-ou-pas"); code != 2 {
		t.Fatalf("statut inconnu : code %d", code)
	}
	pi.out.Reset()
	if code := pi.run("catalogue", "--etiquette", "rien"); code != 0 || !strings.Contains(pi.out.String(), "Aucune application ne correspond") {
		t.Fatalf("aucune : code %d :\n%s", code, pi.out.String())
	}
	// Catalogue intégré, dernière lecture ratée.
	pi.routes["GET catalog"] = func(w http.ResponseWriter, _ []byte) {
		io.WriteString(w, `{"apps": [], "source": {"online": false, "error": "pas d'internet"}}`)
	}
	pi.out.Reset()
	pi.run("catalog")
	wantOut(t, pi.out.String(), "Catalogue intégré à la console", "Dernière lecture en ligne ratée (pas d'internet)")
}

func TestCatalogueDetail(t *testing.T) {
	pi := newMarketPi(t, "")
	if code := pi.run("catalogue", "nextcloud"); code != 0 {
		t.Fatalf("code %d : %s", code, pi.err.String())
	}
	wantOut(t, pi.out.String(), "Catégorie : Fichiers et documents", "Fichiers, Travail à plusieurs, Bêta, à tester", "licence : AGPL-3.0",
		"tout le monde, sur internet (--acces home-2fa|home-users|home|users-2fa|users|public)", "--param admin_email=…   Adresse de l'administrateur (obligatoire)",
		"créé par le Pi", "Installation : pia installer nextcloud --param admin_email=…")
	pi.out.Reset()
	pi.run("catalogue", "pi-manager")
	wantOut(t, pi.out.String(), "réservé au responsable du projet", "a la main sur tout le Pi")
	if strings.Contains(pi.out.String(), "pia installer pi-manager") {
		t.Errorf("installation proposée pour un service réservé :\n%s", pi.out.String())
	}
	pi.out.Reset()
	pi.run("catalogue", "wireguard")
	wantOut(t, pi.out.String(), "Pas de page web", "Ports ouverts sur le Pi : 51820/udp")
	if code := pi.run("catalogue", "compose-libre"); code != 1 || !strings.Contains(pi.err.String(), "pia compose") {
		t.Fatalf("compose-libre : code %d : %s", code, pi.err.String())
	}
}

func TestCatalogueRefreshAndTags(t *testing.T) {
	pi := newMarketPi(t, "")
	pi.routes["POST catalog/refresh"] = func(w http.ResponseWriter, _ []byte) {
		io.WriteString(w, `{"changed": true, "source": {"online": true, "updated_at": "2026-12-03T10:00:00Z"}}`)
	}
	if code := pi.run("catalogue", "relire"); code != 0 {
		t.Fatalf("code %d : %s", code, pi.err.String())
	}
	wantOut(t, pi.out.String(), "il a changé", "Catalogue mis à jour en ligne")
	if countRequests(pi, "POST /pi-appliance/api/catalog/refresh") != 1 {
		t.Fatal("catalogue non relu")
	}
	pi.out.Reset()
	if code := pi.run("catalogue", "etiquettes"); code != 0 {
		t.Fatalf("étiquettes : code %d : %s", code, pi.err.String())
	}
	wantOut(t, pi.out.String(), "fichiers         Fichiers               2 application(s)", "beta             Bêta, à tester         3 application(s)", "Fichiers et documents")
	if code := pi.run("catalogue", "relire", "trop"); code != 2 {
		t.Fatalf("argument en trop : code %d", code)
	}
}

func TestInstallChecks(t *testing.T) {
	pi := newMarketPi(t, "")
	if code := pi.run("installer", "nextcloud"); code != 1 || !strings.Contains(pi.err.String(), "--param admin_email=") {
		t.Fatalf("paramètre manquant : code %d : %s", code, pi.err.String())
	}
	pi.err.Reset()
	if code := pi.run("installer", "nextcloud", "--param", "inconnu=1"); code != 1 || !strings.Contains(pi.err.String(), "pas de paramètre « inconnu »") {
		t.Fatalf("paramètre inconnu : code %d : %s", code, pi.err.String())
	}
	pi.err.Reset()
	if code := pi.run("installer", "pi-manager"); code != 1 || !strings.Contains(pi.err.String(), "réservé") {
		t.Fatalf("réservé : code %d : %s", code, pi.err.String())
	}
	if code := pi.run("installer", "filebrowser", "--acces", "partout"); code != 2 {
		t.Fatalf("accès inconnu : code %d", code)
	}
	if countRequests(pi, "POST /pi-appliance/api/services") != 0 {
		t.Fatal("demande envoyée malgré l'erreur")
	}
	if code := pi.run("installer", "filebrowser", "--nom", "Mes Fichiers"); code != 0 {
		t.Fatalf("code %d : %s", code, pi.err.String())
	}
	if body := lastRequest(pi, "POST /pi-appliance/api/services"); body["name"] != "mes-fichiers" {
		t.Fatalf("nom %v", body["name"])
	}
}

// Risques signalés par la console (409) : expliqués, une question, puis la
// demande confirmée (withRisks de app.js).
func TestInstallRisksQuestion(t *testing.T) {
	for _, test := range []struct {
		code, answer, want string
		installed          bool
	}{
		{"memory", "oui\n", "pas assez de mémoire libre", true},
		{"camera", "o\n", "Prévenez les personnes filmées", true},
		{"docker_socket", "non\n", "donnent la main sur tout le Pi", false},
	} {
		pi := newMarketPi(t, test.answer)
		pi.routes["POST services"] = func(w http.ResponseWriter, body []byte) {
			var request map[string]any
			json.Unmarshal(body, &request)
			if request["confirm_risks"] != true {
				w.WriteHeader(http.StatusConflict)
				io.WriteString(w, `{"error": "À confirmer.", "risks": [{"service": "camera", "code": "`+test.code+`", "message": "le détail"}]}`)
				return
			}
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, `{"instance": {"name": "camera", "address": "camera-controltower.local"}}`)
		}
		code := pi.run("installer", "camera")
		wantOut(t, pi.out.String(), test.want, "Installer quand même ? [o/N]")
		if test.code != "camera" {
			wantOut(t, pi.out.String(), "le détail")
		}
		if test.installed != (code == 0) || countRequests(pi, "POST /pi-appliance/api/services") != map[bool]int{true: 2, false: 1}[test.installed] {
			t.Fatalf("%s : code %d : %s", test.code, code, pi.err.String())
		}
		if !test.installed && !strings.Contains(pi.err.String(), "Rien n'a été installé") {
			t.Fatalf("%s : %s", test.code, pi.err.String())
		}
	}
}

func TestProgressLine(t *testing.T) {
	for _, test := range []struct {
		progress progress
		want     string
	}{
		{progress{Step: "prepare"}, "Préparation"},
		{progress{Step: "download", Images: 2, Image: 1, Received: 50 << 20, Total: 200 << 20}, "Téléchargement (image 1 sur 2, 20 % de 200 Mo)"},
		{progress{Step: "download", Images: 1, Image: 1}, "Téléchargement"},
		{progress{Step: "check"}, "Vérification que le service répond (certains services"},
	} {
		if got := progressLine(test.progress); !strings.HasPrefix(got, test.want) {
			t.Errorf("%+v : %q", test.progress, got)
		}
	}
	pi := newMarketPi(t, "")
	pi.routes["POST services"] = func(w http.ResponseWriter, _ []byte) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `{"error": "Le service ne démarre pas."}`)
	}
	pi.routes["GET services/fichiers/progress"] = func(w http.ResponseWriter, _ []byte) {
		io.WriteString(w, `{"step": "start", "finished": true, "error": "échec"}`)
	}
	if code := pi.run("installer", "filebrowser"); code != 1 || !strings.Contains(pi.out.String(), "arrêtée à l'étape : Démarrage") {
		t.Fatalf("code %d :\n%s%s", code, pi.out.String(), pi.err.String())
	}
}

func TestGuessComposeService(t *testing.T) {
	for _, test := range []struct {
		text, service string
		port          int
	}{
		{"services:\n  whoami:\n    image: traefik/whoami\n", "whoami", 0},
		{"version: '3'\nservices:\n  app:\n    image: x\n    ports:\n      - \"9001:80\"\n  db:\n    image: y\n", "app", 80},
		{"services:\r\n  web:\r\n    ports:\r\n      - 8080:8000/tcp\r\n", "web", 8000},
		{"pas de services\n", "", 0},
	} {
		service, port := guessComposeService(test.text)
		if service != test.service || port != test.port {
			t.Errorf("%q : %q %d", test.text, service, port)
		}
	}
}

func TestCompose(t *testing.T) {
	pi := newMarketPi(t, "")
	file := filepath.Join(t.TempDir(), "compose.yaml")
	os.WriteFile(file, []byte("services:\n  Mon_App:\n    image: x\n    ports:\n      - \"9001:3000\"\n"), 0o644)
	pi.routes["GET compose/env"] = func(w http.ResponseWriter, _ []byte) { io.WriteString(w, `{"env": "CLE=ancienne\n"}`) }
	pi.routes["POST compose"] = func(w http.ResponseWriter, _ []byte) {
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"instance": {"name": "mon-app", "address": "mon-app-controltower.local"}, "warnings": ["Port 9001 non publié."]}`)
	}
	if code := pi.run("compose", file); code != 0 {
		t.Fatalf("code %d : %s", code, pi.err.String())
	}
	body := lastRequest(pi, "POST /pi-appliance/api/compose")
	if body["name"] != "mon-app" || body["service"] != "Mon_App" || body["port"] != float64(3000) || body["env"] != "CLE=ancienne\n" || body["confirm_risks"] != false {
		t.Fatalf("demande %v", body)
	}
	wantOut(t, pi.out.String(), "ancienne installation de mon-app repris", "ni vérifié ni pris en charge", "Adresse : https://mon-app-controltower.local", "Attention : Port 9001 non publié.")
	// Options données, .env lu dans un fichier, depuis une adresse.
	envFile := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(envFile, []byte("CLE=nouvelle\n"), 0o644)
	pi.routes["POST compose/fetch"] = func(w http.ResponseWriter, body []byte) {
		io.WriteString(w, `{"url": "https://raw.example.org/compose.yaml", "compose": "services:\n  web:\n    image: x\n"}`)
	}
	if code := pi.run("docker-compose", "https://example.org/compose.yaml", "--nom", "site", "--port", "8080", "--env", envFile, "--confirmer"); code != 0 {
		t.Fatalf("adresse : code %d : %s", code, pi.err.String())
	}
	body = lastRequest(pi, "POST /pi-appliance/api/compose")
	if body["name"] != "site" || body["service"] != "web" || body["port"] != float64(8080) || body["env"] != "CLE=nouvelle\n" || body["source_url"] != "https://raw.example.org/compose.yaml" || body["confirm_risks"] != true {
		t.Fatalf("demande %v", body)
	}
	// Entrée standard, risques confirmés par la question.
	pi = newMarketPi(t, "services:\n  app:\n    image: x\n")
	pi.routes["POST compose"] = func(w http.ResponseWriter, body []byte) {
		var request map[string]any
		json.Unmarshal(body, &request)
		if request["confirm_risks"] != true {
			w.WriteHeader(http.StatusConflict)
			io.WriteString(w, `{"error": "À confirmer.", "risks": [{"service": "app", "code": "privileged", "message": "privileged: true"}]}`)
			return
		}
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"instance": {"name": "app"}}`)
	}
	if code := pi.run("compose", "-"); code != 1 || !strings.Contains(pi.out.String(), "privileged: true") {
		t.Fatalf("entrée standard : code %d :\n%s%s", code, pi.out.String(), pi.err.String())
	}
	if code := pi.run("-force", "compose", "-", "--conteneur", "app"); code != 0 {
		t.Fatalf("-force : code %d : %s", code, pi.err.String())
	}
	for _, args := range [][]string{{"compose"}, {"compose", "-", "--port", "abc", "--conteneur", "x"}} {
		if code := pi.run(args...); code != 2 {
			t.Fatalf("%v : code %d", args, code)
		}
	}
}
