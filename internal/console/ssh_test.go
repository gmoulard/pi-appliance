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
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/gmoulard/pi-appliance/internal/sshlogin"
)

// sshScript tient lieu de ssh-login.sh : il garde les comptes ouverts et
// note les mots de passe reçus.
type sshScript struct {
	mu        sync.Mutex
	accounts  map[string]string
	passwords map[string]string
	admins    map[string]bool
	keys      map[string][]string
}

func (s *sshScript) Run(_ context.Context, stdin []byte, args ...string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	line := strings.TrimSuffix(string(stdin), "\n")
	switch args[0] {
	case "enable":
		fields := strings.SplitN(line, " ", 3)
		s.accounts[fields[0]] = "pia-" + fields[0]
		s.passwords[fields[0]] = fields[2]
		s.admins[fields[0]] = fields[1] == "1"
		return []byte(`{"ok": true, "user": "pia-` + fields[0] + `"}`), nil
	case "password":
		name, password, _ := strings.Cut(line, " ")
		if s.accounts[name] != "" {
			s.passwords[name] = password
		}
	case "keys":
		name, rest, _ := strings.Cut(string(stdin), "\n")
		if s.accounts[name] == "" {
			return []byte(`{"ok": false, "error": "invalid", "message": "Autorisez d'abord SSH pour votre compte."}`), errors.New("exit status 1")
		}
		s.keys[name] = strings.Fields(strings.ReplaceAll(rest, " ", "_"))
	case "disable":
		delete(s.accounts, args[1])
	case "sync":
		keep := map[string]bool{}
		for _, entry := range strings.Split(line, "\n") {
			name, admin, _ := strings.Cut(entry, " ")
			keep[name] = true
			if s.accounts[name] != "" {
				s.admins[name] = admin == "1"
			}
		}
		for name := range s.accounts {
			if !keep[name] {
				delete(s.accounts, name)
			}
		}
	}
	var pairs, keys []string
	for name, user := range s.accounts {
		pairs = append(pairs, `"`+name+`": "`+user+`"`)
		list, _ := json.Marshal(s.keys[name])
		keys = append(keys, `"`+name+`": `+string(list))
	}
	return []byte(`{"ok": true, "installed": true, "active": true, "password_auth": true, "accounts": {` + strings.Join(pairs, ",") +
		`}, "keys": {` + strings.Join(keys, ",") + `}}`), nil
}

func sshFixture(t *testing.T) (fixture, *sshScript) {
	t.Helper()
	f := newFixture(t)
	script := &sshScript{accounts: map[string]string{}, passwords: map[string]string{}, admins: map[string]bool{}, keys: map[string][]string{}}
	f.handler = Handler(Config{Version: "1.2.3", Services: f.manager, Accounts: f.accounts, ACMEEmailFile: f.acmeEmailFile,
		SSHLogin: &sshlogin.Client{Runner: script}, Hostname: func() (string, error) { return "salon", nil }})
	return f, script
}

// SSH avec son compte de la console : mot de passe vérifié, compte système
// ouvert avec le même mot de passe, qui suit ensuite celui de la console.
func TestSSHLogin(t *testing.T) {
	f, script := sshFixture(t)
	admin := f.admin(t)
	const path = "/pi-appliance/api/account/ssh"

	state := decode[SSHLoginState](t, f.do(http.MethodGet, path, "", "", admin))
	if !state.Available || !state.Allowed || state.Enabled || state.Host != "salon.local" {
		t.Fatalf("état de départ : %+v", state)
	}
	if response := f.do(http.MethodPost, path, "application/json", `{"password": "pas le bon"}`, admin); response.Code != http.StatusUnauthorized {
		t.Fatalf("mauvais mot de passe : %d %s", response.Code, response.Body.String())
	}
	if len(script.accounts) != 0 {
		t.Fatalf("compte ouvert malgré le mauvais mot de passe : %v", script.accounts)
	}
	// Depuis internet : refusé (console fermée sur internet ici, ou refus de SSH).
	if response := f.fromOutside(http.MethodPost, path, `{"password": "`+adminPassword+`"}`, admin); response.Code == http.StatusOK || len(script.accounts) != 0 {
		t.Fatalf("depuis internet : %d %s", response.Code, response.Body.String())
	}
	response := f.do(http.MethodPost, path, "application/json", `{"password": "`+adminPassword+`"}`, admin)
	state = decode[SSHLoginState](t, response)
	if response.Code != http.StatusOK || !state.Enabled || state.User != "pia-marie" {
		t.Fatalf("SSH ouvert : %d %+v", response.Code, state)
	}
	if script.passwords["marie"] != adminPassword || !script.admins["marie"] {
		t.Fatalf("mot de passe et sudo : %v %v", script.passwords, script.admins)
	}

	// Nouveau mot de passe de la console : reporté sur le compte système.
	change := f.do(http.MethodPost, "/pi-appliance/api/account/password", "application/json",
		`{"current": "`+adminPassword+`", "password": "une autre phrase de passe"}`, admin)
	if change.Code != http.StatusOK {
		t.Fatalf("changement du mot de passe : %d %s", change.Code, change.Body.String())
	}
	if script.passwords["marie"] != "une autre phrase de passe" {
		t.Fatalf("mot de passe pas reporté : %q", script.passwords["marie"])
	}
	admin = sessionCookie(t, change)

	// Un utilisateur a SSH sans sudo ; supprimé, il le perd tout de suite.
	token := f.invite(t, admin, `{"name": "paul", "email": "paul@example.org", "role": "user"}`)
	paul := sessionCookie(t, f.do(http.MethodPost, "/pi-appliance/api/invitation", "application/json", `{"token": "`+token+`", "password": "huit car"}`, nil))
	if response := f.do(http.MethodPost, path, "application/json", `{"password": "huit car"}`, paul); response.Code != http.StatusOK || script.admins["paul"] {
		t.Fatalf("utilisateur : %d %v", response.Code, script.admins)
	}
	if response := f.do(http.MethodDelete, "/pi-appliance/api/accounts/paul", "", "", admin); response.Code != http.StatusNoContent {
		t.Fatalf("suppression de paul : %d", response.Code)
	}
	if script.accounts["paul"] != "" {
		t.Fatalf("compte système de paul gardé : %v", script.accounts)
	}

	// Fermé : le compte système part.
	response = f.do(http.MethodDelete, path, "", "", admin)
	if state = decode[SSHLoginState](t, response); response.Code != http.StatusOK || state.Enabled {
		t.Fatalf("SSH fermé : %d %+v", response.Code, state)
	}
}

// Un invité n'a pas SSH.
func TestSSHLoginGuest(t *testing.T) {
	f, script := sshFixture(t)
	admin := f.admin(t)
	token := f.invite(t, admin, `{"name": "lea", "email": "lea@example.org", "role": "guest", "expires": "2099-01-01T00:00:00Z"}`)
	lea := sessionCookie(t, f.do(http.MethodPost, "/pi-appliance/api/invitation", "application/json", `{"token": "`+token+`", "password": "huit car"}`, nil))
	state := decode[SSHLoginState](t, f.do(http.MethodGet, "/pi-appliance/api/account/ssh", "", "", lea))
	if state.Allowed {
		t.Fatalf("invité : %+v", state)
	}
	if response := f.do(http.MethodPost, "/pi-appliance/api/account/ssh", "application/json", `{"password": "huit car"}`, lea); response.Code != http.StatusForbidden || len(script.accounts) != 0 {
		t.Fatalf("invité : %d %v", response.Code, script.accounts)
	}
}

const sshTestKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"

// Clé publique donnée à l'ouverture, puis remplacée et retirée ; mot de passe
// demandé à chaque fois, clé abîmée refusée avant tout.
func TestSSHLoginKeys(t *testing.T) {
	f, script := sshFixture(t)
	admin := f.admin(t)
	const path = "/pi-appliance/api/account/ssh"
	body := func(password, keys string) string {
		data, _ := json.Marshal(SSHLoginRequest{Password: password, PublicKeys: keys})
		return string(data)
	}
	if response := f.do(http.MethodPost, path, "application/json", body(adminPassword, "pas une clé"), admin); response.Code != http.StatusBadRequest || len(script.accounts) != 0 {
		t.Fatalf("clé abîmée : %d %v", response.Code, script.accounts)
	}
	if response := f.do(http.MethodPut, path+"/keys", "application/json", body(adminPassword, sshTestKey), admin); response.Code != http.StatusBadRequest {
		t.Fatalf("clés sans SSH : %d %s", response.Code, response.Body.String())
	}
	response := f.do(http.MethodPost, path, "application/json", body(adminPassword, sshTestKey+" marie@pc\n"), admin)
	state := decode[SSHLoginState](t, response)
	if response.Code != http.StatusOK || !state.Enabled || len(state.PublicKeys) != 1 {
		t.Fatalf("ouvert avec une clé : %d %+v", response.Code, state)
	}
	if response := f.do(http.MethodPut, path+"/keys", "application/json", body("pas le bon", ""), admin); response.Code != http.StatusUnauthorized || len(script.keys["marie"]) != 1 {
		t.Fatalf("mauvais mot de passe : %d %v", response.Code, script.keys)
	}
	response = f.do(http.MethodPut, path+"/keys", "application/json", body(adminPassword, sshTestKey+" a\n"+sshTestKey+" b"), admin)
	if state = decode[SSHLoginState](t, response); response.Code != http.StatusOK || len(state.PublicKeys) != 2 {
		t.Fatalf("deux clés : %d %+v", response.Code, state)
	}
	response = f.do(http.MethodPut, path+"/keys", "application/json", body(adminPassword, ""), admin)
	if state = decode[SSHLoginState](t, response); response.Code != http.StatusOK || len(state.PublicKeys) != 0 {
		t.Fatalf("clés retirées : %d %+v", response.Code, state)
	}
}
