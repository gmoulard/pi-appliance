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

package relay

import (
	"context"
	"net"
	"net/smtp"
	"strings"
	"sync"
	"testing"
)

type fakeServices struct{ allowed bool }

func (f fakeServices) ServiceByIP(_ context.Context, ip string) (string, error) {
	if ip == "127.0.0.1" {
		return "nautilink", nil
	}
	return "", nil
}

func (f fakeServices) MailAllowed(name string) (string, bool) { return name, f.allowed }

type sent struct{ service, to, message string }

type fakeSender struct {
	mu   sync.Mutex
	sent []sent
}

func (f *fakeSender) SendService(service, to string, message []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, sent{service, to, string(message)})
	return nil
}

func start(t *testing.T, allowed bool) (string, *fakeSender) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	sender := &fakeSender{}
	server := &Server{Services: fakeServices{allowed: allowed}, Sender: sender, Logf: t.Logf}
	go server.Serve(ln)
	t.Cleanup(func() { ln.Close() })
	return ln.Addr().String(), sender
}

func TestRelay(t *testing.T) {
	addr, sender := start(t, true)
	message := "From: NautiLink <nautilink@moulard.org>\r\nTo: a@exemple.org\r\nSubject: =?utf-8?q?Alerte_SOS_=C3=A9?=\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\nBonjour =C3=A9\r\n.point en d=C3=A9but\r\n"
	if err := smtp.SendMail(addr, nil, "nautilink@moulard.org", []string{"a@exemple.org", "b@exemple.org"}, []byte(message)); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 2 {
		t.Fatalf("envoyés : %+v", sender.sent)
	}
	got := sender.sent[0]
	if got.service != "nautilink" || got.to != "a@exemple.org" || got.message != message || !strings.Contains(got.message, "\r\n.point en d=C3=A9but\r\n") {
		t.Fatalf("message : %+v", got)
	}
}

func TestRelayRefused(t *testing.T) {
	addr, sender := start(t, false)
	err := smtp.SendMail(addr, nil, "x@y.z", []string{"a@exemple.org"}, []byte("Subject: s\r\n\r\nt\r\n"))
	if err == nil || !strings.Contains(err.Error(), "554") || len(sender.sent) != 0 {
		t.Fatalf("relais fermé accepté : %v", err)
	}
}

// Message mis en page (TODO-2.100) : texte, HTML et logo joint passent tels
// quels, sans être réécrits.
func TestRelayMultipart(t *testing.T) {
	addr, sender := start(t, true)
	message := "From: NautiLink <noreply@nautilink.local>\r\nTo: a@exemple.org\r\nSubject: Alerte\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: multipart/alternative; boundary=xx\r\n\r\n" +
		"--xx\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nTexte\r\n" +
		"--xx\r\nContent-Type: multipart/related; boundary=yy\r\n\r\n" +
		"--yy\r\nContent-Type: text/html; charset=utf-8\r\n\r\n<p style=\"color:#c00\"><img src=\"cid:logo\">HTML</p>\r\n" +
		"--yy\r\nContent-Type: image/png\r\nContent-ID: <logo>\r\nContent-Transfer-Encoding: base64\r\n\r\niVBORw0KGgo=\r\n--yy--\r\n" +
		"--xx--\r\n"
	if err := smtp.SendMail(addr, nil, "noreply@nautilink.local", []string{"a@exemple.org"}, []byte(message)); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 1 || sender.sent[0].message != message {
		t.Fatalf("message changé : %+v", sender.sent)
	}
}

func TestRelayTooBig(t *testing.T) {
	addr, sender := start(t, true)
	client, err := smtp.Dial(addr)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if ok, size := client.Extension("SIZE"); !ok || size != "10485760" {
		t.Fatalf("SIZE annoncé : %v %q", ok, size)
	}
	if err := client.Mail("x@y.z"); err != nil {
		t.Fatal(err)
	}
	if err := client.Rcpt("a@exemple.org"); err != nil {
		t.Fatal(err)
	}
	writer, err := client.Data()
	if err != nil {
		t.Fatal(err)
	}
	line := strings.Repeat("A", 998) + "\r\n"
	writer.Write([]byte("Subject: gros\r\n\r\n"))
	for written := 0; written <= MaxMessage; written += len(line) {
		writer.Write([]byte(line))
	}
	err = writer.Close()
	if err == nil || !strings.Contains(err.Error(), "552") || !strings.Contains(err.Error(), "10 Mo au plus") || len(sender.sent) != 0 {
		t.Fatalf("message trop gros : %v", err)
	}
}
