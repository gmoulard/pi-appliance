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

// Package service est la tour de contrôle pi-appliance, service d'adresses du
// projet (spécification 7.1, 10.2), sur deux Pi du projet (TODO-3.23) : il réserve les noms <nom>.pi-appliance.com,
// chacun lié à la clé d'une appliance, et écrit chez OVH l'adresse IP que
// chaque appliance lui envoie (entrées DynHost) ; il garde aussi le dernier état
// envoyé par chaque Pi, montré aux comptes connectés du Pi de la tour.
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gmoulard/pi-appliance/internal/addresses"
)

// maxBody : taille maximale d'une demande ; maxStatusBody : de PUT /api/status.
const (
	maxBody       = 4 << 10
	maxStatusBody = 64 << 10
)

// entry : DNSUpdated, dernière adresse IP écrite chez OVH (DynHost) par cette
// tour ou l'autre ; DNSError, DNSErrorAt : dernier refus, effacé au succès suivant.
type entry struct {
	Key        string              `json:"key"`
	IP         string              `json:"ip"`
	Reserved   time.Time           `json:"reserved"`
	LastSeen   time.Time           `json:"last_seen"`
	DNSUpdated time.Time           `json:"dns_updated,omitzero"`
	DNSError   string              `json:"dns_error,omitempty"`
	DNSErrorAt time.Time           `json:"dns_error_at,omitzero"`
	Status     *addresses.PiStatus `json:"status,omitempty"`
	StatusAt   time.Time           `json:"status_at,omitzero"`
}

type released struct {
	Key string    `json:"key"`
	At  time.Time `json:"at"`
}

// registry : seul fichier du service (spécification 10.2) : nom, clé publique,
// adresse IP écrite dans la zone (publique de toute façon), dates ; pas d'e-mail.
type registry struct {
	Names    map[string]*entry   `json:"names"`
	Released map[string]released `json:"released"`
}

// Service : registre des adresses et API pour les appliances.
type Service struct {
	Path string
	DNS  DNS
	Now  func() time.Time
	Logf func(string, ...any)
	// BehindProxy : l'adresse du client est lue dans X-Real-IP, posé par le
	// reverse proxy du Pi du projet. Elle sert aux limites, en mémoire seulement.
	BehindProxy bool
	// Peers : adresses des tours de contrôle (addresses.ServiceURLs), elle-même
	// comprise, reconnue par ID ; Secret : ReplicaSecret ; sans Secret, pas de recopie.
	Peers  []string
	Secret []byte
	ID     string
	HTTP   Doer

	mu     sync.Mutex
	data   registry
	limits limiter

	pushes  chan struct{}
	peersMu sync.Mutex
	self    map[string]bool
	failing map[string]bool
	seen    map[string]bool
}

// Open lit le registre (absent : registre vide).
func Open(path string, dns DNS) (*Service, error) {
	s := &Service{Path: path, DNS: dns, ID: NewTowerID(), data: registry{Names: map[string]*entry{}, Released: map[string]released{}},
		pushes: make(chan struct{}, 1), self: map[string]bool{}, failing: map[string]bool{}, seen: map[string]bool{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.data); err != nil {
		return nil, fmt.Errorf("%s illisible : %w", path, err)
	}
	if s.data.Names == nil {
		s.data.Names = map[string]*entry{}
	}
	if s.data.Released == nil {
		s.data.Released = map[string]released{}
	}
	return s, nil
}

// Handler : API du service (addresses/protocol.go).
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /api/names/{name}", s.check)
	mux.HandleFunc("GET /api/mine", s.signed(s.mine))
	mux.HandleFunc("POST /api/names", s.signed(s.reserve))
	mux.HandleFunc("PUT /api/names/{name}", s.signed(s.update))
	mux.HandleFunc("DELETE /api/names/{name}", s.signed(s.release))
	mux.HandleFunc("PUT /api/status", s.signedUpTo(maxStatusBody, s.status))
	mux.HandleFunc("GET "+piPath+"{name}", s.piPage)
	mux.HandleFunc("GET "+replicaPath, s.replica)
	mux.HandleFunc("POST "+replicaPath, s.replica)
	return mux
}

// Run libère chaque heure les adresses sans signe de vie et recopie le
// registre avec les autres tours, jusqu'à la fin de ctx.
func (s *Service) Run(ctx context.Context) {
	if len(s.Peers) > 0 && len(s.Secret) > 0 {
		go s.replicate(ctx)
	}
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		s.Expire(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Expire libère les adresses sans signe de vie depuis addresses.Expiry et
// oublie les noms libérés depuis plus de addresses.Cooldown.
func (s *Service) Expire(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	changed := false
	for name, e := range s.data.Names {
		if now.Sub(e.LastSeen) < addresses.Expiry {
			continue
		}
		if err := s.DNS.Remove(ctx, addresses.Hostname(name)); err != nil {
			s.logf("adresse %s sans signe de vie, non retirée : %v", name, err)
			continue
		}
		delete(s.data.Names, name)
		s.data.Released[name] = released{Key: e.Key, At: now}
		s.logf("adresse %s libérée : pas de signe de vie depuis le %s", name, e.LastSeen.Format(time.DateOnly))
		changed = true
	}
	for name, r := range s.data.Released {
		if now.Sub(r.At) >= addresses.Cooldown {
			delete(s.data.Released, name)
			changed = true
		}
	}
	if changed {
		if err := s.save(); err != nil {
			s.logf("registre : %v", err)
		}
		s.changedLocally()
	}
}

func (s *Service) check(w http.ResponseWriter, r *http.Request) {
	// Public : le site www.pi-appliance.com pose aussi la question (spécification 13).
	w.Header().Set("Access-Control-Allow-Origin", "*")
	now := s.now()
	if !s.limits.allow("check|"+s.clientIP(r), time.Minute, addresses.ChecksPerMinute, now) {
		writeError(w, http.StatusTooManyRequests, "trop de questions d'un coup, réessayez dans une minute")
		return
	}
	name := addresses.Normalize(r.PathValue("name"))
	result := addresses.Availability{Name: name}
	if err := addresses.Check(name); err != nil {
		result.Reason = strings.TrimPrefix(err.Error(), addresses.ErrInvalid.Error()+" : ")
		writeJSON(w, http.StatusOK, result)
		return
	}
	s.mu.Lock()
	reason := s.taken(name, "", now)
	s.mu.Unlock()
	result.Available = reason == ""
	result.Reason = reason
	if result.Available {
		result.Hostname = addresses.Hostname(name)
	}
	writeJSON(w, http.StatusOK, result)
}

// taken dit pourquoi name n'est pas libre pour la clé key ("" : libre). À appeler sous s.mu.
func (s *Service) taken(name, key string, now time.Time) string {
	if e, found := s.data.Names[name]; found && e.Key != key {
		return "ce nom est déjà pris"
	}
	if r, found := s.data.Released[name]; found && r.Key != key && now.Sub(r.At) < addresses.Cooldown {
		return "ce nom n'est pas libre pour l'instant"
	}
	return ""
}

type signedHandler func(w http.ResponseWriter, r *http.Request, key string, body []byte)

func (s *Service) signed(next signedHandler) http.HandlerFunc {
	return s.signedUpTo(maxBody, next)
}

func (s *Service) signedUpTo(limit int64, next signedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var buffer bytes.Buffer
		if _, err := buffer.ReadFrom(http.MaxBytesReader(w, r.Body, limit)); err != nil {
			writeError(w, http.StatusRequestEntityTooLarge, "demande trop longue")
			return
		}
		key, err := addresses.Verify(r, buffer.Bytes(), s.now())
		if err != nil {
			writeError(w, http.StatusUnauthorized, "demande non reconnue : vérifiez la date et l'heure de l'appliance")
			return
		}
		next(w, r, key, buffer.Bytes())
	}
}

// nameOf renvoie le nom réservé par key ("" : aucun). À appeler sous s.mu.
func (s *Service) nameOf(key string) string {
	for name, e := range s.data.Names {
		if e.Key == key {
			return name
		}
	}
	return ""
}

func (s *Service) mine(w http.ResponseWriter, _ *http.Request, key string, _ []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.nameOf(key)
	if name == "" {
		writeError(w, http.StatusNotFound, "aucune adresse pour cette appliance")
		return
	}
	writeJSON(w, http.StatusOK, record(name, s.data.Names[name]))
}

func (s *Service) reserve(w http.ResponseWriter, r *http.Request, key string, body []byte) {
	var request addresses.Request
	if !decode(w, body, &request) {
		return
	}
	name := addresses.Normalize(request.Name)
	if err := addresses.Check(name); err != nil {
		writeError(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), addresses.ErrInvalid.Error()+" : "))
		return
	}
	ip, err := addresses.CheckIP(request.IP)
	if err != nil {
		writeError(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), addresses.ErrInvalid.Error()+" : "))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	mine := s.nameOf(key)
	if mine == name {
		// Même demande reçue deux fois : réponse perdue, puis envoyée à l'autre tour (TODO-3.23).
		e := s.data.Names[name]
		if ip != e.IP {
			if err := s.DNS.Set(r.Context(), addresses.Hostname(name), ip); err != nil {
				s.logf("réservation de %s : %v", name, err)
				s.dnsFailed(e, err, now)
				writeError(w, http.StatusServiceUnavailable, "l'adresse ne peut pas être écrite pour l'instant, réessayez plus tard")
				return
			}
			e.IP = ip
			e.DNSUpdated, e.DNSError, e.DNSErrorAt = now, "", time.Time{}
		}
		e.LastSeen = now
		if err := s.save(); err != nil {
			s.logf("registre : %v", err)
		}
		s.changedLocally()
		writeJSON(w, http.StatusCreated, record(name, e))
		return
	}
	if mine != "" {
		writeError(w, http.StatusConflict, "cette appliance a déjà l'adresse "+addresses.Hostname(mine)+" : libérez-la d'abord")
		return
	}
	if reason := s.taken(name, key, now); reason != "" {
		writeError(w, http.StatusConflict, reason)
		return
	}
	client := "ip|" + s.clientIP(r)
	if !s.limits.peek(client, 24*time.Hour, addresses.ReservationsPerIP, now) {
		writeError(w, http.StatusTooManyRequests, "trop de réservations depuis votre connexion aujourd'hui, réessayez demain")
		return
	}
	if !s.limits.peek("day", 24*time.Hour, addresses.ReservationsPerDay, now) {
		writeError(w, http.StatusTooManyRequests, "trop de réservations aujourd'hui pour le service, réessayez demain")
		return
	}
	if err := s.DNS.Set(r.Context(), addresses.Hostname(name), ip); err != nil {
		s.logf("réservation de %s : %v", name, err)
		writeError(w, http.StatusServiceUnavailable, "l'adresse ne peut pas être écrite pour l'instant, réessayez plus tard")
		return
	}
	s.limits.allow(client, 24*time.Hour, addresses.ReservationsPerIP, now)
	s.limits.allow("day", 24*time.Hour, addresses.ReservationsPerDay, now)
	e := &entry{Key: key, IP: ip, Reserved: now, LastSeen: now, DNSUpdated: now}
	s.data.Names[name] = e
	delete(s.data.Released, name)
	if err := s.save(); err != nil {
		s.logf("registre : %v", err)
	}
	s.changedLocally()
	s.logf("adresse %s réservée", name)
	writeJSON(w, http.StatusCreated, record(name, e))
}

// owned renvoie l'adresse name si elle appartient à key, sinon répond l'erreur. À appeler sous s.mu.
func (s *Service) owned(w http.ResponseWriter, name, key string) *entry {
	e, found := s.data.Names[name]
	if !found {
		writeError(w, http.StatusNotFound, "cette adresse n'est pas réservée")
		return nil
	}
	if e.Key != key {
		writeError(w, http.StatusForbidden, "cette adresse appartient à une autre appliance")
		return nil
	}
	return e
}

func (s *Service) update(w http.ResponseWriter, r *http.Request, key string, body []byte) {
	var request addresses.Request
	if !decode(w, body, &request) {
		return
	}
	ip, err := addresses.CheckIP(request.IP)
	if err != nil {
		writeError(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), addresses.ErrInvalid.Error()+" : "))
		return
	}
	name := addresses.Normalize(r.PathValue("name"))
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.owned(w, name, key)
	if e == nil {
		return
	}
	now := s.now()
	if ip != e.IP {
		if !s.limits.allow("ip-change|"+name, 24*time.Hour, addresses.IPChangesPerDay, now) {
			writeError(w, http.StatusTooManyRequests, "l'adresse a changé trop souvent aujourd'hui, réessayez demain")
			return
		}
		if err := s.DNS.Set(r.Context(), addresses.Hostname(name), ip); err != nil {
			s.logf("nouvelle adresse IP de %s : %v", name, err)
			s.dnsFailed(e, err, now)
			writeError(w, http.StatusServiceUnavailable, "l'adresse ne peut pas être écrite pour l'instant, réessayez plus tard")
			return
		}
		e.IP = ip
		e.DNSUpdated, e.DNSError, e.DNSErrorAt = now, "", time.Time{}
	}
	e.LastSeen = now
	if err := s.save(); err != nil {
		s.logf("registre : %v", err)
	}
	s.changedLocally()
	writeJSON(w, http.StatusOK, record(name, e))
}

func (s *Service) release(w http.ResponseWriter, r *http.Request, key string, _ []byte) {
	name := addresses.Normalize(r.PathValue("name"))
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.owned(w, name, key)
	if e == nil {
		return
	}
	if err := s.DNS.Remove(r.Context(), addresses.Hostname(name)); err != nil {
		s.logf("libération de %s : %v", name, err)
		writeError(w, http.StatusServiceUnavailable, "l'adresse ne peut pas être retirée pour l'instant, réessayez plus tard")
		return
	}
	delete(s.data.Names, name)
	s.data.Released[name] = released{Key: key, At: s.now()}
	if err := s.save(); err != nil {
		s.logf("registre : %v", err)
	}
	s.changedLocally()
	s.logf("adresse %s libérée par son appliance", name)
	w.WriteHeader(http.StatusNoContent)
}

// dnsFailed garde le refus d'OVH pour la page du Pi. À appeler sous s.mu.
func (s *Service) dnsFailed(e *entry, err error, now time.Time) {
	e.DNSError, e.DNSErrorAt = err.Error(), now
	if err := s.save(); err != nil {
		s.logf("registre : %v", err)
	}
}

// status garde l'état envoyé par le Pi de l'adresse de key ; c'est aussi un signe de vie.
func (s *Service) status(w http.ResponseWriter, _ *http.Request, key string, body []byte) {
	var status addresses.PiStatus
	if err := json.Unmarshal(body, &status); err != nil {
		writeError(w, http.StatusBadRequest, "demande illisible")
		return
	}
	if err := addresses.CheckStatus(status); err != nil {
		writeError(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), addresses.ErrInvalid.Error()+" : "))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.nameOf(key)
	if name == "" {
		writeError(w, http.StatusNotFound, "aucune adresse pour cette appliance")
		return
	}
	e := s.data.Names[name]
	now := s.now()
	e.Status, e.StatusAt, e.LastSeen = &status, now, now
	if err := s.save(); err != nil {
		s.logf("registre : %v", err)
	}
	s.changedLocally()
	w.WriteHeader(http.StatusNoContent)
}

func record(name string, e *entry) addresses.Record {
	return addresses.Record{Name: name, Hostname: addresses.Hostname(name), IP: e.IP, Reserved: e.Reserved, LastSeen: e.LastSeen}
}

// save écrit le registre (droits 600) en remplaçant l'ancien d'un coup. À appeler sous s.mu.
func (s *Service) save() error {
	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	temporary := s.Path + ".tmp"
	if err := os.WriteFile(temporary, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, s.Path)
}

// clientIP : adresse du client pour les limites, jamais écrite ni journalisée.
func (s *Service) clientIP(r *http.Request) string {
	if s.BehindProxy {
		if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) logf(format string, args ...any) {
	if s.Logf != nil {
		s.Logf(format, args...)
	}
}

func decode(w http.ResponseWriter, body []byte, value any) bool {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		writeError(w, http.StatusBadRequest, "demande illisible")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, addresses.ErrorBody{Error: message})
}

// limiter compte des événements par clé sur une fenêtre fixe, en mémoire seulement.
type limiter struct {
	mu      sync.Mutex
	windows map[string]window
}

type window struct {
	start time.Time
	count int
}

func (l *limiter) current(key string, length time.Duration, now time.Time) window {
	if l.windows == nil {
		l.windows = map[string]window{}
	}
	w := l.windows[key]
	if now.Sub(w.start) >= length {
		w = window{start: now}
	}
	return w
}

// peek dit si un événement de plus resterait sous max, sans le compter.
func (l *limiter) peek(key string, length time.Duration, max int, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.current(key, length, now).count < max
}

// allow compte un événement et dit s'il reste sous max.
func (l *limiter) allow(key string, length time.Duration, max int, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.current(key, length, now)
	if w.count >= max {
		l.windows[key] = w
		return false
	}
	w.count++
	l.windows[key] = w
	// Les fenêtres finies sont oubliées de temps en temps : pas d'adresse IP gardée plus que nécessaire.
	if len(l.windows) > 10000 {
		for k, old := range l.windows {
			if now.Sub(old.start) >= 24*time.Hour {
				delete(l.windows, k)
			}
		}
	}
	return true
}
