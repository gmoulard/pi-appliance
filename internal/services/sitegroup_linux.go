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
	"strconv"
	"syscall"
)

// NE PAS reprendre ailleurs : valeur d'O_PATH sur arm, arm64 et amd64 seulement (absente de syscall hors arm64).
const openPath = 0x200000

// shareSiteFiles donne le dossier d'un site au groupe www-data (siteOwner),
// en écriture, pour Nextcloud et FileBrowser Quantum (groupe ajouté) : chacun
// modifie ce que l'autre a déposé. Lancé en root sur un dossier que des
// conteneurs modifient : rien n'est ouvert par un chemin qui suit un lien
// symbolique (openat, O_NOFOLLOW) ; un fichier est ouvert en O_PATH, sans
// ouvrir un fichier spécial qu'un conteneur y aurait créé.
func shareSiteFiles(dir string) error {
	if os.Geteuid() != 0 {
		return nil
	}
	fd, err := syscall.Open(dir, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	return shareDir(fd, 0)
}

// shareDir prend fd (un dossier) et le ferme.
func shareDir(fd, depth int) error {
	dir := os.NewFile(uintptr(fd), "")
	defer dir.Close()
	if err := shareEntry(fd, true); err != nil {
		return err
	}
	if depth >= 64 {
		return nil
	}
	names, err := dir.Readdirnames(-1)
	if err != nil {
		return err
	}
	for _, name := range names {
		child, err := syscall.Openat(fd, name, openPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		if err != nil {
			continue
		}
		var st syscall.Stat_t
		err = syscall.Fstat(child, &st)
		switch {
		case err == nil && st.Mode&syscall.S_IFMT == syscall.S_IFDIR:
			syscall.Close(child)
			sub, err := syscall.Openat(fd, name, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
			if err != nil {
				continue
			}
			if err := shareDir(sub, depth+1); err != nil {
				return err
			}
		case err == nil && st.Mode&syscall.S_IFMT == syscall.S_IFREG:
			err := shareEntry(child, false)
			syscall.Close(child)
			if err != nil {
				return err
			}
		default:
			syscall.Close(child)
		}
	}
	return nil
}

// shareEntry : groupe www-data, écriture du groupe, et setgid pour un dossier
// (ce qui y est créé garde le groupe). Un fichier en O_PATH se modifie par
// /proc/self/fd, qui désigne le fichier ouvert et non un chemin.
func shareEntry(fd int, dir bool) error {
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return err
	}
	mode := st.Mode & 0o7777
	// NE PAS garder setuid ni setgid sur un fichier : root les remettrait sur un fichier déposé par un conteneur.
	want := mode&0o777 | 0o020
	if dir {
		want = mode&0o1777 | 0o020 | syscall.S_ISGID
	}
	if st.Gid == siteOwner && want == mode {
		return nil
	}
	path := "/proc/self/fd/" + strconv.Itoa(fd)
	if st.Gid != siteOwner {
		if err := os.Chown(path, -1, siteOwner); err != nil {
			return err
		}
	}
	return syscall.Chmod(path, want)
}
