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

package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	FileBrowserApp = "filebrowser"
	// NE PAS changer sans le manifeste de FileBrowser Quantum : dossier de sa source « Sites ».
	fileBrowserSitesMount = "/home/filebrowser/data/sites"
	fileBrowserSitesName  = "Sites"
)

// FileBrowserFolder : dossier d'un site dans FileBrowser Quantum.
func FileBrowserFolder(site string) string {
	return fileBrowserSitesName + "/" + site
}

// siteDirPath : dossier des fichiers d'un site sur le Pi, en chemin absolu.
func (m *Manager) siteDirPath(name string) string {
	dir := filepath.Join(m.serviceDir(name), siteDir)
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

// fileBrowserVolumes : un dossier par site sous la source « Sites ».
func (m *Manager) fileBrowserVolumes(instances []Instance) []string {
	var volumes []string
	for _, instance := range instances {
		if instance.SiteFiles {
			volumes = append(volumes, filepath.Join(m.serviceDir(instance.Name), siteDir)+":"+fileBrowserSitesMount+"/"+instance.Name)
		}
	}
	slices.Sort(volumes)
	return volumes
}

// fileBrowserOverride : groupe www-data, pour écrire dans les dossiers des
// sites (sitegroup_linux.go), et les sites déjà installés.
func (m *Manager) fileBrowserOverride(service map[string]any) {
	service["group_add"] = []string{strconv.Itoa(siteOwner)}
	instances, err := m.List()
	if err != nil {
		return
	}
	if volumes := m.fileBrowserVolumes(instances); len(volumes) > 0 {
		service["volumes"] = volumes
	}
}

// LinkFileBrowser met les droits partagés sur les dossiers des sites et
// relie chaque site à chaque FileBrowser Quantum installé ; un FileBrowser
// en marche dont les sites ont changé est recréé, un FileBrowser arrêté les
// prend à son prochain démarrage.
func (m *Manager) LinkFileBrowser(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	instances, err := m.List()
	if err != nil {
		return err
	}
	var errs []error
	for _, instance := range instances {
		if instance.SiteFiles {
			if err := m.prepareSiteDir(instance.Name); err != nil {
				errs = append(errs, fmt.Errorf("%s : %w", instance.Name, err))
			} else if err := shareSiteFiles(filepath.Join(m.serviceDir(instance.Name), siteDir)); err != nil {
				errs = append(errs, fmt.Errorf("%s, droits des fichiers du site : %w", instance.Name, err))
			}
		}
	}
	volumes := m.fileBrowserVolumes(instances)
	for _, instance := range instances {
		if instance.App != FileBrowserApp {
			continue
		}
		changed, err := m.setFileBrowserSites(instance.Name, volumes)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s : %w", instance.Name, err))
			continue
		}
		if !changed || !m.running(ctx, instance.Name) {
			continue
		}
		if output, err := m.compose(ctx, instance.Name, "up", "--detach"); err != nil {
			errs = append(errs, fmt.Errorf("%s n'a pas pu être redémarré : %s", instance.Name, trimOutput(output, err)))
		}
	}
	return errors.Join(errs...)
}

// setFileBrowserSites réécrit les dossiers des sites dans l'override de
// FileBrowser Quantum ; ses autres volumes restent.
func (m *Manager) setFileBrowserSites(name string, volumes []string) (bool, error) {
	path := filepath.Join(m.serviceDir(name), overrideName)
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return false, fmt.Errorf("%s : %w", path, err)
	}
	service := publishedService(asMap(doc["services"]))
	if service == nil {
		return false, fmt.Errorf("%s : service publié introuvable", path)
	}
	before, err := json.Marshal(doc)
	if err != nil {
		return false, err
	}
	var kept []any
	for _, volume := range addToList(service["volumes"], "") {
		if text, _ := volume.(string); text != "" && !strings.Contains(text, ":"+fileBrowserSitesMount+"/") {
			kept = append(kept, volume)
		}
	}
	for _, volume := range volumes {
		kept = append(kept, volume)
	}
	if len(kept) > 0 {
		service["volumes"] = kept
	} else {
		delete(service, "volumes")
	}
	service["group_add"] = addToList(service["group_add"], strconv.Itoa(siteOwner))
	after, err := json.Marshal(doc)
	if err != nil || string(after) == string(before) {
		return false, err
	}
	return true, writeJSON(path, doc, 0o600)
}

// running : au moins un conteneur du service est en marche.
func (m *Manager) running(ctx context.Context, name string) bool {
	output, err := m.compose(ctx, name, "ps", "--format", "json")
	if err != nil {
		return false
	}
	containers, err := parsePS(output)
	return err == nil && len(containers) > 0
}

func asMap(value any) map[string]any {
	out, _ := value.(map[string]any)
	return out
}
