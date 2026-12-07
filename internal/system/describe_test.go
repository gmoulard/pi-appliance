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

package system

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDescribe(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	saved := []string{modelPath, osReleasePath, kernelPath, uptimePath}
	t.Cleanup(func() { modelPath, osReleasePath, kernelPath, uptimePath = saved[0], saved[1], saved[2], saved[3] })
	modelPath = write("model", "Raspberry Pi 4 Model B Rev 1.1\x00")
	osReleasePath = write("os-release", "NAME=\"Debian\"\nPRETTY_NAME=\"Debian GNU/Linux 13 (trixie)\"\n")
	kernelPath = write("osrelease", "6.18.60+rpt-rpi-v8\n")
	uptimePath = write("uptime", "3600.42 1234.00\n")
	now := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	got := Describe(now)
	want := Description{Model: "Raspberry Pi 4 Model B Rev 1.1", System: "Debian GNU/Linux 13 (trixie)", Kernel: "6.18.60+rpt-rpi-v8", BootedAt: time.Date(2026, 12, 7, 17, 0, 0, 0, time.UTC)}
	if got != want {
		t.Fatalf("%+v, attendu %+v", got, want)
	}
	modelPath = filepath.Join(dir, "absent")
	if Describe(now).Model != "" {
		t.Fatal("modèle inventé")
	}
}
