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

package console

import (
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/gmoulard/pi-appliance/internal/auth"
	"github.com/gmoulard/pi-appliance/internal/services"
	"github.com/gmoulard/pi-appliance/marketplace"
)

const (
	relayServicesMax = 80
	relayTextMax     = 80
	relayStaleAfter  = 90 * time.Minute
	relayAddressMax  = 200
)

type relayService struct {
	Name     string `json:"name"`
	App      string `json:"app"`
	AppName  string `json:"app_name"`
	Access   string `json:"access"`
	Address  string `json:"address"`
	Internet string `json:"internet,omitempty"`
}

type HomePiServices struct {
	Name     string          `json:"name"`
	LastSeen time.Time       `json:"last_seen"`
	Stale    bool            `json:"stale,omitempty"`
	Unknown  bool            `json:"unknown,omitempty"`
	Services []HomePiService `json:"services"`
}

type HomePiService struct {
	Name    string `json:"name"`
	App     string `json:"app"`
	AppName string `json:"app_name"`
	Address string `json:"address"`
	// Home, Internet : les deux adresses, pour le tableau de « Mes services » (TODO-3.28).
	Home     string `json:"home"`
	Internet string `json:"internet,omitempty"`
	Account  bool   `json:"account,omitempty"`
}

var relayAccesses = []string{services.AccessPublic, services.AccessUsers, services.AccessUsersTwoFactor, services.AccessHome, services.AccessHomeUsers, services.AccessHomeTwoFactor, services.AccessAdmins}

func (c *console) ownRelayServices() []relayService {
	list := []relayService{}
	if c.Services == nil {
		return list
	}
	instances, err := c.Services.List()
	if err != nil {
		log.Printf("Pi de la maison publiés : liste des services : %v", err)
		return list
	}
	published := c.publications()
	for _, instance := range instances {
		if instance.NoWebPage {
			continue
		}
		list = append(list, relayService{Name: instance.Name, App: instance.App, AppName: instance.AppName, Access: instance.Access, Address: strings.ToLower(instance.Address), Internet: published[instance.Name].InternetAddress()})
	}
	return validRelayServices(list)
}

func shortText(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	if r := []rune(s); len(r) > relayTextMax {
		return string(r[:relayTextMax])
	}
	return s
}

func validRelayInternet(value string) string {
	if value == "" || len(value) > relayAddressMax {
		return ""
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Port() != "" || !validRedirectHost(parsed.Hostname()) || parsed.RawQuery != "" || parsed.Fragment != "" {
		return ""
	}
	return parsed.String()
}

func validRelayServices(list []relayService) []relayService {
	// NE PAS rendre une liste vide pour nil : nil dit « Pi d'une version sans liste », la console propose alors sa mise à jour.
	if list == nil {
		return nil
	}
	valid := []relayService{}
	for _, service := range list {
		address := strings.ToLower(strings.TrimSpace(service.Address))
		if len(valid) == relayServicesMax || !marketplace.ValidLabel(service.Name) || !slices.Contains(relayAccesses, service.Access) || len(address) > relayAddressMax || !validRedirectHost(address) {
			continue
		}
		if slices.ContainsFunc(valid, func(s relayService) bool { return s.Name == service.Name }) {
			continue
		}
		internet := validRelayInternet(service.Internet)
		if services.HomeOnly(service.Access) {
			internet = ""
		}
		valid = append(valid, relayService{Name: service.Name, App: shortText(service.App), AppName: shortText(service.AppName), Access: service.Access, Address: address, Internet: internet})
	}
	slices.SortFunc(valid, func(a, b relayService) int { return strings.Compare(a.Name, b.Name) })
	return valid
}

func (c *console) relayServicesList(w http.ResponseWriter, r *http.Request) {
	account, _ := c.account(r)
	admin, outside := account.Role == auth.RoleAdmin, c.fromInternet(r)
	pis := []HomePiServices{}
	for _, pi := range c.relayState().Pis {
		if !marketplace.ValidLabel(pi.Name) {
			continue
		}
		view := HomePiServices{Name: pi.Name, LastSeen: pi.LastSeen, Stale: time.Since(pi.LastSeen) > relayStaleAfter, Unknown: pi.Services == nil, Services: []HomePiService{}}
		for _, service := range validRelayServices(pi.Services) {
			if service.Access == services.AccessAdmins && !admin {
				continue
			}
			home := "https://" + service.Address + "/"
			address := home
			if outside {
				address = service.Internet
			}
			if address == "" {
				continue
			}
			view.Services = append(view.Services, HomePiService{Name: service.Name, App: service.App, AppName: service.AppName, Address: address, Home: home, Internet: service.Internet, Account: services.NeedsAccount(service.Access)})
		}
		pis = append(pis, view)
	}
	slices.SortFunc(pis, func(a, b HomePiServices) int { return strings.Compare(a.Name, b.Name) })
	writeJSON(w, http.StatusOK, map[string]any{"pis": pis})
}
