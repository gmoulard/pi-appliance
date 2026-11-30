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

// Domaine des services sur internet (spécification 7.1, TODO-5.10) : avec une
// adresse <nom>.pi-appliance.com réservée, dont la zone a aussi l'entrée
// *.<nom>.pi-appliance.com, chaque service a en plus l'adresse
// <service>.<nom>.pi-appliance.com. Son adresse à la maison ne change pas
// (<service>-<nom>.local, 6.2) : la console écrit le routeur Traefik de cette
// seconde adresse (internal/console, services-internet.yml), sans toucher aux
// labels du service ni le redémarrer. Ici : l'adresse, et Nextcloud, qui
// refuse une adresse absente de trusted_domains.

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gmoulard/pi-appliance/marketplace"
)

const (
	// nextcloudPublicMarker : adresse internet déjà donnée à Nextcloud.
	nextcloudPublicMarker = "public-address.trusted"
	// nextcloudPublicIndex : place de l'adresse internet dans trusted_domains
	// (0 : adresse de l'installation, 1 : adresse à la maison, Relocate).
	nextcloudPublicIndex = "2"
)

// PublicAddress : adresse du service sous le domaine des services sur
// internet (PublicDomain), vide sans ce domaine, pour un service sans page
// web, un nom réservé, ou quand c'est déjà son adresse (option -domain).
func (m *Manager) PublicAddress(instance Instance) string {
	if m.PublicDomain == nil || instance.NoWebPage || slices.Contains(ReservedNames, instance.Name) || !marketplace.ValidLabel(instance.Name) {
		return ""
	}
	domain := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(m.PublicDomain())), ".")
	if domain == "" || strings.HasSuffix(domain, ".local") || !strings.Contains(domain, ".") {
		return ""
	}
	address := instance.Name + "." + domain
	if strings.EqualFold(address, instance.Address) || checkAddress(instance.Name, address) != nil {
		return ""
	}
	return address
}

// trustPublicAddress met l'adresse internet de Nextcloud dans ses
// trusted_domains (ou l'en retire quand l'adresse est libérée) ; rien n'est
// lancé quand c'est déjà fait.
func (m *Manager) trustPublicAddress(ctx context.Context, instance Instance) error {
	address := m.PublicAddress(instance)
	marker := filepath.Join(m.serviceDir(instance.Name), nextcloudPublicMarker)
	done, err := os.ReadFile(marker)
	if err == nil && strings.TrimSpace(string(done)) == address {
		return nil
	}
	if err != nil && address == "" {
		return nil
	}
	if address == "" {
		if _, err := m.occ(ctx, instance.Name, "config:system:delete", "trusted_domains", nextcloudPublicIndex); err != nil {
			return err
		}
		return os.Remove(marker)
	}
	if _, err := m.occ(ctx, instance.Name, "config:system:set", "trusted_domains", nextcloudPublicIndex, "--value="+address); err != nil {
		return err
	}
	return os.WriteFile(marker, []byte(address+"\n"), 0o600)
}
