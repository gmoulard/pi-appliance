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

package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Sessions gardées sur le disque (TODO-2.107) : une mise à jour de
// pi-appliance redémarre la console, qui ne doit déconnecter personne.
// sessions.json, à côté des comptes, ne garde que l'empreinte de chaque jeton :
// le lire ne permet pas d'ouvrir une session.

// sessionSaveEvery : une prolongation seule n'est écrite qu'au plus une fois
// par période, pour ménager la carte SD ; un redémarrage peut donc raccourcir
// une session d'autant, pas la fermer.
const sessionSaveEvery = time.Hour

type savedSession struct {
	Key     string    `json:"key"`
	Name    string    `json:"name"`
	Expires time.Time `json:"expires"`
	Forward bool      `json:"forward,omitempty"`
	Host    string    `json:"host,omitempty"`
	Parent  string    `json:"parent,omitempty"`
}

// sessionKey : clé d'une session dans s.sessions et sur le disque, empreinte de son jeton.
func sessionKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *Store) sessionsPath() string {
	return filepath.Join(filepath.Dir(s.path), "sessions.json")
}

// addSession enregistre une nouvelle session et rend son jeton (cookie).
func (s *Store) addSession(current session) string {
	token := randomToken()
	s.sessions[sessionKey(token)] = current
	s.storeSessions()
	return token
}

// loadSessions relit les sessions ; une session expirée est fermée à son
// prochain usage ou au prochain nettoyage (cleanup).
func (s *Store) loadSessions() error {
	data, err := os.ReadFile(s.sessionsPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var saved []savedSession
	if err := json.Unmarshal(data, &saved); err != nil {
		log.Printf("%s illisible, sessions oubliées : %v", s.sessionsPath(), err)
		return nil
	}
	for _, current := range saved {
		if current.Key != "" {
			s.sessions[current.Key] = session{name: current.Name, expires: current.Expires, forward: current.Forward, host: current.Host, parent: current.Parent}
		}
	}
	s.sessionsSaved = s.Now()
	return nil
}

// storeSessions écrit les sessions ; une erreur est journalisée : la session
// reste ouverte en mémoire jusqu'au prochain redémarrage.
func (s *Store) storeSessions() {
	if err := s.saveSessions(); err != nil {
		log.Printf("enregistrement des sessions : %v", err)
	}
}

func (s *Store) saveSessions() error {
	saved := make([]savedSession, 0, len(s.sessions))
	for key, current := range s.sessions {
		saved = append(saved, savedSession{Key: key, Name: current.name, Expires: current.expires, Forward: current.forward, Host: current.host, Parent: current.parent})
	}
	sort.Slice(saved, func(i, j int) bool { return saved[i].Key < saved[j].Key })
	data, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	temporary := s.sessionsPath() + ".tmp"
	if err := os.WriteFile(temporary, append(data, '\n'), 0o600); err != nil {
		return err
	}
	if err := os.Rename(temporary, s.sessionsPath()); err != nil {
		return fmt.Errorf("%s : %w", s.sessionsPath(), err)
	}
	s.sessionsSaved = s.Now()
	return nil
}
