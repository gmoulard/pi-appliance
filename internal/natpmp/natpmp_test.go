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

package natpmp

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gmoulard/pi-appliance/internal/upnp"
)

// fakeBox : une box NAT-PMP ou PCP en mémoire, sur 127.0.0.1.
type fakeBox struct {
	mu       sync.Mutex
	pcp      bool              // parle PCP (sinon NAT-PMP seul)
	natpmp   bool              // parle aussi NAT-PMP
	noPrefer bool              // PCP sans l'option PREFER_FAILURE
	refuse   bool              // ouverture refusée (NOT_AUTHORIZED)
	maxLease uint32            // bail le plus long accordé (0 : celui demandé)
	taken    map[string]bool   // ports publics donnés à un autre appareil
	mappings map[string]uint32 // "443/TCP" -> bail des ports ouverts au Pi
	nonces   map[string][]byte
	requests []string
	conn     *net.UDPConn
}

func newFakeBox(t *testing.T, pcp, natpmp bool) *fakeBox {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	box := &fakeBox{pcp: pcp, natpmp: natpmp, taken: map[string]bool{}, mappings: map[string]uint32{}, nonces: map[string][]byte{}, conn: conn}
	t.Cleanup(func() { conn.Close() })
	go box.serve()
	return box
}

func (b *fakeBox) address() string { return b.conn.LocalAddr().String() }

func (b *fakeBox) client() *Client {
	return &Client{Gateway: b.address(), Timeout: 20 * time.Millisecond, Tries: 2}
}

func (b *fakeBox) serve() {
	buffer := make([]byte, 1100)
	for {
		n, from, err := b.conn.ReadFromUDP(buffer)
		if err != nil {
			return
		}
		if reply := b.handle(buffer[:n]); reply != nil {
			b.conn.WriteToUDP(reply, from)
		}
	}
}

func (b *fakeBox) handle(data []byte) []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(data) < 2 {
		return nil
	}
	switch {
	case data[0] == versionPCP && b.pcp:
		return b.handlePCP(data)
	case data[0] == versionPCP && b.natpmp:
		b.requests = append(b.requests, "PCP refusé")
		return []byte{versionNATPMP, 128 + data[1], 0, natpmpUnsupportedVersion, 0, 0, 0, 1}
	case data[0] == versionNATPMP && b.natpmp:
		return b.handleNATPMP(data)
	}
	return nil
}

func (b *fakeBox) open(key string, external, lifetime uint32) (uint32, uint32, bool) {
	if lifetime == 0 {
		delete(b.mappings, key)
		return 0, 0, true
	}
	if b.taken[key] {
		return external + 1, lifetime, false
	}
	if b.maxLease > 0 && lifetime > b.maxLease {
		lifetime = b.maxLease
	}
	b.mappings[key] = lifetime
	return external, lifetime, true
}

func (b *fakeBox) handleNATPMP(data []byte) []byte {
	reply := make([]byte, 16)
	reply[0] = versionNATPMP
	reply[1] = 128 + data[1]
	if data[1] == 0 {
		b.requests = append(b.requests, "NAT-PMP adresse")
		copy(reply[8:12], net.IPv4(203, 0, 113, 7).To4())
		return reply[:12]
	}
	internal := binary.BigEndian.Uint16(data[4:])
	lifetime := binary.BigEndian.Uint32(data[8:])
	protocol := "TCP"
	if data[1] == 1 {
		protocol = "UDP"
	}
	key := fmt.Sprintf("%d/%s", internal, protocol)
	b.requests = append(b.requests, fmt.Sprintf("NAT-PMP %s %d", key, lifetime))
	binary.BigEndian.PutUint16(reply[8:], internal)
	if b.refuse && lifetime > 0 {
		binary.BigEndian.PutUint16(reply[2:], natpmpNotAuthorized)
		return reply
	}
	external, granted, _ := b.open(key, uint32(binary.BigEndian.Uint16(data[6:])), lifetime)
	binary.BigEndian.PutUint16(reply[10:], uint16(external))
	binary.BigEndian.PutUint32(reply[12:], granted)
	return reply
}

func (b *fakeBox) handlePCP(data []byte) []byte {
	reply := make([]byte, 24)
	reply[0] = versionPCP
	reply[1] = 0x80 | data[1]
	if data[1] == pcpOpAnnounce {
		b.requests = append(b.requests, "PCP annonce")
		return reply
	}
	if len(data) < 60 {
		reply[3] = 3
		return reply
	}
	payload := data[24:60]
	reply = append(reply, payload...)
	lifetime := binary.BigEndian.Uint32(data[4:])
	internal := binary.BigEndian.Uint16(payload[16:])
	protocol := "TCP"
	if payload[12] == 17 {
		protocol = "UDP"
	}
	key := fmt.Sprintf("%d/%s", internal, protocol)
	prefer := len(data) >= 64 && data[60] == pcpOptPreferFailed
	b.requests = append(b.requests, fmt.Sprintf("PCP %s %d prefer=%v", key, lifetime, prefer))
	switch {
	case prefer && b.noPrefer:
		reply[3] = pcpUnsupportedOption
		return reply
	case b.refuse && lifetime > 0:
		reply[3] = pcpNotAuthorized
		return reply
	}
	if nonce, ok := b.nonces[key]; ok && !bytes.Equal(nonce, payload[:12]) {
		reply[3] = pcpNotAuthorized
		return reply
	}
	if prefer && b.taken[key] {
		reply[3] = pcpCannotProvideExternal
		return reply
	}
	external, granted, ok := b.open(key, uint32(binary.BigEndian.Uint16(payload[18:])), lifetime)
	if ok && lifetime > 0 {
		b.nonces[key] = bytes.Clone(payload[:12])
	} else if lifetime == 0 {
		delete(b.nonces, key)
	}
	binary.BigEndian.PutUint32(reply[4:], granted)
	binary.BigEndian.PutUint16(reply[42:], uint16(external))
	copy(reply[44:60], net.IPv4(203, 0, 113, 8).To16())
	return reply
}

func (b *fakeBox) state() (map[string]uint32, []string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	mappings := map[string]uint32{}
	for key, value := range b.mappings {
		mappings[key] = value
	}
	return mappings, slices.Clone(b.requests)
}

var (
	https     = upnp.Mapping{Port: 443, Protocol: "TCP"}
	wireguard = upnp.Mapping{Port: 51820, Protocol: "UDP"}
)

func TestNATPMP(t *testing.T) {
	box := newFakeBox(t, false, true)
	gateway, err := box.client().Find(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gateway.Protocol != "NAT-PMP" || gateway.Name != "127.0.0.1" || gateway.LocalIP != "127.0.0.1" {
		t.Fatalf("box : %+v", gateway)
	}
	if external, err := gateway.ExternalIP(context.Background()); err != nil || external != "203.0.113.7" {
		t.Fatalf("adresse publique : %q %v", external, err)
	}
	if err := gateway.Add(context.Background(), https, time.Hour, "pi-appliance"); err != nil {
		t.Fatal(err)
	}
	if err := gateway.Add(context.Background(), wireguard, time.Hour, "pi-appliance"); err != nil {
		t.Fatal(err)
	}
	mappings, requests := box.state()
	if mappings["443/TCP"] != 3600 || mappings["51820/UDP"] != 3600 {
		t.Fatalf("ouvertures : %v", mappings)
	}
	if !slices.Contains(requests, "PCP refusé") {
		t.Fatalf("PCP pas essayé d'abord : %v", requests)
	}
	if err := gateway.Delete(context.Background(), https); err != nil {
		t.Fatal(err)
	}
	if mappings, _ := box.state(); len(mappings) != 1 {
		t.Fatalf("fermeture : %v", mappings)
	}
}

func TestPCP(t *testing.T) {
	box := newFakeBox(t, true, false)
	client := box.client()
	client.NoncePath = filepath.Join(t.TempDir(), "pcp-nonce")
	gateway, err := client.Find(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gateway.Protocol != "PCP" {
		t.Fatalf("protocole : %q", gateway.Protocol)
	}
	if err := gateway.Add(context.Background(), https, time.Hour, "pi-appliance"); err != nil {
		t.Fatal(err)
	}
	if external, _ := gateway.ExternalIP(context.Background()); external != "203.0.113.8" {
		t.Fatalf("adresse publique : %q", external)
	}
	if info, err := os.Stat(client.NoncePath); err != nil || (info.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/') {
		t.Fatalf("nonce : %v %v", info, err)
	}
	// Après un redémarrage, le même nonce renouvelle puis retire l'ouverture.
	again := &Client{Gateway: box.address(), Timeout: 20 * time.Millisecond, Tries: 2, NoncePath: client.NoncePath}
	gateway, err = again.Find(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := gateway.Add(context.Background(), https, time.Hour, "pi-appliance"); err != nil {
		t.Fatalf("renouvellement : %v", err)
	}
	if err := gateway.Delete(context.Background(), https); err != nil {
		t.Fatal(err)
	}
	if mappings, _ := box.state(); len(mappings) != 0 {
		t.Fatalf("fermeture : %v", mappings)
	}
	// Un autre nonce (nonce perdu) : la box refuse.
	other := &Client{Gateway: box.address(), Timeout: 20 * time.Millisecond, Tries: 2}
	gateway.Add(context.Background(), https, time.Hour, "")
	stranger, _ := other.Find(context.Background())
	if err := stranger.Add(context.Background(), https, time.Hour, ""); err == nil || !strings.Contains(upnp.Explain(err), "refuse") {
		t.Fatalf("autre nonce : %v", err)
	}
}

func TestConflict(t *testing.T) {
	for _, mode := range []string{"NAT-PMP", "PCP", "PCP sans PREFER_FAILURE"} {
		box := newFakeBox(t, mode != "NAT-PMP", mode == "NAT-PMP")
		box.noPrefer = mode == "PCP sans PREFER_FAILURE"
		box.taken["443/TCP"] = true
		gateway, err := box.client().Find(context.Background())
		if err != nil {
			t.Fatal(mode, err)
		}
		err = gateway.Add(context.Background(), https, time.Hour, "")
		var conflict *upnp.Conflict
		if !errors.As(err, &conflict) || conflict.Port != https {
			t.Fatalf("%s : %v", mode, err)
		}
		if mappings, _ := box.state(); len(mappings) != 0 {
			t.Fatalf("%s : port proposé à la place laissé ouvert : %v", mode, mappings)
		}
	}
}

func TestRefusedAndSilent(t *testing.T) {
	box := newFakeBox(t, false, true)
	box.refuse = true
	gateway, err := box.client().Find(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	err = gateway.Add(context.Background(), https, time.Hour, "")
	if !strings.Contains(upnp.Explain(err), "NAT-PMP ou PCP") {
		t.Fatalf("refus : %v", upnp.Explain(err))
	}
	silent := newFakeBox(t, false, false)
	if _, err := silent.client().Find(context.Background()); !errors.Is(err, upnp.ErrNoGateway) {
		t.Fatalf("box muette : %v", err)
	}
	if _, err := (&Client{Gateway: "8.8.8.8"}).Find(context.Background()); !errors.Is(err, upnp.ErrNoGateway) {
		t.Fatalf("passerelle publique : %v", err)
	}
}

func TestDefaultGateway(t *testing.T) {
	path := filepath.Join(t.TempDir(), "route")
	os.WriteFile(path, []byte("Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\nwlan0\t0001A8C0\t00000000\t0001\t0\t0\t0\t00FFFFFF\neth0\t00000000\t0101A8C0\t0003\t0\t0\t0\t00000000\n"), 0o600)
	gateway, err := DefaultGateway(path)
	if err != nil || gateway != "192.168.1.1" {
		t.Fatalf("passerelle : %q %v", gateway, err)
	}
}

// Repli du Manager : box sans UPnP, ouverte en NAT-PMP avec le bail qu'elle
// accorde, puis refermée au retrait de l'accord.
func TestManagerFallback(t *testing.T) {
	box := newFakeBox(t, false, true)
	box.maxLease = 600
	manager, err := upnp.Open(filepath.Join(t.TempDir(), "upnp.json"))
	if err != nil {
		t.Fatal(err)
	}
	manager.Ports = func() []upnp.Mapping { return []upnp.Mapping{{Port: 80, Protocol: "TCP"}, https} }
	manager.Find = func(context.Context) (*upnp.Gateway, error) { return nil, upnp.ErrNoGateway }
	manager.Fallback = box.client().Find
	status, err := manager.Enable(context.Background(), "admin")
	if err != nil {
		t.Fatal(err)
	}
	if status.Error != "" || status.Protocol != "NAT-PMP" || len(status.Ports) != 2 || !status.Ports[0].Open || !status.Ports[1].Open {
		t.Fatalf("état : %+v", status)
	}
	if next := manager.Sync(context.Background()); next != 5*time.Minute {
		t.Fatalf("renouvellement dans %v au lieu de 5 minutes (bail de 10 minutes)", next)
	}
	if _, err := manager.Disable(context.Background(), "admin"); err != nil {
		t.Fatal(err)
	}
	if mappings, _ := box.state(); len(mappings) != 0 {
		t.Fatalf("ports laissés ouverts : %v", mappings)
	}
}
