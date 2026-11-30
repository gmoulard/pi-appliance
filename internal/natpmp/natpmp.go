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

// Package natpmp ouvre les ports de la box par NAT-PMP (RFC 6886) ou PCP
// (RFC 6887), pour les box et routeurs qui ne connaissent pas l'UPnP-IGD (box
// Apple, certains routeurs) : repli de l'ouverture automatique du paquet
// internal/upnp, avec les mêmes règles (accord de l'administrateur, bail
// renouvelé, retrait propre ; spécification 7.2). Bibliothèque standard seule.
package natpmp

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gmoulard/pi-appliance/internal/upnp"
)

// Port de la box qui écoute NAT-PMP et PCP.
const Port = 5351

// Versions des deux protocoles (même port, même premier octet).
const (
	versionNATPMP = 0
	versionPCP    = 2
)

// Codes de PCP utiles (RFC 6887, 7.4).
const (
	pcpSuccess               = 0
	pcpUnsupportedVersion    = 1
	pcpNotAuthorized         = 2
	pcpUnsupportedOption     = 5
	pcpNoResources           = 8
	pcpCannotProvideExternal = 11
)

// Codes de NAT-PMP (RFC 6886, 3.5).
const (
	natpmpSuccess            = 0
	natpmpUnsupportedVersion = 1
	natpmpNotAuthorized      = 2
	natpmpOutOfResources     = 4
)

const (
	pcpOpAnnounce      = 0
	pcpOpMap           = 1
	pcpOptPreferFailed = 2
)

// ErrNoGateway : aucune box ne répond en NAT-PMP ni en PCP.
var ErrNoGateway = fmt.Errorf("aucune box ne répond en NAT-PMP ni en PCP : %w", upnp.ErrNoGateway)

// Error : refus de la box, avec son code.
type Error struct {
	Protocol string
	Code     int
}

func (e *Error) Error() string {
	return fmt.Sprintf("la box refuse (code %s %d)", e.Protocol, e.Code)
}

// Explain : le refus en langage courant (lu par upnp.Explain).
func (e *Error) Explain() string {
	notAuthorized := (e.Protocol == "PCP" && e.Code == pcpNotAuthorized) || (e.Protocol == "NAT-PMP" && e.Code == natpmpNotAuthorized)
	full := (e.Protocol == "PCP" && e.Code == pcpNoResources) || (e.Protocol == "NAT-PMP" && e.Code == natpmpOutOfResources)
	switch {
	case notAuthorized:
		return "La box refuse d'ouvrir des ports : activez l'ouverture automatique des ports (NAT-PMP ou PCP) dans ses réglages, ou ouvrez les ports à la main en suivant le guide."
	case full:
		return "La box n'a plus de place pour une nouvelle redirection : retirez-en une dans la page de la box, ou ouvrez les ports à la main en suivant le guide."
	}
	return fmt.Sprintf("La box a refusé d'ouvrir le port (code %s %d). Ouvrez-le à la main en suivant le guide.", e.Protocol, e.Code)
}

// Client parle à la box en PCP, sinon en NAT-PMP.
type Client struct {
	// Gateway : adresse de la box (« 192.168.1.1 » ou « hôte:port ») ; vide :
	// passerelle par défaut du Pi (/proc/net/route).
	Gateway string
	// NoncePath : fichier du nonce PCP (droits 600), gardé d'un démarrage à
	// l'autre : la box ne laisse renouveler ou retirer une redirection PCP
	// qu'avec le nonce qui l'a créée. Vide : nonce gardé en mémoire.
	NoncePath string
	// Timeout : premier délai d'attente d'une réponse, doublé à chaque nouvel
	// essai (RFC 6886 : 250 ms) ; Tries : nombre d'envois (4 par défaut).
	Timeout time.Duration
	Tries   int

	mu    sync.Mutex
	nonce []byte
}

// Find cherche la box en PCP puis en NAT-PMP, sans rien ouvrir (PCP :
// ANNOUNCE ; NAT-PMP : adresse publique) ; à donner à upnp.Manager.Fallback.
func (c *Client) Find(ctx context.Context) (*upnp.Gateway, error) {
	address, err := c.gatewayAddress()
	if err != nil {
		return nil, err
	}
	mapper := &mapper{client: c, address: address}
	host, _, _ := net.SplitHostPort(address)
	local, err := localIP(address)
	if err != nil {
		return nil, err
	}
	mapper.local = net.ParseIP(local).To4()
	protocol, err := mapper.discover(ctx)
	if err != nil {
		return nil, err
	}
	mapper.protocol = protocol
	return &upnp.Gateway{Name: host, LocalIP: local, Protocol: protocol, Mapper: mapper}, nil
}

func (c *Client) gatewayAddress() (string, error) {
	address := c.Gateway
	if address == "" {
		gateway, err := DefaultGateway("/proc/net/route")
		if err != nil {
			return "", fmt.Errorf("%w (%v)", ErrNoGateway, err)
		}
		address = gateway
	}
	if _, _, err := net.SplitHostPort(address); err != nil {
		address = net.JoinHostPort(address, strconv.Itoa(Port))
	}
	host, _, _ := net.SplitHostPort(address)
	ip := net.ParseIP(host)
	// Comme pour l'UPnP : seulement une box du réseau de la maison.
	if ip == nil || ip.To4() == nil || !(ip.IsPrivate() || ip.IsLoopback()) {
		return "", fmt.Errorf("%w (passerelle %s hors du réseau de la maison)", ErrNoGateway, host)
	}
	return address, nil
}

// DefaultGateway lit la passerelle IPv4 par défaut dans /proc/net/route.
func DefaultGateway(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 || fields[1] != "00000000" {
			continue
		}
		value, err := strconv.ParseUint(fields[2], 16, 32)
		if err != nil || value == 0 {
			continue
		}
		ip := make(net.IP, 4)
		binary.LittleEndian.PutUint32(ip, uint32(value))
		return ip.String(), nil
	}
	return "", errors.New("pas de passerelle par défaut")
}

// localIP : adresse du Pi par laquelle il joint la box (rien n'est envoyé).
func localIP(address string) (string, error) {
	conn, err := net.Dial("udp4", address)
	if err != nil {
		return "", fmt.Errorf("adresse du Pi introuvable : %w", err)
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).IP.String(), nil
}

// clientNonce : nonce PCP, tiré au premier usage puis gardé.
func (c *Client) clientNonce() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.nonce != nil {
		return c.nonce
	}
	if c.NoncePath != "" {
		if data, err := os.ReadFile(c.NoncePath); err == nil {
			if nonce, err := hex.DecodeString(strings.TrimSpace(string(data))); err == nil && len(nonce) == 12 {
				c.nonce = nonce
				return nonce
			}
		}
	}
	nonce := make([]byte, 12)
	rand.Read(nonce)
	c.nonce = nonce
	if c.NoncePath != "" {
		if err := os.MkdirAll(filepath.Dir(c.NoncePath), 0o700); err == nil {
			temporary := c.NoncePath + ".tmp"
			if os.WriteFile(temporary, []byte(hex.EncodeToString(nonce)+"\n"), 0o600) == nil {
				os.Rename(temporary, c.NoncePath)
			}
		}
	}
	return nonce
}

// mapper : la box trouvée, qui ouvre les ports en PCP ou en NAT-PMP.
type mapper struct {
	client   *Client
	address  string
	local    net.IP
	protocol string

	mu       sync.Mutex
	granted  time.Duration
	external string
}

var errTimeout = errors.New("la box ne répond pas")

// exchange envoie request et attend une réponse de la box elle-même (socket
// UDP connectée : les paquets d'un autre appareil sont écartés), avec de
// nouveaux envois à délai doublé.
func (m *mapper) exchange(ctx context.Context, request []byte, valid func([]byte) bool) ([]byte, error) {
	conn, err := net.Dial("udp4", m.address)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	timeout := m.client.Timeout
	if timeout <= 0 {
		timeout = 250 * time.Millisecond
	}
	tries := m.client.Tries
	if tries <= 0 {
		tries = 4
	}
	buffer := make([]byte, 1100)
	for try := 0; try < tries; try++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if _, err := conn.Write(request); err != nil {
			return nil, err
		}
		deadline := time.Now().Add(timeout)
		if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
			deadline = limit
		}
		conn.SetReadDeadline(deadline)
		for {
			n, err := conn.Read(buffer)
			if err != nil {
				break
			}
			if valid(buffer[:n]) {
				return bytes.Clone(buffer[:n]), nil
			}
		}
		timeout *= 2
	}
	return nil, errTimeout
}

// discover : PCP d'abord (RFC 6887, 9), NAT-PMP si la box répond qu'elle ne
// connaît que lui ou ne répond pas en PCP.
func (m *mapper) discover(ctx context.Context) (string, error) {
	request := m.pcpHeader(pcpOpAnnounce, 0)
	response, err := m.exchange(ctx, request, func(data []byte) bool {
		return len(data) >= 4 && (data[0] == versionPCP && data[1] == 0x80|pcpOpAnnounce || data[0] == versionNATPMP)
	})
	if err == nil && response[0] == versionPCP {
		if response[3] == pcpSuccess {
			return "PCP", nil
		}
		if response[3] != pcpUnsupportedVersion {
			return "", &Error{Protocol: "PCP", Code: int(response[3])}
		}
	}
	if err != nil && !errors.Is(err, errTimeout) {
		return "", err
	}
	external, err := m.natpmpExternal(ctx)
	if errors.Is(err, errTimeout) {
		return "", ErrNoGateway
	}
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	m.external = external
	m.mu.Unlock()
	return "NAT-PMP", nil
}

// pcpHeader : en-tête d'une requête PCP (24 octets).
func (m *mapper) pcpHeader(opcode byte, lifetime uint32) []byte {
	header := make([]byte, 24)
	header[0] = versionPCP
	header[1] = opcode
	binary.BigEndian.PutUint32(header[4:], lifetime)
	copy(header[8:], m.local.To16())
	return header
}

// natpmpExternal : adresse publique selon la box (NAT-PMP, opcode 0).
func (m *mapper) natpmpExternal(ctx context.Context) (string, error) {
	response, err := m.exchange(ctx, []byte{versionNATPMP, 0}, func(data []byte) bool {
		return len(data) >= 4 && data[0] == versionNATPMP && data[1] == 128
	})
	if err != nil {
		return "", err
	}
	if code := binary.BigEndian.Uint16(response[2:]); code != natpmpSuccess {
		return "", &Error{Protocol: "NAT-PMP", Code: int(code)}
	}
	if len(response) < 12 {
		return "", errors.New("réponse NAT-PMP trop courte")
	}
	return net.IP(response[8:12]).String(), nil
}

// ExternalIP : adresse publique selon la box. PCP n'a pas de question pour
// elle sans ouvrir un port : celle de la dernière ouverture, sinon NAT-PMP si
// la box le parle aussi.
func (m *mapper) ExternalIP(ctx context.Context) (string, error) {
	if m.protocol == "NAT-PMP" {
		return m.natpmpExternal(ctx)
	}
	m.mu.Lock()
	external := m.external
	m.mu.Unlock()
	if external != "" {
		return external, nil
	}
	external, err := m.natpmpExternal(ctx)
	if err != nil {
		return "", nil
	}
	return external, nil
}

// Granted : bail le plus court accordé par la box au dernier passage.
func (m *mapper) Granted() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.granted
}

func (m *mapper) grant(lifetime time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.granted == 0 || lifetime < m.granted {
		m.granted = lifetime
	}
}

// Add ouvre le port m.Port de la box vers le même port du Pi. NAT-PMP et PCP
// n'ont pas d'ouverture sans fin : lease 0 vaut le bail par défaut.
func (m *mapper) Add(ctx context.Context, port upnp.Mapping, lease time.Duration, _ string) error {
	if lease <= 0 {
		lease = upnp.DefaultLease
	}
	seconds := uint32(lease / time.Second)
	var external int
	var lifetime uint32
	var err error
	if m.protocol == "PCP" {
		external, lifetime, err = m.pcpMap(ctx, port, port.Port, seconds, true)
		var refused *Error
		if errors.As(err, &refused) && refused.Code == pcpUnsupportedOption {
			// Box qui ne connaît pas PREFER_FAILURE : elle peut donner un autre
			// port, vérifié ci-dessous.
			external, lifetime, err = m.pcpMap(ctx, port, port.Port, seconds, false)
		}
		if errors.As(err, &refused) && refused.Code == pcpCannotProvideExternal {
			return &upnp.Conflict{Port: port}
		}
	} else {
		external, lifetime, err = m.natpmpMap(ctx, port, port.Port, seconds)
	}
	if err != nil {
		return err
	}
	if external != port.Port {
		// Port de la box déjà donné à un autre appareil : la box en a proposé
		// un autre, retiré aussitôt (le Pi ouvre le même port des deux côtés).
		m.Delete(ctx, port)
		return &upnp.Conflict{Port: port}
	}
	m.grant(time.Duration(lifetime) * time.Second)
	return nil
}

// Delete referme la redirection du port du Pi (bail 0).
func (m *mapper) Delete(ctx context.Context, port upnp.Mapping) error {
	var err error
	if m.protocol == "PCP" {
		_, _, err = m.pcpMap(ctx, port, 0, 0, false)
	} else {
		_, _, err = m.natpmpMap(ctx, port, 0, 0)
	}
	return err
}

// Owner : NAT-PMP et PCP ne disent pas à qui un port est donné ; une box ne
// laisse de toute façon le Pi toucher qu'à ses propres redirections.
func (m *mapper) Owner(context.Context, upnp.Mapping) (string, error) {
	return "", nil
}

// natpmpMap : requête d'ouverture NAT-PMP (opcode 1 UDP, 2 TCP) ; renvoie le
// port public accordé et le bail.
func (m *mapper) natpmpMap(ctx context.Context, port upnp.Mapping, external int, lifetime uint32) (int, uint32, error) {
	opcode := byte(2)
	if strings.EqualFold(port.Protocol, "UDP") {
		opcode = 1
	}
	request := make([]byte, 12)
	request[0] = versionNATPMP
	request[1] = opcode
	binary.BigEndian.PutUint16(request[4:], uint16(port.Port))
	binary.BigEndian.PutUint16(request[6:], uint16(external))
	binary.BigEndian.PutUint32(request[8:], lifetime)
	response, err := m.exchange(ctx, request, func(data []byte) bool {
		return len(data) >= 4 && data[0] == versionNATPMP && data[1] == 128+opcode &&
			(len(data) < 16 || int(binary.BigEndian.Uint16(data[8:])) == port.Port)
	})
	if errors.Is(err, errTimeout) {
		return 0, 0, errors.New("la box ne répond plus en NAT-PMP")
	}
	if err != nil {
		return 0, 0, err
	}
	if code := binary.BigEndian.Uint16(response[2:]); code != natpmpSuccess {
		return 0, 0, &Error{Protocol: "NAT-PMP", Code: int(code)}
	}
	if len(response) < 16 {
		return 0, 0, errors.New("réponse NAT-PMP trop courte")
	}
	return int(binary.BigEndian.Uint16(response[10:])), binary.BigEndian.Uint32(response[12:]), nil
}

// pcpMap : requête MAP de PCP ; renvoie le port public accordé et le bail.
func (m *mapper) pcpMap(ctx context.Context, port upnp.Mapping, external int, lifetime uint32, preferFailure bool) (int, uint32, error) {
	protocol := byte(6)
	if strings.EqualFold(port.Protocol, "UDP") {
		protocol = 17
	}
	nonce := m.client.clientNonce()
	request := m.pcpHeader(pcpOpMap, lifetime)
	payload := make([]byte, 36)
	copy(payload, nonce)
	payload[12] = protocol
	binary.BigEndian.PutUint16(payload[16:], uint16(port.Port))
	binary.BigEndian.PutUint16(payload[18:], uint16(external))
	// Adresse publique suggérée : « IPv4, sans préférence » (::ffff:0.0.0.0).
	copy(payload[20:], net.IPv4zero.To16())
	request = append(request, payload...)
	if preferFailure {
		request = append(request, pcpOptPreferFailed, 0, 0, 0)
	}
	response, err := m.exchange(ctx, request, func(data []byte) bool {
		return len(data) >= 60 && data[0] == versionPCP && data[1] == 0x80|pcpOpMap &&
			bytes.Equal(data[24:36], nonce) && data[36] == protocol &&
			int(binary.BigEndian.Uint16(data[40:])) == port.Port
	})
	if errors.Is(err, errTimeout) {
		return 0, 0, errors.New("la box ne répond plus en PCP")
	}
	if err != nil {
		return 0, 0, err
	}
	if response[3] != pcpSuccess {
		return 0, 0, &Error{Protocol: "PCP", Code: int(response[3])}
	}
	if lifetime > 0 {
		if ip := net.IP(response[44:60]).To4(); ip != nil && !ip.IsUnspecified() {
			m.mu.Lock()
			m.external = ip.String()
			m.mu.Unlock()
		}
	}
	return int(binary.BigEndian.Uint16(response[42:])), binary.BigEndian.Uint32(response[4:]), nil
}
