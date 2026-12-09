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
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gmoulard/pi-appliance/marketplace"
)

// Qui ouvre la page d'un service (spécification 8.2) : six choix (TODO-2.99),
// de la maison seulement avec double authentification à tout le monde sur
// internet, et AccessAdmins posé par le manifeste.
const (
	// AccessPublic : tout le monde, depuis internet.
	AccessPublic = "public"
	// AccessUsers : les personnes connectées à la console (forward auth).
	AccessUsers = "users"
	// AccessUsersTwoFactor : comme AccessUsers, comptes avec double authentification.
	AccessUsersTwoFactor = "users-2fa"
	// AccessHome : les appareils de la maison (et du VPN) seulement.
	AccessHome = "home"
	// AccessHomeUsers : la maison seulement, personnes connectées à la console.
	AccessHomeUsers = "home-users"
	// AccessHomeTwoFactor : la maison seulement, comptes avec double authentification.
	AccessHomeTwoFactor = "home-2fa"
	// AccessAdmins : les administrateurs de la console, depuis la maison (et
	// le VPN). Réservé aux applications qui ont la main sur tout le Pi
	// (Portainer) : posé par leur manifeste, jamais choisi ni changé.
	AccessAdmins = "admins"
)

// HomeOnly : niveau d'accès fermé depuis internet (jamais publié sous
// l'adresse internet du Pi).
func HomeOnly(access string) bool {
	return access == AccessHome || access == AccessHomeUsers || access == AccessHomeTwoFactor || access == AccessAdmins
}

// NeedsAccount : niveau d'accès derrière la vérification d'accès de la
// console, qui pose Remote-User (comptes du Pi).
func NeedsAccount(access string) bool {
	return access == AccessUsers || access == AccessUsersTwoFactor || access == AccessHomeUsers || access == AccessHomeTwoFactor || access == AccessAdmins
}

// Middlewares Traefik définis dans system/etc/pi-appliance/traefik/dynamic/console.yml.
const (
	authMiddleware = "pi-appliance-auth@file"
	// auth2FAMiddleware : comme authMiddleware, comptes avec double authentification seulement.
	auth2FAMiddleware = "pi-appliance-auth-2fa@file"
	homeMiddleware    = "pi-appliance-home@file"
	adminsMiddleware  = homeMiddleware + ",pi-appliance-admins@file"
	// towerMiddleware : efface Remote-* sur les routeurs ouverts de la tour de contrôle.
	towerMiddleware = "pi-appliance-tower@file"
	// errorsMiddleware : page « service indisponible » de la console quand le
	// service ne répond pas (502 à 504), en premier sur chaque routeur.
	errorsMiddleware = "pi-appliance-errors@file"
)

// routerMiddlewares : middlewares du routeur Traefik d'un service, la page
// d'erreur puis celui de son niveau d'accès ; vide : aucun.
func routerMiddlewares(app, access string) string {
	var chain []string
	// NE PAS mettre la page d'erreur devant la tour de contrôle : elle remplace son refus 503 en JSON par du HTML, que les consoles prennent pour une tour muette.
	if app == TowerApp {
		chain = append(chain, towerMiddleware)
	} else {
		chain = append(chain, errorsMiddleware)
	}
	if middleware := accessMiddleware(app, access); middleware != "" {
		chain = append(chain, middleware)
	}
	return strings.Join(chain, ",")
}

// TowerApp : la tour de contrôle pi-appliance. Ses pages TowerPrivatePath
// (détail d'un Pi) passent par un routeur à part, réservé aux comptes
// connectés de la console (TowerPrivateMiddlewares) ; elle lit Remote-User.
const (
	TowerApp         = "pi-manager"
	TowerPrivatePath = "/pi/"
)

// TowerPrivateMiddlewares : middlewares du routeur protégé de la tour.
// NE PAS y mettre towerMiddleware : il effacerait Remote-User, posé par
// pi-appliance-auth, et la tour refuserait tout le monde.
func TowerPrivateMiddlewares() []string {
	return []string{errorsMiddleware, authMiddleware}
}

// setMiddlewares écrit l'étiquette des middlewares du routeur, retirée quand il n'y en a aucun.
func setMiddlewares(labels map[string]any, router, middlewares string) {
	if middlewares == "" {
		delete(labels, router+".middlewares")
		return
	}
	labels[router+".middlewares"] = middlewares
}

// ValidAccess dit si un niveau d'accès peut être choisi par l'administrateur
// (AccessAdmins ne vient que du manifeste).
func ValidAccess(access string) bool {
	switch access {
	case AccessPublic, AccessUsers, AccessUsersTwoFactor, AccessHome, AccessHomeUsers, AccessHomeTwoFactor:
		return true
	}
	return false
}

// accessMiddleware : middleware Traefik du niveau d'accès ; vide : public.
// Etherpad a le sien, qui accepte aussi ses liens de partage (etherpad.go),
// pour AccessUsers seulement. pi-appliance-home passe en premier : un
// appareil hors de la maison n'est pas renvoyé vers la connexion.
func accessMiddleware(app, access string) string {
	switch access {
	case AccessUsers:
		if app == EtherpadApp {
			return padMiddleware
		}
		return authMiddleware
	case AccessUsersTwoFactor:
		return auth2FAMiddleware
	case AccessHome:
		return homeMiddleware
	case AccessHomeUsers:
		return homeMiddleware + "," + authMiddleware
	case AccessHomeTwoFactor:
		return homeMiddleware + "," + auth2FAMiddleware
	case AccessAdmins:
		return adminsMiddleware
	}
	return ""
}

// webAccess : niveau d'accès gardé à l'installation ; vide pour un service
// sans page web, public quand rien n'est choisi (Docker Compose libre).
func webAccess(app marketplace.App) string {
	if app.Port == 0 {
		// Sans page web, pas de Traefik : seul « home » compte, appliqué par
		// le pare-feu des ports du Pi (homeports.go).
		if app.Access == AccessHome {
			return AccessHome
		}
		return ""
	}
	if app.Access == "" {
		return AccessPublic
	}
	return app.Access
}

// SetAccess change qui ouvre la page d'un service : les labels Traefik sont
// réécrits et le service redémarré ; s'il ne redémarre pas, l'ancien niveau
// est remis. Un service réservé aux administrateurs (AccessAdmins) le reste.
func (m *Manager) SetAccess(ctx context.Context, name, access string) (Instance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !ValidAccess(access) {
		return Instance{}, fmt.Errorf("%w : niveau d'accès « %s » inconnu (public, users ou home)", ErrInvalid, access)
	}
	if err := m.installed(name); err != nil {
		return Instance{}, err
	}
	dir := m.serviceDir(name)
	statePath := filepath.Join(dir, stateName)
	data, err := os.ReadFile(statePath)
	if err != nil {
		return Instance{}, err
	}
	var instance Instance
	if err := json.Unmarshal(data, &instance); err != nil {
		return Instance{}, fmt.Errorf("%s : %w", statePath, err)
	}
	if instance.NoWebPage {
		return Instance{}, fmt.Errorf("%w : %s n'a pas de page web, son accès ne se règle pas ici", ErrInvalid, name)
	}
	if instance.Access == AccessAdmins {
		return Instance{}, fmt.Errorf("%w : %s a la main sur tout le Pi, il reste réservé aux administrateurs, à la maison", ErrInvalid, name)
	}
	overridePath := filepath.Join(dir, overrideName)
	previous, err := os.ReadFile(overridePath)
	if err != nil {
		return Instance{}, err
	}
	app := instance.App
	// NE PAS exiger la connexion d'Etherpad sans le mot de passe de son compte
	// interne (installé avant les liens de partage) : plus personne n'entrerait.
	if _, ok := m.etherpadAuthorization(name); app == EtherpadApp && !ok {
		app = ""
	}
	updated, err := withAccess(previous, name, app, access)
	if err != nil {
		return Instance{}, err
	}
	if err := os.WriteFile(overridePath, updated, 0o600); err != nil {
		return Instance{}, err
	}
	// Les labels ne changent qu'en recréant le conteneur.
	if output, err := m.compose(ctx, name, "up", "--detach", "--wait"); err != nil {
		failure := trimOutput(output, err)
		if writeErr := os.WriteFile(overridePath, previous, 0o600); writeErr != nil {
			return Instance{}, fmt.Errorf("%s n'a pas redémarré (%s) et l'ancien réglage n'a pas pu être remis : %v", name, failure, writeErr)
		}
		if output, err := m.compose(context.WithoutCancel(ctx), name, "up", "--detach", "--wait"); err != nil {
			return Instance{}, fmt.Errorf("%s n'a pas redémarré (%s), ni avec l'ancien réglage : %s", name, failure, trimOutput(output, err))
		}
		return Instance{}, fmt.Errorf("%s n'a pas redémarré, l'ancien réglage est remis : %s", name, failure)
	}
	instance.Access = access
	if err := writeJSON(statePath, instance, 0o600); err != nil {
		return Instance{}, err
	}
	return instance, nil
}

// withAccess pose la page d'erreur et le middleware d'accès (aucun pour public) sur le
// routeur Traefik du service dans le fichier pi-appliance.override.json.
func withAccess(override []byte, name, app, access string) ([]byte, error) {
	var file map[string]any
	if err := json.Unmarshal(override, &file); err != nil {
		return nil, fmt.Errorf("réglages de %s illisibles : %w", name, err)
	}
	router := "traefik.http.routers.pi-" + name
	services, _ := file["services"].(map[string]any)
	found := false
	for _, value := range services {
		service, _ := value.(map[string]any)
		labels, _ := service["labels"].(map[string]any)
		if _, ok := labels[router+".rule"]; !ok {
			continue
		}
		found = true
		setMiddlewares(labels, router, routerMiddlewares(app, access))
		if app == EtherpadApp {
			service["environment"] = etherpadEnvironment(access)
		}
		if app == DokuWikiApp {
			service["environment"] = dokuwikiEnvironment(access)
		}
	}
	if !found {
		return nil, fmt.Errorf("%w : la page web de %s est introuvable dans ses réglages", ErrInvalid, name)
	}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// fullControl : options qui donnent tous les droits sur le Pi, comme le compte
// root (custom.go) : accès à Docker, conteneur privilégié, programmes du Pi
// visibles (pid: host, qui permet d'arrêter tout programme du Pi et, avec un
// conteneur privilégié, d'y lancer des commandes : Claude Code). Les droits
// ajoutés limités du VPN (cap_add) n'en sont pas.
var fullControl = map[string]bool{"docker-socket": true, "privileged": true, "host-pid": true}

// MarketplaceRisks : options d'une application de la marketplace qui donnent
// tous les droits sur le Pi (accès à Docker, conteneur privilégié, pid: host), à faire
// confirmer par l'administrateur avant de l'installer. Une application qui en
// a doit être réservée aux administrateurs, à la maison (access: admins) :
// sinon elle est refusée. L'accès aux caméras du Pi (CameraApp) est aussi à
// confirmer, sans réserver l'application aux administrateurs.
func MarketplaceRisks(app marketplace.App) ([]Risk, error) {
	_, risks, err := AnalyzeCompose(app.Compose)
	if err != nil {
		return nil, err
	}
	var full []Risk
	for _, risk := range risks {
		if fullControl[risk.Code] {
			full = append(full, risk)
		}
	}
	if len(full) > 0 && app.Access != AccessAdmins {
		return nil, fmt.Errorf("%w : %s a la main sur tout le Pi, son manifeste doit le réserver aux administrateurs, à la maison (access: admins)", ErrInvalid, app.Name)
	}
	// Caméras : installation confirmée (vie privée, camera.go).
	if app.ID == CameraApp {
		full = append(full, cameraRisks()...)
	}
	return full, nil
}
