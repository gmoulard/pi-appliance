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
	"fmt"
	"os"
	"path/filepath"

	"github.com/gmoulard/pi-appliance/marketplace"
)

// Password : un mot de passe tiré au hasard par la console à l'installation
// (paramètre « generate » du manifeste), relu dans le .env du service pour
// être montré de nouveau sur sa fiche (spécification 6.2, TODO-2.86).
type Password struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// HasPasswords : le manifeste tire au moins un mot de passe au hasard.
func HasPasswords(app marketplace.App) bool {
	for _, parameter := range app.Parameters {
		if parameter.Generate {
			return true
		}
	}
	return false
}

// Passwords rend les mots de passe tirés au hasard d'un service installé,
// d'après son manifeste installé (et non celui du catalogue, qui a pu changer)
// et son .env. Un Docker Compose libre n'en a pas : son .env se lit ailleurs.
func (m *Manager) Passwords(name string) ([]Password, error) {
	instance, err := m.instance(name)
	if err != nil {
		return nil, err
	}
	passwords := []Password{}
	if instance.App == CustomApp {
		return passwords, nil
	}
	dir := m.serviceDir(name)
	data, err := os.ReadFile(filepath.Join(dir, composeName))
	if err != nil {
		return nil, err
	}
	app, err := marketplace.Parse(instance.App, data)
	if err != nil {
		return nil, fmt.Errorf("manifeste installé de %s illisible : %w", name, err)
	}
	env, err := readEnv(filepath.Join(dir, envName))
	if err != nil {
		return nil, err
	}
	for _, parameter := range app.Parameters {
		if parameter.Generate && env[parameter.Name] != "" {
			label := parameter.Label
			if label == "" {
				label = parameter.Name
			}
			passwords = append(passwords, Password{Label: label, Value: env[parameter.Name]})
		}
	}
	return passwords, nil
}
