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

// passwordChange : comment l'application prend un nouveau mot de passe. Le
// .env est réécrit et le service relancé (le conteneur reçoit la nouvelle
// variable) ; exec : commande lancée ensuite dans le conteneur (compose exec
// -T), qui lit le mot de passe dans sa variable, jamais dans ses arguments ;
// restart : conteneur redémarré après exec ; portainer : changé par l'API de
// Portainer, avec l'ancien mot de passe, sans relance. Liste dans le code,
// pas de clé de manifeste (spécification 6.5) ; un paramètre absent ne se
// change pas.
type passwordChange struct {
	exec      []string
	restart   string
	portainer bool
}

const (
	dokuwikiPassword = `$f = "/storage/conf/users.auth.php"; $lines = file($f); $done = false;
foreach ($lines as $i => $line) { $parts = explode(":", $line); if ($parts[0] === "admin" && count($parts) > 2) { $parts[1] = password_hash(getenv("DOKUWIKI_ADMIN_PASSWORD"), PASSWORD_BCRYPT); $lines[$i] = implode(":", $parts); $done = true; } }
if (!$done) { fwrite(STDERR, "compte admin absent de DokuWiki\n"); exit(1); }
file_put_contents($f, implode("", $lines));`
	wordpressPassword = `$_SERVER["HTTP_HOST"] = "localhost"; $_SERVER["HTTPS"] = "on";
require "/var/www/html/wp-load.php";
$user = get_user_by("login", "admin");
if (!$user) { fwrite(STDERR, "compte admin absent de WordPress\n"); exit(1); }
wp_set_password(getenv("WORDPRESS_ADMIN_PASSWORD"), $user->ID);`
	motioneyePassword = `import gettext, os, sys
gettext.install("motioneye")
from motioneye import config, settings
settings.CONF_PATH = "/etc/motioneye"
settings.MEDIA_PATH = "/var/lib/motioneye"
settings.config_file = "/etc/motioneye/motioneye.conf"
getattr(config, sys.argv[1])(os.environ[sys.argv[2]])`
	raspismsPassword = `$db = new PDO("mysql:host=" . getenv("DATABASE_HOST") . ";dbname=" . getenv("DATABASE_NAME"), getenv("DATABASE_USER"), getenv("DATABASE_PASSWORD"));
$update = $db->prepare("UPDATE user SET password = ? WHERE email = ?");
$update->execute([password_hash(getenv("ADMIN_PASSWORD"), PASSWORD_DEFAULT), getenv("ADMIN_EMAIL")]);
if ($update->rowCount() !== 1) { fwrite(STDERR, "compte administrateur absent de RaspiSMS
"); exit(1); }`
)

var passwordChanges = map[string]passwordChange{
	// Repris par l'application à chaque démarrage.
	"FILEBROWSER_ADMIN_PASSWORD": {},
	"N8N_ADMIN_PASSWORD":         {}, // N8N_INSTANCE_OWNER_MANAGED_BY_ENV
	"ETHERPAD_ADMIN_PASSWORD":    {}, // ADMIN_PASSWORD lu par settings.json
	"SAMBA_PASSWORD":             {}, // compte « partage » recréé par l'image (ACCOUNT_partage)
	// Posés à la création du compte : changés dans l'application.
	"DOKUWIKI_ADMIN_PASSWORD":  {exec: []string{"wiki", "php", "-r", dokuwikiPassword}},
	"WORDPRESS_ADMIN_PASSWORD": {exec: []string{"app", "php", "-r", wordpressPassword}},
	"NEXTCLOUD_ADMIN_PASSWORD": {exec: []string{"--user", "www-data", "app", "sh", "-c", `OC_PASS="$NEXTCLOUD_ADMIN_PASSWORD" exec php occ user:resetpassword --password-from-env admin`}},
	// Mot de passe dans une variable psql (:'pw'), jamais dans le texte SQL.
	"POSTGRES_PASSWORD":        {exec: []string{"db", "sh", "-c", `printf '%s\n' "ALTER USER postgres PASSWORD :'pw';" | psql -v ON_ERROR_STOP=1 -U postgres -v pw="$POSTGRES_PASSWORD"`}},
	"MOTIONEYE_ADMIN_PASSWORD": {exec: []string{"motioneye", "python3", "-c", motioneyePassword, "set_admin_password", "MOTIONEYE_ADMIN_PASSWORD"}, restart: "motioneye"},
	"MOTIONEYE_VIEW_PASSWORD":  {exec: []string{"motioneye", "python3", "-c", motioneyePassword, "set_normal_password", "MOTIONEYE_VIEW_PASSWORD"}, restart: "motioneye"},
	"PORTAINER_ADMIN_PASSWORD": {portainer: true},
	"RASPISMS_ADMIN_PASSWORD":  {exec: []string{"app", "php", "-r", raspismsPassword}},
	"PGADMIN_MOT_DE_PASSE":     {exec: []string{"pgadmin", "sh", "-c", `exec /venv/bin/python3 /pgadmin4/setup.py update-user "$PGADMIN_DEFAULT_EMAIL" --password "$PGADMIN_DEFAULT_PASSWORD"`}},
}

// ErrPasswordKept : le nouveau mot de passe n'a pas pu être pris, l'ancien est remis.
var ErrPasswordKept = errors.New("mot de passe gardé")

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
			Value: env[parameter.Name], Changeable: changeable(parameter.Name),
		})
	}
	return passwords, nil
}

// changeable : la console sait changer ce mot de passe (passwordChanges).
func changeable(parameter string) bool {
	_, ok := passwordChanges[parameter]
	return ok
}

// SetPassword change le mot de passe d'un compte d'application
// (passwordChanges) : nouveau .env, service relancé, puis commande dans le
// conteneur s'il le faut ; en cas d'échec, l'ancien .env est remis et le
// service relancé avec (TODO-2.86).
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
	change, ok := passwordChanges[parameter]
	if !ok {
		return fmt.Errorf("%w : la console ne sait pas changer ce mot de passe ; changez-le dans l'application elle-même", ErrInvalid)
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
	old := env[parameter]
	env[parameter] = value
	if change.portainer {
		// Portainer ne relit pas son mot de passe : changé par son API d'abord,
		// .env ensuite (pour l'afficher), sans relance.
		if err := m.portainerPassword(ctx, name, old, value); err != nil {
			return err
		}
		return writeEnv(dir, env)
	}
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
	if err == nil && len(change.exec) > 0 {
		output, err = m.compose(ctx, name, append([]string{"exec", "-T"}, change.exec...)...)
	}
	if err == nil && change.restart != "" {
		output, err = m.compose(ctx, name, "restart", change.restart)
	}
	if err == nil {
		return nil
	}
	failure := trimOutput(output, err)
	restoreFile(filepath.Join(dir, envName), previous)
	if output, err := m.compose(context.WithoutCancel(ctx), name, "up", "--detach", "--wait", "--remove-orphans"); err != nil {
		return fmt.Errorf("le nouveau mot de passe n'a pas pu être pris (%s), et le service ne redémarre pas avec l'ancien : %s", failure, trimOutput(output, err))
	}
	return fmt.Errorf("%w : %s", ErrPasswordKept, failure)
}
