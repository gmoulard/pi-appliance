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

package sshlogin

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type recorder struct {
	args  []string
	stdin string
	out   string
	err   error
}

func (r *recorder) Run(_ context.Context, stdin []byte, args ...string) ([]byte, error) {
	r.args, r.stdin = args, string(stdin)
	return []byte(r.out), r.err
}

// Mot de passe passé sur l'entrée standard, jamais en argument ; une fin de
// ligne, qui changerait la ligne lue par le script, est refusée.
func TestEnable(t *testing.T) {
	runner := &recorder{out: `{"ok": true, "user": "pia-marie"}`}
	client := &Client{Runner: runner}
	user, err := client.Enable(context.Background(), "marie", true, "une phrase de passe")
	if err != nil || user != "pia-marie" {
		t.Fatalf("Enable : %q %v", user, err)
	}
	if strings.Join(runner.args, " ") != "enable" || runner.stdin != "marie 1 une phrase de passe\n" {
		t.Fatalf("appel : %v %q", runner.args, runner.stdin)
	}
	runner.args = nil
	if _, err := client.Enable(context.Background(), "marie", false, "deux\nlignes"); err == nil || runner.args != nil {
		t.Fatalf("fin de ligne acceptée : %v", err)
	}
}

func TestFailure(t *testing.T) {
	runner := &recorder{out: `{"ok": false, "error": "taken", "message": "Nom pris."}`, err: errors.New("exit status 1")}
	_, err := (&Client{Runner: runner}).Enable(context.Background(), "marie", false, "une phrase de passe")
	var failure Failure
	if !errors.As(err, &failure) || failure.Code != "taken" {
		t.Fatalf("refus : %v", err)
	}
	runner.out = ""
	_, err = (&Client{Runner: runner}).Enable(context.Background(), "marie", false, "une phrase de passe")
	if err == nil || strings.Contains(err.Error(), "phrase") {
		t.Fatalf("mot de passe dans l'erreur : %v", err)
	}
}

func TestSync(t *testing.T) {
	runner := &recorder{out: `{"ok": true, "removed": []}`}
	if err := (&Client{Runner: runner}).Sync(context.Background(), map[string]bool{"paul": false, "marie": true}); err != nil {
		t.Fatal(err)
	}
	if runner.stdin != "marie 1\npaul 0\n" {
		t.Fatalf("liste : %q", runner.stdin)
	}
}

const testKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"

// Clés collées : lignes vides et commentaires sautés ; options, type changé,
// texte quelconque refusés.
func TestParseKeys(t *testing.T) {
	keys, err := ParseKeys("\r\n" + testKey + " marie@pc\r\n# vieux portable\n\n")
	if err != nil || len(keys) != 1 || keys[0] != testKey+" marie@pc" {
		t.Fatalf("ParseKeys : %q %v", keys, err)
	}
	for _, bad := range []string{
		`command="rm -rf /" ` + testKey,
		"ssh-rsa " + strings.Fields(testKey)[1],
		"ssh-ed25519 pas-du-base64",
		"bonjour",
		testKey + " a\x00b",
	} {
		if _, err := ParseKeys(bad); err == nil {
			t.Errorf("clé acceptée : %q", bad)
		}
	}
	if _, err := ParseKeys(strings.Repeat(testKey+"\n", MaxKeys+1)); err == nil {
		t.Error("trop de clés acceptées")
	}
}

func TestSetKeys(t *testing.T) {
	runner := &recorder{out: `{"ok": true, "user": "pia-marie", "count": 1}`}
	client := &Client{Runner: runner}
	if err := client.SetKeys(context.Background(), "marie", []string{testKey}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(runner.args, " ") != "keys" || runner.stdin != "marie\n"+testKey+"\n" {
		t.Fatalf("appel : %v %q", runner.args, runner.stdin)
	}
	if err := client.SetKeys(context.Background(), "marie", nil); err != nil || runner.stdin != "marie\n" {
		t.Fatalf("clés retirées : %q %v", runner.stdin, err)
	}
}
