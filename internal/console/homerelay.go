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
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gmoulard/pi-appliance/internal/addresses"
	"github.com/gmoulard/pi-appliance/internal/services"
	"github.com/gmoulard/pi-appliance/marketplace"
)

const (
	relayAPI          = BasePath + "/api/home-relay"
	relayCodeLifetime = time.Hour
	relayCodeTries    = 5
	relayRefreshEvery = 5 * time.Minute
	relayResolver     = "letsencryptalpn"
	relayCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
)

type RelaySigner interface {
	Sign(r *http.Request, body []byte, now time.Time)
	Public() string
}

type homeRelayState struct {
	Pairing *relayPairing `json:"pairing,omitempty"`
	Pis     []relayedPi   `json:"pis,omitempty"`
	Entry   *relayEntry   `json:"entry,omitempty"`
}

type relayPairing struct {
	Key      string    `json:"key"`
	Expires  time.Time `json:"expires"`
	Failures int       `json:"failures,omitempty"`
}

type relayedPi struct {
	Name     string    `json:"name"`
	Key      string    `json:"key"`
	Secret   string    `json:"secret"`
	IP       string    `json:"ip"`
	Address  string    `json:"address,omitempty"`
	Paired   time.Time `json:"paired"`
	LastSeen time.Time `json:"last_seen"`
	// NE PAS mettre omitempty : nil (Pi publié d'une version sans liste) n'est pas une liste vide.
	Services []relayService `json:"services"`
}

type relayEntry struct {
	Address     string    `json:"address"`
	Name        string    `json:"name"`
	Secret      string    `json:"secret"`
	Domains     []string  `json:"domains"`
	Paired      time.Time `json:"paired"`
	LastContact time.Time `json:"last_contact,omitzero"`
	Error       string    `json:"error,omitempty"`
}

type HomeRelayStatus struct {
	Hosts       []string        `json:"hosts"`
	LocalIP     string          `json:"local_ip"`
	CodeExpires *time.Time      `json:"code_expires,omitempty"`
	Pis         []RelayedPiView `json:"pis"`
	Entry       *RelayEntryView `json:"entry,omitempty"`
}

type RelayedPiView struct {
	Name     string    `json:"name"`
	IP       string    `json:"ip"`
	Domains  []string  `json:"domains"`
	LastSeen time.Time `json:"last_seen"`
}

type RelayEntryView struct {
	Address     string    `json:"address"`
	Name        string    `json:"name"`
	Domains     []string  `json:"domains"`
	LastContact time.Time `json:"last_contact,omitzero"`
	Error       string    `json:"error,omitempty"`
}

type RelayCode struct {
	Code    string    `json:"code"`
	Expires time.Time `json:"expires"`
	Address string    `json:"address"`
}

type relayJoinRequest struct {
	Name     string         `json:"name"`
	Address  string         `json:"address,omitempty"`
	Proof    string         `json:"proof"`
	Services []relayService `json:"services"`
}

type relayJoinReply struct {
	Name    string   `json:"name"`
	Domains []string `json:"domains"`
	Proof   string   `json:"proof"`
}

type relayRefreshRequest struct {
	Name     string         `json:"name"`
	Address  string         `json:"address,omitempty"`
	Services []relayService `json:"services"`
}

type relayRefreshReply struct {
	Domains []string `json:"domains"`
	MAC     string   `json:"mac"`
}

var homeRelayMu sync.Mutex

var errRelayUnknown = errors.New("l'autre Pi ne publie plus ce Pi : refaites le jumelage")

func (c *console) homeRelayRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+relayAPI, c.adminOnly(c.relayStatus))
	mux.HandleFunc("GET "+relayAPI+"/services", c.signedIn(c.relayServicesList))
	mux.HandleFunc("POST "+relayAPI+"/code", c.adminOnly(c.relayCode))
	mux.HandleFunc("DELETE "+relayAPI+"/pis/{name}", c.adminOnly(c.relayRemove))
	mux.HandleFunc("PUT "+relayAPI+"/entry", c.adminOnly(c.relayJoinEntry))
	mux.HandleFunc("DELETE "+relayAPI+"/entry", c.adminOnly(c.relayLeaveEntry))
	mux.HandleFunc("POST "+relayAPI+"/join", c.relayJoin)
	mux.HandleFunc("POST "+relayAPI+"/refresh", c.relayRefresh)
	mux.HandleFunc("POST "+relayAPI+"/leave", c.relayLeave)
}

func (c *console) relayState() homeRelayState {
	var state homeRelayState
	if c.HomeRelayFile == "" {
		return state
	}
	data, err := os.ReadFile(c.HomeRelayFile)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Printf("Pi de la maison publiés : %v", err)
		}
		return state
	}
	if err := json.Unmarshal(data, &state); err != nil {
		log.Printf("Pi de la maison publiés : %v", err)
		return homeRelayState{}
	}
	return state
}

func (c *console) saveRelayState(state homeRelayState) error {
	if c.HomeRelayFile == "" {
		return errors.New("pas de fichier pour les Pi de la maison publiés")
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.HomeRelayFile), 0o700); err != nil {
		return err
	}
	temporary := c.HomeRelayFile + ".tmp"
	if err := os.WriteFile(temporary, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, c.HomeRelayFile)
}

func relayDomains(name string, hosts []string) []string {
	domains := []string{}
	for _, host := range hosts {
		if domain := name + "." + host; validRedirectHost(domain) {
			domains = append(domains, domain)
		}
	}
	return domains
}

func (c *console) relayedDomains() []string {
	entry := c.relayState().Entry
	if entry == nil {
		return nil
	}
	var domains []string
	for _, domain := range entry.Domains {
		if validRedirectHost(domain) && !slices.Contains(domains, domain) {
			domains = append(domains, domain)
		}
	}
	return domains
}

func relayCodeKey(code string) []byte {
	code = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		if strings.ContainsRune(relayCodeAlphabet, r) {
			return r
		}
		return -1
	}, code)
	sum := sha256.Sum256([]byte("pi-appliance home relay code " + code))
	return sum[:]
}

func relayMAC(key []byte, parts ...string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(mac.Sum(nil))
}

func relayMACEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func relaySecret(codeKey []byte, relayedKey string) string {
	return relayMAC(codeKey, "secret", relayedKey)
}

var localIPv4 = func() string {
	connection, err := net.Dial("udp4", "192.0.2.1:9")
	if err != nil {
		return ""
	}
	defer connection.Close()
	if address, ok := connection.LocalAddr().(*net.UDPAddr); ok && address.IP.IsPrivate() {
		return address.IP.String()
	}
	return ""
}

func (c *console) relayStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, c.relayView())
}

func (c *console) relayView() HomeRelayStatus {
	state := c.relayState()
	hosts := c.internetHosts()
	status := HomeRelayStatus{Hosts: hosts, LocalIP: localIPv4(), Pis: []RelayedPiView{}}
	if status.Hosts == nil {
		status.Hosts = []string{}
	}
	if state.Pairing != nil && time.Now().Before(state.Pairing.Expires) {
		expires := state.Pairing.Expires
		status.CodeExpires = &expires
	}
	for _, pi := range state.Pis {
		status.Pis = append(status.Pis, RelayedPiView{Name: pi.Name, IP: pi.IP, Domains: relayDomains(pi.Name, hosts), LastSeen: pi.LastSeen})
	}
	if entry := state.Entry; entry != nil {
		domains := entry.Domains
		if domains == nil {
			domains = []string{}
		}
		status.Entry = &RelayEntryView{Address: strings.TrimPrefix(entry.Address, "https://"), Name: entry.Name, Domains: domains, LastContact: entry.LastContact, Error: entry.Error}
	}
	return status
}

func (c *console) relayCode(w http.ResponseWriter, r *http.Request) {
	homeRelayMu.Lock()
	defer homeRelayMu.Unlock()
	state := c.relayState()
	if state.Entry != nil {
		writeError(w, http.StatusConflict, "Ce Pi est déjà publié par un autre Pi : il ne peut pas en publier d'autres.")
		return
	}
	if len(c.internetHosts()) == 0 {
		writeError(w, http.StatusConflict, "Ce Pi n'a pas encore d'adresse sur internet : réservez une adresse pi-appliance.com ou réglez la vôtre dans « Adresse sur internet ».")
		return
	}
	random := make([]byte, 10)
	if _, err := rand.Read(random); err != nil {
		writeError(w, http.StatusInternalServerError, "Le code n'a pas pu être tiré.")
		return
	}
	var b strings.Builder
	for i, value := range random {
		if i == 5 {
			b.WriteByte('-')
		}
		b.WriteByte(relayCodeAlphabet[int(value)%len(relayCodeAlphabet)])
	}
	code := b.String()
	expires := time.Now().Add(relayCodeLifetime).UTC()
	state.Pairing = &relayPairing{Key: hex.EncodeToString(relayCodeKey(code)), Expires: expires}
	if err := c.saveRelayState(state); err != nil {
		log.Printf("Pi de la maison publiés : %v", err)
		writeError(w, http.StatusInternalServerError, "Le code n'a pas pu être enregistré.")
		return
	}
	writeJSON(w, http.StatusOK, RelayCode{Code: code, Expires: expires, Address: localIPv4()})
}

func (c *console) relayRemove(w http.ResponseWriter, r *http.Request) {
	homeRelayMu.Lock()
	state := c.relayState()
	count := len(state.Pis)
	state.Pis = slices.DeleteFunc(state.Pis, func(pi relayedPi) bool { return pi.Name == r.PathValue("name") })
	if len(state.Pis) == count {
		homeRelayMu.Unlock()
		writeError(w, http.StatusNotFound, "Ce Pi n'est pas publié ici.")
		return
	}
	err := c.saveRelayState(state)
	homeRelayMu.Unlock()
	if err != nil {
		log.Printf("Pi de la maison publiés : %v", err)
		writeError(w, http.StatusInternalServerError, "Le réglage n'a pas pu être enregistré.")
		return
	}
	c.syncTraefikNow()
	writeJSON(w, http.StatusOK, c.relayView())
}

func (c *console) relayRequest(w http.ResponseWriter, r *http.Request) ([]byte, string, string, bool) {
	ip := net.ParseIP(clientIP(r))
	if ip == nil || !ip.IsPrivate() || c.fromInternet(r) {
		writeError(w, http.StatusForbidden, "Le jumelage des Pi se fait depuis la maison.")
		return nil, "", "", false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "Demande trop grande.")
		return nil, "", "", false
	}
	key, err := addresses.Verify(r, body, time.Now())
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Demande non reconnue.")
		return nil, "", "", false
	}
	return body, key, ip.String(), true
}

func (c *console) relayNameProblem(state homeRelayState, name, key string) string {
	switch {
	case !marketplace.ValidLabel(name):
		return "Le nom de l'autre Pi ne convient pas à une adresse internet."
	case name == c.piName():
		return "Les deux Pi portent le même nom : renommez l'un d'eux dans « Mon Pi »."
	case slices.ContainsFunc(state.Pis, func(pi relayedPi) bool { return pi.Name == name && pi.Key != key }):
		return "Un autre Pi publié ici porte déjà ce nom : renommez-le dans « Mon Pi »."
	}
	if c.Services != nil {
		if instances, err := c.Services.List(); err == nil && slices.ContainsFunc(instances, func(i services.Instance) bool { return i.Name == name }) {
			return "Un service de ce Pi porte le nom de l'autre Pi : renommez l'autre Pi dans « Mon Pi »."
		}
	}
	return ""
}

// ownRelayAddress : adresse <nom>.pi-appliance.com réservée par ce Pi, que
// le Pi d'entrée fait suivre aussi (TODO-3.26) ; vide sans réservation.
func (c *console) ownRelayAddress() string {
	if c.Address == nil {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(c.Address.Status().Hostname)), ".")
	if !strings.HasSuffix(host, "."+addresses.Zone) || !validRedirectHost(host) {
		return ""
	}
	return host
}

// relayAddress : adresse propre du Pi publié gardée par le Pi d'entrée, vide
// si elle est à lui, sous une de ses adresses, ou déjà à un autre Pi publié.
func (c *console) relayAddress(state homeRelayState, address, key string) string {
	address = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(address)), ".")
	if !strings.HasSuffix(address, "."+addresses.Zone) || !validRedirectHost(address) {
		return ""
	}
	for _, host := range c.internetHosts() {
		if address == host || strings.HasSuffix(address, "."+host) || strings.HasSuffix(host, "."+address) {
			return ""
		}
	}
	if slices.ContainsFunc(state.Pis, func(pi relayedPi) bool { return pi.Key != key && pi.Address == address }) {
		return ""
	}
	return address
}

func (c *console) relayJoin(w http.ResponseWriter, r *http.Request) {
	body, key, ip, ok := c.relayRequest(w, r)
	if !ok {
		return
	}
	var request relayJoinRequest
	if json.Unmarshal(body, &request) != nil {
		writeError(w, http.StatusBadRequest, "Demande illisible.")
		return
	}
	homeRelayMu.Lock()
	state := c.relayState()
	pairing := state.Pairing
	var codeKey []byte
	if pairing != nil && time.Now().Before(pairing.Expires) {
		codeKey, _ = hex.DecodeString(pairing.Key)
	}
	if len(codeKey) == 0 {
		homeRelayMu.Unlock()
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Code incorrect ou périmé.", "code": "code"})
		return
	}
	if !relayMACEqual(request.Proof, relayMAC(codeKey, "join", key, request.Name)) {
		pairing.Failures++
		if pairing.Failures >= relayCodeTries {
			state.Pairing = nil
		}
		c.saveRelayState(state)
		homeRelayMu.Unlock()
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Code incorrect ou périmé.", "code": "code"})
		return
	}
	if problem := c.relayNameProblem(state, request.Name, key); problem != "" {
		homeRelayMu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{"error": problem, "code": "name"})
		return
	}
	now := time.Now().UTC()
	pi := relayedPi{Name: request.Name, Key: key, Secret: relaySecret(codeKey, key), IP: ip, Address: c.relayAddress(state, request.Address, key), Paired: now, LastSeen: now, Services: validRelayServices(request.Services)}
	state.Pairing = nil
	state.Pis = slices.DeleteFunc(state.Pis, func(p relayedPi) bool { return p.Key == key })
	state.Pis = append(state.Pis, pi)
	err := c.saveRelayState(state)
	homeRelayMu.Unlock()
	if err != nil {
		log.Printf("Pi de la maison publiés : %v", err)
		writeError(w, http.StatusInternalServerError, "Le jumelage n'a pas pu être enregistré.")
		return
	}
	log.Printf("Pi de la maison publiés : %s (%s) publié par ce Pi", pi.Name, pi.IP)
	c.syncTraefikNow()
	domains := relayDomains(pi.Name, c.internetHosts())
	writeJSON(w, http.StatusOK, relayJoinReply{Name: c.piName(), Domains: domains, Proof: relayMAC(codeKey, append([]string{"reply", key}, domains...)...)})
}

func (c *console) relayRefresh(w http.ResponseWriter, r *http.Request) {
	body, key, ip, ok := c.relayRequest(w, r)
	if !ok {
		return
	}
	var request relayRefreshRequest
	if json.Unmarshal(body, &request) != nil {
		writeError(w, http.StatusBadRequest, "Demande illisible.")
		return
	}
	homeRelayMu.Lock()
	state := c.relayState()
	i := slices.IndexFunc(state.Pis, func(pi relayedPi) bool { return pi.Key == key })
	if i < 0 {
		homeRelayMu.Unlock()
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Ce Pi n'est pas publié ici.", "code": "unknown"})
		return
	}
	pi := &state.Pis[i]
	changed := pi.IP != ip
	pi.IP = ip
	if request.Name != pi.Name && c.relayNameProblem(state, request.Name, key) == "" {
		pi.Name, changed = request.Name, true
	}
	if address := c.relayAddress(state, request.Address, key); address != pi.Address {
		pi.Address, changed = address, true
	}
	listed := validRelayServices(request.Services)
	newList := (listed == nil) != (pi.Services == nil) || !slices.Equal(listed, pi.Services)
	pi.Services = listed
	if changed || newList || time.Since(pi.LastSeen) > time.Hour {
		pi.LastSeen = time.Now().UTC()
		if err := c.saveRelayState(state); err != nil {
			log.Printf("Pi de la maison publiés : %v", err)
		}
	}
	name, secret := pi.Name, pi.Secret
	homeRelayMu.Unlock()
	if changed {
		c.syncTraefikNow()
	}
	domains := relayDomains(name, c.internetHosts())
	writeJSON(w, http.StatusOK, relayRefreshReply{Domains: domains, MAC: relayMAC([]byte(secret), append([]string{"refresh", r.Header.Get(addresses.HeaderDate)}, domains...)...)})
}

func (c *console) relayLeave(w http.ResponseWriter, r *http.Request) {
	_, key, _, ok := c.relayRequest(w, r)
	if !ok {
		return
	}
	homeRelayMu.Lock()
	state := c.relayState()
	count := len(state.Pis)
	state.Pis = slices.DeleteFunc(state.Pis, func(pi relayedPi) bool { return pi.Key == key })
	var err error
	if len(state.Pis) != count {
		err = c.saveRelayState(state)
	}
	homeRelayMu.Unlock()
	if err != nil {
		log.Printf("Pi de la maison publiés : %v", err)
	}
	if len(state.Pis) != count {
		c.syncTraefikNow()
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *console) relayEntryAddress(ctx context.Context, value string) (string, error) {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.TrimPrefix(strings.TrimPrefix(value, "https://"), "http://")
	if i := strings.IndexAny(value, "/?#"); i >= 0 {
		value = value[:i]
	}
	host, port, err := net.SplitHostPort(value)
	if err != nil {
		host, port = strings.Trim(value, "[]"), ""
	}
	invalid := errors.New("Tapez l'adresse donnée par l'autre Pi, par exemple 192.168.1.196.")
	if host == "" {
		return "", invalid
	}
	ip := net.ParseIP(host)
	if ip == nil {
		lookup := c.LookupHost
		if lookup == nil {
			lookup = net.DefaultResolver.LookupHost
		}
		found, err := lookup(ctx, host)
		if err != nil {
			return "", invalid
		}
		for _, address := range found {
			if candidate := net.ParseIP(address); candidate != nil && (candidate.IsPrivate() || candidate.IsLoopback()) {
				ip = candidate
				break
			}
		}
	}
	if ip == nil || !(ip.IsPrivate() || ip.IsLoopback()) {
		return "", errors.New("L'autre Pi doit être sur le réseau de la maison : tapez l'adresse qu'il donne, par exemple 192.168.1.196.")
	}
	address := ip.String()
	if port != "" {
		address = net.JoinHostPort(address, port)
	} else if ip.To4() == nil {
		address = "[" + address + "]"
	}
	return "https://" + address, nil
}

// NE PAS vérifier le certificat local du Pi d'entrée (auto-signé, change avec son nom) : le code puis le secret commun authentifient ses réponses.
func (c *console) relayHTTP() *http.Client {
	if c.HomeRelayHTTP != nil {
		return c.HomeRelayHTTP
	}
	return &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
}

func (c *console) relayPost(ctx context.Context, address, path string, value any) (*http.Response, string, error) {
	if c.HomeRelayKey == nil {
		return nil, "", errors.New("ce Pi n'a pas de clé pour signer ses demandes")
	}
	body, err := json.Marshal(value)
	if err != nil {
		return nil, "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address+relayAPI+path, bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(apiHeader, "1")
	c.HomeRelayKey.Sign(request, body, time.Now())
	response, err := c.relayHTTP().Do(request)
	if err != nil {
		log.Printf("Pi de la maison publiés : %s : %v", address, err)
		return nil, "", errors.New("l'autre Pi ne répond pas : vérifiez son adresse et qu'il est allumé")
	}
	return response, request.Header.Get(addresses.HeaderDate), nil
}

func relayRefused(response *http.Response) error {
	var refused struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&refused)
	if refused.Code == "unknown" {
		return errRelayUnknown
	}
	if refused.Error != "" {
		return errors.New(refused.Error)
	}
	return fmt.Errorf("l'autre Pi a répondu %d", response.StatusCode)
}

func (c *console) relayJoinEntry(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Address string `json:"address"`
		Code    string `json:"code"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	if len(c.relayState().Pis) > 0 {
		writeError(w, http.StatusConflict, "Ce Pi publie déjà d'autres Pi : il ne peut pas passer lui-même par un autre Pi.")
		return
	}
	address, err := c.relayEntryAddress(r.Context(), request.Address)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(request.Code) == "" {
		writeError(w, http.StatusBadRequest, "Tapez le code affiché sur l'autre Pi.")
		return
	}
	if c.HomeRelayKey == nil {
		writeError(w, http.StatusNotImplemented, "Ce Pi ne peut pas être publié par un autre Pi ici.")
		return
	}
	codeKey, key, name := relayCodeKey(request.Code), c.HomeRelayKey.Public(), c.piName()
	response, _, err := c.relayPost(r.Context(), address, "/join", relayJoinRequest{Name: name, Address: c.ownRelayAddress(), Proof: relayMAC(codeKey, "join", key, name), Services: c.ownRelayServices()})
	if err != nil {
		writeError(w, http.StatusBadGateway, capitalizeFirst(err.Error())+".")
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		writeError(w, http.StatusBadGateway, capitalizeFirst(relayRefused(response).Error()))
		return
	}
	var reply relayJoinReply
	if json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&reply) != nil || !relayMACEqual(reply.Proof, relayMAC(codeKey, append([]string{"reply", key}, reply.Domains...)...)) {
		writeError(w, http.StatusBadGateway, "La réponse de l'autre Pi n'est pas reconnue : vérifiez l'adresse et le code.")
		return
	}
	now := time.Now().UTC()
	homeRelayMu.Lock()
	state := c.relayState()
	state.Pairing = nil
	state.Entry = &relayEntry{Address: address, Name: reply.Name, Secret: relaySecret(codeKey, key), Domains: validDomains(reply.Domains), Paired: now, LastContact: now}
	err = c.saveRelayState(state)
	homeRelayMu.Unlock()
	if err != nil {
		log.Printf("Pi de la maison publiés : %v", err)
		writeError(w, http.StatusInternalServerError, "Le jumelage n'a pas pu être enregistré.")
		return
	}
	log.Printf("Pi de la maison publiés : ce Pi est publié par %s (%s)", reply.Name, address)
	c.syncTraefikNow()
	// NE PAS retirer : la liste envoyée au jumelage n'a pas encore les adresses internet des services, connues seulement maintenant.
	c.refreshEntry(r.Context())
	writeJSON(w, http.StatusOK, c.relayView())
}

func (c *console) relayLeaveEntry(w http.ResponseWriter, r *http.Request) {
	homeRelayMu.Lock()
	state := c.relayState()
	entry := state.Entry
	state.Entry = nil
	var err error
	if entry != nil {
		err = c.saveRelayState(state)
	}
	homeRelayMu.Unlock()
	if err != nil {
		log.Printf("Pi de la maison publiés : %v", err)
		writeError(w, http.StatusInternalServerError, "Le réglage n'a pas pu être enregistré.")
		return
	}
	if entry != nil {
		if response, _, err := c.relayPost(r.Context(), entry.Address, "/leave", struct{}{}); err == nil {
			response.Body.Close()
		}
		c.syncTraefikNow()
	}
	writeJSON(w, http.StatusOK, c.relayView())
}

func validDomains(domains []string) []string {
	valid := []string{}
	for _, domain := range domains {
		if validRedirectHost(domain) && !slices.Contains(valid, domain) {
			valid = append(valid, domain)
		}
	}
	return valid
}

func (c *console) refreshEntry(ctx context.Context) {
	entry := c.relayState().Entry
	if entry == nil {
		return
	}
	domains, err := c.askEntry(ctx, *entry)
	homeRelayMu.Lock()
	state := c.relayState()
	if state.Entry == nil || state.Entry.Address != entry.Address || state.Entry.Secret != entry.Secret {
		homeRelayMu.Unlock()
		return
	}
	before := slices.Clone(state.Entry.Domains)
	switch {
	case err == nil:
		state.Entry.Domains, state.Entry.Error, state.Entry.LastContact = domains, "", time.Now().UTC()
	case errors.Is(err, errRelayUnknown):
		state.Entry.Domains, state.Entry.Error = []string{}, capitalizeFirst(err.Error())+"."
	default:
		state.Entry.Error = capitalizeFirst(err.Error()) + "."
	}
	if saveErr := c.saveRelayState(state); saveErr != nil {
		log.Printf("Pi de la maison publiés : %v", saveErr)
	}
	changed := !slices.Equal(before, state.Entry.Domains)
	homeRelayMu.Unlock()
	if err != nil {
		log.Printf("Pi de la maison publiés : %v", err)
	}
	if changed {
		c.syncTraefikNow()
	}
}

func (c *console) askEntry(ctx context.Context, entry relayEntry) ([]string, error) {
	response, date, err := c.relayPost(ctx, entry.Address, "/refresh", relayRefreshRequest{Name: c.piName(), Address: c.ownRelayAddress(), Services: c.ownRelayServices()})
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, relayRefused(response)
	}
	var reply relayRefreshReply
	if json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&reply) != nil || !relayMACEqual(reply.MAC, relayMAC([]byte(entry.Secret), append([]string{"refresh", date}, reply.Domains...)...)) {
		return nil, errors.New("la réponse de l'autre Pi n'est pas reconnue")
	}
	return validDomains(reply.Domains), nil
}

func RunHomeRelay(ctx context.Context, config Config, every time.Duration) {
	c := &console{Config: config}
	for {
		c.refreshEntry(ctx)
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

func capitalizeFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

var sniPattern = regexp.QuoteMeta

func (c *console) traefikHomeRelay() string {
	state := c.relayState()
	if len(state.Pis) > 0 {
		return traefikEntry(state.Pis, c.internetHosts())
	}
	if state.Entry != nil {
		return traefikRelayed(c.relayedDomains(), c.publications(), c.internetEnabled())
	}
	return ""
}

func traefikEntry(pis []relayedPi, hosts []string) string {
	var routers, servicesPart strings.Builder
	for _, pi := range pis {
		ip := net.ParseIP(pi.IP)
		if ip == nil || !ip.IsPrivate() || !marketplace.ValidLabel(pi.Name) {
			continue
		}
		var rules []string
		domains := relayDomains(pi.Name, hosts)
		if pi.Address != "" {
			domains = append(domains, pi.Address)
		}
		for _, domain := range domains {
			rules = append(rules, "HostSNI(`"+domain+"`)", "HostSNIRegexp(`^[a-z0-9-]+\\."+sniPattern(domain)+"$`)")
		}
		if len(rules) == 0 {
			continue
		}
		id := "pi-relay-" + pi.Name
		fmt.Fprintf(&routers, "    %s:\n", id)
		routers.WriteString("      entryPoints: [websecure]\n")
		fmt.Fprintf(&routers, "      rule: '%s'\n", strings.Join(rules, " || "))
		fmt.Fprintf(&routers, "      service: %s\n", id)
		routers.WriteString("      tls:\n        passthrough: true\n")
		fmt.Fprintf(&servicesPart, "    %s:\n      loadBalancer:\n        serversTransport: pi-relay-proxy\n        servers:\n", id)
		fmt.Fprintf(&servicesPart, "          - address: \"%s\"\n", net.JoinHostPort(ip.String(), "443"))
	}
	if routers.Len() == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("# Écrit par la console pi-appliance (Pi de la maison publiés, spécification 7.4).\n")
	b.WriteString("# Ne pas modifier à la main : la console le réécrit à chaque changement.\n")
	b.WriteString("tcp:\n  routers:\n")
	b.WriteString(routers.String())
	b.WriteString("  services:\n")
	b.WriteString(servicesPart.String())
	b.WriteString("  serversTransports:\n    pi-relay-proxy:\n      proxyProtocol:\n        version: 2\n")
	return b.String()
}

func traefikRelayed(domains []string, published map[string]servicePublication, consoleOpen bool) string {
	if len(domains) == 0 {
		return ""
	}
	names := make([]string, 0, len(published))
	for name, publication := range published {
		if len(publication.Relayed) > 0 && !slices.Contains(services.ReservedNames, name) && marketplace.ValidLabel(name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	var routers strings.Builder
	for _, name := range names {
		publication := published[name]
		for i, host := range publication.Relayed {
			if !validRedirectHost(host) {
				continue
			}
			fmt.Fprintf(&routers, "    pi-%s-relayed-%d:\n", name, i)
			routers.WriteString("      entryPoints: [websecure]\n")
			fmt.Fprintf(&routers, "      rule: \"Host(`%s`)\"\n", host)
			routers.WriteString("      priority: 10\n")
			fmt.Fprintf(&routers, "      middlewares: [%s]\n", strings.Join(services.RouterMiddlewares(publication.App, publication.Access), ", "))
			fmt.Fprintf(&routers, "      service: pi-%s@docker\n", name)
			fmt.Fprintf(&routers, "      tls:\n        certResolver: %s\n", relayResolver)
		}
	}
	if consoleOpen {
		for i, domain := range domains {
			fmt.Fprintf(&routers, "    pi-appliance-console-relayed-%d:\n", i)
			routers.WriteString("      entryPoints: [websecure]\n")
			fmt.Fprintf(&routers, "      rule: \"Host(`%s`) && PathPrefix(`%s`) && !PathPrefix(`%s/api/auth/forward`)\"\n", domain, BasePath, BasePath)
			routers.WriteString("      priority: 2\n")
			routers.WriteString("      service: pi-appliance-console@file\n")
			fmt.Fprintf(&routers, "      tls:\n        certResolver: %s\n", relayResolver)
		}
	}
	if routers.Len() == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("# Écrit par la console pi-appliance (Pi publié par un autre Pi de la maison, spécification 7.4).\n")
	b.WriteString("# Ne pas modifier à la main : la console le réécrit à chaque changement.\n")
	b.WriteString("http:\n  routers:\n")
	b.WriteString(routers.String())
	return b.String()
}
