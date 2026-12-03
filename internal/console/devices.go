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

// Appairage de l'application mobile (spécification 8.1) : un téléphone
// appairé ouvre la console sans mot de passe. L'application envoie un
// formulaire par une navigation (nouvel onglet), pas par fetch ; la console
// répond par une courte page qui passe à la console par une navigation du
// même site, pour que le cookie SameSite=Strict de la session soit envoyé.

import (
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/gmoulard/pi-appliance/internal/auth"
)

// mobileOrigins : sites d'où viennent les formulaires de l'ancienne
// application web (adresse définitive, et adresse provisoire de GitHub Pages).
// L'application installée passe par api/device/… (en-tête X-Pi-Appliance).
var mobileOrigins = []string{webApp, "https://gmoulard.github.io"}

// Raisons d'un refus, passées à la console (?appareil=…) qui les dit en
// langage courant dans la langue choisie ; « appaire » : appairage réussi.
const internetPairingRefused = "Depuis internet, l'appairage demande la double authentification : activez-la dans « Mon compte », ou appairez le téléphone depuis la maison."

const (
	devicePaired  = "appaire"
	deviceRevoked = "retire"
	deviceCode    = "code"
	deviceUnknown = "inconnu"
	deviceClock   = "heure"
	deviceTooMany = "essais"
	deviceRefused = "refus"
)

func (c *console) deviceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST "+BasePath+"/appareil/appairer", c.devicePair)
	mux.HandleFunc("POST "+BasePath+"/appareil/connexion", c.deviceLogin)
	mux.HandleFunc("POST "+BasePath+"/appareil/retirer", c.deviceRevoke)
	mux.HandleFunc("GET "+BasePath+"/api/account/devices", c.ownAccount(c.listAccountDevices))
	mux.HandleFunc("PUT "+BasePath+"/api/account/devices/{id}", c.ownAccount(c.renameAccountDevice))
	mux.HandleFunc("DELETE "+BasePath+"/api/account/devices/{id}", c.ownAccount(c.removeAccountDevice))
	// Application installée (Flutter, dossier mobile/, TODO-5.31) : mêmes
	// opérations en JSON, protégées par l'en-tête X-Pi-Appliance (apiHeaderGuard)
	// au lieu du contrôle d'origine, qu'une application n'a pas.
	mux.HandleFunc("POST "+BasePath+"/api/device/code", c.ownAccount(c.deviceCode))
	mux.HandleFunc("POST "+BasePath+"/api/device/pair", c.devicePairJSON)
	mux.HandleFunc("POST "+BasePath+"/api/device/login", c.deviceLoginJSON)
	mux.HandleFunc("POST "+BasePath+"/api/device/revoke", c.deviceRevokeJSON)
}

// DeviceRequest : demande de l'application installée ; Code et Key (JWK) pour
// l'appairage, Key (empreinte) pour la connexion et le retrait.
type DeviceRequest struct {
	Code      string `json:"code,omitempty"`
	Key       string `json:"key"`
	Name      string `json:"name,omitempty"`
	Message   string `json:"message"`
	Signature string `json:"signature"`
}

// DeviceCode : code d'appairage donné à l'application installée qui vient
// d'ouvrir une session (création du compte au premier démarrage, ou connexion
// par le mot de passe) : il remplace le code QR.
type DeviceCode struct {
	Code    string    `json:"code"`
	PiID    string    `json:"pi_id"`
	Expires time.Time `json:"expires"`
}

func (c *console) deviceCode(w http.ResponseWriter, r *http.Request, account auth.Account) {
	if c.fromInternet(r) && !account.HasTwoFactor() {
		writeError(w, http.StatusForbidden, internetPairingRefused)
		return
	}
	id := DeviceID(c.DevicePublicKey)
	if id == "" {
		writeError(w, http.StatusServiceUnavailable, "La clé du Pi manque : l'appairage n'est pas possible.")
		return
	}
	code, expires := c.Accounts.PairingCode(account.Name)
	writeJSON(w, http.StatusOK, DeviceCode{Code: code, PiID: id, Expires: expires.UTC()})
}

// writeDeviceError : même raison que la page de passage (deviceReason), en JSON.
func writeDeviceError(w http.ResponseWriter, err error) {
	status, reason := deviceReason(err)
	writeJSON(w, status, map[string]string{"error": reason})
}

func (c *console) devicePairJSON(w http.ResponseWriter, r *http.Request) {
	var request DeviceRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	token, account, err := c.Accounts.Pair(request.Code, request.Key, request.Name, request.Message, request.Signature, DeviceID(c.DevicePublicKey), clientIP(r), c.fromInternet(r))
	if errors.Is(err, auth.ErrPairingTwoFactor) {
		writeError(w, http.StatusForbidden, internetPairingRefused)
		return
	}
	if err != nil {
		writeDeviceError(w, err)
		return
	}
	openSession(w, r, token)
	writeJSON(w, http.StatusOK, account.Public())
}

func (c *console) deviceLoginJSON(w http.ResponseWriter, r *http.Request) {
	var request DeviceRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	token, account, err := c.Accounts.DeviceLogin(request.Key, request.Message, request.Signature, DeviceID(c.DevicePublicKey), clientIP(r))
	if err != nil {
		writeDeviceError(w, err)
		return
	}
	openSession(w, r, token)
	writeJSON(w, http.StatusOK, account.Public())
}

func (c *console) deviceRevokeJSON(w http.ResponseWriter, r *http.Request) {
	var request DeviceRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if err := c.Accounts.DeviceRevoke(request.Key, request.Message, request.Signature, DeviceID(c.DevicePublicKey), clientIP(r)); err != nil {
		writeDeviceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"revoked": true})
}

// deviceForm : champs du formulaire de l'application, refusé s'il ne vient pas
// d'un site de l'application (contrôle d'origine) ou s'il est illisible.
func deviceForm(w http.ResponseWriter, r *http.Request) bool {
	if !slices.Contains(mobileOrigins, r.Header.Get("Origin")) {
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	return r.ParseForm() == nil
}

func deviceReason(err error) (int, string) {
	var tooMany auth.TooManyError
	switch {
	case errors.As(err, &tooMany):
		return http.StatusTooManyRequests, deviceTooMany
	case errors.Is(err, auth.ErrPairingCode):
		return http.StatusForbidden, deviceCode
	case errors.Is(err, auth.ErrDeviceUnknown), errors.Is(err, auth.ErrNotFound):
		return http.StatusForbidden, deviceUnknown
	case errors.Is(err, auth.ErrDeviceClock):
		return http.StatusForbidden, deviceClock
	case errors.Is(err, auth.ErrDeviceSignature), errors.Is(err, auth.ErrTooManyDevices), errors.Is(err, auth.ErrPairingTwoFactor):
		return http.StatusForbidden, deviceRefused
	default:
		log.Printf("appareil : %v", err)
		return http.StatusInternalServerError, deviceRefused
	}
}

// devicePair : POST appareil/appairer (code, cle, appareil, message, signature).
func (c *console) devicePair(w http.ResponseWriter, r *http.Request) {
	if !deviceForm(w, r) {
		devicePage(w, http.StatusForbidden, deviceRefused)
		return
	}
	form := r.PostForm
	token, _, err := c.Accounts.Pair(form.Get("code"), form.Get("cle"), form.Get("appareil"), form.Get("message"), form.Get("signature"), DeviceID(c.DevicePublicKey), clientIP(r), c.fromInternet(r))
	if err != nil {
		status, reason := deviceReason(err)
		devicePage(w, status, reason)
		return
	}
	openSession(w, r, token)
	devicePage(w, http.StatusOK, devicePaired)
}

// deviceLogin : POST appareil/connexion (cle : empreinte, message, signature).
func (c *console) deviceLogin(w http.ResponseWriter, r *http.Request) {
	if !deviceForm(w, r) {
		devicePage(w, http.StatusForbidden, deviceRefused)
		return
	}
	form := r.PostForm
	token, _, err := c.Accounts.DeviceLogin(form.Get("cle"), form.Get("message"), form.Get("signature"), DeviceID(c.DevicePublicKey), clientIP(r))
	if err != nil {
		status, reason := deviceReason(err)
		devicePage(w, status, reason)
		return
	}
	openSession(w, r, token)
	devicePage(w, http.StatusOK, "")
}

// deviceRevoke : POST appareil/retirer (cle, message, signature) : le
// téléphone se retire lui-même, sans ouvrir de session.
func (c *console) deviceRevoke(w http.ResponseWriter, r *http.Request) {
	if !deviceForm(w, r) {
		devicePage(w, http.StatusForbidden, deviceRefused)
		return
	}
	form := r.PostForm
	if err := c.Accounts.DeviceRevoke(form.Get("cle"), form.Get("message"), form.Get("signature"), DeviceID(c.DevicePublicKey), clientIP(r)); err != nil {
		status, reason := deviceReason(err)
		devicePage(w, status, reason)
		return
	}
	devicePage(w, http.StatusOK, deviceRevoked)
}

// devicePage : page de passage vers la console, par une navigation du même
// site (rafraîchissement immédiat, et un lien sans rafraîchissement) ; reason :
// raison à dire à la console, vide pour une connexion réussie.
func devicePage(w http.ResponseWriter, status int, reason string) {
	next := BasePath + "/"
	if reason != "" {
		next += "?appareil=" + reason
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	w.WriteHeader(status)
	link := html.EscapeString(next)
	fmt.Fprintf(w, `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta http-equiv="refresh" content="0;url=%s"><title>pi-appliance</title></head><body style="font-family: sans-serif; margin: 3rem auto; text-align: center"><p><a href="%s">pi-appliance</a></p></body></html>`, link, link)
}

func (c *console) listAccountDevices(w http.ResponseWriter, _ *http.Request, account auth.Account) {
	writeJSON(w, http.StatusOK, map[string]any{"devices": c.Accounts.Devices(account.Name)})
}

func (c *console) renameAccountDevice(w http.ResponseWriter, r *http.Request, account auth.Account) {
	var request struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	device, err := c.Accounts.RenameDevice(account.Name, r.PathValue("id"), request.Name)
	switch {
	case errors.Is(err, auth.ErrDeviceUnknown):
		writeError(w, http.StatusNotFound, "Cet appareil n'est pas appairé à votre compte.")
	case errors.Is(err, auth.ErrInvalid):
		writeError(w, http.StatusBadRequest, "Donnez un nom à l'appareil.")
	case err != nil:
		log.Printf("appareil : %v", err)
		writeError(w, http.StatusInternalServerError, "Le nom de l'appareil n'a pas pu être enregistré.")
	default:
		writeJSON(w, http.StatusOK, device)
	}
}

func (c *console) removeAccountDevice(w http.ResponseWriter, r *http.Request, account auth.Account) {
	err := c.Accounts.RemoveDevice(account.Name, r.PathValue("id"))
	switch {
	case errors.Is(err, auth.ErrDeviceUnknown):
		writeError(w, http.StatusNotFound, "Cet appareil n'est pas appairé à votre compte.")
	case err != nil:
		log.Printf("appareil : %v", err)
		writeError(w, http.StatusInternalServerError, "L'appareil n'a pas pu être retiré.")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
