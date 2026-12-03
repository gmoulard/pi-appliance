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
	"os"
	"regexp"
	"strings"
	"testing"
)

// La page de manuel (man pia, posée par install.sh avec system/usr) reprend
// chaque commande et chaque option des aides de pia.
func TestManPage(t *testing.T) {
	data, err := os.ReadFile("../../system/usr/local/share/man/man1/pia.1")
	if err != nil {
		t.Fatal(err)
	}
	if alias, err := os.ReadFile("../../system/usr/local/share/man/man1/pi-appliance.1"); err != nil || string(alias) != ".so man1/pia.1\n" {
		t.Fatalf("pi-appliance.1 : %q %v", alias, err)
	}
	text := regexp.MustCompile(`\f[BIRP]`).ReplaceAllString(string(data), "")
	text = strings.NewReplacer(`\-`, "-", `"`, " ").Replace(text)
	text = strings.Join(strings.Fields(text), " ")
	word := regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	gap := regexp.MustCompile(`\s{2,}`)
	for _, aide := range []string{help, userHelp, mailHelp} {
		for _, option := range regexp.MustCompile(`(^|[\s\[(])(--?[a-z][a-z0-9-]*)`).FindAllStringSubmatch(aide, -1) {
			if !strings.Contains(text, option[2]) {
				t.Errorf("option %s absente de la page de manuel", option[2])
			}
		}
		for _, line := range strings.Split(aide, "\n") {
			// Commande en début de ligne, avant sa description (deux espaces ou plus).
			fields := strings.Fields(gap.Split(strings.TrimSpace(line), 2)[0])
			if len(fields) < 2 || fields[0] != "pia" {
				continue
			}
			command := "pia"
			for _, next := range fields[1:] {
				alternatives := strings.Split(next, "|")
				if !word.MatchString(alternatives[0]) {
					break
				}
				command += " " + alternatives[0]
				for _, other := range alternatives[1:] {
					if !strings.Contains(text, " "+other) {
						t.Errorf("%s absent de la page de manuel", other)
					}
				}
				if len(alternatives) > 1 {
					break
				}
			}
			if !strings.Contains(text, command) {
				t.Errorf("« %s » absent de la page de manuel", command)
			}
		}
	}
	if !strings.Contains(help, "man pia") {
		t.Error("l'aide ne renvoie pas à man pia")
	}
}
