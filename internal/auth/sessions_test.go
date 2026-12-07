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

package auth

import (
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// reopen relit le magasin comme la console après un redémarrage (mise à jour).
func reopen(t *testing.T, store *Store, c *clock) *Store {
	t.Helper()
	reopened, err := Open(store.path)
	if err != nil {
		t.Fatal(err)
	}
	reopened.Now = c.Now
	return reopened
}

func TestSessionsSurviveRestart(t *testing.T) {
	store, c := withAdmin(t)
	token, _, err := store.Login("marie", password, "", "192.168.1.20")
	if err != nil {
		t.Fatal(err)
	}
	other := store.StartSession("marie")
	code, ok := store.StartLoginCode(token, "wiki.maison.example.org", "etat")
	if !ok {
		t.Fatal("code de connexion refusé")
	}
	forward, ok := store.UseLoginCode(code, "wiki.maison.example.org", "etat")
	if !ok {
		t.Fatal("session déléguée refusée")
	}
	store.Logout(other)

	data, err := os.ReadFile(store.sessionsPath())
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{token, other, forward} {
		if strings.Contains(string(data), secret) {
			t.Fatalf("jeton en clair dans sessions.json : %s", data)
		}
	}
	if info, err := os.Stat(store.sessionsPath()); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
		t.Fatalf("sessions.json : %v %v", info.Mode(), err)
	}

	reopened := reopen(t, store, c)
	if account, ok := reopened.Session(token); !ok || account.Name != "marie" {
		t.Fatal("session de la console perdue au redémarrage")
	}
	if _, ok := reopened.ForwardSession(forward, "wiki.maison.example.org"); !ok {
		t.Fatal("session déléguée perdue au redémarrage")
	}
	if _, ok := reopened.Session(other); ok {
		t.Fatal("session fermée rouverte au redémarrage")
	}

	reopened.Logout(token)
	again := reopen(t, reopened, c)
	if _, ok := again.Session(token); ok {
		t.Fatal("déconnexion perdue au redémarrage")
	}
	if _, ok := again.ForwardSession(forward, "wiki.maison.example.org"); ok {
		t.Fatal("session déléguée gardée après la déconnexion de la console")
	}
}

func TestSessionsExpireAfterRestart(t *testing.T) {
	store, c := withAdmin(t)
	token := store.StartSession("marie")
	c.now = c.now.Add(SessionLifetime + time.Minute)
	if _, ok := reopen(t, store, c).Session(token); ok {
		t.Fatal("session expirée rouverte au redémarrage")
	}
}

// Une prolongation seule n'est écrite qu'au plus une fois par heure.
func TestSessionExtensionSavedHourly(t *testing.T) {
	store, c := withAdmin(t)
	token := store.StartSession("marie")
	c.now = c.now.Add(10 * time.Minute)
	store.Session(token)
	if _, ok := reopen(t, store, c).sessions[sessionKey(token)]; !ok {
		t.Fatal("session absente du fichier")
	}
	if got := reopen(t, store, c).sessions[sessionKey(token)].expires; !got.Equal(c.now.Add(-10 * time.Minute).Add(SessionLifetime)) {
		t.Fatalf("prolongation écrite avant une heure : %v", got)
	}
	c.now = c.now.Add(sessionSaveEvery)
	store.Session(token)
	if got := reopen(t, store, c).sessions[sessionKey(token)].expires; !got.Equal(c.now.Add(SessionLifetime)) {
		t.Fatalf("prolongation non écrite après une heure : %v", got)
	}
}

func TestPasswordChangeClosesSavedSessions(t *testing.T) {
	store, c := withAdmin(t)
	old := store.StartSession("marie")
	token, _, err := store.ChangePassword("marie", password, "une autre phrase de passe")
	if err != nil {
		t.Fatal(err)
	}
	reopened := reopen(t, store, c)
	if _, ok := reopened.Session(old); ok {
		t.Fatal("ancienne session rouverte après le changement de mot de passe")
	}
	if _, ok := reopened.Session(token); !ok {
		t.Fatal("nouvelle session perdue au redémarrage")
	}
}
