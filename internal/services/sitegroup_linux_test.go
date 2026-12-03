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

//go:build linux && (arm || arm64 || amd64)

package services

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// Droits partagés des fichiers d'un site : groupe www-data, écriture du
// groupe, setgid des dossiers ; un lien symbolique et ce qu'il désigne, un
// fichier spécial et les bits setuid ne sont pas suivis ni gardés.
func TestShareSiteFiles(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("root seulement")
	}
	root := t.TempDir()
	site := filepath.Join(root, "www")
	outside := filepath.Join(root, "secret")
	for _, step := range []error{
		os.MkdirAll(filepath.Join(site, "_posts", "2026"), 0o755),
		os.WriteFile(filepath.Join(site, "index.md"), []byte("x"), 0o644),
		os.WriteFile(filepath.Join(site, "_posts", "2026", "p.md"), []byte("x"), 0o640),
		os.WriteFile(filepath.Join(site, "outil"), []byte("x"), 0o4755),
		os.WriteFile(outside, []byte("x"), 0o600),
		os.Symlink(outside, filepath.Join(site, "lien")),
		os.Symlink(root, filepath.Join(site, "_posts", "haut")),
		syscall.Mkfifo(filepath.Join(site, "tube"), 0o600),
	} {
		if step != nil {
			t.Fatal(step)
		}
	}
	if err := shareSiteFiles(site); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]uint32{
		site:                                          0o2775,
		filepath.Join(site, "_posts"):                 0o2775,
		filepath.Join(site, "_posts", "2026"):         0o2775,
		filepath.Join(site, "index.md"):               0o664,
		filepath.Join(site, "_posts", "2026", "p.md"): 0o660,
		filepath.Join(site, "outil"):                  0o775,
	} {
		var st syscall.Stat_t
		if err := syscall.Lstat(path, &st); err != nil {
			t.Fatal(err)
		}
		if st.Mode&0o7777 != want || st.Gid != siteOwner {
			t.Errorf("%s : %o groupe %d, attendu %o groupe %d", path, st.Mode&0o7777, st.Gid, want, siteOwner)
		}
	}
	for _, path := range []string{outside, root, filepath.Join(site, "tube")} {
		var st syscall.Stat_t
		if err := syscall.Lstat(path, &st); err != nil {
			t.Fatal(err)
		}
		if st.Gid == siteOwner {
			t.Errorf("%s modifié", path)
		}
	}
}
