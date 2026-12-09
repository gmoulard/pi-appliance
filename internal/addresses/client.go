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

package addresses

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	// ErrUnreachable : aucune tour de contrôle ne répond.
	ErrUnreachable = errors.New("la tour de contrôle pi-appliance ne répond pas, réessayez plus tard")
	// ErrNoIP : l'adresse IP publique de la box n'a pas pu être lue.
	ErrNoIP = errors.New("l'adresse IP publique de la box n'a pas pu être lue : vérifiez que le Pi est relié à internet, puis réessayez")
	// ErrNotReserved : l'appliance n'a pas d'adresse.
	ErrNotReserved = errors.New("cette appliance n'a pas d'adresse pi-appliance.com")
)

// ServiceError : refus du service d'adresses, avec son message en langage courant.
type ServiceError struct {
	Status  int
	Message string
}

func (e *ServiceError) Error() string { return e.Message }

// Doer envoie une requête HTTP ; *http.Client en est un, les tests le remplacent.
type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

// State : adresse de l'appliance, gardée sur le Pi et montrée à l'administrateur.
type State struct {
	Name     string    `json:"name,omitempty"`
	Hostname string    `json:"hostname,omitempty"`
	IP       string    `json:"ip,omitempty"`
	Reserved time.Time `json:"reserved,omitzero"`
	LastSync time.Time `json:"last_sync,omitzero"`
	Error    string    `json:"error,omitempty"`
}

// DefaultLookupURL : service qui renvoie l'adresse IPv4 publique de qui le demande.
const DefaultLookupURL = "https://api.ipify.org"

// Client : côté console de la tour de contrôle (service d'adresses). Il
// réserve, libère, et envoie au service l'adresse IP publique de la box
// (spécification 7.1). URLs : les tours, essayées dans l'ordre à partir de la
// dernière qui a répondu.
type Client struct {
	URLs      []string
	Key       *Key
	Path      string
	LookupURL string // DefaultLookupURL par défaut
	// PublicIP lit l'adresse IP publique de la box ; nil : par LookupURL.
	PublicIP func(context.Context) (string, error)
	HTTP     Doer
	Now      func() time.Time
	Logf     func(string, ...any)
	// Report : état du Pi envoyé à la tour avec le signe de vie ; nil : rien.
	Report func() PiStatus

	mu      sync.Mutex
	state   State
	wake    chan struct{}
	current int // index dans URLs de la dernière tour qui a répondu
}

// OpenClient lit l'état gardé dans path (absent : pas encore d'adresse).
func OpenClient(path string, key *Key) (*Client, error) {
	c := &Client{URLs: ServiceURLs, Key: key, Path: path, wake: make(chan struct{}, 1)}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &c.state); err != nil {
		return nil, fmt.Errorf("%s illisible : %w", path, err)
	}
	return c, nil
}

// Status renvoie l'état de l'adresse.
func (c *Client) Status() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

// Check dit si un nom suit les règles et s'il est libre.
func (c *Client) Check(ctx context.Context, name string) (Availability, error) {
	name = Normalize(name)
	if err := Check(name); err != nil {
		return Availability{Name: name, Reason: strings.TrimPrefix(err.Error(), ErrInvalid.Error()+" : ")}, nil
	}
	var result Availability
	err := c.call(ctx, http.MethodGet, "/api/names/"+url.PathEscape(name), nil, false, &result)
	return result, err
}

// Reserve réserve name, vers l'adresse IP publique actuelle de la box.
func (c *Client) Reserve(ctx context.Context, name string) (State, error) {
	name = Normalize(name)
	if err := Check(name); err != nil {
		return State{}, err
	}
	ip, err := c.publicIP(ctx)
	if err != nil {
		c.logf("adresse IP publique : %v", err)
		return State{}, ErrNoIP
	}
	var record Record
	if err := c.call(ctx, http.MethodPost, "/api/names", Request{Name: name, IP: ip}, true, &record); err != nil {
		return State{}, err
	}
	return c.store(record, "")
}

// Release libère l'adresse de l'appliance.
func (c *Client) Release(ctx context.Context) error {
	state := c.Status()
	if state.Name == "" {
		return ErrNotReserved
	}
	err := c.call(ctx, http.MethodDelete, "/api/names/"+url.PathEscape(state.Name), nil, true, nil)
	var refused *ServiceError
	if err != nil && !(errors.As(err, &refused) && refused.Status == http.StatusNotFound) {
		return err
	}
	_, err = c.store(Record{}, "")
	return err
}

// Sync lit l'adresse IP publique de la box et l'envoie au service ; c'est aussi le signe de vie.
func (c *Client) Sync(ctx context.Context) error {
	ip, err := c.publicIP(ctx)
	if err != nil {
		c.logf("adresse IP publique : %v", err)
		ip = ""
	}
	return c.send(ctx, ip)
}

// send envoie ip au service ("" : l'adresse déjà connue, signe de vie seulement).
func (c *Client) send(ctx context.Context, ip string) error {
	state := c.Status()
	if state.Name == "" {
		return ErrNotReserved
	}
	if ip == "" {
		ip = state.IP
	}
	if ip == "" {
		c.setError(ErrNoIP.Error())
		return ErrNoIP
	}
	var record Record
	err := c.call(ctx, http.MethodPut, "/api/names/"+url.PathEscape(state.Name), Request{IP: ip}, true, &record)
	var refused *ServiceError
	switch {
	case errors.As(err, &refused) && refused.Status == http.StatusNotFound:
		_, storeErr := c.store(Record{}, fmt.Sprintf("L'adresse %s a été libérée par la tour de contrôle pi-appliance.", state.Hostname))
		return errors.Join(err, storeErr)
	case err != nil:
		c.setError(err.Error())
		return err
	}
	_, err = c.store(record, "")
	return err
}

// Recover reprend l'adresse connue du service quand le Pi l'a oubliée
// (fichier d'état perdu, clé restaurée d'une sauvegarde).
func (c *Client) Recover(ctx context.Context) error {
	if c.Status().Name != "" {
		return nil
	}
	var record Record
	err := c.call(ctx, http.MethodGet, "/api/mine", nil, true, &record)
	var refused *ServiceError
	if errors.As(err, &refused) && refused.Status == http.StatusNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = c.store(record, "")
	return err
}

// WakeUp demande un envoi tout de suite (chargement de la console), un par minute au plus.
func (c *Client) WakeUp() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// Run tient l'adresse à jour jusqu'à la fin de ctx (décision du 2026-11-26) :
// envoi au démarrage et à chaque chargement de la console (WakeUp), adresse IP
// publique regardée tous les interval (IPCheck) et envoyée seulement si elle a
// changé, et un envoi par jour à une heure tirée au hasard entre 5 h et 8 h
// (heure du Pi), qui vaut signe de vie. Après un échec, nouvel essai à chaque tour.
func (c *Client) Run(ctx context.Context, interval time.Duration) {
	if err := c.Recover(ctx); err != nil {
		c.logf("adresse : %v", err)
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	daily := NextDaily(c.now(), rand.N[time.Duration])
	force := true // démarrage de la console
	var lastWake time.Time
	for {
		now := c.now()
		dailyDue := !now.Before(daily)
		if state := c.Status(); state.Name != "" {
			ip, err := c.publicIP(ctx)
			if err != nil {
				c.logf("adresse IP publique : %v", err)
				ip = ""
			}
			if force || dailyDue || state.Error != "" || ip != "" && ip != state.IP {
				if err := c.send(ctx, ip); err != nil {
					c.logf("adresse : %v", err)
				} else if force || dailyDue {
					if err := c.SendStatus(ctx); err != nil {
						c.logf("état du Pi pour la tour de contrôle : %v", err)
					}
				}
			}
		}
		if dailyDue {
			daily = NextDaily(now, rand.N[time.Duration])
		}
		force = false
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-c.wake:
			if now := c.now(); now.Sub(lastWake) >= time.Minute {
				force, lastWake = true, now
			}
		}
	}
}

// SendStatus envoie l'état du Pi (Report) à la tour ; Run l'appelle au
// démarrage, au chargement de la console et chaque jour avec le signe de vie.
// Une tour d'avant la 0.5.12 ne le connaît pas : Run journalise seulement l'échec.
func (c *Client) SendStatus(ctx context.Context) error {
	if c.Report == nil {
		return nil
	}
	return c.call(ctx, http.MethodPut, "/api/status", c.Report(), true, nil)
}

// NextDaily : heure du prochain envoi quotidien après now, entre DailyFrom et
// DailyFrom+DailySpan (heure locale du Pi) ; random tire une durée dans [0, n).
func NextDaily(now time.Time, random func(n time.Duration) time.Duration) time.Time {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	next := day.Add(DailyFrom + random(DailySpan))
	if !next.After(now) {
		day = time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
		next = day.Add(DailyFrom + random(DailySpan))
	}
	return next
}

// publicIP lit l'adresse IPv4 publique de la box.
func (c *Client) publicIP(ctx context.Context) (string, error) {
	if c.PublicIP != nil {
		ip, err := c.PublicIP(ctx)
		if err != nil {
			return "", err
		}
		return CheckIP(ip)
	}
	return LookupPublicIP(ctx, c.HTTP, c.LookupURL)
}

// LookupPublicIP demande l'adresse IPv4 publique de la box à lookupURL
// (DefaultLookupURL si vide), qui la renvoie en texte.
func LookupPublicIP(ctx context.Context, doer Doer, lookupURL string) (string, error) {
	if lookupURL == "" {
		lookupURL = DefaultLookupURL
	}
	if doer == nil {
		doer = &http.Client{Timeout: 15 * time.Second}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, lookupURL, nil)
	if err != nil {
		return "", err
	}
	response, err := doer.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(response.Body, 256))
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("réponse %d de %s", response.StatusCode, lookupURL)
	}
	return CheckIP(string(data))
}

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Client) logf(format string, args ...any) {
	if c.Logf != nil {
		c.Logf(format, args...)
	}
}

func (c *Client) setError(message string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Error = message
}

// store garde l'adresse reçue du service (Record vide : plus d'adresse).
func (c *Client) store(record Record, message string) (State, error) {
	state := State{Error: message}
	if record.Name != "" {
		state = State{Name: record.Name, Hostname: Hostname(record.Name), IP: record.IP, Reserved: record.Reserved, LastSync: c.now()}
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return State{}, err
	}
	if err := os.MkdirAll(filepath.Dir(c.Path), 0o700); err != nil {
		return State{}, err
	}
	temporary := c.Path + ".tmp"
	if err := os.WriteFile(temporary, append(data, '\n'), 0o600); err != nil {
		return State{}, err
	}
	if err := os.Rename(temporary, c.Path); err != nil {
		return State{}, err
	}
	c.mu.Lock()
	c.state = state
	c.mu.Unlock()
	return state, nil
}

// call envoie une demande à la tour qui a répondu en dernier, puis aux autres
// tant qu'aucune ne répond (TODO-3.23), signée si signed, et décode la réponse
// dans result. Une tour injoignable ou indisponible (503 : elle ne peut pas
// écrire chez OVH) fait passer à la suivante ; un autre refus est la réponse.
// Toutes indisponibles : le dernier message d'une tour, sinon ErrUnreachable.
func (c *Client) call(ctx context.Context, method, path string, body any, signed bool, result any) error {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	c.mu.Lock()
	urls, first := c.URLs, c.current
	c.mu.Unlock()
	if len(urls) == 0 {
		return ErrUnreachable
	}
	var unavailable error = ErrUnreachable
	for attempt := range len(urls) {
		index := (first + attempt) % len(urls)
		err := c.callOne(ctx, urls[index], method, path, payload, signed, result)
		var refused *ServiceError
		if ctx.Err() == nil {
			if errors.Is(err, ErrUnreachable) {
				continue
			}
			if errors.As(err, &refused) && refused.Status == http.StatusServiceUnavailable {
				c.logf("tour de contrôle %s indisponible : %s", urls[index], refused.Message)
				unavailable = err
				continue
			}
		}
		c.mu.Lock()
		c.current = index
		c.mu.Unlock()
		return err
	}
	return unavailable
}

func (c *Client) callOne(ctx context.Context, base, method, path string, payload []byte, signed bool, result any) error {
	request, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(base, "/")+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if signed {
		c.Key.Sign(request, payload, c.now())
	}
	doer := c.HTTP
	if doer == nil {
		doer = &http.Client{Timeout: 30 * time.Second}
	}
	response, err := doer.Do(request)
	if err != nil {
		c.logf("tour de contrôle %s : %v", base, err)
		return ErrUnreachable
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		c.logf("tour de contrôle %s : réponse %d coupée : %v", base, response.StatusCode, err)
		return ErrUnreachable
	}
	if response.StatusCode >= 500 && response.StatusCode != http.StatusServiceUnavailable {
		c.logf("tour de contrôle %s : réponse %d : %s", base, response.StatusCode, excerpt(data))
		return ErrUnreachable
	}
	if response.StatusCode >= 300 {
		var refused ErrorBody
		if json.Unmarshal(data, &refused) != nil || refused.Error == "" {
			c.logf("tour de contrôle %s : réponse %d incomprise : %s", base, response.StatusCode, excerpt(data))
			return ErrUnreachable
		}
		return &ServiceError{Status: response.StatusCode, Message: refused.Error}
	}
	if result == nil || response.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.Unmarshal(data, result); err != nil {
		c.logf("tour de contrôle %s : réponse %d incomprise : %s", base, response.StatusCode, excerpt(data))
		return ErrUnreachable
	}
	return nil
}

// excerpt : début d'une réponse, sur une ligne, pour le journal.
func excerpt(data []byte) string {
	text := strings.Join(strings.Fields(string(data)), " ")
	if runes := []rune(text); len(runes) > 200 {
		return string(runes[:200]) + "…"
	}
	return text
}
