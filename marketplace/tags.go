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

package marketplace

import (
	"fmt"
	"strings"
)

// Tag : étiquette d'un service de la marketplace, pour filtrer le catalogue
// (spécification 6.5). La liste est fermée : la console traduit chaque libellé
// dans les 12 langues (TAG_LABELS de app.js).
type Tag struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// MaxTags : nombre maximal d'étiquettes par application.
const MaxTags = 4

var Tags = []Tag{
	{"site-web", "Site web"},
	{"fichiers", "Fichiers"},
	{"documents", "Documents"},
	{"collaboration", "Travail à plusieurs"},
	{"donnees", "Base de données"},
	{"administration", "Administration"},
	{"reseau", "Réseau"},
	{"maison", "Maison"},
}

// Statuses : état d'une application, montré comme une étiquette (demande de
// l'utilisateur du 2026-12-03). Clé status du manifeste, publiée à côté du
// fichier Compose (withoutPublishedKeys) : les consoles 0.3.2 et avant la
// refuseraient dans x-pi-appliance, et leurs étiquettes forment une liste fermée.
var Statuses = []Tag{
	{"valide", "Validé"},
	{"beta", "Bêta, à tester"},
}

func checkStatus(status string) []string {
	for _, known := range Statuses {
		if known.ID == status {
			return nil
		}
	}
	return []string{fmt.Sprintf("status %q inconnu (valide ou beta)", status)}
}

// KnownTag : l'étiquette est dans la liste fermée Tags.
func KnownTag(id string) bool {
	return knownTag(id)
}

func knownTag(id string) bool {
	for _, tag := range Tags {
		if tag.ID == id {
			return true
		}
	}
	return false
}

func checkTags(tags []string) []string {
	var problems []string
	if len(tags) == 0 || len(tags) > MaxTags {
		problems = append(problems, fmt.Sprintf("tags : de 1 à %d étiquettes", MaxTags))
	}
	seen := map[string]bool{}
	for _, tag := range tags {
		switch {
		case !knownTag(tag):
			problems = append(problems, fmt.Sprintf("étiquette %q inconnue", tag))
		case seen[tag]:
			problems = append(problems, fmt.Sprintf("étiquette %q en double", tag))
		}
		seen[tag] = true
	}
	return problems
}

func withoutPublishedKeys(data []byte) []byte {
	lines := strings.SplitAfter(string(data), "\n")
	var kept strings.Builder
	inMeta, skipping := false, false
	keyIndent := -1
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		blank := strings.TrimSpace(line) == ""
		if !blank && indent == 0 {
			inMeta = strings.HasPrefix(trimmed, "x-pi-appliance:")
			skipping = false
			keyIndent = -1
		} else if inMeta && !blank {
			if keyIndent < 0 {
				keyIndent = indent
			}
			if indent == keyIndent && !strings.HasPrefix(trimmed, "- ") {
				skipping = strings.HasPrefix(trimmed, "tags:") || strings.HasPrefix(trimmed, "local_certificate:") || strings.HasPrefix(trimmed, "status:")
			}
		}
		if inMeta && skipping && (blank || indent >= keyIndent) {
			continue
		}
		kept.WriteString(line)
	}
	return []byte(kept.String())
}
