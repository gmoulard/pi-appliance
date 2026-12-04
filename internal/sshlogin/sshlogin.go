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

// Package sshlogin ouvre une session SSH sur le Pi avec son compte de la
// console (« Mon compte », spécification 8.1) : un compte système au nom de
// la personne, avec le même mot de passe que la console, créé par le script
// ssh-login.sh de l'image. Les administrateurs y ont sudo ; les invités n'y
// ont pas droit. Le mot de passe suit celui de la console (SetPassword) ; un
// compte supprimé, devenu invité ou dont le rôle change est suivi dans la
// minute (Run).
package sshlogin

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
)

// DefaultScript est le script installé par l'image.
const DefaultScript = "/usr/local/lib/pi-appliance/ssh-login.sh"

// Runner lance ssh-login.sh avec ses arguments (network.Script convient).
type Runner interface {
	Run(ctx context.Context, stdin []byte, args ...string) ([]byte, error)
}

// Failure est un refus de ssh-login.sh : code pour la console, message en
// langage courant.
type Failure struct {
	Code    string `json:"error"`
	Message string `json:"message"`
}

func (f Failure) Error() string {
	return f.Message
}

// Status : réponse de « ssh-login.sh status ».
type Status struct {
	// Installed : SSH est installé sur le Pi.
	Installed bool `json:"installed"`
	// Active, Enabled : SSH en marche, et allumé au démarrage.
	Active  bool `json:"active"`
	Enabled bool `json:"enabled"`
	// PasswordAuth : SSH accepte les mots de passe (pia ssh mot-de-passe).
	PasswordAuth bool `json:"password_auth"`
	// Accounts : compte système de chaque compte de la console qui a SSH.
	Accounts map[string]string `json:"accounts"`
	// Keys : clés publiques de chaque compte (~/.ssh/authorized_keys).
	Keys map[string][]string `json:"keys"`
}

// MaxKeys : clés publiques par compte, au plus (KEYS_MAX de ssh-login.sh).
const MaxKeys = 20

const maxKeyLength = 16384

var keyTypes = []string{
	"ssh-ed25519", "ssh-rsa", "ecdsa-sha2-nistp256", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521",
	"sk-ssh-ed25519@openssh.com", "sk-ecdsa-sha2-nistp256@openssh.com",
}

// ParseKeys lit les clés publiques collées dans la console, une par ligne
// (lignes vides et commentaires sautés) : chacune « type clé [commentaire] »,
// sans option d'authorized_keys (command=, from=…), le type écrit dans la clé
// étant celui annoncé. ssh-login.sh les vérifie encore avec ssh-keygen.
func ParseKeys(text string) ([]string, error) {
	var keys []string
	for _, raw := range strings.Split(text, "\n") {
		key := strings.TrimSpace(raw)
		if key == "" || strings.HasPrefix(key, "#") {
			continue
		}
		if len(key) > maxKeyLength {
			return nil, Failure{Code: "invalid", Message: "Cette clé publique est trop longue."}
		}
		if strings.ContainsFunc(key, unicode.IsControl) || !validKey(key) {
			return nil, Failure{Code: "invalid", Message: "Ce n'est pas une clé publique SSH : collez le contenu du fichier .pub (il commence par ssh-ed25519, ssh-rsa ou ecdsa-sha2-…)."}
		}
		keys = append(keys, key)
	}
	if len(keys) > MaxKeys {
		return nil, Failure{Code: "invalid", Message: fmt.Sprintf("%d clés publiques au plus.", MaxKeys)}
	}
	return keys, nil
}

func validKey(key string) bool {
	fields := strings.Fields(key)
	if len(fields) < 2 || !slices.Contains(keyTypes, fields[0]) {
		return false
	}
	blob, err := base64.StdEncoding.DecodeString(fields[1])
	if err != nil || len(blob) < 4 {
		return false
	}
	size := binary.BigEndian.Uint32(blob)
	return uint64(size) <= uint64(len(blob)-4) && string(blob[4:4+size]) == fields[0]
}

// Client pilote ssh-login.sh.
type Client struct {
	Runner Runner
	Logf   func(format string, args ...any)
}

const timeout = time.Minute

func (c *Client) logf(format string, args ...any) {
	if c.Logf != nil {
		c.Logf(format, args...)
	}
}

func (c *Client) run(ctx context.Context, stdin []byte, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, err := c.Runner.Run(ctx, stdin, args...)
	if err != nil {
		var failure Failure
		if json.Unmarshal(out, &failure) == nil && failure.Code != "" {
			return nil, failure
		}
		// Jamais un mot de passe dans l'erreur : seulement la commande.
		return nil, fmt.Errorf("ssh-login.sh %s : %w", strings.Join(args, " "), err)
	}
	return out, nil
}

// line refuse un champ qui casserait la ligne lue par le script.
func line(fields ...string) ([]byte, error) {
	for _, field := range fields {
		if strings.ContainsAny(field, "\n\r\x00") {
			return nil, Failure{Code: "invalid", Message: "Ce mot de passe ne peut pas servir pour SSH."}
		}
	}
	return []byte(strings.Join(fields, " ") + "\n"), nil
}

func flag(admin bool) string {
	if admin {
		return "1"
	}
	return "0"
}

// Status lit l'état de SSH et des comptes ouverts.
func (c *Client) Status(ctx context.Context) (Status, error) {
	out, err := c.run(ctx, nil, "status")
	if err != nil {
		return Status{}, err
	}
	var status Status
	if err := json.Unmarshal(out, &status); err != nil {
		return Status{}, fmt.Errorf("ssh-login.sh status : réponse illisible : %w", err)
	}
	if status.Accounts == nil {
		status.Accounts = map[string]string{}
	}
	if status.Keys == nil {
		status.Keys = map[string][]string{}
	}
	return status, nil
}

// Enable crée ou met à jour le compte système de name, avec ce mot de passe,
// sudo pour un administrateur, et allume SSH ; rend le compte système.
func (c *Client) Enable(ctx context.Context, name string, admin bool, password string) (string, error) {
	stdin, err := line(name, flag(admin), password)
	if err != nil {
		return "", err
	}
	out, err := c.run(ctx, stdin, "enable")
	if err != nil {
		return "", err
	}
	var reply struct {
		User string `json:"user"`
	}
	if err := json.Unmarshal(out, &reply); err != nil || reply.User == "" {
		return "", fmt.Errorf("ssh-login.sh enable : réponse illisible")
	}
	return reply.User, nil
}

// SetPassword reporte un nouveau mot de passe de la console sur le compte
// système de name, s'il en a un.
func (c *Client) SetPassword(ctx context.Context, name, password string) error {
	stdin, err := line(name, password)
	if err != nil {
		return err
	}
	_, err = c.run(ctx, stdin, "password")
	return err
}

// SetKeys remplace les clés publiques du compte système de name (aucune :
// clés retirées).
func (c *Client) SetKeys(ctx context.Context, name string, keys []string) error {
	if _, err := line(name); err != nil {
		return err
	}
	for _, key := range keys {
		if strings.ContainsAny(key, "\n\r\x00") {
			return Failure{Code: "invalid", Message: "Cette clé publique est abîmée."}
		}
	}
	stdin := name + "\n"
	if len(keys) > 0 {
		stdin += strings.Join(keys, "\n") + "\n"
	}
	_, err := c.run(ctx, []byte(stdin), "keys")
	return err
}

// Disable supprime le compte système de name et son dossier.
func (c *Client) Disable(ctx context.Context, name string) error {
	_, err := c.run(ctx, nil, "disable", name)
	return err
}

// Sync garde les comptes système des comptes de la console listés (nom →
// administrateur), sudo suivant le rôle, et supprime les autres.
func (c *Client) Sync(ctx context.Context, accounts map[string]bool) error {
	names := make([]string, 0, len(accounts))
	for name := range accounts {
		names = append(names, name)
	}
	slices.Sort(names)
	var stdin strings.Builder
	for _, name := range names {
		fmt.Fprintf(&stdin, "%s %s\n", name, flag(accounts[name]))
	}
	_, err := c.run(ctx, []byte(stdin.String()), "sync")
	return err
}

// Run synchronise les comptes chaque minute : un compte de la console
// supprimé ou devenu invité perd son compte système, sudo suit le rôle.
func (c *Client) Run(ctx context.Context, accounts func() map[string]bool) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if err := c.Sync(ctx, accounts()); err != nil && ctx.Err() == nil {
			c.logf("SSH : %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
