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
	"html/template"
	"net/http"
	"sort"
	"time"

	"github.com/gmoulard/pi-appliance/internal/addresses"
)

type homeRow struct {
	Name     string
	Hostname string
	Reserved string
	LastSeen string
}

// NE PAS afficher l'adresse IP ni la clé : la page est ouverte à tout le monde.
var homePage = template.Must(template.New("home").Parse(`<!DOCTYPE html>
<html lang="fr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Tour de contrôle pi-appliance</title>
<style>
body{font-family:system-ui,sans-serif;margin:0;background:#f5f7fa;color:#1d2733}
main{max-width:48rem;margin:0 auto;padding:1.5rem}
h1{font-size:1.5rem;margin:0 0 .25rem}
p{margin:.25rem 0 1rem;color:#4a5868}
table{width:100%;border-collapse:collapse;background:#fff;border-radius:.5rem;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,.08)}
th,td{text-align:left;padding:.6rem .8rem;border-bottom:1px solid #e3e8ee}
th{background:#eef2f6;font-weight:600}
tr:last-child td{border-bottom:0}
a{color:#1565c0}
</style>
</head>
<body>
<main>
<h1>Tour de contrôle pi-appliance</h1>
{{if .Rows}}<p>{{len .Rows}} Pi enregistré{{if gt (len .Rows) 1}}s{{end}}.</p>
<table>
<thead><tr><th>Nom du Pi</th><th>Enregistré le</th><th>Dernier signe de vie</th></tr></thead>
<tbody>
{{range .Rows}}<tr><td><a href="https://{{.Hostname}}/">{{.Name}}</a></td><td>{{.Reserved}}</td><td>{{.LastSeen}}</td></tr>
{{end}}</tbody>
</table>
{{else}}<p>Aucun Pi enregistré pour l'instant.</p>
{{end}}</main>
</body>
</html>
`))

func (s *Service) home(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	rows := make([]homeRow, 0, len(s.data.Names))
	for name, e := range s.data.Names {
		rows = append(rows, homeRow{Name: name, Hostname: addresses.Hostname(name), Reserved: frenchDate(e.Reserved), LastSeen: frenchDate(e.LastSeen)})
	}
	s.mu.Unlock()
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	homePage.Execute(w, struct{ Rows []homeRow }{rows})
}

func frenchDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("02/01/2006")
}
