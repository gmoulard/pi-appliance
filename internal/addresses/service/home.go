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

type homeRow struct {
	Name     string
	Hostname string
	Version  string
	Model    string
	Services string
	Reserved string
	LastSeen string
	Silent   bool
	DynHost  string
}

const pageStyle = `<style>
body{font-family:system-ui,sans-serif;margin:0;background:#f5f7fa;color:#1d2733}
main{max-width:48rem;margin:0 auto;padding:1.5rem}
main.wide{max-width:72rem}
.scroll{overflow-x:auto}
h1{font-size:1.5rem;margin:0 0 .25rem}
h2{font-size:1.15rem;margin:1.5rem 0 .5rem}
p{margin:.25rem 0 1rem;color:#4a5868}
table{width:100%;border-collapse:collapse;background:#fff;border-radius:.5rem;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,.08)}
th,td{text-align:left;padding:.6rem .8rem;border-bottom:1px solid #e3e8ee;vertical-align:top}
th{background:#eef2f6;font-weight:600}
tr:last-child td{border-bottom:0}
a{color:#1565c0}
.error{color:#b71c1c}
.small{display:block;font-size:.85rem;color:#4a5868}
</style>`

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
<main class="wide">
<h1>Tour de contrôle pi-appliance</h1>
{{if .Rows}}<p>{{len .Rows}} Pi enregistré{{if gt (len .Rows) 1}}s{{end}}. Le détail d'un Pi demande de se connecter à la console du Pi de la tour.</p>
<div class="scroll"><table>
<thead><tr><th>Nom du Pi</th><th>Version</th><th>Modèle</th><th>Services</th><th>Enregistré le</th><th>Dernier signe de vie</th><th>Adresse mise à jour chez OVH</th></tr></thead>
<tbody>
{{range .Rows}}<tr><td><a href="/pi/{{.Name}}">{{.Name}}</a><a class="small" href="https://{{.Hostname}}/">{{.Hostname}}</a></td><td>{{.Version}}</td><td>{{.Model}}</td><td>{{.Services}}</td><td>{{.Reserved}}</td><td{{if .Silent}} class="error"{{end}}>{{.LastSeen}}{{if .Silent}} (silencieux){{end}}</td><td>{{.DynHost}}</td></tr>
{{end}}</tbody>
</table></div>
<p>Version, modèle et services : envoyés par chaque Pi à partir de pi-appliance 0.5.12.</p>
{{else}}<p>Aucun Pi enregistré pour l'instant.</p>
{{end}}</main>
</body>
</html>
`))

func (s *Service) home(w http.ResponseWriter, _ *http.Request) {
	now := s.now()
	s.mu.Lock()
	rows := make([]homeRow, 0, len(s.data.Names))
	for name, e := range s.data.Names {
		rows = append(rows, summaryRow(name, e, now))
	}
	s.mu.Unlock()
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	homePage.Execute(w, struct{ Rows []homeRow }{rows})
}

// summaryRow : ligne de la liste publique. NE PAS y mettre l'adresse IP, la
// liste des services ni les disques : réservés au détail (TODO-3.25, 3.27).
func summaryRow(name string, e *entry, now time.Time) homeRow {
	row := homeRow{Name: name, Hostname: addresses.Hostname(name), Version: "–", Model: "–", Services: "–",
		Reserved: frenchDate(e.Reserved), LastSeen: frenchTime(e.LastSeen), Silent: now.Sub(e.LastSeen) > silentAfter,
		DynHost: orUnknown(frenchTime(e.DNSUpdated))}
	if e.Status != nil {
		row.Version = orUnknown(e.Status.Version)
		row.Model = orUnknown(e.Status.Model)
		row.Services = fmt.Sprint(len(e.Status.Services))
	}
	return row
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
<main>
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
{{if .Services}}<table>
<thead><tr><th>Nom</th><th>Application</th><th>Accès</th><th>Installé le</th></tr></thead>
<tbody>
{{range .Services}}<tr><td>{{.Name}}</td><td>{{.App}}</td><td>{{.Access}}</td><td>{{.Installed}}</td></tr>
{{end}}</tbody></table>{{else}}<p>Aucun service installé.</p>{{end}}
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
	return rows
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
