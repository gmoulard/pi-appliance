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
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DNS écrit l'adresse IP de <nom>.pi-appliance.com et *.<nom>.pi-appliance.com.
type DNS interface {
	// Set crée ou met à jour les deux noms, vers ip.
	Set(ctx context.Context, hostname, ip string) error
	// Remove retire les deux enregistrements ; absents : pas d'erreur.
	Remove(ctx context.Context, hostname string) error
}

// Credentials : clés de l'API OVH du service, les mêmes que les secrets GitHub
// Actions OVH_Application_key, OVH_Application_secret et OVH_Consumer_Key
// (décision du 2026-11-26). NE PAS journaliser ni versionner : elles se
// trouvent sur le Pi du projet seulement, jamais sur les Pi des utilisateurs.
type Credentials struct {
	ApplicationKey    string
	ApplicationSecret string
	ConsumerKey       string
}

// LoadCredentials lit un fichier de lignes NOM=valeur, aux noms des secrets
// GitHub Actions (OVH_Application_key, OVH_Application_secret,
// OVH_Consumer_Key) ; lignes vides et commentaires « # » ignorés.
func LoadCredentials(path string) (Credentials, error) {
	file, err := os.Open(path)
	if err != nil {
		return Credentials{}, err
	}
	defer file.Close()
	var credentials Credentials
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		switch strings.TrimSpace(key) {
		case "OVH_Application_key":
			credentials.ApplicationKey = value
		case "OVH_Application_secret":
			credentials.ApplicationSecret = value
		case "OVH_Consumer_Key":
			credentials.ConsumerKey = value
		}
	}
	if err := scanner.Err(); err != nil {
		return Credentials{}, err
	}
	return credentials.complete(path)
}

// CredentialsFromEnv : les mêmes clés, dans les variables d'environnement de
// ces noms (service de la marketplace, fichier .env du service).
func CredentialsFromEnv(getenv func(string) string) (Credentials, error) {
	credentials := Credentials{
		ApplicationKey:    strings.TrimSpace(getenv("OVH_Application_key")),
		ApplicationSecret: strings.TrimSpace(getenv("OVH_Application_secret")),
		ConsumerKey:       strings.TrimSpace(getenv("OVH_Consumer_Key")),
	}
	return credentials.complete("variables d'environnement")
}

func (c Credentials) complete(source string) (Credentials, error) {
	if c.ApplicationKey == "" || c.ApplicationSecret == "" || c.ConsumerKey == "" {
		return Credentials{}, fmt.Errorf("%s : il faut OVH_Application_key, OVH_Application_secret et OVH_Consumer_Key", source)
	}
	return c, nil
}

// Doer envoie une requête HTTP ; *http.Client en est un, les tests le remplacent.
type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

// DefaultOVHEndpoint : API OVH Europe.
const DefaultOVHEndpoint = "https://eu.api.ovh.com/1.0"

// OVH : <nom>.pi-appliance.com est une entrée DynHost, créée par l'API OVH
// (/domain/zone/{zone}/dynHost/record) puis tenue à jour par DynHost
// (nic/update, identifiant DynHost de la tour) ; *.<nom> est un alias (CNAME)
// vers <nom>.pi-appliance.com.
type OVH struct {
	Zone            string // pi-appliance.com
	Credentials     Credentials
	TTL             int
	Endpoint        string // DefaultOVHEndpoint par défaut
	DynHostEndpoint string // DefaultDynHostEndpoint par défaut
	HTTP            Doer
	Now             func() time.Time

	mu    sync.Mutex
	delta time.Duration // heure d'OVH moins heure du Pi, lue par /auth/time
	timed bool
}

// DefaultDynHostEndpoint : mise à jour DynHost d'OVH.
const DefaultDynHostEndpoint = "https://www.ovh.com/nic/update"

// dynHostSuffix : identifiant DynHost des tours, <zone>-tours.
const dynHostSuffix = "tours"

// OVHError : refus de l'API OVH.
type OVHError struct {
	Status  int
	Message string
}

func (e *OVHError) Error() string {
	return fmt.Sprintf("OVH : réponse %d : %s", e.Status, e.Message)
}

type ovhRecord struct {
	ID        int64  `json:"id,omitempty"`
	FieldType string `json:"fieldType,omitempty"`
	SubDomain string `json:"subDomain,omitempty"`
	Target    string `json:"target"`
	TTL       int    `json:"ttl"`
}

type dynHostRecord struct {
	ID        int64  `json:"id,omitempty"`
	SubDomain string `json:"subDomain,omitempty"`
	IP        string `json:"ip"`
}

func (o *OVH) Set(ctx context.Context, hostname, ip string) error {
	sub, err := o.subDomain(hostname)
	if err != nil {
		return err
	}
	switch o.dynUpdate(ctx, sub, ip) {
	case "good", "nochg":
		return nil
	case "badauth":
		if err := o.setLogin(ctx); err != nil {
			return err
		}
	}
	return o.write(ctx, sub, ip)
}

// write : l'entrée DynHost et l'alias *.<nom> par l'API, quand DynHost n'a
// pas suffi (nom nouveau, ancien enregistrement A, identifiant refusé).
func (o *OVH) write(ctx context.Context, sub, ip string) error {
	ids, err := o.dynRecords(ctx, sub)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		// NE PAS retirer les A quand l'entrée DynHost existe : OVH peut la
		// montrer aussi comme A, et la retirer ferait perdre l'adresse.
		for _, fieldType := range []string{"A", "CNAME"} {
			if err := o.removeType(ctx, sub, fieldType); err != nil {
				return err
			}
		}
		if err := o.call(ctx, http.MethodPost, o.dynPath(""), dynHostRecord{SubDomain: sub, IP: ip}, nil); err != nil {
			return err
		}
	} else {
		if err := o.call(ctx, http.MethodPut, o.dynPath(strconv.FormatInt(ids[0], 10)), dynHostRecord{IP: ip}, nil); err != nil {
			return err
		}
		for _, id := range ids[1:] {
			if err := o.deleteAt(ctx, o.dynPath(strconv.FormatInt(id, 10))); err != nil {
				return err
			}
		}
	}
	if err := o.setAlias(ctx, sub); err != nil {
		return err
	}
	return o.refresh(ctx)
}

// setAlias : *.<nom> en CNAME vers <nom>.<zone>, à la place d'un ancien A.
func (o *OVH) setAlias(ctx context.Context, sub string) error {
	wildcard := "*." + sub
	if err := o.removeType(ctx, wildcard, "A"); err != nil {
		return err
	}
	ids, err := o.records(ctx, wildcard, "CNAME")
	if err != nil {
		return err
	}
	ttl := o.TTL
	if ttl == 0 {
		ttl = 300
	}
	target := sub + "." + o.Zone + "."
	if len(ids) == 0 {
		return o.call(ctx, http.MethodPost, "/domain/zone/"+o.Zone+"/record", ovhRecord{FieldType: "CNAME", SubDomain: wildcard, Target: target, TTL: ttl}, nil)
	}
	if err := o.call(ctx, http.MethodPut, o.recordPath(ids[0]), ovhRecord{Target: target, TTL: ttl}, nil); err != nil {
		return err
	}
	for _, id := range ids[1:] {
		if err := o.deleteRecord(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (o *OVH) Remove(ctx context.Context, hostname string) error {
	sub, err := o.subDomain(hostname)
	if err != nil {
		return err
	}
	ids, err := o.dynRecords(ctx, sub)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := o.deleteAt(ctx, o.dynPath(strconv.FormatInt(id, 10))); err != nil {
			return err
		}
	}
	for _, name := range []string{sub, "*." + sub} {
		for _, fieldType := range []string{"A", "CNAME"} {
			if err := o.removeType(ctx, name, fieldType); err != nil {
				return err
			}
		}
	}
	return o.refresh(ctx)
}

func (o *OVH) dynPath(id string) string {
	path := "/domain/zone/" + o.Zone + "/dynHost/record"
	if id != "" {
		path += "/" + id
	}
	return path
}

func (o *OVH) dynRecords(ctx context.Context, sub string) ([]int64, error) {
	var ids []int64
	err := o.call(ctx, http.MethodGet, o.dynPath("")+"?"+url.Values{"subDomain": {sub}}.Encode(), nil, &ids)
	return ids, err
}

func (o *OVH) dynLogin() string {
	return o.Zone + "-" + dynHostSuffix
}

// dynPassword : mot de passe DynHost des tours, tiré des clés de l'API.
// NE PAS le tirer au hasard : les deux tours doivent trouver le même sans se
// parler, sinon chacune change celui de l'autre.
func (o *OVH) dynPassword() string {
	mac := hmac.New(sha256.New, []byte(o.Credentials.ApplicationSecret))
	mac.Write([]byte("pi-appliance dynhost\x00" + o.Credentials.ApplicationKey + "\x00" + o.Credentials.ConsumerKey))
	return "Pa9" + hex.EncodeToString(mac.Sum(nil))[:24]
}

// dynUpdate : réponse de DynHost (good, nochg, badauth, nohost…), vide si
// DynHost ne répond pas.
func (o *OVH) dynUpdate(ctx context.Context, sub, ip string) string {
	endpoint := o.DynHostEndpoint
	if endpoint == "" {
		endpoint = DefaultDynHostEndpoint
	}
	query := url.Values{"system": {"dyndns"}, "hostname": {sub + "." + o.Zone}, "myip": {ip}}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return ""
	}
	request.SetBasicAuth(o.dynLogin(), o.dynPassword())
	response, err := o.doer().Do(request)
	if err != nil {
		return ""
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(response.Body, 1<<10))
	if response.StatusCode == http.StatusUnauthorized {
		return "badauth"
	}
	if fields := strings.Fields(string(data)); len(fields) > 0 && response.StatusCode == http.StatusOK {
		return fields[0]
	}
	return ""
}

// setLogin crée l'identifiant DynHost des tours (tous les noms de la zone),
// ou lui remet le mot de passe tiré des clés.
func (o *OVH) setLogin(ctx context.Context) error {
	base := "/domain/zone/" + o.Zone + "/dynHost/login"
	var logins []string
	if err := o.call(ctx, http.MethodGet, base, nil, &logins); err != nil {
		return err
	}
	for _, login := range logins {
		if login == o.dynLogin() {
			return o.call(ctx, http.MethodPost, base+"/"+url.PathEscape(login)+"/changePassword", map[string]string{"password": o.dynPassword()}, nil)
		}
	}
	return o.call(ctx, http.MethodPost, base, map[string]string{"loginSuffix": dynHostSuffix, "password": o.dynPassword(), "subDomain": "*"}, nil)
}

// subDomain : <nom> de <nom>.<zone>.
func (o *OVH) subDomain(hostname string) (string, error) {
	sub, found := strings.CutSuffix(strings.TrimSuffix(hostname, "."), "."+o.Zone)
	if !found || sub == "" || strings.Contains(sub, ".") {
		return "", fmt.Errorf("%s n'est pas un nom de la zone %s", hostname, o.Zone)
	}
	return sub, nil
}

func (o *OVH) recordPath(id int64) string {
	return "/domain/zone/" + o.Zone + "/record/" + strconv.FormatInt(id, 10)
}

func (o *OVH) records(ctx context.Context, sub, fieldType string) ([]int64, error) {
	query := url.Values{"fieldType": {fieldType}, "subDomain": {sub}}
	var ids []int64
	err := o.call(ctx, http.MethodGet, "/domain/zone/"+o.Zone+"/record?"+query.Encode(), nil, &ids)
	return ids, err
}

func (o *OVH) removeType(ctx context.Context, sub, fieldType string) error {
	ids, err := o.records(ctx, sub, fieldType)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := o.deleteRecord(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (o *OVH) deleteRecord(ctx context.Context, id int64) error {
	return o.deleteAt(ctx, o.recordPath(id))
}

// deleteAt : déjà retiré (par l'autre tour de contrôle, TODO-3.23) : pas d'erreur.
func (o *OVH) deleteAt(ctx context.Context, path string) error {
	err := o.call(ctx, http.MethodDelete, path, nil, nil)
	var refused *OVHError
	if errors.As(err, &refused) && refused.Status == http.StatusNotFound {
		return nil
	}
	return err
}

func (o *OVH) refresh(ctx context.Context) error {
	return o.call(ctx, http.MethodPost, "/domain/zone/"+o.Zone+"/refresh", nil, nil)
}

func (o *OVH) endpoint() string {
	if o.Endpoint != "" {
		return strings.TrimSuffix(o.Endpoint, "/")
	}
	return DefaultOVHEndpoint
}

func (o *OVH) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

func (o *OVH) doer() Doer {
	if o.HTTP != nil {
		return o.HTTP
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// timestamp : heure d'OVH, lue une fois par /auth/time (non signé), puis
// déduite de l'horloge du Pi.
func (o *OVH) timestamp(ctx context.Context) (int64, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.timed {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, o.endpoint()+"/auth/time", nil)
		if err != nil {
			return 0, err
		}
		response, err := o.doer().Do(request)
		if err != nil {
			return 0, err
		}
		data, _ := io.ReadAll(io.LimitReader(response.Body, 1<<10))
		response.Body.Close()
		server, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
		if response.StatusCode != http.StatusOK || err != nil {
			return 0, fmt.Errorf("OVH : heure illisible (réponse %d)", response.StatusCode)
		}
		o.delta = time.Unix(server, 0).Sub(o.now())
		o.timed = true
	}
	return o.now().Add(o.delta).Unix(), nil
}

// Signature : "$1$" + SHA-1 en hexadécimal de
// secret+clé client+méthode+URL+corps+horodatage, séparés par « + ».
func ovhSignature(secret, consumer, method, url, body string, timestamp int64) string {
	sum := sha1.Sum([]byte(strings.Join([]string{secret, consumer, method, url, body, strconv.FormatInt(timestamp, 10)}, "+")))
	return "$1$" + hex.EncodeToString(sum[:])
}

// call envoie une requête signée et décode la réponse dans result (nil : ignorée).
func (o *OVH) call(ctx context.Context, method, path string, body, result any) error {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	timestamp, err := o.timestamp(ctx)
	if err != nil {
		return err
	}
	address := o.endpoint() + path
	request, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Ovh-Application", o.Credentials.ApplicationKey)
	request.Header.Set("X-Ovh-Consumer", o.Credentials.ConsumerKey)
	request.Header.Set("X-Ovh-Timestamp", strconv.FormatInt(timestamp, 10))
	request.Header.Set("X-Ovh-Signature", ovhSignature(o.Credentials.ApplicationSecret, o.Credentials.ConsumerKey, method, address, string(payload), timestamp))
	response, err := o.doer().Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if response.StatusCode >= 300 {
		var refused struct {
			Message string `json:"message"`
		}
		json.Unmarshal(data, &refused)
		if response.StatusCode == http.StatusBadRequest || response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
			// Horloge peut-être décalée : l'heure d'OVH sera relue.
			o.mu.Lock()
			o.timed = false
			o.mu.Unlock()
		}
		return &OVHError{Status: response.StatusCode, Message: refused.Message}
	}
	if result == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, result)
}
