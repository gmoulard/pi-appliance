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
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

// MaxServiceMessage : taille d'un e-mail de service transmis par le relais,
// en octets (images comprises).
const MaxServiceMessage = 10 << 20

// dropped : en-têtes du service retirés avant l'envoi. L'expéditeur est
// remplacé ; les autres ne valent que pour le transport et feraient refuser le
// message (signature DKIM cassée, Bcc visible, adresses internes du Pi).
var dropped = map[string]bool{
	"from": true, "sender": true, "return-path": true, "bcc": true, "delivered-to": true,
	"received": true, "dkim-signature": true, "domainkey-signature": true,
	"arc-seal": true, "arc-message-signature": true, "arc-authentication-results": true,
	"authentication-results": true, "x-original-to": true,
}

// ServiceMessage rend l'e-mail d'un service prêt à partir par le serveur
// d'envoi de la console (TODO-2.100) : corps et parties gardés tels quels
// (texte, HTML, images jointes), From remplacé par from, Reply-To mis à
// l'expéditeur du service s'il n'en a pas et que son adresse est sur
// internet ; Date, Message-ID et Auto-Submitted ajoutés s'ils manquent.
func ServiceMessage(from string, data []byte, now time.Time) ([]byte, error) {
	if len(data) > MaxServiceMessage {
		return nil, fmt.Errorf("%w : message trop gros", ErrInvalid)
	}
	if strings.ContainsAny(from, "\r\n") {
		return nil, ErrInvalid
	}
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	head, body, found := bytes.Cut(data, []byte("\n\n"))
	if !found {
		head, body = bytes.TrimSuffix(data, []byte("\n")), nil
	}
	var fields []string
	for _, line := range strings.Split(string(head), "\n") {
		if line == "" {
			continue
		}
		if (line[0] == ' ' || line[0] == '\t') && len(fields) > 0 {
			fields[len(fields)-1] += "\r\n" + line
			continue
		}
		if !strings.Contains(line, ":") {
			return nil, fmt.Errorf("%w : en-tête illisible", ErrInvalid)
		}
		fields = append(fields, line)
	}
	original := ""
	present := map[string]bool{}
	var kept []string
	for _, field := range fields {
		name, value, _ := strings.Cut(field, ":")
		key := strings.ToLower(strings.TrimSpace(name))
		present[key] = true
		if key == "from" {
			if address, err := mail.ParseAddress(strings.TrimSpace(strings.ReplaceAll(value, "\r\n", ""))); err == nil {
				original = address.Address
			}
		}
		if !dropped[key] {
			kept = append(kept, field)
		}
	}
	domain := "pi-appliance.com"
	if at := strings.LastIndex(from, "@"); at >= 0 {
		domain = strings.Trim(from[at+1:], "<> ")
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", from)
	if !present["reply-to"] && publicAddress(original) {
		fmt.Fprintf(&b, "Reply-To: <%s>\r\n", original)
	}
	if !present["date"] {
		fmt.Fprintf(&b, "Date: %s\r\n", now.UTC().Format(time.RFC1123Z))
	}
	if !present["message-id"] {
		id := make([]byte, 12)
		if _, err := rand.Read(id); err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "Message-ID: <%s@%s>\r\n", hex.EncodeToString(id), domain)
	}
	if !present["auto-submitted"] {
		b.WriteString("Auto-Submitted: auto-generated\r\n")
	}
	for _, field := range kept {
		b.WriteString(field)
		b.WriteString("\r\n")
	}
	b.WriteString("\r\n")
	b.Write(bytes.ReplaceAll(body, []byte("\n"), []byte("\r\n")))
	if _, err := mail.ReadMessage(bytes.NewReader(b.Bytes())); err != nil {
		return nil, fmt.Errorf("%w : message illisible", ErrInvalid)
	}
	return b.Bytes(), nil
}

// publicAddress : une adresse joignable depuis internet, pas une adresse
// interne du Pi ou de la maison (nautilink@localhost, x@pi.local…).
func publicAddress(address string) bool {
	at := strings.LastIndex(address, "@")
	if at < 0 {
		return false
	}
	domain := strings.ToLower(address[at+1:])
	if !strings.Contains(domain, ".") {
		return false
	}
	for _, suffix := range []string{".local", ".lan", ".home", ".internal", ".localhost", ".localdomain", ".home.arpa", ".invalid", ".test", ".example"} {
		if strings.HasSuffix(domain, suffix) {
			return false
		}
	}
	return true
}
