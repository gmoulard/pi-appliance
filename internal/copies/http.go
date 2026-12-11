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

package copies

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Listing : sous-dossiers d'un dossier, pour choisir en parcourant le Pi.
type Listing struct {
	Path   string   `json:"path"`
	Parent string   `json:"parent"`
	Dirs   []string `json:"dirs"`
}

// maxDirs : au-delà, la liste est coupée (un dossier de milliers de photos).
const maxDirs = 500

// Browse rend les sous-dossiers de path, sans ceux du noyau (/proc, /sys…).
func Browse(path string) (Listing, error) {
	if path == "" {
		path = "/"
	}
	if !filepath.IsAbs(path) {
		return Listing{}, ErrInvalid
	}
	path = filepath.Clean(path)
	entries, err := os.ReadDir(path)
	if err != nil {
		return Listing{}, ErrNotFound
	}
	listing := Listing{Path: path, Dirs: []string{}}
	if path != "/" {
		listing.Parent = filepath.Dir(path)
	}
	for _, entry := range entries {
		full := filepath.Join(path, entry.Name())
		if slices.ContainsFunc(forbidden, func(dir string) bool { return within(full, dir) }) {
			continue
		}
		if info, err := os.Stat(full); err == nil && info.IsDir() {
			listing.Dirs = append(listing.Dirs, entry.Name())
		}
		if len(listing.Dirs) == maxDirs {
			break
		}
	}
	return listing, nil
}

// AddRequest : nouvelle copie.
type AddRequest struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Nightly     bool   `json:"nightly"`
}

// NightlyRequest : copie chaque nuit, ou plus.
type NightlyRequest struct {
	Nightly bool `json:"nightly"`
}

// Routes ajoute l'API sous prefix ; admin garde chaque route.
func (m *Manager) Routes(mux *http.ServeMux, prefix string, admin func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET "+prefix, admin(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, m.Status())
	}))
	mux.HandleFunc("GET "+prefix+"/browse", admin(func(w http.ResponseWriter, r *http.Request) {
		listing, err := Browse(r.URL.Query().Get("path"))
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, listing)
	}))
	mux.HandleFunc("POST "+prefix, admin(func(w http.ResponseWriter, r *http.Request) {
		var request AddRequest
		if !decode(w, r, &request) {
			return
		}
		job, err := m.Add(request.Source, request.Destination, request.Nightly)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, job)
	}))
	mux.HandleFunc("PUT "+prefix+"/{id}", admin(func(w http.ResponseWriter, r *http.Request) {
		var request NightlyRequest
		if !decode(w, r, &request) {
			return
		}
		if err := m.SetNightly(r.PathValue("id"), request.Nightly); err != nil {
			writeFailure(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("DELETE "+prefix+"/{id}", admin(func(w http.ResponseWriter, r *http.Request) {
		if err := m.Remove(r.PathValue("id")); err != nil {
			writeFailure(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("POST "+prefix+"/{id}/run", admin(func(w http.ResponseWriter, r *http.Request) {
		if err := m.Start(r.PathValue("id")); err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]bool{"started": true})
	}))
}

func writeFailure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalid):
		message := strings.TrimPrefix(err.Error(), ErrInvalid.Error()+" : ")
		if message == ErrInvalid.Error() {
			message = "Dossier inconnu."
		}
		writeError(w, http.StatusBadRequest, strings.ToUpper(message[:1])+message[1:]+".")
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "Ce dossier ou cette copie est introuvable.")
	case errors.Is(err, ErrBusy):
		writeError(w, http.StatusConflict, "Une copie est déjà en cours : attendez qu'elle se termine.")
	default:
		log.Printf("copies : %v", err)
		writeError(w, http.StatusInternalServerError, "La liste des copies n'a pas pu être enregistrée.")
	}
}

func decode(w http.ResponseWriter, r *http.Request, value any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(value); err != nil {
		writeError(w, http.StatusBadRequest, "Demande illisible.")
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("réponse JSON : %v", err)
	}
}
