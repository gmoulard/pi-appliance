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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gmoulard/pi-appliance/marketplace"
)

// Marketplace en ligne de commande (spécification 5.2) : ce que montre la
// carte Marketplace de la console (app.js, loadCatalog et suivantes), par la
// même API : api/catalog, api/catalog/refresh, api/services, api/compose.

type parameter struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Generate bool   `json:"generate"`
	Default  string `json:"default"`
}

type app struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Category    string      `json:"category"`
	Tags        []string    `json:"tags"`
	Status      string      `json:"status"`
	License     string      `json:"license"`
	Subdomain   string      `json:"subdomain"`
	Access      string      `json:"access"`
	MemoryMB    int         `json:"memory_mb"`
	DiskMB      int         `json:"disk_mb"`
	Web         bool        `json:"web"`
	Reserved    bool        `json:"reserved"`
	Parameters  []parameter `json:"parameters"`
	HostPorts   []struct {
		Port     int    `json:"port"`
		Protocol string `json:"protocol"`
	} `json:"host_ports"`
}

type catalogSource struct {
	Online    bool       `json:"online"`
	UpdatedAt *time.Time `json:"updated_at"`
	Error     string     `json:"error"`
	Refused   []string   `json:"refused"`
}

func readCatalog(ctx context.Context, env Env) ([]app, *catalogSource, error) {
	var reply struct {
		Apps   []app          `json:"apps"`
		Source *catalogSource `json:"source"`
	}
	err := call(ctx, env, http.MethodGet, "catalog", nil, &reply)
	sort.Slice(reply.Apps, func(i, j int) bool { return reply.Apps[i].ID < reply.Apps[j].ID })
	return reply.Apps, reply.Source, err
}

func findApp(items []app, id string) *app {
	for i := range items {
		if items[i].ID == id {
			return &items[i]
		}
	}
	return nil
}

// customApp : « Docker Compose libre », hors du catalogue (pia compose).
const customApp = "compose-libre"

// accessWords : libellés de « Qui peut l'ouvrir » (ACCESS_LABELS de app.js, TODO-2.99).
var accessWords = map[string]string{
	"home-2fa":   "la maison seulement, avec un compte et la double authentification",
	"home-users": "la maison seulement, avec un compte",
	"home":       "la maison seulement, sans compte",
	"users-2fa":  "sur internet, avec un compte et la double authentification",
	"users":      "sur internet, avec un compte",
	"public":     "tout le monde, sur internet",
	"admins":     "les administrateurs de ce Pi, à la maison seulement (et le VPN)",
}

// accessChoices : niveaux que l'on peut choisir (services.ValidAccess), dans l'ordre de l'aide.
var accessChoices = []string{"home-2fa", "home-users", "home", "users-2fa", "users", "public"}

const adminsWarning = "Attention : cette application a la main sur tout le Pi. Elle n'est ouverte qu'aux administrateurs, depuis la maison. Ne modifiez pas dans cette application les services installés par la console : leurs mises à jour et leurs sauvegardes pourraient ne plus marcher."

// appWarnings : avertissement propre à une application (APP_WARNINGS de app.js).
var appWarnings = map[string]string{
	"claude-code": "Claude aura tous les droits sur votre Pi : il peut tout lire, tout modifier, tout effacer ; chaque action passe par votre application Claude, où vous l'acceptez ou la refusez. Il faut un abonnement Claude (Pro ou Max). Après l'installation, ouvrez le service pour vous connecter une fois à votre compte Claude.",
}

const reservedWords = "réservé au responsable du projet pi-appliance : il ne s'installe qu'avec son compte, son adresse e-mail vérifiée, depuis la console"

func tagLabel(id string) string {
	for _, list := range [][]marketplace.Tag{marketplace.Tags, marketplace.Statuses} {
		for _, tag := range list {
			if tag.ID == id {
				return tag.Label
			}
		}
	}
	if id == "docker-custom" {
		return "Docker Custom"
	}
	return id
}

// statusID : « validé », « bêta »… ramenés à valide ou beta.
func statusID(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "valide", "validé", "validated", "stable":
		return "valide"
	case "beta", "bêta", "test", "a-tester", "à-tester":
		return "beta"
	}
	return ""
}

func plain(value string) string {
	return marketplace.NormalizeLabel(value)
}

func catalogue(env Env, args []string) error {
	if len(args) > 0 {
		switch strings.ToLower(args[0]) {
		case "relire", "refresh", "actualiser", "recharger":
			if len(args) > 1 {
				return usageError{"pia catalogue relire ne prend pas d'argument."}
			}
			return refreshCatalogue(env)
		case "etiquettes", "étiquettes", "tags", "categories", "catégories":
			if len(args) > 1 {
				return usageError{"pia catalogue etiquettes ne prend pas d'argument."}
			}
			return catalogueTags(env)
		}
	}
	f, err := parseFlags(args, []string{"etiquette", "categorie", "statut"}, []string{"installables"})
	if err != nil {
		return err
	}
	if len(f.positional) > 1 {
		return usageError{"pia catalogue prend au plus le nom d'une application."}
	}
	status := ""
	if value := f.value("statut"); value != "" {
		if status = statusID(value); status == "" {
			return usageError{"Statut inconnu : " + value + " (valide ou beta)."}
		}
	}
	items, source, err := readCatalog(context.Background(), env)
	if err != nil {
		return err
	}
	if len(f.positional) == 1 {
		chosen := findApp(items, f.positional[0])
		if chosen == nil {
			return unknownApp(f.positional[0])
		}
		showApp(env, *chosen)
		return nil
	}
	showSource(env, source)
	shown := 0
	for _, item := range items {
		if !matches(item, f.values["etiquette"], f.value("categorie"), status) || (f.set["installables"] && item.Reserved) {
			continue
		}
		shown++
		marks := []string{}
		if item.Status != "" {
			marks = append(marks, strings.ToLower(strings.SplitN(tagLabel(item.Status), ",", 2)[0]))
		}
		if item.Reserved {
			marks = append(marks, "réservé")
		}
		fmt.Fprintf(env.Out, "%-16s %-22s %-16s %s\n", item.ID, item.Name, strings.Join(marks, ", "), firstSentence(item.Description))
	}
	if shown == 0 {
		fmt.Fprintln(env.Out, "Aucune application ne correspond. Étiquettes et catégories : pia catalogue etiquettes")
	}
	fmt.Fprintln(env.Out, "\nDétail : pia catalogue <application> ; installation : pia installer <application>")
	fmt.Fprintln(env.Out, "Votre propre fichier Docker Compose, hors marketplace : pia compose <fichier|adresse>")
	return nil
}

func unknownApp(id string) error {
	if id == customApp {
		return fmt.Errorf("Docker Compose libre s'installe par : pia compose <fichier|adresse> --nom NOM")
	}
	return fmt.Errorf("Application inconnue : %s. Voir : pia catalogue", id)
}

// matches : filtre de la barre du haut de la console, une étiquette ou une
// autre (choix multiple), et la catégorie et le statut demandés.
func matches(item app, tags []string, category, status string) bool {
	if status != "" && item.Status != status {
		return false
	}
	if category != "" && plain(item.Category) != plain(category) {
		return false
	}
	if len(tags) == 0 {
		return true
	}
	for _, wanted := range tags {
		for _, tag := range append(append([]string{}, item.Tags...), item.Status) {
			if tag != "" && (tag == plain(wanted) || plain(tagLabel(tag)) == plain(wanted)) {
				return true
			}
		}
	}
	return false
}

func showSource(env Env, source *catalogSource) {
	if source == nil {
		return
	}
	switch {
	case source.Online && source.UpdatedAt != nil:
		fmt.Fprintf(env.Out, "Catalogue mis à jour en ligne le %s.\n", source.UpdatedAt.Local().Format("02/01/2006 à 15:04"))
	case source.Online:
		fmt.Fprintln(env.Out, "Catalogue lu en ligne.")
	default:
		fmt.Fprintln(env.Out, "Catalogue intégré à la console : il n'a pas encore pu être lu en ligne.")
	}
	if source.Error != "" {
		fmt.Fprintf(env.Out, "Dernière lecture en ligne ratée (%s) : le catalogue précédent reste.\n", source.Error)
	}
	if len(source.Refused) > 0 {
		fmt.Fprintf(env.Out, "Pas encore disponibles sur cette console : %s (une version plus récente de pi-appliance les accepte : pia update).\n", strings.Join(source.Refused, ", "))
	}
	fmt.Fprintln(env.Out)
}

func showApp(env Env, item app) {
	fmt.Fprintf(env.Out, "%s (%s)\n%s\n\n", item.Name, item.ID, strings.TrimSpace(item.Description))
	tags := []string{}
	for _, tag := range append(append([]string{}, item.Tags...), item.Status) {
		if tag != "" {
			tags = append(tags, tagLabel(tag))
		}
	}
	fmt.Fprintf(env.Out, "Catégorie : %s ; étiquettes : %s ; licence : %s\n", orUnknown(item.Category), orUnknown(strings.Join(tags, ", ")), orUnknown(item.License))
	fmt.Fprintf(env.Out, "Nom proposé : %s ; mémoire : %d Mo ; disque : %d Mo\n", item.Subdomain, item.MemoryMB, item.DiskMB)
	access := orUnknown(accessWords[item.Access])
	switch {
	case item.Access == "admins":
		fmt.Fprintf(env.Out, "Qui peut l'ouvrir : %s\n%s\n", access, adminsWarning)
	case !item.Web:
		fmt.Fprintf(env.Out, "Pas de page web ; qui peut le joindre : %s (fixé par l'application)\n", access)
	default:
		fmt.Fprintf(env.Out, "Qui peut l'ouvrir, par défaut : %s (--acces %s)\n", access, strings.Join(accessChoices, "|"))
	}
	if len(item.HostPorts) > 0 {
		ports := []string{}
		for _, port := range item.HostPorts {
			ports = append(ports, fmt.Sprintf("%d/%s", port.Port, port.Protocol))
		}
		fmt.Fprintf(env.Out, "Ports ouverts sur le Pi : %s\n", strings.Join(ports, ", "))
	}
	if warning := appWarnings[item.ID]; warning != "" {
		fmt.Fprintln(env.Out, "Attention : "+warning)
	}
	if item.Reserved {
		fmt.Fprintf(env.Out, "Installation : %s.\n", reservedWords)
	}
	if len(item.Parameters) > 0 {
		fmt.Fprintln(env.Out, "Paramètres :")
	}
	example := "pia installer " + item.ID
	for _, p := range item.Parameters {
		note := ""
		switch {
		case p.Generate:
			note = " (créé par le Pi si absent, affiché une fois à la fin)"
		case p.Default != "":
			note = " (par défaut : " + p.Default + ")"
		default:
			note = " (obligatoire)"
			example += " --param " + p.Name + "=…"
		}
		fmt.Fprintf(env.Out, "  --param %s=…   %s%s\n", p.Name, p.Label, note)
	}
	if !item.Reserved {
		fmt.Fprintf(env.Out, "\nInstallation : %s\n", example)
	}
}

func refreshCatalogue(env Env) error {
	var reply struct {
		Changed bool           `json:"changed"`
		Source  *catalogSource `json:"source"`
	}
	if err := call(context.Background(), env, http.MethodPost, "catalog/refresh", nil, &reply); err != nil {
		return err
	}
	if reply.Changed {
		fmt.Fprintln(env.Out, "Catalogue relu en ligne : il a changé (nouvelles applications ou nouvelles versions, voir pia catalogue et pia services).")
	} else {
		fmt.Fprintln(env.Out, "Catalogue relu : rien de nouveau (une lecture par minute au plus).")
	}
	showSource(env, reply.Source)
	return nil
}

func catalogueTags(env Env) error {
	items, _, err := readCatalog(context.Background(), env)
	if err != nil {
		return err
	}
	tags, statuses, categories := map[string]int{}, map[string]int{}, map[string]int{}
	for _, item := range items {
		for _, tag := range item.Tags {
			tags[tag]++
		}
		if item.Status != "" {
			statuses[item.Status]++
		}
		if item.Category != "" {
			categories[item.Category]++
		}
	}
	fmt.Fprintln(env.Out, "Étiquettes (pia catalogue --etiquette NOM, plusieurs possibles) :")
	for _, tag := range marketplace.Tags {
		if tags[tag.ID] > 0 {
			fmt.Fprintf(env.Out, "  %-16s %-22s %d application(s)\n", tag.ID, tag.Label, tags[tag.ID])
		}
	}
	fmt.Fprintln(env.Out, "Statut (pia catalogue --statut valide|beta) :")
	for _, status := range marketplace.Statuses {
		fmt.Fprintf(env.Out, "  %-16s %-22s %d application(s)\n", status.ID, status.Label, statuses[status.ID])
	}
	fmt.Fprintln(env.Out, "Catégories (pia catalogue --categorie NOM) :")
	names := make([]string, 0, len(categories))
	for name := range categories {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Fprintf(env.Out, "  %-39s %d application(s)\n", name, categories[name])
	}
	return nil
}

func firstSentence(text string) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\n", " "))
	if i := strings.Index(text, ". "); i > 0 {
		text = text[:i+1]
	}
	if runes := []rune(text); len(runes) > 70 {
		text = string(runes[:69]) + "…"
	}
	return text
}

// installResult : réponse de POST api/services et api/compose.
type installResult struct {
	Instance service           `json:"instance"`
	Warnings []string          `json:"warnings"`
	Secrets  map[string]string `json:"secrets"`
}

// install : installe une application et suit l'avancement.
func install(env Env, args []string) error {
	f, err := parseFlags(args, []string{"nom", "acces", "param"}, []string{"confirmer"})
	if err != nil {
		return err
	}
	if len(f.positional) != 1 {
		return usageError{"Indiquez une application : pia installer <application> (voir pia catalogue)."}
	}
	ctx := context.Background()
	items, _, err := readCatalog(ctx, env)
	if err != nil {
		return err
	}
	chosen := findApp(items, f.positional[0])
	if chosen == nil {
		return unknownApp(f.positional[0])
	}
	if chosen.Reserved {
		return fmt.Errorf("%s est %s.", chosen.Name, reservedWords)
	}
	name := plain(f.value("nom"))
	if f.value("nom") == "" {
		name = chosen.Subdomain
	}
	if name == "" {
		return usageError{"Nom du service illisible : " + f.value("nom") + " (lettres, chiffres et tirets)."}
	}
	parameters := map[string]string{}
	known := map[string]bool{}
	for _, p := range chosen.Parameters {
		known[p.Name] = true
	}
	for _, pair := range f.values["param"] {
		key, value, ok := strings.Cut(pair, "=")
		if !ok || key == "" {
			return usageError{"Paramètre à écrire --param nom=valeur : " + pair}
		}
		if !known[key] {
			return fmt.Errorf("%s n'a pas de paramètre « %s ». Voir : pia catalogue %s", chosen.Name, key, chosen.ID)
		}
		parameters[key] = value
	}
	var missing []string
	for _, p := range chosen.Parameters {
		if !p.Generate && p.Default == "" && strings.TrimSpace(parameters[p.Name]) == "" {
			missing = append(missing, fmt.Sprintf("  --param %s=…   %s", p.Name, p.Label))
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("Il manque des paramètres pour installer %s :\n%s", chosen.Name, strings.Join(missing, "\n"))
	}
	request := map[string]any{"app": chosen.ID, "name": name, "parameters": parameters}
	if access := f.value("acces"); access != "" {
		if !slices.Contains(accessChoices, access) {
			return usageError{"Accès inconnu : " + access + " (" + strings.Join(accessChoices, ", ") + ")."}
		}
		request["access"] = access
	}
	if warning := appWarnings[chosen.ID]; warning != "" {
		fmt.Fprintln(env.Out, "Attention : "+warning)
	}
	fmt.Fprintf(env.Out, "Installation de %s sous le nom « %s »… Le premier téléchargement peut prendre plusieurs minutes.\n", chosen.Name, name)
	result, err := runInstall(ctx, env, name, f.set["confirmer"], func(confirm bool, out *installResult) error {
		request["confirm_risks"] = confirm
		return call(ctx, env, http.MethodPost, "services", request, out)
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(env.Out, "%s est installé.\n", chosen.Name)
	showResult(env, result)
	return nil
}

// runInstall envoie la demande et suit l'avancement ; si la console signale
// des risques (409), les montre et pose la question (withRisks de app.js),
// puis renvoie la demande confirmée.
func runInstall(ctx context.Context, env Env, name string, confirmed bool, send func(bool, *installResult) error) (installResult, error) {
	confirmed = confirmed || env.Force
	for {
		var result installResult
		follow, stop := context.WithCancel(ctx)
		stopped := make(chan struct{})
		go func() {
			defer close(stopped)
			followProgress(follow, env, name)
		}()
		err := send(confirmed, &result)
		stop()
		<-stopped
		var failure apiError
		if !confirmed && errors.As(err, &failure) && failure.status == http.StatusConflict {
			ok, riskErr := askRisks(env, failure, "Installer quand même ?", "Rien n'a été installé.")
			if riskErr != nil {
				return result, riskErr
			}
			if ok {
				confirmed = true
				continue
			}
		}
		if err != nil {
			if step := failedStep(ctx, env, name); step != "" {
				fmt.Fprintf(env.Out, "L'installation s'est arrêtée à l'étape : %s.\n", step)
			}
		}
		return result, err
	}
}

type risk struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// askRisks : vrai si la personne accepte ; une erreur s'il n'y a rien à
// confirmer (la réponse 409 est alors l'erreur) ou si elle refuse.
// question : « Installer quand même ? » ; refused : « Rien n'a été installé. ».
func askRisks(env Env, failure apiError, question, refused string) (bool, error) {
	var reply struct {
		Risks []risk `json:"risks"`
	}
	if json.Unmarshal(failure.body, &reply) != nil || len(reply.Risks) == 0 {
		return false, failure
	}
	var memory, camera, other []string
	for _, item := range reply.Risks {
		switch item.Code {
		case "memory":
			memory = append(memory, item.Message)
		case "camera":
			camera = append(camera, item.Message)
		default:
			other = append(other, item.Message)
		}
	}
	if len(memory) > 0 {
		fmt.Fprintf(env.Out, "Ce Pi n'a pas assez de mémoire libre pour ce service :\n  - %s\nVous pouvez l'installer quand même, ou d'abord arrêter un service dont vous ne vous servez pas.\n", strings.Join(memory, "\n  - "))
	}
	if len(camera) > 0 {
		fmt.Fprintln(env.Out, "Ce service voit et enregistre les images des caméras branchées au Pi. Les images restent sur le Pi. Prévenez les personnes filmées : filmer quelqu'un sans le lui dire peut être interdit.")
	}
	if len(other) > 0 {
		fmt.Fprintf(env.Out, "Attention, ces options donnent la main sur tout le Pi :\n  - %s\nUn service mal intentionné ou mal écrit pourrait alors abîmer le Pi ou lire toutes vos données.\n", strings.Join(other, "\n  - "))
	}
	if !confirm(env, question) {
		return false, errors.New(refused + " Pour accepter sans question : --confirmer (ou -force).")
	}
	return true, nil
}

func showResult(env Env, result installResult) {
	if result.Instance.Address != "" && !result.Instance.NoWeb {
		fmt.Fprintf(env.Out, "Adresse : https://%s\n", result.Instance.Address)
	}
	for _, warning := range result.Warnings {
		fmt.Fprintln(env.Out, "Attention : "+warning)
	}
	if len(result.Secrets) > 0 {
		fmt.Fprintln(env.Out, "Mots de passe créés par le Pi, à noter maintenant (ils ne seront plus affichés) :")
		keys := make([]string, 0, len(result.Secrets))
		for key := range result.Secrets {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			fmt.Fprintf(env.Out, "  %s : %s\n", key, result.Secrets[key])
		}
	}
}

var stepWords = map[string]string{
	"prepare": "Préparation", "download": "Téléchargement", "create": "Création du service",
	"start": "Démarrage", "check": "Vérification que le service répond", "done": "Terminé",
}

type progress struct {
	Step     string `json:"step"`
	Images   int    `json:"images"`
	Image    int    `json:"image"`
	Received int64  `json:"received_bytes"`
	Total    int64  `json:"total_bytes"`
	Finished bool   `json:"finished"`
	Error    string `json:"error"`
}

func readProgress(ctx context.Context, env Env, name string) (progress, error) {
	var current progress
	err := call(ctx, env, http.MethodGet, "services/"+url.PathEscape(name)+"/progress", nil, &current)
	return current, err
}

// progressLine : l'étape en clair ; pendant le téléchargement, l'image et la
// part reçue par dizaine de pour cent (une ligne quand elle change).
func progressLine(current progress) string {
	line := orUnknown(stepWords[current.Step])
	if current.Step != "download" {
		if current.Step == "check" {
			line += " (certains services mettent plusieurs minutes à répondre la première fois)"
		}
		return line
	}
	var details []string
	if current.Images > 1 {
		details = append(details, fmt.Sprintf("image %d sur %d", current.Image, current.Images))
	}
	if current.Total > 0 {
		details = append(details, fmt.Sprintf("%d %% de %d Mo", current.Received*10/current.Total*10, (current.Total+1<<20-1)>>20))
	}
	if len(details) > 0 {
		line += " (" + strings.Join(details, ", ") + ")"
	}
	return line
}

// followProgress affiche chaque nouvelle étape de l'installation.
func followProgress(ctx context.Context, env Env, name string) {
	last := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
		current, err := readProgress(ctx, env, name)
		if err != nil || current.Finished || ctx.Err() != nil {
			continue
		}
		if line := progressLine(current); line != last {
			fmt.Fprintln(env.Out, "  "+line+"…")
			last = line
		}
	}
}

func failedStep(ctx context.Context, env Env, name string) string {
	current, err := readProgress(ctx, env, name)
	if err != nil || current.Error == "" {
		return ""
	}
	return orUnknown(stepWords[current.Step])
}

// compose : Docker Compose libre (spécification 6.4), carte de la
// marketplace réservée aux administrateurs (customComposeCard de app.js).
func compose(env Env, args []string) error {
	f, err := parseFlags(args, []string{"nom", "conteneur", "port", "env"}, []string{"confirmer"})
	if err != nil {
		return err
	}
	if len(f.positional) != 1 {
		return usageError{"Indiquez le fichier Docker Compose : pia compose <fichier|adresse|-> [--nom NOM] [--conteneur NOM] [--port N] [--env FICHIER]."}
	}
	ctx := context.Background()
	source := f.positional[0]
	request := map[string]any{}
	var text string
	switch {
	case strings.HasPrefix(source, "https://") || strings.HasPrefix(source, "http://"):
		var fetched struct {
			URL     string `json:"url"`
			Compose string `json:"compose"`
		}
		if err := call(ctx, env, http.MethodPost, "compose/fetch", map[string]string{"url": source}, &fetched); err != nil {
			return err
		}
		fmt.Fprintf(env.Out, "Fichier lu : %s\n", fetched.URL)
		text = fetched.Compose
		request["source_url"] = fetched.URL
	case source == "-":
		data, err := io.ReadAll(io.LimitReader(env.In, 1<<20))
		if err != nil {
			return err
		}
		text = string(data)
	default:
		data, err := os.ReadFile(source)
		if err != nil {
			return fmt.Errorf("Fichier illisible : %v", err)
		}
		text = string(data)
	}
	guessed, guessedPort := guessComposeService(text)
	container := f.value("conteneur")
	if container == "" {
		container = guessed
	}
	if container == "" {
		return usageError{"Indiquez le conteneur à ouvrir à l'adresse du service : --conteneur NOM."}
	}
	port := guessedPort
	if value := f.value("port"); value != "" {
		if port, err = strconv.Atoi(value); err != nil {
			return usageError{"Port illisible : " + value + " (de 1 à 65535)."}
		}
	}
	if port == 0 {
		port = 80
	}
	name := plain(f.value("nom"))
	if f.value("nom") == "" {
		name = plain(strings.TrimLeft(container, "0123456789-_."))
	}
	if name == "" {
		return usageError{"Indiquez le nom du service (son adresse) : --nom NOM."}
	}
	envFile := ""
	if path := f.value("env"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("Fichier .env illisible : %v", err)
		}
		envFile = string(data)
	} else {
		var kept struct {
			Env string `json:"env"`
		}
		if call(ctx, env, http.MethodGet, "compose/env?name="+url.QueryEscape(name), nil, &kept) == nil && kept.Env != "" {
			envFile = kept.Env
			fmt.Fprintf(env.Out, "Fichier .env de l'ancienne installation de %s repris (--env FICHIER pour en donner un autre).\n", name)
		}
	}
	request["name"], request["compose"], request["service"], request["port"], request["env"] = name, text, container, port, envFile
	fmt.Fprintln(env.Out, "Ce service ne sera ni vérifié ni pris en charge par le projet pi-appliance. Les images doivent être prêtes à l'emploi (pas de « build ») et exister pour le Pi (arm64).")
	fmt.Fprintf(env.Out, "Installation de « %s » (conteneur %s, port %d)… Le premier téléchargement peut prendre plusieurs minutes.\n", name, container, port)
	result, err := runInstall(ctx, env, name, f.set["confirmer"], func(confirm bool, out *installResult) error {
		request["confirm_risks"] = confirm
		return call(ctx, env, http.MethodPost, "compose", request, out)
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(env.Out, "%s est installé.\n", name)
	showResult(env, result)
	return nil
}

var (
	composeServices = regexp.MustCompile(`(?m)^services:[ \t]*\r?\n((?:[ \t]+.*\r?\n?|[ \t]*\r?\n)*)`)
	composeFirst    = regexp.MustCompile(`(?m)^([ \t]+)([A-Za-z0-9][\w.-]*):`)
	composePort     = regexp.MustCompile(`^\s*-\s*["']?(?:[^"'\s#]*:)?(\d+)(?:/\w+)?["']?`)
	composePorts    = regexp.MustCompile(`^\s*ports:\s*$`)
)

// guessComposeService : premier service du fichier et le port de son
// conteneur (« - "9001:80" » donne 80), comme guessComposeService de app.js.
func guessComposeService(text string) (string, int) {
	block := composeServices.FindStringSubmatch(text)
	if block == nil {
		return "", 0
	}
	first := composeFirst.FindStringSubmatchIndex(block[1])
	if first == nil {
		return "", 0
	}
	name := block[1][first[4]:first[5]]
	indent := first[3] - first[2]
	inPorts := false
	for _, line := range strings.Split(block[1][first[1]:], "\n") {
		line = strings.TrimRight(line, "\r")
		depth := len(line) - len(strings.TrimLeft(line, " \t"))
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if depth <= indent {
			break
		}
		if composePorts.MatchString(line) {
			inPorts = true
			continue
		}
		if inPorts {
			if match := composePort.FindStringSubmatch(line); match != nil {
				port, _ := strconv.Atoi(match[1])
				return name, port
			}
			if !strings.HasPrefix(strings.TrimSpace(line), "-") {
				inPorts = false
			}
		}
	}
	return name, 0
}
