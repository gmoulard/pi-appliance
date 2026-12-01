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
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gmoulard/pi-appliance/marketplace"
)

// Mots de passe tirés au hasard montrés de nouveau sur la fiche (TODO-2.86) :
// les mêmes que ceux affichés une fois à l'installation, et gardés à la mise à jour.
func TestPasswords(t *testing.T) {
	catalog, err := marketplace.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	app, ok := catalog.Get("filebrowser")
	if !ok || !HasPasswords(app) {
		t.Fatal("FileBrowser absent du catalogue ou sans mot de passe tiré au hasard")
	}
	m := manager(t, &fakeRunner{})
	result, err := m.Install(context.Background(), app, "fichiers", nil)
	if err != nil {
		t.Fatal(err)
	}
	passwords, err := m.Passwords("fichiers")
	if err != nil {
		t.Fatal(err)
	}
	if len(passwords) != 1 || passwords[0].Value == "" || result.Secrets[passwords[0].Label] != passwords[0].Value {
		t.Fatalf("mots de passe : %+v, affichés à l'installation : %v", passwords, result.Secrets)
	}
	if passwords[0].Username != "admin" {
		t.Fatalf("identifiant de FileBrowser : %q", passwords[0].Username)
	}
	if _, err := m.Passwords("absent"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("service absent : %v", err)
	}
	if _, err := m.Passwords("../fichiers"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("nom invalide : %v", err)
	}
	// Chaque mot de passe montré du catalogue a son identifiant ; les secrets
	// internes (sans libellé) ne sont pas montrés.
	for _, app := range catalog.Apps() {
		for _, parameter := range app.Parameters {
			if parameter.Generate && parameter.Label != "" && passwordUsername(parameter) == "" {
				t.Errorf("%s : identifiant inconnu pour « %s »", app.ID, parameter.Label)
			}
		}
	}
	m.Domain = "maison.example.org"
	pad, ok := catalog.Get(EtherpadApp)
	if !ok {
		t.Fatal("Etherpad absent du catalogue")
	}
	if _, err := m.Install(context.Background(), pad, "pad", nil); err != nil {
		t.Fatal(err)
	}
	if passwords, err := m.Passwords("pad"); err != nil || len(passwords) != 1 || passwords[0].Username != "admin" {
		t.Fatalf("Etherpad : %+v %v", passwords, err)
	}
	if app, ok := catalog.Get("site-web"); ok && HasPasswords(app) {
		t.Fatal("Site web n'a pas de mot de passe tiré au hasard")
	}
}

// Changer un mot de passe que l'application reprend à chaque démarrage :
// .env réécrit et service relancé ; refusé pour les autres, et remis si le
// service ne redémarre pas.
func TestSetPassword(t *testing.T) {
	catalog, err := marketplace.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{}
	m := manager(t, runner)
	files, _ := catalog.Get("filebrowser")
	if _, err := m.Install(context.Background(), files, "fichiers", nil); err != nil {
		t.Fatal(err)
	}
	if passwords, _ := m.Passwords("fichiers"); len(passwords) != 1 || !passwords[0].Changeable || passwords[0].Name != "FILEBROWSER_ADMIN_PASSWORD" {
		t.Fatalf("FileBrowser : %+v", passwords)
	}
	runner.calls = nil
	if err := m.SetPassword(context.Background(), "fichiers", "FILEBROWSER_ADMIN_PASSWORD", "un-nouveau-mot-2026"); err != nil {
		t.Fatal(err)
	}
	if passwords, _ := m.Passwords("fichiers"); passwords[0].Value != "un-nouveau-mot-2026" {
		t.Fatalf("mot de passe pas changé : %+v", passwords)
	}
	if !runner.called("up --detach --wait --remove-orphans") {
		t.Fatal("service pas relancé")
	}
	for _, bad := range []string{"court", "avec'apostrophe-longue", "retour\nà-la-ligne-long"} {
		if err := m.SetPassword(context.Background(), "fichiers", "FILEBROWSER_ADMIN_PASSWORD", bad); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%q accepté : %v", bad, err)
		}
	}
	if err := m.SetPassword(context.Background(), "fichiers", "PI_INSTANCE", "un-nouveau-mot-2026"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("variable de la console changée : %v", err)
	}
	runner.fail = map[string]bool{"up --detach --wait --remove-orphans": true}
	if err := m.SetPassword(context.Background(), "fichiers", "FILEBROWSER_ADMIN_PASSWORD", "encore-un-autre-2026"); err == nil {
		t.Fatal("échec du redémarrage non dit")
	}
	if passwords, _ := m.Passwords("fichiers"); passwords[0].Value != "un-nouveau-mot-2026" {
		t.Fatalf("ancien mot de passe pas remis : %+v", passwords)
	}
	runner.fail = nil
	// WordPress : relancé, puis mot de passe posé par PHP dans le conteneur,
	// lu dans sa variable (jamais dans les arguments).
	press, _ := catalog.Get("wordpress")
	if _, err := m.Install(context.Background(), press, "blog", nil); err != nil {
		t.Fatal(err)
	}
	if passwords, _ := m.Passwords("blog"); len(passwords) != 1 || !passwords[0].Changeable || passwords[0].Username != "admin" {
		t.Fatalf("WordPress : %+v", passwords)
	}
	runner.calls = nil
	if err := m.SetPassword(context.Background(), "blog", "WORDPRESS_ADMIN_PASSWORD", "un-nouveau-mot-2026"); err != nil {
		t.Fatal(err)
	}
	if !runner.called("exec -T app php -r") {
		t.Fatalf("mot de passe pas posé dans WordPress : %v", runner.calls)
	}
	for _, call := range runner.calls {
		if strings.Contains(call, "un-nouveau-mot-2026") {
			t.Fatalf("mot de passe dans les arguments : %q", call)
		}
	}
	runner.fail = map[string]bool{"exec -T app php": true}
	if err := m.SetPassword(context.Background(), "blog", "WORDPRESS_ADMIN_PASSWORD", "encore-un-autre-2026"); !errors.Is(err, ErrPasswordKept) {
		t.Fatalf("échec dans WordPress : %v", err)
	}
	if passwords, _ := m.Passwords("blog"); passwords[0].Value != "un-nouveau-mot-2026" {
		t.Fatalf("ancien mot de passe de WordPress pas remis : %+v", passwords)
	}
	runner.fail = nil
	// Chaque mot de passe montré du catalogue se change.
	for _, app := range catalog.Apps() {
		for _, parameter := range app.Parameters {
			if parameter.Generate && parameter.Label != "" && !changeable(parameter.Name) {
				t.Errorf("%s : la console ne sait pas changer « %s »", app.ID, parameter.Label)
			}
		}
	}
}

// Portainer : changé par son API avec l'ancien mot de passe, sans relance.
func TestSetPortainerPassword(t *testing.T) {
	catalog, err := marketplace.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	var changed map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /api/auth":
			var login map[string]string
			json.NewDecoder(r.Body).Decode(&login)
			if login["username"] != "admin" || login["password"] != portainerTestPassword {
				w.WriteHeader(http.StatusUnprocessableEntity)
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"jwt": "jeton"})
		case "GET /api/users/me":
			json.NewEncoder(w).Encode(map[string]int{"Id": 1})
		case "PUT /api/users/1/passwd":
			if r.Header.Get("Authorization") != "Bearer jeton" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			json.NewDecoder(r.Body).Decode(&changed)
			portainerTestPassword = changed["newPassword"]
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	saved := portainerAddress
	portainerAddress = func(context.Context, *Manager, string) (string, error) { return server.URL, nil }
	defer func() { portainerAddress = saved }()
	runner := &fakeRunner{}
	m := manager(t, runner)
	app, _ := catalog.Get("portainer")
	if _, err := m.Install(context.Background(), app, "portainer", nil); err != nil {
		t.Fatal(err)
	}
	passwords, _ := m.Passwords("portainer")
	portainerTestPassword = passwords[0].Value
	runner.calls = nil
	if err := m.SetPassword(context.Background(), "portainer", "PORTAINER_ADMIN_PASSWORD", "un-nouveau-mot-2026"); err != nil {
		t.Fatal(err)
	}
	if portainerTestPassword != "un-nouveau-mot-2026" || changed["password"] != passwords[0].Value {
		t.Fatalf("Portainer : %v", changed)
	}
	if after, _ := m.Passwords("portainer"); after[0].Value != "un-nouveau-mot-2026" {
		t.Fatalf(".env pas changé : %+v", after)
	}
	if runner.called("up ") {
		t.Fatal("Portainer relancé")
	}
	// Mot de passe changé dans Portainer : refusé, .env gardé.
	portainerTestPassword = "change-dans-portainer"
	if err := m.SetPassword(context.Background(), "portainer", "PORTAINER_ADMIN_PASSWORD", "encore-un-autre-2026"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("ancien mot de passe refusé : %v", err)
	}
	if after, _ := m.Passwords("portainer"); after[0].Value != "un-nouveau-mot-2026" {
		t.Fatalf(".env changé malgré le refus : %+v", after)
	}
}

var portainerTestPassword string
