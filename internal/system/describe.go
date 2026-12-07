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
	"strconv"
	"strings"
	"time"
)

// Description : ce qu'est le Pi (modèle, système, noyau, démarrage), envoyé à
// la tour de contrôle avec l'état du Pi ; vide quand c'est inconnu.
type Description struct {
	Model    string
	System   string
	Kernel   string
	BootedAt time.Time
}

var (
	modelPath     = "/proc/device-tree/model"
	osReleasePath = "/etc/os-release"
	kernelPath    = "/proc/sys/kernel/osrelease"
	uptimePath    = "/proc/uptime"
)

// Describe lit la description du Pi ; now sert à dater son démarrage.
func Describe(now time.Time) Description {
	var d Description
	if data, err := os.ReadFile(modelPath); err == nil {
		d.Model = strings.TrimSpace(strings.TrimRight(string(data), "\x00"))
	}
	if data, err := os.ReadFile(osReleasePath); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if value, ok := strings.CutPrefix(line, "PRETTY_NAME="); ok {
				d.System = strings.Trim(strings.TrimSpace(value), `"'`)
			}
		}
	}
	if data, err := os.ReadFile(kernelPath); err == nil {
		d.Kernel = strings.TrimSpace(string(data))
	}
	if data, err := os.ReadFile(uptimePath); err == nil {
		if fields := strings.Fields(string(data)); len(fields) > 0 {
			if seconds, err := strconv.ParseFloat(fields[0], 64); err == nil && seconds >= 0 {
				d.BootedAt = now.Add(-time.Duration(seconds * float64(time.Second))).Truncate(time.Second)
			}
		}
	}
	return d
}
