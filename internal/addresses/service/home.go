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

package service

import (
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gmoulard/pi-appliance/internal/addresses"
	"github.com/gmoulard/pi-appliance/internal/system"
)

// piPath : pages de détail d'un Pi, /pi/<nom>. La console du Pi de la tour ne
// les ouvre qu'aux comptes connectés (routeur Traefik protégé, en-tête
// Remote-User posé par sa vérification d'accès, spécification 8.1).
const piPath = "/pi/"

// RemoteUserHeader : compte connecté, posé par la vérification d'accès de la console.
const RemoteUserHeader = "Remote-User"

// silentAfter : au-delà, un Pi est dit « silencieux » sur la liste (il envoie
// un signe de vie au moins une fois par jour, spécification 7.1).
const silentAfter = 48 * time.Hour

// fact : une information d'un Pi sur la liste ; seules celles qu'il a
// envoyées (ou que la tour connaît) sont montrées.
type fact struct {
	Label string
	Value string
	Error bool
}

type homeRow struct {
	Name     string
	Hostname string
	Silent   bool
	Facts    []fact
}

type homeView struct {
	Rows   []homeRow
	Online int
	Silent int
}

// pageStyle : couleurs de la console (internal/console/web/styles.css).
const pageStyle = `<style>
:root{--brand:#c71f5d;--brand-dark:#a8174e;--brand-shadow:#7e0f39;--brand-pale:#fce4ec;--ink:#33141f;--muted:#6b3d4e;--paper:#fff5f7;--line:#f0d3dc;--ok:#17663c;--ok-pale:#e2f4ea;--title:ui-rounded,"SF Pro Rounded",system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",Roboto,"Helvetica Neue",Arial,sans-serif;font-size:1.0625rem;line-height:1.5;color:var(--ink);background:var(--paper)}
header{max-width:64rem;margin:0 auto;padding:.875rem 1rem 0;display:flex;align-items:center;gap:.5rem}
header svg{width:2rem;height:2rem}
.wordmark{margin:0;font-family:var(--title);font-size:1.3rem;font-weight:400;letter-spacing:-.02em}
.wordmark b{color:var(--brand);font-weight:800}
.wordmark a{color:inherit;text-decoration:none}
main{max-width:64rem;margin:0 auto;padding:1.25rem 1rem 2rem;display:flex;flex-direction:column;gap:1.25rem}
main.narrow{max-width:44rem}
h1,h2{font-family:var(--title);font-weight:800;line-height:1.2;margin:0}
h1{font-size:1.75rem}
h2{font-size:1.3rem;margin-top:.5rem}
p{margin:0;color:var(--muted)}
a{color:var(--brand-dark)}
.hero{border-radius:1.75rem;background:var(--brand);color:#fff;padding:1.375rem;box-shadow:0 4px 0 var(--brand-shadow);display:flex;flex-direction:column;gap:.5rem}
.hero p,.hero a{color:#fff}
.counts{display:flex;flex-wrap:wrap;gap:.5rem}
.count{background:rgba(255,255,255,.18);border-radius:999px;padding:.25rem .8rem;font-weight:700;font-variant-numeric:tabular-nums}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(18rem,1fr));gap:1rem}
.card{background:#fff;border:2px solid var(--line);border-radius:1.25rem;padding:1rem 1.125rem;display:flex;flex-direction:column;gap:.5rem}
.card.silent{border-color:var(--brand)}
.card-head{display:flex;align-items:center;gap:.5rem}
.card-head h2{margin:0;font-size:1.25rem}
.card-head h2 a{color:var(--ink);text-decoration:none}
.card-head h2 a:hover{color:var(--brand)}
.pill{margin-inline-start:auto;border-radius:999px;padding:.1rem .6rem;font-size:.85rem;font-weight:700;background:var(--ok-pale);color:var(--ok);white-space:nowrap}
.pill.silent{background:var(--brand-pale);color:var(--brand-dark)}
.host{font-size:.9rem;word-break:break-all}
dl{margin:0;display:grid;grid-template-columns:auto 1fr;gap:.25rem .75rem;font-size:.95rem}
dt{color:var(--muted)}
dd{margin:0;font-weight:600;font-variant-numeric:tabular-nums}
table{width:100%;border-collapse:collapse;background:#fff;border:2px solid var(--line);border-radius:1.25rem;overflow:hidden}
th,td{text-align:left;padding:.6rem .9rem;border-bottom:1px solid var(--line);vertical-align:top}
th{color:var(--muted);font-weight:600}
thead th{background:var(--brand-pale);color:var(--brand-dark)}
tr:last-child td,tr:last-child th{border-bottom:0}
.scroll{overflow-x:auto}
.error{color:var(--brand-dark);font-weight:700}
.note{font-size:.9rem}
</style>`

// pageHeader : symbole et nom de pi-appliance, comme en tête de la console.
const pageHeader = `<header><svg viewBox="0 0 120 120" role="img" aria-label="pi-appliance"><path d="M16 56 L60 18 L104 56" stroke="#C71F5D" stroke-width="10" stroke-linecap="round" stroke-linejoin="round" fill="none"/><rect x="28" y="52" width="64" height="54" rx="10" fill="#33141F"/><rect x="40" y="64" width="40" height="8" rx="4" fill="#FFFFFF"/><path d="M52 72 V94" stroke="#FFFFFF" stroke-width="8" stroke-linecap="round" fill="none"/><path d="M68 72 V90 Q68 94 73 94" stroke="#FFFFFF" stroke-width="8" stroke-linecap="round" fill="none"/></svg><p class="wordmark"><a href="/"><b>pi</b>-appliance</a></p></header>`

// NE PAS afficher l'adresse IP ni la clé : la page est ouverte à tout le monde.
var homePage = template.Must(template.New("home").Parse(`<!DOCTYPE html>
<html lang="fr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Tour de contrôle pi-appliance</title>
` + pageStyle + `
</head>
<body>
` + pageHeader + `
<main>
<section class="hero">
<h1>Tour de contrôle</h1>
{{if .Rows}}<div class="counts"><span class="count">{{len .Rows}} Pi enregistré{{if gt (len .Rows) 1}}s{{end}}</span><span class="count">{{.Online}} en ligne</span>{{if .Silent}}<span class="count">{{.Silent}} silencieux</span>{{end}}</div>
<p>Touchez le nom d'un Pi pour voir son détail (connexion à la console du Pi de la tour).</p>
{{else}}<p>Aucun Pi enregistré pour l'instant.</p>{{end}}
</section>
{{if .Rows}}<div class="grid">
{{range .Rows}}<article class="card{{if .Silent}} silent{{end}}">
<div class="card-head"><h2><a href="/pi/{{.Name}}">{{.Name}}</a></h2>{{if .Silent}}<span class="pill silent">silencieux</span>{{else}}<span class="pill">en ligne</span>{{end}}</div>
<a class="host" href="https://{{.Hostname}}/">{{.Hostname}}</a>
<dl>
{{range .Facts}}<dt>{{.Label}}</dt><dd{{if .Error}} class="error"{{end}}>{{.Value}}</dd>
{{end}}</dl>
</article>
{{end}}</div>
<p class="note">Chaque Pi envoie sa version, son modèle et ses services à partir de pi-appliance 0.5.12 ; une information qu'il n'a pas envoyée n'apparaît pas.</p>
{{end}}</main>
</body>
</html>
`))

func (s *Service) home(w http.ResponseWriter, _ *http.Request) {
	now := s.now()
	var view homeView
	s.mu.Lock()
	for name, e := range s.data.Names {
		row := summaryRow(name, e, now)
		if row.Silent {
			view.Silent++
		} else {
			view.Online++
		}
		view.Rows = append(view.Rows, row)
	}
	s.mu.Unlock()
	sort.Slice(view.Rows, func(i, j int) bool { return view.Rows[i].Name < view.Rows[j].Name })
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	homePage.Execute(w, view)
}

// summaryRow : carte de la liste publique, faite des seules informations
// connues. NE PAS y mettre l'adresse IP, la liste des services ni les
// disques : réservés au détail (TODO-3.25, 3.27).
func summaryRow(name string, e *entry, now time.Time) homeRow {
	row := homeRow{Name: name, Hostname: addresses.Hostname(name), Silent: now.Sub(e.LastSeen) > silentAfter}
	if e.Status != nil {
		row.Facts = appendFact(row.Facts, "Version", e.Status.Version, false)
		row.Facts = appendFact(row.Facts, "Modèle", e.Status.Model, false)
		row.Facts = appendFact(row.Facts, "Système", e.Status.System, false)
		row.Facts = appendFact(row.Facts, "Services", servicesCount(len(e.Status.Services)), false)
	}
	row.Facts = appendFact(row.Facts, "Dernier signe de vie", frenchTime(e.LastSeen), row.Silent)
	row.Facts = appendFact(row.Facts, "Adresse chez OVH", frenchTime(e.DNSUpdated), false)
	if e.DNSError != "" {
		row.Facts = appendFact(row.Facts, "Refus d'OVH", frenchTime(e.DNSErrorAt), true)
	}
	row.Facts = appendFact(row.Facts, "Enregistré le", frenchDate(e.Reserved), false)
	return row
}

func appendFact(facts []fact, label, value string, isError bool) []fact {
	if value == "" {
		return facts
	}
	return append(facts, fact{Label: label, Value: value, Error: isError})
}

func servicesCount(n int) string {
	switch n {
	case 0:
		return "aucun"
	case 1:
		return "1 installé"
	}
	return fmt.Sprintf("%d installés", n)
}

type detailRow struct {
	Label string
	Value string
	Error bool
}

type serviceRow struct {
	Name      string
	App       string
	Access    string
	Installed string
}

type piView struct {
	Name     string
	Hostname string
	User     string
	Found    bool
	Rows     []detailRow
	Status   []detailRow
	Services []serviceRow
	Reported bool
}

var piTemplate = template.Must(template.New("pi").Parse(`<!DOCTYPE html>
<html lang="fr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<title>{{.Name}} – Tour de contrôle pi-appliance</title>
` + pageStyle + `
</head>
<body>
` + pageHeader + `
<main class="narrow">
<p><a href="/">← Tous les Pi</a> · connecté : {{.User}}</p>
<h1>{{.Name}}</h1>
{{if not .Found}}<p>Ce Pi n'est pas enregistré (ou plus).</p>{{else}}
<p><a href="https://{{.Hostname}}/">{{.Hostname}}</a></p>
<h2>Adresse sur internet</h2>
<table><tbody>
{{range .Rows}}<tr><th>{{.Label}}</th><td{{if .Error}} class="error"{{end}}>{{.Value}}</td></tr>
{{end}}</tbody></table>
<h2>Configuration du Pi</h2>
{{if .Reported}}<table><tbody>
{{range .Status}}<tr><th>{{.Label}}</th><td>{{.Value}}</td></tr>
{{end}}</tbody></table>
<h2>Services installés</h2>
{{if .Services}}<div class="scroll"><table>
<thead><tr><th>Nom</th><th>Application</th><th>Accès</th><th>Installé le</th></tr></thead>
<tbody>
{{range .Services}}<tr><td>{{.Name}}</td><td>{{.App}}</td><td>{{.Access}}</td><td>{{.Installed}}</td></tr>
{{end}}</tbody></table></div>{{else}}<p>Aucun service installé.</p>{{end}}
{{else}}<p>Ce Pi n'a pas encore envoyé sa configuration (il le fait à partir de pi-appliance 0.5.12, au démarrage de sa console puis chaque jour).</p>{{end}}
{{end}}</main>
</body>
</html>
`))

// piPage : détail d'un Pi, pour un compte connecté du Pi de la tour seulement.
// NE PAS l'ouvrir sans Remote-User : seul le routeur protégé de la console le
// pose, et les autres routeurs de la tour l'effacent (pi-appliance-tower@file).
func (s *Service) piPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user := strings.TrimSpace(r.Header.Get(RemoteUserHeader))
	if user == "" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintf(w, "Connectez-vous à la console du Pi de la tour, puis ouvrez cette page à son adresse https://<tour>.pi-appliance.com%s%s.\n", piPath, addresses.Normalize(r.PathValue("name")))
		return
	}
	name := addresses.Normalize(r.PathValue("name"))
	view := piView{Name: name, Hostname: addresses.Hostname(name), User: user}
	s.mu.Lock()
	if e, found := s.data.Names[name]; found {
		view.Found = true
		view.Rows = addressRows(e)
		if e.Status != nil {
			view.Reported = true
			view.Status = statusRows(e.Status, e.StatusAt)
			for _, service := range e.Status.Services {
				app := service.App
				if service.AppName != "" {
					app = service.AppName + " (" + service.App + ")"
				}
				view.Services = append(view.Services, serviceRow{Name: service.Name, App: app, Access: service.Access, Installed: frenchDate(service.InstalledAt)})
			}
		}
	}
	s.mu.Unlock()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	piTemplate.Execute(w, view)
}

func addressRows(e *entry) []detailRow {
	rows := []detailRow{
		{Label: "Adresse IP de la box", Value: e.IP},
		{Label: "Enregistré le", Value: frenchTime(e.Reserved)},
		{Label: "Dernier signe de vie", Value: frenchTime(e.LastSeen)},
		{Label: "Dernière mise à jour DynHost", Value: orUnknown(frenchTime(e.DNSUpdated))},
	}
	if e.DNSError != "" {
		rows = append(rows, detailRow{Label: "Dernier refus d'OVH", Value: frenchTime(e.DNSErrorAt) + " : " + e.DNSError, Error: true})
	}
	return rows
}

func statusRows(status *addresses.PiStatus, at time.Time) []detailRow {
	version := status.Version
	if len(status.Commit) >= 7 {
		version += " (commit " + status.Commit[:7] + ")"
	}
	rows := []detailRow{
		{Label: "Reçue le", Value: frenchTime(at)},
		{Label: "Version de pi-appliance", Value: version},
		{Label: "Nom du Pi", Value: orUnknown(status.Hostname)},
		{Label: "Modèle", Value: orUnknown(status.Model)},
		{Label: "Système", Value: orUnknown(status.System)},
		{Label: "Noyau", Value: orUnknown(status.Kernel)},
		{Label: "Démarré le", Value: orUnknown(frenchTime(status.BootedAt))},
		{Label: "Mémoire", Value: gauge(status.Resources.Memory)},
		{Label: "Carte SD", Value: gauge(status.Resources.Disk)},
		{Label: "Disque USB", Value: gauge(status.Resources.USBDisk)},
	}
	if status.Resources.TemperatureC != nil {
		rows = append(rows, detailRow{Label: "Température", Value: fmt.Sprintf("%.0f °C", *status.Resources.TemperatureC)})
	}
	return slices.DeleteFunc(rows, func(row detailRow) bool { return row.Value == "" || row.Value == "inconnu" })
}

func gauge(g *system.Gauge) string {
	if g == nil || g.TotalMB <= 0 {
		return "inconnu"
	}
	return fmt.Sprintf("%s libres sur %s", megabytes(g.FreeMB), megabytes(g.TotalMB))
}

func megabytes(mb int64) string {
	if mb >= 1024 {
		return strings.Replace(fmt.Sprintf("%.1f Go", float64(mb)/1024), ".", ",", 1)
	}
	return fmt.Sprintf("%d Mo", mb)
}

func orUnknown(value string) string {
	if value == "" {
		return "inconnu"
	}
	return value
}

// paris : heure de la page ; NE PAS retirer time/tzdata de la tour (image sans
// fuseaux horaires), sinon tout s'affiche en UTC.
var paris = func() *time.Location {
	if location, err := time.LoadLocation("Europe/Paris"); err == nil {
		return location
	}
	return time.UTC
}()

func frenchDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(paris).Format("02/01/2006")
}

func frenchTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(paris).Format("02/01/2006 à 15:04")
}
