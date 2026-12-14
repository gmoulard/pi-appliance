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

package copies

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	*Manager
	root  string
	calls [][]string
	err   error
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"photos/2026", "disque", "echange/disque", "etc"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "photos", "a.jpg"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	saved := destinations
	destinations = []string{filepath.Join(root, "disque"), filepath.Join(root, "echange")}
	t.Cleanup(func() { destinations = saved })
	f := &fixture{root: root}
	f.Manager = &Manager{
		File:       filepath.Join(root, "state", "copies.json"),
		Mounts:     []string{filepath.Join(root, "echange", "disque")},
		Hour:       4,
		MountsFile: filepath.Join(root, "mounts"),
		Rsync: func(_ context.Context, args []string) ([]byte, error) {
			f.calls = append(f.calls, args)
			return []byte("rsync: some error\n"), f.err
		},
	}
	f.mountTable("/dev/mmcblk0p2 / ext4 rw 0 0\n")
	if err := f.Load(); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) mountTable(content string) {
	if err := os.WriteFile(f.MountsFile, []byte(content), 0o644); err != nil {
		panic(err)
	}
}

func (f *fixture) path(name string) string {
	return filepath.Join(f.root, name)
}

func TestCheck(t *testing.T) {
	f := newFixture(t)
	refused := map[string][2]string{
		"noyau":                   {"/proc", f.path("disque")},
		"périphériques":           {"/dev", f.path("disque")},
		"chemin relatif":          {"photos", f.path("disque")},
		"dossier absent":          {f.path("absent"), f.path("disque")},
		"destination système":     {f.path("photos"), f.path("etc")},
		"destination dans source": {f.path("disque"), f.path("disque")},
		"tout le Pi":              {"/", f.path("disque")},
		"fichier comme source":    {f.path("photos/a.jpg"), f.path("disque")},
	}
	for name, paths := range refused {
		if _, _, err := Check(paths[0], paths[1]); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s : %v", name, err)
		}
	}
	saved := destinations
	destinations = []string{f.root}
	if _, _, err := Check(f.path("photos"), f.path("photos/2026")); !errors.Is(err, ErrInvalid) {
		t.Errorf("copie dans un sous-dossier de la source acceptée : %v", err)
	}
	destinations = saved
	src, dst, err := Check(f.path("photos")+"/", f.path("disque"))
	if err != nil || src != f.path("photos") || dst != f.path("disque") {
		t.Fatalf("%q %q %v", src, dst, err)
	}
}

func TestAddRunRemove(t *testing.T) {
	f := newFixture(t)
	job, err := f.Add(f.path("photos"), f.path("disque"), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Add(f.path("photos"), f.path("disque"), true); !errors.Is(err, ErrInvalid) {
		t.Fatalf("copie en double : %v", err)
	}
	outcome, err := f.Run(context.Background(), job.ID)
	if err != nil || !outcome.OK {
		t.Fatalf("%+v %v", outcome, err)
	}
	want := []string{"-aH", "--partial", "--", f.path("photos"), f.path("disque") + "/"}
	if len(f.calls) != 1 || !slices.Equal(f.calls[0], want) {
		t.Fatalf("%q", f.calls)
	}
	// Liste relue : la dernière copie est gardée.
	again := &Manager{File: f.File}
	if err := again.Load(); err != nil || len(again.Status().Jobs) != 1 || again.Status().Jobs[0].Last == nil || !again.Status().Jobs[0].Last.OK {
		t.Fatalf("%+v %v", again.Status(), err)
	}
	if err := f.SetNightly(job.ID, true); err != nil || !f.Status().Jobs[0].Nightly {
		t.Fatalf("%+v %v", f.Status(), err)
	}
	if err := f.Remove(job.ID); err != nil || len(f.Status().Jobs) != 0 {
		t.Fatalf("%+v %v", f.Status(), err)
	}
	if err := f.Remove(job.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

func TestNeverDelete(t *testing.T) {
	for _, kind := range []string{"ext4", "exfat", "vfat", "ntfs3", ""} {
		for _, arg := range args(kind, "/a", "/mnt/b") {
			if strings.HasPrefix(arg, "--del") || strings.HasPrefix(arg, "--remove") {
				t.Fatalf("%s : %q", kind, arg)
			}
		}
	}
}

func TestNTFSWithoutOwners(t *testing.T) {
	got := strings.Join(args("ntfs3", "/a", "/mnt/b"), " ")
	if got != "-rt --modify-window=2 --partial -- /a /mnt/b/" {
		t.Fatalf("args NTFS : %s", got)
	}
}

func TestExchangeDisk(t *testing.T) {
	f := newFixture(t)
	job, err := f.Add(f.path("photos"), f.path("echange/disque"), true)
	if err != nil {
		t.Fatal(err)
	}
	// Disque débranché : rien n'est copié sur la carte SD.
	outcome, err := f.Run(context.Background(), job.ID)
	if err != nil || outcome.OK || !strings.Contains(outcome.Message, "pas branché") || len(f.calls) != 0 {
		t.Fatalf("%+v %v %q", outcome, err, f.calls)
	}
	f.mountTable("/dev/mmcblk0p2 / ext4 rw 0 0\n/dev/sdc1 " + f.path("echange/disque") + " exfat rw 0 0\n")
	if outcome, err = f.Run(context.Background(), job.ID); err != nil || !outcome.OK {
		t.Fatalf("%+v %v", outcome, err)
	}
	if !slices.Equal(f.calls[0][:3], []string{"-rt", "--modify-window=2", "--partial"}) {
		t.Fatalf("exFAT : %q", f.calls[0])
	}
}

func TestFailures(t *testing.T) {
	f := newFixture(t)
	job, err := f.Add(f.path("photos"), f.path("disque"), false)
	if err != nil {
		t.Fatal(err)
	}
	for code, ok := range map[int]bool{24: true, 23: false, 11: false, 12: false} {
		f.err = exitError(t, code)
		outcome, err := f.Run(context.Background(), job.ID)
		if err != nil || outcome.OK != ok || (!ok && !strings.Contains(outcome.Message, "rsync: some error")) {
			t.Errorf("code %d : %+v %v", code, outcome, err)
		}
	}
	f.running = "autre"
	if _, err := f.Run(context.Background(), job.ID); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
}

func exitError(t *testing.T, code int) error {
	t.Helper()
	err := exec.Command("sh", "-c", fmt.Sprintf("exit %d", code)).Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != code {
		t.Fatalf("code %d : %v", code, err)
	}
	return err
}

func TestNightly(t *testing.T) {
	f := newFixture(t)
	if _, err := f.Add(f.path("photos"), f.path("disque"), true); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Add(f.path("etc"), f.path("disque"), false); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 11, 3, 59, 0, 0, time.Local)
	f.now = func() time.Time { return now }
	f.nightly(context.Background())
	if len(f.calls) != 0 {
		t.Fatalf("avant l'heure : %q", f.calls)
	}
	now = now.Add(time.Minute)
	f.nightly(context.Background())
	now = now.Add(time.Minute)
	f.nightly(context.Background())
	if len(f.calls) != 1 || f.calls[0][3] != f.path("photos") {
		t.Fatalf("une seule copie, celle cochée : %q", f.calls)
	}
	now = now.Add(24 * time.Hour)
	f.nightly(context.Background())
	if len(f.calls) != 2 {
		t.Fatalf("nuit suivante : %q", f.calls)
	}
}

func TestBrowse(t *testing.T) {
	f := newFixture(t)
	listing, err := Browse(f.path("photos"))
	if err != nil || !slices.Equal(listing.Dirs, []string{"2026"}) || listing.Parent != f.root {
		t.Fatalf("%+v %v", listing, err)
	}
	if _, err := Browse("photos"); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := Browse(f.path("absent")); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if listing, err := Browse("/"); err != nil || slices.Contains(listing.Dirs, "proc") || listing.Parent != "" {
		t.Fatalf("%+v %v", listing, err)
	}
}
