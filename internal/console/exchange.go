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

import (
	"net/http"
)

// Disque d'échange (TODO-2.110) : un disque USB en exFAT, lisible par
// Windows et Mac, ouvert dans le service Partage réseau ; réservé à
// l'administrateur.

func (c *console) exchangeRoutes(mux *http.ServeMux) {
	base := BasePath + "/api/exchange"
	mux.HandleFunc("GET "+base, c.adminOnly(c.exchangeStatus))
	mux.HandleFunc("POST "+base+"/use", c.adminOnly(c.exchangeUse))
	mux.HandleFunc("POST "+base+"/format", c.adminOnly(c.exchangeFormat))
	mux.HandleFunc("POST "+base+"/eject", c.adminOnly(c.exchangeEject))
	mux.HandleFunc("POST "+base+"/forget", c.adminOnly(c.exchangeForget))
}

func (c *console) exchangeReady(w http.ResponseWriter) bool {
	if c.Exchange == nil {
		writeError(w, http.StatusServiceUnavailable, "Le disque d'échange ne se règle pas depuis cette console.")
		return false
	}
	return true
}

func (c *console) exchangeStatus(w http.ResponseWriter, r *http.Request) {
	if !c.exchangeReady(w) {
		return
	}
	status, err := c.Exchange.Status(r.Context())
	if err != nil {
		writeStorageError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (c *console) exchangeUse(w http.ResponseWriter, r *http.Request) {
	var request StorageUseRequest
	if !decodeJSON(w, r, &request) || !c.exchangeReady(w) {
		return
	}
	c.exchangeDone(w, c.Exchange.Use(r.Context(), request.Partition))
}

func (c *console) exchangeFormat(w http.ResponseWriter, r *http.Request) {
	var request StorageFormatRequest
	if !decodeJSON(w, r, &request) || !c.exchangeReady(w) {
		return
	}
	if !request.Erase {
		writeError(w, http.StatusBadRequest, "Confirmez que le contenu du disque sera effacé.")
		return
	}
	c.exchangeDone(w, c.Exchange.Format(r.Context(), request.Disk))
}

func (c *console) exchangeEject(w http.ResponseWriter, r *http.Request) {
	if c.exchangeReady(w) {
		c.exchangeDone(w, c.Exchange.Eject(r.Context()))
	}
}

func (c *console) exchangeForget(w http.ResponseWriter, r *http.Request) {
	if c.exchangeReady(w) {
		c.exchangeDone(w, c.Exchange.Forget(r.Context()))
	}
}

func (c *console) exchangeDone(w http.ResponseWriter, err error) {
	if err != nil {
		writeStorageError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
