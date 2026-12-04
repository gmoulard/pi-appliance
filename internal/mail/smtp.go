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

package mail

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gmoulard/pi-appliance/internal/auth"
)

// Envoi des e-mails par le serveur SMTP choisi par l'administrateur, depuis le
// Pi lui-même (choix de l'utilisateur du 2026-11-22, spécification 10.2) : la
// boîte e-mail de l'administrateur (Gmail, OVH, Free, Orange…) envoie les
// invitations, les liens « mot de passe oublié », les codes de connexion et de
// vérification. Sans ce réglage, le Pi n'envoie aucun e-mail.
//
// Réglage gardé dans <données>/smtp.json, droits 600. NE PAS renvoyer le mot
// de passe par l'API ni l'écrire dans les journaux : Status ne dit que s'il
// est enregistré.

// Sécurité de la connexion au serveur : jamais en clair, le mot de passe y passe.
const (
	SecuritySTARTTLS = "starttls"
	SecurityTLS      = "tls"
)

const (
	smtpTimeout = 30 * time.Second
	// smtpPerHour : e-mails envoyés par heure au plus, pour ne pas faire bloquer
	// la boîte de l'administrateur si quelqu'un abuse d'un formulaire.
	smtpPerHour = 60
	passwordMax = 256
)

// serviceLimit : limite propre à un service du Pi, à la place de la limite
// commune (smtpPerHour) : ses e-mails ne comptent pas dans la limite commune
// et n'en subissent pas la saturation.
type serviceLimit struct {
	max    int
	window time.Duration
}

// serviceLimits : exceptions à la limite commune, par nom de service.
// NautiLink envoie un e-mail par position automatique de la trace au
// navigateur (RG-NOT-06), plus les invitations et les alertes SOS : 10 e-mails
// par minute au plus.
var serviceLimits = map[string]serviceLimit{
	"nautilink": {max: 10, window: time.Minute},
}

var (
	// ErrNotConfigured : l'envoi des e-mails n'est pas réglé sur ce Pi.
	ErrNotConfigured = errors.New("l'envoi des e-mails n'est pas réglé sur ce Pi")
	// ErrTooMany : trop d'e-mails envoyés dans l'heure.
	ErrTooMany  = errors.New("trop d'e-mails envoyés dans l'heure, réessayez plus tard")
	hostPattern = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,62}[a-z0-9])?\.)+[a-z][a-z0-9-]{0,62}$`)
)

// SMTPSettings : le réglage enregistré, mot de passe compris (jamais renvoyé).
type SMTPSettings struct {
	Host      string    `json:"host"`
	Port      int       `json:"port"`
	Security  string    `json:"security"`
	Username  string    `json:"username,omitempty"`
	Password  string    `json:"password,omitempty"`
	From      string    `json:"from"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
	UpdatedBy string    `json:"updated_by,omitempty"`
	// VerifiedAt : dernier e-mail d'essai parti avec ce réglage ; remis à zéro
	// quand le serveur, l'identifiant, le mot de passe ou l'expéditeur changent.
	VerifiedAt time.Time `json:"verified_at,omitzero"`
}

// sameServer : mêmes réglages de connexion et d'expédition.
func (v SMTPSettings) sameServer(other SMTPSettings) bool {
	return v.Host == other.Host && v.Port == other.Port && v.Security == other.Security &&
		v.Username == other.Username && v.Password == other.Password && v.From == other.From
}

// SMTPStatus : le réglage tel que l'API le rend, sans le mot de passe.
type SMTPStatus struct {
	Configured  bool      `json:"configured"`
	Host        string    `json:"host"`
	Port        int       `json:"port"`
	Security    string    `json:"security"`
	Username    string    `json:"username"`
	From        string    `json:"from"`
	PasswordSet bool      `json:"password_set"`
	UpdatedAt   time.Time `json:"updated_at,omitzero"`
	UpdatedBy   string    `json:"updated_by,omitempty"`
	// Verified : un e-mail d'essai est parti avec ce réglage (VerifiedAt).
	Verified   bool      `json:"verified"`
	VerifiedAt time.Time `json:"verified_at,omitzero"`
}

// SMTPError : un envoi refusé, avec ce qu'il faut vérifier, en langage courant.
// NE PAS y mettre le mot de passe ni le contenu du message.
type SMTPError struct {
	Advice string
	Err    error
}

func (e SMTPError) Error() string { return e.Advice }
func (e SMTPError) Unwrap() error { return e.Err }

// SettingsError : un réglage tapé refusé avant tout envoi (TestSettings) ;
// Error : ce qu'il faut corriger, en langage courant.
type SettingsError struct{ Err error }

func (e SettingsError) Error() string {
	return strings.TrimPrefix(e.Err.Error(), ErrInvalid.Error()+" : ")
}
func (e SettingsError) Unwrap() error { return e.Err }

// SMTP : le réglage et l'envoi. Sa méthode Invite, PasswordReset et SendCode
// en font l'expéditeur de la console (auth.Mailer et auth.CodeMailer).
type SMTP struct {
	path string
	// RootCAs : autorités acceptées pour le certificat du serveur ; nil : celles
	// du système (remplacé dans les tests par le faux serveur).
	RootCAs *x509.CertPool
	Now     func() time.Time

	mu       sync.Mutex
	settings *SMTPSettings
	sent     []time.Time
	// sentService : envois récents des services qui ont leur propre limite.
	sentService map[string][]time.Time
}

// OpenSMTP lit le réglage ; absent, l'envoi n'est pas réglé.
func OpenSMTP(path string) (*SMTP, error) {
	s := &SMTP{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var settings SMTPSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("%s : %w", path, err)
	}
	s.settings = &settings
	return s, nil
}

func (s *SMTP) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Configured : l'envoi est réglé.
func (s *SMTP) Configured() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings != nil
}

// Status : le réglage sans le mot de passe.
func (s *SMTP) Status() SMTPStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.settings == nil {
		return SMTPStatus{Port: 587, Security: SecuritySTARTTLS}
	}
	v := s.settings
	return SMTPStatus{Configured: true, Host: v.Host, Port: v.Port, Security: v.Security, Username: v.Username, From: v.From, PasswordSet: v.Password != "", UpdatedAt: v.UpdatedAt, UpdatedBy: v.UpdatedBy, Verified: !v.VerifiedAt.IsZero(), VerifiedAt: v.VerifiedAt}
}

// Check vérifie un réglage et le renvoie nettoyé ; current : le réglage
// enregistré, dont le mot de passe est gardé si le nouveau est vide et que le
// serveur et l'identifiant n'ont pas changé.
func (v SMTPSettings) Check(current *SMTPSettings) (SMTPSettings, error) {
	v.Host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(v.Host), "."))
	if (!hostPattern.MatchString(v.Host) && net.ParseIP(v.Host) == nil) || len(v.Host) > 253 {
		return SMTPSettings{}, fmt.Errorf("%w : le nom du serveur d'envoi « %s » ne semble pas valide (par exemple smtp.gmail.com)", ErrInvalid, v.Host)
	}
	switch v.Security {
	case SecuritySTARTTLS, SecurityTLS:
	default:
		return SMTPSettings{}, fmt.Errorf("%w : choisissez la sécurité STARTTLS (port 587 le plus souvent) ou TLS (port 465)", ErrInvalid)
	}
	if v.Port == 0 {
		v.Port = 587
		if v.Security == SecurityTLS {
			v.Port = 465
		}
	}
	if v.Port < 1 || v.Port > 65535 {
		return SMTPSettings{}, fmt.Errorf("%w : le port doit être un nombre entre 1 et 65535 (587 ou 465 le plus souvent)", ErrInvalid)
	}
	v.Username = strings.TrimSpace(v.Username)
	if len(v.Username) > 254 || strings.IndexFunc(v.Username, unicode.IsControl) >= 0 {
		return SMTPSettings{}, fmt.Errorf("%w : identifiant illisible", ErrInvalid)
	}
	if v.Password == "" && current != nil && current.Host == v.Host && current.Username == v.Username {
		v.Password = current.Password
	}
	if len(v.Password) > passwordMax || strings.IndexFunc(v.Password, unicode.IsControl) >= 0 {
		return SMTPSettings{}, fmt.Errorf("%w : mot de passe illisible (%d caractères au plus)", ErrInvalid, passwordMax)
	}
	if v.Username != "" && v.Password == "" {
		return SMTPSettings{}, fmt.Errorf("%w : entrez le mot de passe du compte e-mail (pour Gmail, un mot de passe d'application)", ErrInvalid)
	}
	v.From = strings.TrimSpace(v.From)
	if v.From == "" && strings.Contains(v.Username, "@") {
		v.From = v.Username
	}
	if v.From == "" {
		return SMTPSettings{}, fmt.Errorf("%w : entrez l'adresse d'expédition, votre adresse e-mail complète (par exemple jean.dupont@free.fr)", ErrInvalid)
	}
	address, err := mail.ParseAddress(v.From)
	if err != nil || address.Address != v.From || address.Name != "" || len(v.From) > 254 {
		return SMTPSettings{}, fmt.Errorf("%w : l'adresse d'expédition « %s » ne semble pas valide", ErrInvalid, v.From)
	}
	return v, nil
}

// Save enregistre un nouveau réglage (droits 600). Un mot de passe vide garde
// l'ancien, si le serveur et l'identifiant ne changent pas. Un réglage de
// connexion inchangé reste vérifié.
func (s *SMTP) Save(v SMTPSettings, by string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, err := v.Check(s.settings)
	if err != nil {
		return err
	}
	v.VerifiedAt = time.Time{}
	if s.settings != nil && s.settings.sameServer(v) {
		v.VerifiedAt = s.settings.VerifiedAt
	}
	v.UpdatedAt, v.UpdatedBy = s.now().UTC(), by
	return s.store(v)
}

// store écrit le réglage tel quel ; appelé verrou pris.
func (s *SMTP) store(v SMTPSettings) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	temporary := s.path + ".tmp"
	if err := os.WriteFile(temporary, append(data, '\n'), 0o600); err != nil {
		return err
	}
	if err := os.Chmod(temporary, 0o600); err != nil {
		return err
	}
	if err := os.Rename(temporary, s.path); err != nil {
		return err
	}
	s.settings = &v
	return nil
}

// Forget efface le réglage : le Pi n'envoie plus d'e-mail par ce serveur.
func (s *SMTP) Forget() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(s.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	s.settings = nil
	return nil
}

// Send compose et envoie un message par le serveur réglé.
func (s *SMTP) Send(m Message) error {
	return s.send("", "pi-appliance", m)
}

// SendService envoie l'e-mail d'un service du Pi (relais, TODO-2.74) tel que
// le service l'a écrit (texte, HTML, images : TODO-2.100), à l'expéditeur
// près : il part de l'adresse réglée, sous le nom « <service> (pi-appliance) »
// (ServiceMessage), avec la limite du service ou la limite commune.
func (s *SMTP) SendService(service, to string, message []byte) error {
	if !serviceNamePattern.MatchString(service) {
		return fmt.Errorf("%w : nom du service", ErrInvalid)
	}
	s.mu.Lock()
	if s.settings == nil {
		s.mu.Unlock()
		return ErrNotConfigured
	}
	settings := *s.settings
	s.mu.Unlock()
	if err := checkRecipient(to); err != nil {
		return err
	}
	if len(message) > MaxServiceMessage {
		return fmt.Errorf("%w : message trop gros", ErrInvalid)
	}
	now, err := s.reserve(service)
	if err != nil {
		return err
	}
	data, err := ServiceMessage(service+" (pi-appliance) <"+settings.From+">", message, now)
	if err != nil {
		return err
	}
	return s.deliver(settings, to, data)
}

var serviceNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// send : service vide pour les e-mails du Pi (limite commune).
func (s *SMTP) send(service, sender string, m Message) error {
	s.mu.Lock()
	if s.settings == nil {
		s.mu.Unlock()
		return ErrNotConfigured
	}
	settings := *s.settings
	s.mu.Unlock()
	return s.sendWith(settings, service, sender, m)
}

// recent garde les envois de moins de window.
func recent(sent []time.Time, now time.Time, window time.Duration) []time.Time {
	kept := sent[:0]
	for _, at := range sent {
		if now.Sub(at) < window {
			kept = append(kept, at)
		}
	}
	return kept
}

// sendWith envoie un message avec un réglage donné, dans la limite du service
// (serviceLimits) ou, sinon, la limite commune par heure.
func (s *SMTP) sendWith(settings SMTPSettings, service, sender string, m Message) error {
	now, err := s.reserve(service)
	if err != nil {
		return err
	}
	if err := checkRecipient(m.To); err != nil {
		return err
	}
	message, err := Compose(sender+" <"+settings.From+">", m, now)
	if err != nil {
		return err
	}
	return s.deliver(settings, m.To, message)
}

// reserve compte un envoi dans la limite du service (serviceLimits) ou, sinon,
// dans la limite commune par heure ; rend l'heure de l'envoi.
func (s *SMTP) reserve(service string) (time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if limit, ok := serviceLimits[service]; ok {
		if s.sentService == nil {
			s.sentService = map[string][]time.Time{}
		}
		kept := recent(s.sentService[service], now, limit.window)
		if len(kept) >= limit.max {
			s.sentService[service] = kept
			return now, ErrTooMany
		}
		s.sentService[service] = append(kept, now)
		return now, nil
	}
	s.sent = recent(s.sent, now, time.Hour)
	if len(s.sent) >= smtpPerHour {
		return now, ErrTooMany
	}
	s.sent = append(s.sent, now)
	return now, nil
}

func checkRecipient(to string) error {
	address, err := mail.ParseAddress(to)
	if err != nil || address.Address != to {
		return fmt.Errorf("%w : adresse e-mail", ErrInvalid)
	}
	return nil
}

// Test envoie l'e-mail d'essai à to, avec le réglage enregistré ; parti, le
// réglage est noté vérifié.
func (s *SMTP) Test(to, name, lang string) error {
	s.mu.Lock()
	if s.settings == nil {
		s.mu.Unlock()
		return ErrNotConfigured
	}
	settings := *s.settings
	s.mu.Unlock()
	return s.TestSettings(settings, to, name, lang, settings.UpdatedBy)
}

// TestSettings envoie l'e-mail d'essai avec le réglage v, tel qu'il est tapé
// dans la console (mot de passe vide : celui enregistré, comme Save) ; parti,
// v est enregistré et noté vérifié au nom de by. Refusé, rien ne change.
func (s *SMTP) TestSettings(v SMTPSettings, to, name, lang, by string) error {
	s.mu.Lock()
	v, err := v.Check(s.settings)
	s.mu.Unlock()
	if err != nil {
		return SettingsError{Err: err}
	}
	if err := s.sendWith(v, "", "pi-appliance", Message{Kind: KindTest, To: to, Name: name, Lang: lang}); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now().UTC()
	v.UpdatedAt, v.UpdatedBy = now, by
	if s.settings != nil && s.settings.sameServer(v) {
		v.UpdatedAt, v.UpdatedBy = s.settings.UpdatedAt, s.settings.UpdatedBy
	}
	v.VerifiedAt = now
	return s.store(v)
}

// deliver : une connexion par message, chiffrée avant l'identifiant.
func (s *SMTP) deliver(v SMTPSettings, to string, message []byte) error {
	addr := net.JoinHostPort(v.Host, fmt.Sprint(v.Port))
	config := &tls.Config{ServerName: v.Host, MinVersion: tls.VersionTLS12, RootCAs: s.RootCAs}
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	var conn net.Conn
	var err error
	if v.Security == SecurityTLS {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, config)
		if err != nil {
			return connectError(err, v)
		}
	} else {
		conn, err = dialer.Dial("tcp", addr)
		if err != nil {
			return connectError(err, v)
		}
	}
	conn.SetDeadline(time.Now().Add(smtpTimeout))
	client, err := smtp.NewClient(conn, v.Host)
	if err != nil {
		conn.Close()
		return SMTPError{Advice: "Le serveur d'envoi ne répond pas comme prévu : vérifiez son nom, son port et la sécurité choisie (STARTTLS ou TLS).", Err: err}
	}
	defer client.Close()
	if err := client.Hello("localhost"); err != nil {
		return SMTPError{Advice: "Le serveur d'envoi refuse la connexion.", Err: err}
	}
	if v.Security == SecuritySTARTTLS {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return SMTPError{Advice: "Ce serveur ne propose pas STARTTLS sur ce port : essayez TLS avec le port 465.", Err: errors.New("STARTTLS absent")}
		}
		if err := client.StartTLS(config); err != nil {
			return SMTPError{Advice: "La connexion chiffrée au serveur d'envoi a échoué : vérifiez son nom et la sécurité choisie.", Err: err}
		}
	}
	if v.Username != "" {
		ok, mechanisms := client.Extension("AUTH")
		if !ok {
			return SMTPError{Advice: "Ce serveur ne demande pas d'identifiant : laissez l'identifiant et le mot de passe vides, ou vérifiez le nom du serveur.", Err: errors.New("AUTH absent")}
		}
		var method smtp.Auth = smtp.PlainAuth("", v.Username, v.Password, v.Host)
		if !strings.Contains(" "+strings.ToUpper(mechanisms)+" ", " PLAIN ") && strings.Contains(" "+strings.ToUpper(mechanisms)+" ", " LOGIN ") {
			method = loginAuth{username: v.Username, password: v.Password}
		}
		if err := client.Auth(method); err != nil {
			return SMTPError{Advice: "Le serveur d'envoi refuse l'identifiant ou le mot de passe. Pour Gmail, il faut un mot de passe d'application (voir l'aide).", Err: errors.New(safeReply(err))}
		}
	}
	if err := client.Mail(v.From); err != nil {
		return SMTPError{Advice: "Le serveur d'envoi refuse l'adresse d'expédition : elle doit souvent être celle du compte e-mail.", Err: err}
	}
	if err := client.Rcpt(to); err != nil {
		return SMTPError{Advice: "Le serveur d'envoi refuse l'adresse du destinataire.", Err: err}
	}
	writer, err := client.Data()
	if err != nil {
		return SMTPError{Advice: "Le serveur d'envoi refuse le message.", Err: err}
	}
	if _, err := writer.Write(message); err != nil {
		writer.Close()
		return SMTPError{Advice: "L'envoi du message a été coupé.", Err: err}
	}
	if err := writer.Close(); err != nil {
		return SMTPError{Advice: "Le serveur d'envoi refuse le message.", Err: err}
	}
	client.Quit()
	return nil
}

func connectError(err error, v SMTPSettings) error {
	var certificate *tls.CertificateVerificationError
	var record tls.RecordHeaderError
	switch {
	case errors.As(err, &certificate):
		return SMTPError{Advice: "Le certificat du serveur d'envoi n'est pas valable pour ce nom : vérifiez le nom du serveur.", Err: err}
	case errors.As(err, &record):
		return SMTPError{Advice: "Ce port n'attend pas une connexion TLS : essayez STARTTLS (port 587).", Err: err}
	}
	return SMTPError{Advice: fmt.Sprintf("Le serveur d'envoi %s ne répond pas sur le port %d : vérifiez son nom, son port, et que le Pi est relié à internet.", v.Host, v.Port), Err: err}
}

// safeReply : la réponse du serveur à l'identifiant, sans rien de ce qui a été envoyé.
func safeReply(err error) string {
	var reply *textproto.Error
	if errors.As(err, &reply) {
		return fmt.Sprintf("%d %s", reply.Code, reply.Msg)
	}
	return "identifiant refusé"
}

// loginAuth : méthode AUTH LOGIN, pour les serveurs qui ne connaissent pas
// PLAIN ; seulement sur une connexion chiffrée.
type loginAuth struct {
	username, password string
}

func (a loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !server.TLS {
		return "", nil, errors.New("connexion non chiffrée")
	}
	return "LOGIN", nil, nil
}

func (a loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(strings.TrimSpace(string(fromServer))) {
	case "username:":
		return []byte(a.username), nil
	case "password:":
		return []byte(a.password), nil
	}
	return nil, errors.New("question inattendue du serveur")
}

var (
	_ auth.Mailer     = (*SMTP)(nil)
	_ auth.CodeMailer = (*SMTP)(nil)
)

// Invite envoie le lien d'invitation d'un nouveau compte.
func (s *SMTP) Invite(account auth.Public, link, lang string) error {
	return s.sendLink(KindInvite, account, link, lang)
}

// PasswordReset envoie le lien « mot de passe oublié ».
func (s *SMTP) PasswordReset(account auth.Public, link, lang string) error {
	return s.sendLink(KindReset, account, link, lang)
}

func (s *SMTP) sendLink(kind Kind, account auth.Public, link, lang string) error {
	request, err := Request{Kind: kind, To: account.Email, Name: account.Name, Link: link, Lang: lang}.Check()
	if err != nil {
		return err
	}
	return s.Send(Message{Kind: kind, To: request.To, Name: request.Name, Link: request.Link, Lang: request.Lang})
}

// SendCode envoie un code à 6 chiffres : connexion (double authentification)
// ou vérification de l'adresse.
func (s *SMTP) SendCode(account auth.Public, purpose auth.CodePurpose, code, lang string) error {
	kind := KindLoginCode
	if purpose == auth.CodeVerify {
		kind = KindVerifyCode
	}
	return s.Send(Message{Kind: kind, To: account.Email, Name: account.Name, Code: code, Lang: lang})
}

// SendAlert envoie une alerte (spécification 8.6) à un administrateur ;
// subject et body viennent du paquet alerts.
func (s *SMTP) SendAlert(to, name, lang, subject, body string) error {
	return s.Send(Message{Kind: KindAlert, To: to, Name: name, Lang: lang, Subject: subject, Body: body})
}
