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

package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gmoulard/pi-appliance/internal/addresses"
)

// Deux tours de contrôle (TODO-3.23, spécification 10.2) : chaque tour répond
// aux consoles et écrit chez OVH ce qu'elle reçoit ; les registres se
// recopient de l'une à l'autre, envoyés à chaque changement et relus chaque
// minute. Fusion par nom : l'état le plus récent gagne (signe de vie d'une
// adresse, date de libération) ; un nom réservé des deux côtés pour deux
// appliances pendant une coupure va à la première réservation.

const (
	replicaPath     = "/api/replica"
	replicaMaxBody  = 64 << 20
	replicaSkew     = 5 * time.Minute
	replicaInterval = time.Minute
	headerTower     = "X-Tower-Id"
	headerTime      = "X-Tower-Time"
	headerSignature = "X-Tower-Signature"
)

// ReplicaSecret : clé des échanges entre tours, tirée des clés OVH, les mêmes
// sur les deux tours : pas de secret de plus à taper.
func ReplicaSecret(c Credentials) []byte {
	sum := sha256.Sum256([]byte("pi-appliance tour de contrôle\x00" + c.ApplicationKey + "\x00" + c.ApplicationSecret + "\x00" + c.ConsumerKey))
	return sum[:]
}

// NewTowerID : identifiant tiré au démarrage, pour reconnaître sa propre adresse dans Peers.
func NewTowerID() string {
	var b [12]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func replicaSignature(secret []byte, method, path, tower string, timestamp int64, body []byte) string {
	bodySum := sha256.Sum256(body)
	mac := hmac.New(sha256.New, secret)
	fmt.Fprintf(mac, "%s\n%s\n%s\n%d\n%x", method, path, tower, timestamp, bodySum)
	return hex.EncodeToString(mac.Sum(nil))
}

// verifyReplica : demande signée par une tour qui a les mêmes clés OVH.
func (s *Service) verifyReplica(r *http.Request, body []byte) bool {
	if len(s.Secret) == 0 {
		return false
	}
	timestamp, err := strconv.ParseInt(r.Header.Get(headerTime), 10, 64)
	if err != nil {
		return false
	}
	if d := s.now().Sub(time.Unix(timestamp, 0)); d > replicaSkew || d < -replicaSkew {
		return false
	}
	expected := replicaSignature(s.Secret, r.Method, r.URL.Path, r.Header.Get(headerTower), timestamp, body)
	return hmac.Equal([]byte(expected), []byte(r.Header.Get(headerSignature)))
}

// replica : GET renvoie le registre, POST fusionne celui d'une autre tour.
func (s *Service) replica(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(headerTower, s.ID)
	var buffer bytes.Buffer
	if _, err := buffer.ReadFrom(http.MaxBytesReader(w, r.Body, replicaMaxBody)); err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "registre trop long")
		return
	}
	if !s.verifyReplica(r, buffer.Bytes()) {
		writeError(w, http.StatusUnauthorized, "demande non reconnue")
		return
	}
	if r.Header.Get(headerTower) == s.ID {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method == http.MethodGet {
		s.mu.Lock()
		data, err := json.Marshal(s.data)
		s.mu.Unlock()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "registre illisible")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
		return
	}
	var remote registry
	if err := json.Unmarshal(buffer.Bytes(), &remote); err != nil {
		writeError(w, http.StatusBadRequest, "registre illisible")
		return
	}
	s.Merge(r.Context(), remote)
	w.WriteHeader(http.StatusNoContent)
}

// Merge fusionne le registre d'une autre tour dans celui-ci et l'enregistre.
// Chez OVH, la tour ne réécrit que les noms dont elle a pu écrire un état
// dépassé : réservé chez elle pour une autre appliance, ou libéré chez elle
// alors que l'adresse vit encore. Une adresse nouvelle de l'autre tour y est
// déjà écrite : rien à refaire.
func (s *Service) Merge(ctx context.Context, remote registry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	changed := false
	names := map[string]bool{}
	for name := range remote.Names {
		names[name] = true
	}
	for name := range remote.Released {
		names[name] = true
	}
	for name := range names {
		if addresses.Check(name) != nil {
			continue
		}
		local, hasLocal := s.data.Names[name]
		localReleased, wasReleased := s.data.Released[name]
		if e, found := remote.Names[name]; found && e != nil && now.Sub(e.LastSeen) < addresses.Expiry && e.Key != "" && validIP(e.IP) {
			switch {
			case hasLocal && local.Key != e.Key:
				if !e.Reserved.Before(local.Reserved) && !(e.Reserved.Equal(local.Reserved) && e.Key < local.Key) {
					continue
				}
			case hasLocal:
				if !e.LastSeen.After(local.LastSeen) {
					continue
				}
			case wasReleased && !e.LastSeen.After(localReleased.At):
				continue
			}
			rewrite := hasLocal && local.Key != e.Key || !hasLocal && wasReleased
			adopted := *e
			if hasLocal && local.Key == e.Key && local.Reserved.Before(adopted.Reserved) {
				adopted.Reserved = local.Reserved
			}
			s.data.Names[name] = &adopted
			delete(s.data.Released, name)
			changed = true
			if rewrite {
				if err := s.DNS.Set(ctx, addresses.Hostname(name), adopted.IP); err != nil {
					s.logf("adresse %s reprise de l'autre tour, non écrite : %v", name, err)
				}
			}
			continue
		}
		r, found := remote.Released[name]
		if !found || now.Sub(r.At) >= addresses.Cooldown {
			continue
		}
		switch {
		case hasLocal && !r.At.After(local.LastSeen):
			continue
		case !hasLocal && wasReleased && !r.At.After(localReleased.At):
			continue
		}
		delete(s.data.Names, name)
		s.data.Released[name] = r
		changed = true
	}
	if changed {
		if err := s.save(); err != nil {
			s.logf("registre : %v", err)
		}
	}
}

func validIP(ip string) bool {
	_, err := addresses.CheckIP(ip)
	return err == nil
}

// changedLocally : un changement venu d'une console, à envoyer aux autres tours. À appeler sous s.mu.
func (s *Service) changedLocally() {
	if s.pushes == nil {
		return
	}
	select {
	case s.pushes <- struct{}{}:
	default:
	}
}

// replicate : envoie le registre aux autres tours à chaque changement et relit
// le leur chaque minute, jusqu'à la fin de ctx.
func (s *Service) replicate(ctx context.Context) {
	ticker := time.NewTicker(replicaInterval)
	defer ticker.Stop()
	s.pull(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.pushes:
			s.push(ctx)
		case <-ticker.C:
			s.pull(ctx)
		}
	}
}

// Pull relit le registre de chaque autre tour et le fusionne.
func (s *Service) pull(ctx context.Context) {
	for _, peer := range s.Peers {
		data, err := s.exchange(ctx, peer, http.MethodGet, nil)
		if err != nil || data == nil {
			continue
		}
		var remote registry
		if err := json.Unmarshal(data, &remote); err != nil {
			s.peerState(peer, fmt.Errorf("registre illisible : %w", err))
			continue
		}
		s.Merge(ctx, remote)
	}
}

func (s *Service) push(ctx context.Context) {
	s.mu.Lock()
	data, err := json.Marshal(s.data)
	s.mu.Unlock()
	if err != nil {
		return
	}
	for _, peer := range s.Peers {
		s.exchange(ctx, peer, http.MethodPost, data)
	}
}

// exchange envoie une demande signée à une autre tour ; nil sans erreur : rien à lire
// (cette tour elle-même, ou un envoi).
func (s *Service) exchange(ctx context.Context, peer, method string, body []byte) ([]byte, error) {
	s.peersMu.Lock()
	self := s.self[peer]
	s.peersMu.Unlock()
	if self {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(peer, "/")+replicaPath, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	timestamp := s.now().Unix()
	request.Header.Set(headerTower, s.ID)
	request.Header.Set(headerTime, strconv.FormatInt(timestamp, 10))
	request.Header.Set(headerSignature, replicaSignature(s.Secret, method, request.URL.Path, s.ID, timestamp, body))
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	doer := s.HTTP
	if doer == nil {
		doer = &http.Client{Timeout: 30 * time.Second}
	}
	response, err := doer.Do(request)
	if err != nil {
		s.peerState(peer, err)
		return nil, err
	}
	defer response.Body.Close()
	if response.Header.Get(headerTower) == s.ID {
		s.peersMu.Lock()
		s.self[peer] = true
		s.peersMu.Unlock()
		return nil, nil
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, replicaMaxBody))
	if err == nil && response.StatusCode >= 300 {
		err = fmt.Errorf("réponse %d", response.StatusCode)
	}
	s.peerState(peer, err)
	if err != nil || method != http.MethodGet {
		return nil, err
	}
	return data, nil
}

// peerState journalise une tour qui cesse ou recommence de répondre, une fois par changement.
func (s *Service) peerState(peer string, err error) {
	s.peersMu.Lock()
	defer s.peersMu.Unlock()
	failing := err != nil
	if s.failing[peer] == failing && s.seen[peer] {
		return
	}
	s.seen[peer], s.failing[peer] = true, failing
	if failing {
		s.logf("autre tour %s injoignable : %v", peer, err)
	} else {
		s.logf("autre tour %s jointe, registres recopiés", peer)
	}
}
