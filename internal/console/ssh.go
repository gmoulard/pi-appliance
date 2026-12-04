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

package console

// Connexion SSH avec son compte de la console (« Mon compte », spécification
// 8.1, demande de l'utilisateur du 2026-12-03) : la personne ouvre une
// session sur le Pi par SSH, avec son nom et son mot de passe de la console.
// Un compte système est créé à son nom (sshlogin, ssh-login.sh) ; sudo pour
// les administrateurs. Ouvert depuis la maison seulement (SSH ne l'est que
// là), jamais aux invités ; le mot de passe suit celui de la console.

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gmoulard/pi-appliance/internal/auth"
	"github.com/gmoulard/pi-appliance/internal/sshlogin"
)

// SSHLoginState : état montré par GET api/account/ssh.
type SSHLoginState struct {
	// Available : la console sait ouvrir SSH sur ce Pi.
	Available bool `json:"available"`
	// Allowed : ce compte peut avoir SSH (pas un invité).
	Allowed bool `json:"allowed"`
	// Enabled : ce compte a son compte système ; User : son nom sur le Pi.
	Enabled bool   `json:"enabled"`
	User    string `json:"user,omitempty"`
	// Host : adresse du Pi à la maison (<nom>.local).
	Host string `json:"host"`
	// Active : SSH en marche sur le Pi.
	Active bool `json:"active"`
	// PasswordAuth : SSH accepte les mots de passe.
	PasswordAuth bool `json:"password_auth"`
	// FromInternet : la demande vient d'internet, où SSH ne s'ouvre pas.
	FromInternet bool `json:"from_internet"`
	// PublicKeys : clés publiques du compte système (authorized_keys).
	PublicKeys []string `json:"public_keys"`
}

// SSHLoginRequest : POST api/account/ssh, PUT api/account/ssh/keys. Le mot
// de passe de la console est toujours demandé ; PublicKeys : clés publiques
// collées, une par ligne, qui remplacent les précédentes (facultatives à
// l'ouverture).
type SSHLoginRequest struct {
	Password   string `json:"password"`
	PublicKeys string `json:"public_keys"`
}

// SSHAccounts : comptes de la console qui peuvent garder SSH (nom →
// administrateur) : administrateurs et utilisateurs, jamais les invités ni
// les invitations en attente.
func SSHAccounts(accounts *auth.Store) func() map[string]bool {
	return func() map[string]bool {
		allowed := map[string]bool{}
		for _, account := range accounts.List() {
			if account.Invited || account.Role == auth.RoleGuest {
				continue
			}
			allowed[account.Name] = account.Role == auth.RoleAdmin
		}
		return allowed
	}
}

func sshAllowed(account auth.Account) bool {
	return account.Role == auth.RoleAdmin || account.Role == auth.RoleUser
}

func (c *console) sshLoginRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+BasePath+"/api/account/ssh", c.ownAccount(c.sshLoginStatus))
	mux.HandleFunc("POST "+BasePath+"/api/account/ssh", c.ownAccount(c.sshLoginEnable))
	mux.HandleFunc("DELETE "+BasePath+"/api/account/ssh", c.ownAccount(c.sshLoginDisable))
	mux.HandleFunc("PUT "+BasePath+"/api/account/ssh/keys", c.ownAccount(c.sshLoginKeys))
}

func (c *console) sshLoginState(r *http.Request, account auth.Account) (SSHLoginState, error) {
	state := SSHLoginState{
		Available:    c.SSHLogin != nil,
		Allowed:      sshAllowed(account),
		Host:         c.piName() + ".local",
		FromInternet: c.fromInternet(r),
		PublicKeys:   []string{},
	}
	if c.SSHLogin == nil {
		return state, nil
	}
	status, err := c.SSHLogin.Status(r.Context())
	if err != nil {
		return state, err
	}
	state.Available = status.Installed
	state.User = status.Accounts[account.Name]
	state.Enabled = state.User != ""
	if keys := status.Keys[account.Name]; state.Enabled && keys != nil {
		state.PublicKeys = keys
	}
	state.Active, state.PasswordAuth = status.Active, status.PasswordAuth
	return state, nil
}

func (c *console) sshLoginStatus(w http.ResponseWriter, r *http.Request, account auth.Account) {
	state, err := c.sshLoginState(r, account)
	if err != nil {
		log.Printf("SSH : %v", err)
		writeError(w, http.StatusInternalServerError, "L'état de SSH est illisible pour l'instant.")
		return
	}
	writeJSON(w, http.StatusOK, state)
}

// sshLoginCheck : demande permise (SSH réglable, pas un invité, depuis la
// maison) et mot de passe de la console vérifié ; sinon la réponse est écrite.
func (c *console) sshLoginCheck(w http.ResponseWriter, r *http.Request, account auth.Account, password string) bool {
	switch {
	case c.SSHLogin == nil:
		writeError(w, http.StatusNotImplemented, "SSH ne se règle pas depuis la console sur ce Pi.")
		return false
	case !sshAllowed(account):
		writeError(w, http.StatusForbidden, "Les comptes invités n'ont pas accès à SSH.")
		return false
	case c.fromInternet(r):
		writeError(w, http.StatusForbidden, "SSH ne s'ouvre que depuis la maison : faites-le depuis le réseau de la maison.")
		return false
	}
	if _, err := c.Accounts.CheckOwnPassword(account.Name, password); err != nil {
		if errors.Is(err, auth.ErrCredentials) {
			writeError(w, http.StatusUnauthorized, "Mot de passe incorrect.")
			return false
		}
		writeAuthError(w, err)
		return false
	}
	return true
}

// sshLoginEnable : POST api/account/ssh {"password", "public_keys"}. Le mot
// de passe de la console, vérifié, devient celui du compte système ; les
// clés publiques données sont posées dans son authorized_keys.
func (c *console) sshLoginEnable(w http.ResponseWriter, r *http.Request, account auth.Account) {
	var request SSHLoginRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	keys, err := sshlogin.ParseKeys(request.PublicKeys)
	if err != nil {
		sshLoginError(w, err, "")
		return
	}
	if !c.sshLoginCheck(w, r, account, request.Password) {
		return
	}
	user, err := c.SSHLogin.Enable(r.Context(), account.Name, account.Role == auth.RoleAdmin, request.Password)
	if err != nil {
		sshLoginError(w, err, "SSH n'a pas pu être ouvert pour votre compte.")
		return
	}
	log.Printf("SSH : ouvert pour %s (compte système %s)", account.Name, user)
	if len(keys) > 0 {
		if err := c.SSHLogin.SetKeys(r.Context(), account.Name, keys); err != nil {
			sshLoginError(w, err, "SSH est autorisé, mais votre clé publique n'a pas pu être enregistrée : réessayez dans « Clés publiques ».")
			return
		}
		log.Printf("SSH : %d clé(s) publique(s) pour %s", len(keys), account.Name)
	}
	c.sshLoginStatus(w, r, account)
}

// sshLoginKeys : PUT api/account/ssh/keys {"password", "public_keys"} :
// les clés publiques du compte système sont remplacées (aucune : retirées).
func (c *console) sshLoginKeys(w http.ResponseWriter, r *http.Request, account auth.Account) {
	var request SSHLoginRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	keys, err := sshlogin.ParseKeys(request.PublicKeys)
	if err != nil {
		sshLoginError(w, err, "")
		return
	}
	if !c.sshLoginCheck(w, r, account, request.Password) {
		return
	}
	if err := c.SSHLogin.SetKeys(r.Context(), account.Name, keys); err != nil {
		sshLoginError(w, err, "Les clés publiques n'ont pas pu être enregistrées.")
		return
	}
	log.Printf("SSH : %d clé(s) publique(s) pour %s", len(keys), account.Name)
	c.sshLoginStatus(w, r, account)
}

// sshLoginDisable : DELETE api/account/ssh ; permis partout.
func (c *console) sshLoginDisable(w http.ResponseWriter, r *http.Request, account auth.Account) {
	if c.SSHLogin == nil {
		writeError(w, http.StatusNotImplemented, "SSH ne se règle pas depuis la console sur ce Pi.")
		return
	}
	if err := c.SSHLogin.Disable(r.Context(), account.Name); err != nil {
		sshLoginError(w, err, "SSH n'a pas pu être fermé pour votre compte.")
		return
	}
	log.Printf("SSH : fermé pour %s", account.Name)
	c.sshLoginStatus(w, r, account)
}

func sshLoginError(w http.ResponseWriter, err error, message string) {
	var failure sshlogin.Failure
	if errors.As(err, &failure) {
		status := http.StatusConflict
		if failure.Code == "invalid" {
			status = http.StatusBadRequest
		}
		writeError(w, status, failure.Message)
		return
	}
	log.Printf("SSH : %v", err)
	writeError(w, http.StatusInternalServerError, message)
}

// sshPasswordChanged reporte un nouveau mot de passe de la console sur le
// compte SSH de la personne, si elle en a un.
func (c *console) sshPasswordChanged(name, password string) {
	if c.SSHLogin == nil {
		return
	}
	if err := c.SSHLogin.SetPassword(context.Background(), name, password); err != nil {
		log.Printf("SSH : nouveau mot de passe de %s pas reporté : %v", name, err)
	}
}

// sshSync suit tout de suite un compte supprimé ou dont le rôle change, sans
// attendre la synchronisation de la minute (sshlogin.Client.Run).
func (c *console) sshSync() {
	if c.SSHLogin == nil || c.Accounts == nil {
		return
	}
	if err := c.SSHLogin.Sync(context.Background(), SSHAccounts(c.Accounts)()); err != nil {
		log.Printf("SSH : %v", err)
	}
}
