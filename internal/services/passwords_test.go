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
	press, _ := catalog.Get("wordpress")
	if _, err := m.Install(context.Background(), press, "blog", nil); err != nil {
		t.Fatal(err)
	}
	if passwords, _ := m.Passwords("blog"); len(passwords) != 1 || passwords[0].Changeable || passwords[0].Username != "admin" {
		t.Fatalf("WordPress : %+v", passwords)
	}
	if err := m.SetPassword(context.Background(), "blog", "WORDPRESS_ADMIN_PASSWORD", "un-nouveau-mot-2026"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("mot de passe de WordPress changé : %v", err)
	}
}
