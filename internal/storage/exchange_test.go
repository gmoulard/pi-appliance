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

package storage

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestExchange(t *testing.T) {
	f := &fake{out: `{"disks": [{"device": "/dev/sdc", "partition": "/dev/sdc1", "fstype": "exfat"}], "target": {"uuid": "1A2B-3C4D", "fstype": "exfat", "device": null, "mounted": false, "mountpoint": "/mnt/pi-appliance-echange/disque"}}`}
	e := &Exchange{Runner: f}
	status, err := e.Status(context.Background())
	if err != nil || len(status.Disks) != 1 || status.Target == nil || status.Target.Mounted || status.Target.Device != nil {
		t.Fatalf("%+v %v", status, err)
	}
	for _, bad := range []string{"sdc1", "/dev/sdc1;reboot", ""} {
		if err := e.Use(context.Background(), bad); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%q : %v", bad, err)
		}
		if err := e.Format(context.Background(), bad); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%q : %v", bad, err)
		}
	}
	f.out = `{"ok": true}`
	for _, call := range []func() error{
		func() error { return e.Use(context.Background(), "/dev/sdc1") },
		func() error { return e.Format(context.Background(), "/dev/sdc") },
		func() error { return e.Eject(context.Background()) },
		func() error { return e.Forget(context.Background()) },
	} {
		if err := call(); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(f.calls, ","); got != "status,use /dev/sdc1,format /dev/sdc,eject,forget" {
		t.Fatal(got)
	}
	f.out, f.err = `{"ok": false, "error": "busy", "message": "Le disque est en cours d'utilisation."}`, errors.New("exit status 1")
	var failure Failure
	if err := e.Eject(context.Background()); !errors.As(err, &failure) || failure.Code != "busy" {
		t.Fatalf("%v", err)
	}
}
