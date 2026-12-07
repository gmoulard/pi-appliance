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
	"slices"
	"testing"
)

func TestParseImage(t *testing.T) {
	for ref, want := range map[string]Image{
		"nginx:1.30.8-alpine":                           {"nginx", "1.30.8-alpine"},
		"ghcr.io/gmoulard/pi-appliance-addresses:0.5.7": {"pi-appliance-addresses", "0.5.7"},
		"localhost:5000/outil":                          {"outil", "latest"},
		"n8nio/n8n:2.48.7@sha256:abc":                   {"n8n", "2.48.7"},
	} {
		if got := ParseImage(ref); got != want {
			t.Errorf("%s : %+v, attendu %+v", ref, got, want)
		}
	}
}

func TestImagesOf(t *testing.T) {
	compose := []byte(`x-pi-appliance:
  service: web
services:
  builder:
    image: hugomods/hugo:std-0.165.0
  web:
    image: nginx:1.30.8-alpine
  copie:
    image: nginx:1.30.8-alpine
  sans-image:
    build: .
`)
	want := []Image{{"nginx", "1.30.8-alpine"}, {"hugo", "std-0.165.0"}}
	if got := ImagesOf(compose); !slices.Equal(got, want) {
		t.Fatalf("%+v, attendu %+v", got, want)
	}
	if got := ImagesOf([]byte("services: [")); got != nil {
		t.Fatalf("fichier illisible : %+v", got)
	}
}
