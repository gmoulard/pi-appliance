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

package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Réglages d'un service installé, comme sur sa fiche dans la console
// (app.js : accessChooser, case « sous le chemin », advancedPanel), par la
// même API : PUT api/services/<nom>/access, PUT …/subpath, GET et PUT …/advanced.

// internetReasons : pourquoi un service ne s'ouvre pas depuis internet
// (INTERNET_REASONS de app.js, internet_reason de GET api/services).
var internetReasons = map[string]string{
	"home":       "Ce service ne s'ouvre qu'à la maison.",
	"console":    "Depuis internet, ce service s'ouvrira quand la console sera ouverte sur internet (Adresse sur internet) : la connexion passe par elle.",
	"no_address": "Ce service ne s'ouvre pas encore depuis internet : le Pi n'a pas d'adresse sur internet (Adresse sur internet).",
	"subpath":    "Ce service ne s'ouvre qu'à la maison : il ne marche pas sous une adresse partagée avec la console (pour un Docker Compose libre qui sait marcher sous /<nom>/ : pia chemin <nom> on).",
	"update":     "Mettez ce service à jour pour l'ouvrir depuis internet.",
	"reserved":   "Ce service ne s'ouvre pas depuis internet : son nom est réservé à la console. Réinstallez-le sous un autre nom.",
}

// findService : un service installé, d'après GET api/services.
func findService(ctx context.Context, env Env, name string) (*service, error) {
	items, err := services(ctx, env)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].Name == name {
			return &items[i], nil
		}
	}
	return nil, fmt.Errorf("Service inconnu : %s. Voir : pia services", name)
}

// showInternet : adresse du service depuis internet, ou la raison de son absence.
func showInternet(ctx context.Context, env Env, name string) {
	item, err := findService(ctx, env, name)
	if err != nil {
		return
	}
	switch {
	case item.InternetAddress != "":
		fmt.Fprintf(env.Out, "Depuis internet : %s\n", item.InternetAddress)
	case internetReasons[item.InternetReason] != "":
		fmt.Fprintln(env.Out, internetReasons[item.InternetReason])
	}
}

// access : pia acces <service> <niveau>, « Qui peut l'ouvrir ».
func access(env Env, args []string) error {
	if len(args) != 2 {
		return usageError{"Indiquez un service et qui peut l'ouvrir : pia acces <service> " + strings.Join(accessChoices, "|") + "."}
	}
	name, level := args[0], strings.ToLower(args[1])
	if !slices.Contains(accessChoices, level) {
		return usageError{"Accès inconnu : " + args[1] + " (" + strings.Join(accessChoices, ", ") + ")."}
	}
	ctx := context.Background()
	fmt.Fprintf(env.Out, "Changement de l'accès à %s… Le service redémarre.\n", name)
	var instance service
	if err := call(ctx, env, http.MethodPut, "services/"+url.PathEscape(name)+"/access", map[string]string{"access": level}, &instance); err != nil {
		return err
	}
	if instance.Access == "" {
		instance.Access = level
	}
	fmt.Fprintf(env.Out, "%s : accès changé. Qui peut l'ouvrir : %s.\n", name, orUnknown(accessWords[instance.Access]))
	showInternet(ctx, env, name)
	return nil
}

// onOff : on, oui, activer… ou off, non, desactiver…
func onOff(value string) (bool, bool) {
	switch strings.ToLower(value) {
	case "on", "oui", "o", "yes", "y", "true", "1", "activer", "cocher":
		return true, true
	case "off", "non", "n", "no", "false", "0", "desactiver", "désactiver", "decocher", "décocher":
		return false, true
	}
	return false, false
}

// subPath : pia chemin <service> on|off, case « Ce service marche sous le
// chemin /<nom>/ » d'un Docker Compose libre (TODO-2.72).
func subPath(env Env, args []string) error {
	if len(args) != 2 {
		return usageError{"Indiquez un service et on ou off : pia chemin <service> on|off."}
	}
	name := args[0]
	on, ok := onOff(args[1])
	if !ok {
		return usageError{"Valeur inconnue : " + args[1] + " (on ou off)."}
	}
	ctx := context.Background()
	if err := call(ctx, env, http.MethodPut, "services/"+url.PathEscape(name)+"/subpath", map[string]bool{"sub_path": on}, nil); err != nil {
		return err
	}
	if on {
		fmt.Fprintf(env.Out, "%s marche sous le chemin /%s/ : il est publié sur internet à cette adresse, chemin gardé.\n", name, name)
	} else {
		fmt.Fprintf(env.Out, "%s n'est plus publié sous le chemin /%s/.\n", name, name)
	}
	showInternet(ctx, env, name)
	return nil
}

// Réglages avancés (services.Advanced) : un conteneur du service, ses
// variables, ses ports ouverts sur le Pi et ses volumes.
type advancedPort struct {
	Host      int    `json:"host"`
	Container int    `json:"container"`
	Protocol  string `json:"protocol"`
}

type advancedMount struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	ReadOnly bool   `json:"read_only"`
}

type advancedSettings struct {
	Service     string            `json:"service"`
	Environment map[string]string `json:"environment"`
	Ports       []advancedPort    `json:"ports"`
	Volumes     []advancedMount   `json:"volumes"`
}

var (
	variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	portPattern  = regexp.MustCompile(`^(\d+):(\d+)(?:/(tcp|udp))?$`)
)

const advancedUsage = "pia reglages <service> [--conteneur NOM] [--var NOM=valeur]... [--port PI:CONTENEUR[/udp]]... [--volume SOURCE:CIBLE[:ro]]... [--retirer-var NOM]... [--retirer-port PI[/udp]]... [--retirer-volume CIBLE]... [--confirmer]"

// advanced : pia reglages <service> [options]. Sans option, affiche les
// réglages ; avec, lit les réglages en place, y ajoute ou remplace ce qui
// est donné (une variable du même nom, un port du Pi du même numéro, un
// volume vers le même dossier du conteneur), retire ce qui est demandé, et
// renvoie le tout : rien de ce qui n'est pas cité ne change.
func advanced(env Env, args []string) error {
	f, err := parseFlags(args,
		[]string{"conteneur", "var", "port", "volume", "retirer-var", "retirer-port", "retirer-volume"},
		[]string{"confirmer"})
	if err != nil {
		return err
	}
	if len(f.positional) != 1 {
		return usageError{"Indiquez un service : " + advancedUsage + "."}
	}
	name := f.positional[0]
	ctx := context.Background()
	path := "services/" + url.PathEscape(name) + "/advanced"
	var current struct {
		Settings advancedSettings `json:"settings"`
		Services []string         `json:"services"`
	}
	if err := call(ctx, env, http.MethodGet, path, nil, &current); err != nil {
		return err
	}
	settings := current.Settings
	if settings.Environment == nil {
		settings.Environment = map[string]string{}
	}
	if len(f.values) == 0 {
		showAdvanced(env, name, settings, current.Services)
		return nil
	}
	if err := changeAdvanced(&settings, f, current.Services); err != nil {
		return err
	}
	fmt.Fprintf(env.Out, "Application des réglages de %s… Le service redémarre.\n", name)
	confirmed := f.set["confirmer"] || env.Force
	for {
		err := call(ctx, env, http.MethodPut, path, map[string]any{"settings": settings, "confirm_risks": confirmed}, nil)
		var failure apiError
		if !confirmed && errors.As(err, &failure) && failure.status == http.StatusConflict {
			ok, riskErr := askRisks(env, failure, "Appliquer quand même ?", "Rien n'a été changé.")
			if riskErr != nil {
				return riskErr
			}
			if ok {
				confirmed = true
				continue
			}
		}
		if err != nil {
			return err
		}
		break
	}
	fmt.Fprintf(env.Out, "Les réglages de %s sont appliqués.\n\n", name)
	showAdvanced(env, name, settings, current.Services)
	return nil
}

// changeAdvanced applique les options à settings (lire, fusionner, réécrire).
func changeAdvanced(settings *advancedSettings, f flags, containers []string) error {
	if container := f.value("conteneur"); container != "" {
		if len(containers) > 0 && !slices.Contains(containers, container) {
			return fmt.Errorf("Le conteneur « %s » n'existe pas dans ce service (%s).", container, strings.Join(containers, ", "))
		}
		settings.Service = container
	}
	for _, key := range f.values["retirer-var"] {
		if _, ok := settings.Environment[key]; !ok {
			return fmt.Errorf("La variable %s n'est pas dans les réglages avancés.", key)
		}
		delete(settings.Environment, key)
	}
	for _, pair := range f.values["var"] {
		key, value, ok := strings.Cut(pair, "=")
		if !ok || !variableName.MatchString(key) {
			return usageError{"Variable à écrire --var NOM=valeur (lettres, chiffres et _) : " + pair}
		}
		settings.Environment[key] = value
	}
	for _, value := range f.values["retirer-port"] {
		number, protocol, _ := strings.Cut(strings.ToLower(value), "/")
		if protocol == "" {
			protocol = "tcp"
		}
		host, err := strconv.Atoi(number)
		if err != nil || (protocol != "tcp" && protocol != "udp") {
			return usageError{"Port à écrire --retirer-port PI ou PI/udp : " + value}
		}
		index := slices.IndexFunc(settings.Ports, func(p advancedPort) bool { return p.Host == host && portProtocol(p) == protocol })
		if index < 0 {
			return fmt.Errorf("Le port %d/%s du Pi n'est pas dans les réglages avancés.", host, protocol)
		}
		settings.Ports = slices.Delete(settings.Ports, index, index+1)
	}
	for _, value := range f.values["port"] {
		match := portPattern.FindStringSubmatch(strings.ToLower(value))
		if match == nil {
			return usageError{"Port à écrire --port PI:CONTENEUR, ou PI:CONTENEUR/udp : " + value}
		}
		host, _ := strconv.Atoi(match[1])
		inside, _ := strconv.Atoi(match[2])
		port := advancedPort{Host: host, Container: inside, Protocol: match[3]}
		if port.Protocol == "" {
			port.Protocol = "tcp"
		}
		settings.Ports = slices.DeleteFunc(settings.Ports, func(p advancedPort) bool { return p.Host == host && portProtocol(p) == port.Protocol })
		settings.Ports = append(settings.Ports, port)
	}
	for _, target := range f.values["retirer-volume"] {
		index := slices.IndexFunc(settings.Volumes, func(m advancedMount) bool { return m.Target == target })
		if index < 0 {
			return fmt.Errorf("Aucun volume vers %s dans les réglages avancés.", target)
		}
		settings.Volumes = slices.Delete(settings.Volumes, index, index+1)
	}
	for _, value := range f.values["volume"] {
		parts := strings.Split(value, ":")
		if len(parts) < 2 || len(parts) > 3 || parts[0] == "" || parts[1] == "" || (len(parts) == 3 && parts[2] != "ro") {
			return usageError{"Volume à écrire --volume SOURCE:CIBLE, ou SOURCE:CIBLE:ro (lecture seule) : " + value}
		}
		mount := advancedMount{Source: parts[0], Target: parts[1], ReadOnly: len(parts) == 3}
		settings.Volumes = slices.DeleteFunc(settings.Volumes, func(m advancedMount) bool { return m.Target == mount.Target })
		settings.Volumes = append(settings.Volumes, mount)
	}
	return nil
}

func portProtocol(p advancedPort) string {
	if p.Protocol == "" {
		return "tcp"
	}
	return p.Protocol
}

func showAdvanced(env Env, name string, settings advancedSettings, containers []string) {
	fmt.Fprintf(env.Out, "Réglages avancés de %s\n", name)
	fmt.Fprintf(env.Out, "Conteneur concerné : %s", orUnknown(settings.Service))
	if len(containers) > 1 {
		fmt.Fprintf(env.Out, " (conteneurs du service : %s ; --conteneur NOM pour en changer)", strings.Join(containers, ", "))
	}
	fmt.Fprintln(env.Out)
	keys := make([]string, 0, len(settings.Environment))
	for key := range settings.Environment {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	fmt.Fprintln(env.Out, "Variables :")
	for _, key := range keys {
		fmt.Fprintf(env.Out, "  %s=%s\n", key, settings.Environment[key])
	}
	if len(keys) == 0 {
		fmt.Fprintln(env.Out, "  (aucune)")
	}
	fmt.Fprintln(env.Out, "Ports ouverts directement sur le Pi (port du Pi:port du conteneur) :")
	for _, p := range settings.Ports {
		suffix := ""
		if portProtocol(p) == "udp" {
			suffix = "/udp"
		}
		fmt.Fprintf(env.Out, "  %d:%d%s\n", p.Host, p.Container, suffix)
	}
	if len(settings.Ports) == 0 {
		fmt.Fprintln(env.Out, "  (aucun)")
	}
	fmt.Fprintln(env.Out, "Volumes (source:dossier du conteneur) :")
	for _, m := range settings.Volumes {
		suffix := ""
		if m.ReadOnly {
			suffix = ":ro"
		}
		fmt.Fprintf(env.Out, "  %s:%s%s\n", m.Source, m.Target, suffix)
	}
	if len(settings.Volumes) == 0 {
		fmt.Fprintln(env.Out, "  (aucun)")
	}
}
