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
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gmoulard/pi-appliance/marketplace"
)

// Password : un mot de passe tiré au hasard par la console à l'installation
// (paramètre « generate » du manifeste), relu dans le .env du service pour
// être montré de nouveau sur sa fiche (spécification 6.2, TODO-2.86).
// Username : l'identifiant du compte, à côté du mot de passe (vide : inconnu).
// Name : la variable du manifeste ; Changeable : la console peut le changer
// (SetPassword).
type Password struct {
	Name       string `json:"name"`
	Label      string `json:"label"`
	Username   string `json:"username,omitempty"`
	Value      string `json:"value"`
	Changeable bool   `json:"changeable,omitempty"`
}

// changeablePasswords : mots de passe que l'application reprend à chaque
// démarrage ; les autres (WordPress, Nextcloud, Portainer, DokuWiki,
// PostgreSQL, Caméra) ne servent qu'à la création du compte : les changer
// dans le .env ne changerait rien dans l'application. Liste dans le code,
// pas de clé de manifeste (spécification 6.5).
var changeablePasswords = map[string]bool{
	"FILEBROWSER_ADMIN_PASSWORD": true, // FILEBROWSER_ADMIN_PASSWORD remis à chaque démarrage
	"N8N_ADMIN_PASSWORD":         true, // N8N_INSTANCE_OWNER_MANAGED_BY_ENV
	"ETHERPAD_ADMIN_PASSWORD":    true, // ADMIN_PASSWORD lu par settings.json à chaque démarrage
}

const (
	minServicePassword = 12
	maxServicePassword = 128
)

// labelUsername : identifiant dit par le libellé du manifeste, « (identifiant
// admin) », « (utilisateur postgres) », « (adresse e-mail admin@…) ».
var labelUsername = regexp.MustCompile(`\((?:identifiant|utilisateur|adresse e-mail) ([^ )]+)\)`)

// knownUsernames : comptes dont le libellé ne dit pas l'identifiant. NE PAS
// changer plutôt le libellé du manifeste : le fichier Compose changé
// proposerait une mise à jour à chaque service installé, et les services
// installés gardent leur ancien manifeste.
var knownUsernames = map[string]string{
	"DOKUWIKI_ADMIN_PASSWORD":  "admin",
	"ETHERPAD_ADMIN_PASSWORD":  "admin",
	"NEXTCLOUD_ADMIN_PASSWORD": "admin",
}

func passwordUsername(parameter marketplace.Parameter) string {
	if match := labelUsername.FindStringSubmatch(parameter.Label); match != nil {
		return match[1]
	}
	return knownUsernames[parameter.Name]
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

// installedPasswordParameters : paramètres tirés au hasard et montrés (avec
// un libellé) du manifeste installé, et le .env du service.
func (m *Manager) installedPasswordParameters(name string) (Instance, []marketplace.Parameter, map[string]string, error) {
	instance, err := m.instance(name)
	if err != nil {
		return Instance{}, nil, nil, err
	}
	if instance.App == CustomApp {
		return instance, nil, nil, nil
	}
	dir := m.serviceDir(name)
	data, err := os.ReadFile(filepath.Join(dir, composeName))
	if err != nil {
		return Instance{}, nil, nil, err
	}
	app, err := marketplace.Parse(instance.App, data)
	if err != nil {
		return Instance{}, nil, nil, fmt.Errorf("manifeste installé de %s illisible : %w", name, err)
	}
	env, err := readEnv(filepath.Join(dir, envName))
	if err != nil {
		return Instance{}, nil, nil, err
	}
	var parameters []marketplace.Parameter
	// Sans libellé : secret interne de l'application (Etherpad), jamais
	// montré, comme à l'installation.
	for _, parameter := range app.Parameters {
		if parameter.Generate && parameter.Label != "" && env[parameter.Name] != "" {
			parameters = append(parameters, parameter)
		}
	}
	return instance, parameters, env, nil
}

// Passwords rend les mots de passe tirés au hasard d'un service installé,
// d'après son manifeste installé (et non celui du catalogue, qui a pu changer)
// et son .env. Un Docker Compose libre n'en a pas : son .env se lit ailleurs.
func (m *Manager) Passwords(name string) ([]Password, error) {
	_, parameters, env, err := m.installedPasswordParameters(name)
	if err != nil {
		return nil, err
	}
	passwords := []Password{}
	for _, parameter := range parameters {
		passwords = append(passwords, Password{
			Name: parameter.Name, Label: parameter.Label, Username: passwordUsername(parameter),
			Value: env[parameter.Name], Changeable: changeablePasswords[parameter.Name],
		})
	}
	return passwords, nil
}

// SetPassword change un mot de passe que l'application reprend à chaque
// démarrage (changeablePasswords) : nouveau .env, service relancé ; s'il ne
// redémarre pas, l'ancien .env est remis (TODO-2.86).
func (m *Manager) SetPassword(ctx context.Context, name, parameter, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, parameters, env, err := m.installedPasswordParameters(name)
	if err != nil {
		return err
	}
	found := false
	for _, p := range parameters {
		if p.Name == parameter {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("%w : %s n'a pas ce mot de passe", ErrInvalid, name)
	}
	if !changeablePasswords[parameter] {
		return fmt.Errorf("%w : l'application ne reprend ce mot de passe qu'à sa première installation ; changez-le dans l'application elle-même", ErrInvalid)
	}
	switch {
	case len([]rune(value)) < minServicePassword:
		return fmt.Errorf("%w : le mot de passe doit avoir au moins %d caractères", ErrInvalid, minServicePassword)
	case len([]rune(value)) > maxServicePassword:
		return fmt.Errorf("%w : le mot de passe doit avoir au plus %d caractères", ErrInvalid, maxServicePassword)
	case strings.ContainsAny(value, "'\r\n"):
		return fmt.Errorf("%w : le mot de passe ne doit contenir ni apostrophe ni retour à la ligne", ErrInvalid)
	}
	if env[parameter] == value {
		return nil
	}
	dir := m.serviceDir(name)
	previous, err := os.ReadFile(filepath.Join(dir, envName))
	if err != nil {
		return err
	}
	env[parameter] = value
	if err := writeEnv(dir, env); err != nil {
		restoreFile(filepath.Join(dir, envName), previous)
		return err
	}
	output, err := m.compose(ctx, name, "up", "--detach", "--wait", "--remove-orphans")
	if err == nil {
		// Un conteneur qui redémarre en boucle compte comme un échec (watch.go).
		if err = m.checkStarted(ctx, name); err != nil {
			output = nil
		}
	}
	if err == nil {
		return nil
	}
	failure := trimOutput(output, err)
	restoreFile(filepath.Join(dir, envName), previous)
	if output, err := m.compose(context.WithoutCancel(ctx), name, "up", "--detach", "--wait", "--remove-orphans"); err != nil {
		return fmt.Errorf("avec le nouveau mot de passe, le service ne démarre pas (%s), et avec l'ancien non plus : %s", failure, trimOutput(output, err))
	}
	return fmt.Errorf("%w : %s", ErrSettingsRestored, failure)
}
