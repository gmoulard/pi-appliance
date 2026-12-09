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

// Services sur internet (spécification 7.1, 8.2 ; TODO-3.17, choix de
// l'utilisateur du 2026-11-22) : un service s'ouvre depuis internet sous un
// chemin de chaque adresse internet du Pi, https://<adresse>/<service>/ (par
// exemple https://vdl.moulard.org/hugo/), sans entrée DNS à créer. La console
// écrit services-internet.yml (configuration dynamique de Traefik) : un
// routeur par service publié, avec les middlewares de son routeur Docker.
//   - « Tout le monde, sur internet » (public) : toujours publié ;
//   - « Personnes connectées » (users) : seulement console ouverte sur
//     internet, la connexion passant par elle ;
//   - « Maison seulement » (home) et administrateurs (admins) : jamais.
// Le service partage alors l'adresse (l'origine) de la console : risque
// accepté par l'utilisateur, écrit dans la spécification (8.3).
//
// Avec une adresse <nom>.pi-appliance.com réservée (TODO-5.10), dont la zone a
// aussi *.<nom>.pi-appliance.com, chaque service publié selon les mêmes règles
// a en plus sa propre adresse, https://<service>.<nom>.pi-appliance.com/
// (services.Manager.PublicAddress), sans chemin : elle marche aussi pour une
// application qui ne se met pas sous un chemin, et ne partage pas l'origine
// de la console. Certificat Let's Encrypt de ce nom par le défi HTTP de
// Traefik (pas de certificat générique : il demanderait le défi DNS, donc les
// clés OVH sur chaque Pi). Seulement pour pi-appliance.com : une adresse
// personnelle n'a pas d'entrée *.<adresse> (choix du 2026-11-22).

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/gmoulard/pi-appliance/internal/services"
	"github.com/gmoulard/pi-appliance/marketplace"
)

// Pourquoi un service ne s'ouvre pas depuis internet (internet_reason de
// GET api/services) ; vide : il s'ouvre à internet_address.
const (
	reasonHome      = "home"
	reasonConsole   = "console"
	reasonNoAddress = "no_address"
)

// servicePublication : adresse internet d'un service, ou pourquoi il n'en a pas.
type servicePublication struct {
	App     string
	Access  string
	Address string
	Reason  string
	// KeepPath : l'application attend /<nom>/ dans l'adresse (services.InstanceKeepsPath).
	KeepPath bool
	// RedirectHosts : domaines renvoyés vers Address (TODO-3.18).
	RedirectHosts []string
	// Subdomain : adresse propre du service sur internet,
	// <service>.<nom>.pi-appliance.com (TODO-5.10) ; vide sinon.
	Subdomain string
	Relayed   []string
}

func (p servicePublication) Subdomains() []string {
	var hosts []string
	if p.Subdomain != "" {
		hosts = append(hosts, p.Subdomain)
	}
	return append(hosts, p.Relayed...)
}

// InternetAddress : adresse du service donnée par la console, sa propre
// adresse sur internet d'abord, sinon le chemin sous l'adresse du Pi.
func (p servicePublication) InternetAddress() string {
	if hosts := p.Subdomains(); len(hosts) > 0 {
		return "https://" + hosts[0] + "/"
	}
	return p.Address
}

// publications : pour chaque service installé avec une page web, son
// adresse sur internet ou la raison de son absence.
func (c *console) publications() map[string]servicePublication {
	result := map[string]servicePublication{}
	if c.Services == nil {
		return result
	}
	instances, err := c.Services.List()
	if err != nil {
		log.Printf("services sur internet : %v", err)
		return result
	}
	enabled, hosts, relayed := c.internetEnabled(), c.internetHosts(), c.relayedDomains()
	for _, instance := range instances {
		if instance.NoWebPage {
			continue
		}
		publication := servicePublication{App: instance.App, Access: instance.Access, KeepPath: services.InstanceKeepsPath(instance), RedirectHosts: instance.RedirectHosts}
		switch {
		case instance.Access != services.AccessPublic && instance.Access != services.AccessUsers && instance.Access != services.AccessUsersTwoFactor:
			publication.Reason = reasonHome
		case services.NeedsAccount(instance.Access) && !enabled:
			publication.Reason = reasonConsole
		case len(hosts) == 0:
			publication.Reason = reasonNoAddress
		default:
			publication.Reason = c.Services.InternetPath(instance)
		}
		if publication.Reason == "" {
			publication.Address = "https://" + hosts[0] + "/" + instance.Name + "/"
		}
		// Même règle d'accès que sous un chemin, sans exiger l'application
		// capable d'y marcher : sa propre adresse (TODO-5.10).
		if publication.Reason != reasonHome && publication.Reason != reasonConsole {
			publication.Subdomain = c.Services.PublicAddress(instance)
			hostname := c.fixedHostname(instance.App, instance.Name)
			if hostname != "" {
				publication.Subdomain = hostname
			}
			if hostname == "" && !slices.Contains(services.ReservedNames, instance.Name) && marketplace.ValidLabel(instance.Name) {
				for _, domain := range relayed {
					if host := instance.Name + "." + domain; validRedirectHost(host) {
						publication.Relayed = append(publication.Relayed, host)
					}
				}
			}
		}
		result[instance.Name] = publication
	}
	return result
}

// fixedHostname : adresse fixe sur internet d'une application réservée
// (hostname du manifeste : pi-manager.pi-appliance.com, ou
// pi-manager2.pi-appliance.com pour l'installation nommée pi-manager2,
// TODO-3.23) ; vide sinon.
func (c *console) fixedHostname(appID, instance string) string {
	if c.Catalog == nil {
		return ""
	}
	app, _ := c.Catalog.Get(appID)
	return app.HostnameFor(instance)
}

// traefikServices : configuration dynamique de Traefik des services publiés
// sous les adresses internet du Pi ; vide sans service publié.
//
// Règle (Path(`/<nom>`) || PathPrefix(`/<nom>/`)) : jamais /<nom>2 ; aucun
// nom ne vaut pi-appliance ni cockpit (services.ReservedNames), la console,
// api/hello, l'authentification déléguée et les pages d'erreur restent à la
// console. Priorité 10 : au-dessus de la console (2), d'api/hello (3) et du
// dernier recours (1). Middlewares : /<nom> mène à /<nom>/, page d'erreur et
// niveau d'accès comme sur le routeur Docker, chemin retiré en dernier (le
// forward auth voit donc l'adresse complète, X-Forwarded-Uri en /<nom>/…),
// avec l'en-tête X-Forwarded-Prefix posé par stripPrefix ; chemin gardé pour
// une application réglée sur /<nom>/ (services.KeepsPath : FileBrowser).
func traefikServices(hosts []string, published map[string]servicePublication) string {
	names := make([]string, 0, len(published))
	for name, publication := range published {
		if (publication.Address != "" || publication.Subdomain != "") && !slices.Contains(services.ReservedNames, name) && marketplace.ValidLabel(name) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	slices.Sort(names)
	rules := make([]string, len(hosts))
	for i, host := range hosts {
		rules[i] = "Host(`" + host + "`)"
	}
	hostRule := strings.Join(rules, " || ")
	var routers, middlewares strings.Builder
	for _, name := range names {
		publication := published[name]
		writeSubdomain(&routers, name, publication)
		if publication.Address == "" || len(hosts) == 0 {
			continue
		}
		id := "pi-" + name + "-internet"
		chain := []string{id + "-slash@file"}
		chain = append(chain, services.RouterMiddlewares(publication.App, publication.Access)...)
		strip := !publication.KeepPath
		if strip {
			chain = append(chain, id+"-strip@file")
		}
		fmt.Fprintf(&routers, "    %s:\n", id)
		routers.WriteString("      entryPoints: [websecure]\n")
		fmt.Fprintf(&routers, "      rule: \"(%s) && (Path(`/%s`) || PathPrefix(`/%s/`))\"\n", hostRule, name, name)
		routers.WriteString("      priority: 10\n")
		fmt.Fprintf(&routers, "      middlewares: [%s]\n", strings.Join(chain, ", "))
		fmt.Fprintf(&routers, "      service: pi-%s@docker\n", name)
		routers.WriteString("      tls:\n        certResolver: letsencrypt\n")
		fmt.Fprintf(&middlewares, "    %s-slash:\n      redirectRegex:\n", id)
		fmt.Fprintf(&middlewares, "        regex: '^(https?://[^/]+/%s)(\\?.*)?$'\n", name)
		middlewares.WriteString("        replacement: '${1}/${2}'\n")
		if strip {
			fmt.Fprintf(&middlewares, "    %s-strip:\n      stripPrefix:\n        prefixes: [\"/%s\"]\n", id, name)
		}
		writeRedirect(&routers, &middlewares, name, publication)
	}
	if routers.Len() == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("# Écrit par la console pi-appliance (services sur internet, spécification 8.2).\n")
	b.WriteString("# Ne pas modifier à la main : la console le réécrit à chaque changement.\n")
	b.WriteString("http:\n  routers:\n")
	b.WriteString(routers.String())
	if middlewares.Len() > 0 {
		b.WriteString("  middlewares:\n")
		b.WriteString(middlewares.String())
	}
	return b.String()
}

// writeSubdomain : routeur de l'adresse propre d'un service sur internet
// (TODO-5.10), mêmes middlewares que son routeur Docker (page d'erreur,
// niveau d'accès), sans chemin à retirer ; Traefik demande à Let's Encrypt le
// certificat de ce nom (défi HTTP sur le port 80, traefik.yml).
func writeSubdomain(routers *strings.Builder, name string, publication servicePublication) {
	if publication.Subdomain == "" || !validRedirectHost(publication.Subdomain) {
		return
	}
	id := "pi-" + name + "-subdomain"
	fmt.Fprintf(routers, "    %s:\n", id)
	routers.WriteString("      entryPoints: [websecure]\n")
	fmt.Fprintf(routers, "      rule: \"Host(`%s`)\"\n", publication.Subdomain)
	routers.WriteString("      priority: 10\n")
	if middlewares := services.RouterMiddlewares(publication.App, publication.Access); len(middlewares) > 0 {
		fmt.Fprintf(routers, "      middlewares: [%s]\n", strings.Join(middlewares, ", "))
	}
	fmt.Fprintf(routers, "      service: pi-%s@docker\n", name)
	routers.WriteString("      tls:\n        certResolver: letsencrypt\n")
	if publication.App != services.TowerApp {
		return
	}
	fmt.Fprintf(routers, "    %s-private:\n", id)
	routers.WriteString("      entryPoints: [websecure]\n")
	fmt.Fprintf(routers, "      rule: \"Host(`%s`) && PathPrefix(`%s`)\"\n", publication.Subdomain, services.TowerPrivatePath)
	routers.WriteString("      priority: 100\n")
	fmt.Fprintf(routers, "      middlewares: [%s]\n", strings.Join(services.TowerPrivateMiddlewares(), ", "))
	fmt.Fprintf(routers, "      service: pi-%s@docker\n", name)
	routers.WriteString("      tls:\n        certResolver: letsencrypt\n")
}

// subdomainService : service dont host est l'adresse propre sur internet
// (TODO-5.10), et sa publication ; faux sinon.
func (c *console) subdomainService(host string) (string, servicePublication, bool) {
	host = requestHostOf(host)
	if host == "" || c.Services == nil {
		return "", servicePublication{}, false
	}
	for name, publication := range c.publications() {
		if slices.Contains(publication.Subdomains(), host) {
			return name, publication, true
		}
	}
	return "", servicePublication{}, false
}

// forwardTarget : clé de la session déléguée d'une adresse demandée et chemin
// de son cookie. Sous une adresse internet du Pi, un service publié a sa
// propre clé, <adresse>/<nom>, et ses cookies sous /<nom> : sa session ne
// vaut ni pour la console ni pour un autre service de la même adresse.
// service : l'adresse est celle d'un service publié ; protected : il demande
// une connexion.
func (c *console) forwardTarget(host, uri string) (key, cookiePath string, service, protected bool) {
	host = requestHostOf(host)
	if host == "" || !slices.Contains(c.internetHosts(), host) {
		return host, "/", false, false
	}
	path, _, _ := strings.Cut(uri, "?")
	first, _, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	publication, ok := c.publications()[first]
	if !ok || publication.Address == "" {
		return host, "/", false, false
	}
	protected = services.NeedsAccount(publication.Access)
	return host + "/" + first, "/" + first, true, protected
}

// writeRedirect : domaines personnels d'un service publié (TODO-3.18), renvoyés
// pour de bon (301) vers son adresse internet, chemin de la demande gardé :
// https://nautilink.exemple.org/x → https://<adresse du Pi>/nautilink/x.
// Traefik obtient leur certificat (Let's Encrypt, défi HTTP) quand leur DNS
// mène au Pi ; le port 80 renvoie déjà vers HTTPS (traefik.yml).
func writeRedirect(routers, middlewares *strings.Builder, name string, publication servicePublication) {
	var hosts []string
	for _, host := range publication.RedirectHosts {
		if validRedirectHost(host) {
			hosts = append(hosts, "Host(`"+host+"`)")
		}
	}
	if len(hosts) == 0 {
		return
	}
	id := "pi-" + name + "-redirect"
	fmt.Fprintf(routers, "    %s:\n", id)
	routers.WriteString("      entryPoints: [websecure]\n")
	fmt.Fprintf(routers, "      rule: \"%s\"\n", strings.Join(hosts, " || "))
	routers.WriteString("      priority: 20\n")
	fmt.Fprintf(routers, "      middlewares: [%s@file]\n", id)
	routers.WriteString("      service: noop@internal\n")
	routers.WriteString("      tls:\n        certResolver: letsencrypt\n")
	fmt.Fprintf(middlewares, "    %s:\n      redirectRegex:\n", id)
	middlewares.WriteString("        regex: '^https?://[^/]+/?(.*)$'\n")
	fmt.Fprintf(middlewares, "        replacement: '%s${1}'\n", publication.Address)
	middlewares.WriteString("        permanent: true\n")
}

// validRedirectHost : nom de domaine sûr à écrire dans une règle Traefik.
func validRedirectHost(host string) bool {
	if host == "" || len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if !marketplace.ValidLabel(label) {
			return false
		}
	}
	return strings.Contains(host, ".")
}
