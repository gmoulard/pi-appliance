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
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type Image struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func ImagesOf(compose []byte) []Image {
	var file struct {
		Meta struct {
			Service string `yaml:"service"`
		} `yaml:"x-pi-appliance"`
		Services map[string]struct {
			Image string `yaml:"image"`
		} `yaml:"services"`
	}
	if yaml.Unmarshal(compose, &file) != nil {
		return nil
	}
	names := make([]string, 0, len(file.Services))
	for name := range file.Services {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if (names[i] == file.Meta.Service) != (names[j] == file.Meta.Service) {
			return names[i] == file.Meta.Service
		}
		return names[i] < names[j]
	})
	var images []Image
	seen := map[Image]bool{}
	for _, name := range names {
		ref := strings.TrimSpace(file.Services[name].Image)
		if ref == "" {
			continue
		}
		image := ParseImage(ref)
		if !seen[image] {
			seen[image] = true
			images = append(images, image)
		}
	}
	return images
}

func ParseImage(ref string) Image {
	ref, _, _ = strings.Cut(ref, "@")
	repository, tag := ref, "latest"
	if i := strings.LastIndex(ref, ":"); i > strings.LastIndex(ref, "/") {
		repository, tag = ref[:i], ref[i+1:]
	}
	return Image{Name: repository[strings.LastIndex(repository, "/")+1:], Version: tag}
}
