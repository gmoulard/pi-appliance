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

// Package copies copie des dossiers du Pi l'un dans l'autre par rsync
// (spécification 4, TODO-2.111) : l'administrateur choisit deux dossiers ; la
// copie n'ajoute que les fichiers nouveaux ou modifiés et n'efface jamais
// rien dans la destination ; à la demande et, si l'administrateur le veut,
// chaque nuit.
package copies

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalid  = errors.New("demande invalide")
	ErrNotFound = errors.New("copie introuvable")
	ErrBusy     = errors.New("une copie est déjà en cours")
)

// Dossiers jamais copiés : fichiers du noyau et des périphériques, pas des fichiers.
var forbidden = []string{"/proc", "/sys", "/dev", "/run"}

// Destinations permises : disques, comptes et volumes des services ; jamais
// le système (/etc, /usr, /boot…), que la copie pourrait abîmer.
var destinations = []string{"/mnt", "/media", "/home", "/srv", "/var/lib/docker/volumes"}

// Outcome : dernière copie d'un dossier.
type Outcome struct {
	Start   time.Time `json:"start"`
	End     time.Time `json:"end"`
	OK      bool      `json:"ok"`
	Message string    `json:"message"`
}

// Job : une copie de Source dans Destination (Source y devient un dossier du
// même nom).
type Job struct {
	ID          string   `json:"id"`
	Source      string   `json:"source"`
	Destination string   `json:"destination"`
	Nightly     bool     `json:"nightly"`
	Last        *Outcome `json:"last"`
}

// Status : réponse de GET api/copies.
type Status struct {
	Jobs    []Job  `json:"jobs"`
	Running string `json:"running"`
	Hour    int    `json:"hour"`
}

// Manager garde la liste des copies dans File et les lance.
type Manager struct {
	File string
	// Mounts : points de montage des disques USB (données, sauvegardes,
	// échange) ; une copie qui y passe attend que le disque soit branché,
	// sinon elle remplirait la carte SD.
	Mounts []string
	// Hour : heure de la copie de la nuit.
	Hour int
	// MountsFile : /proc/self/mounts (vide : celui du Pi).
	MountsFile string
	// Rsync lance rsync ; nil : le programme du Pi.
	Rsync func(ctx context.Context, args []string) ([]byte, error)
	// Context : celui de la console, où vivent les copies lancées par un
	// bouton (pas celui de la demande) ; nil : context.Background().
	Context context.Context
	Logf    func(format string, args ...any)
	now     func() time.Time

	mu      sync.Mutex
	jobs    []Job
	running string
	night   string
}

func (m *Manager) logf(format string, args ...any) {
	if m.Logf != nil {
		m.Logf(format, args...)
	}
}

func (m *Manager) clock() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

// Load lit la liste des copies ; un fichier absent est une liste vide.
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, err := os.ReadFile(m.File)
	if errors.Is(err, os.ErrNotExist) {
		m.jobs = []Job{}
		return nil
	}
	if err != nil {
		return err
	}
	var jobs []Job
	if err := json.Unmarshal(data, &jobs); err != nil {
		return fmt.Errorf("%s : %w", m.File, err)
	}
	m.jobs = jobs
	return nil
}

func (m *Manager) save() error {
	data, err := json.MarshalIndent(m.jobs, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.File), 0o700); err != nil {
		return err
	}
	tmp := m.File + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, m.File)
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Status{Jobs: slices.Clone(m.jobs), Running: m.running, Hour: m.Hour}
}

func within(path, dir string) bool {
	return path == dir || dir == "/" || strings.HasPrefix(path, dir+"/")
}

// directory : chemin absolu et sans lien symbolique d'un dossier existant.
func directory(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%w : chemin %q à donner depuis la racine", ErrInvalid, path)
	}
	real, err := filepath.EvalSymlinks(filepath.Clean(path))
	if err != nil {
		return "", fmt.Errorf("%w : le dossier %s n'existe pas", ErrInvalid, path)
	}
	info, err := os.Stat(real)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("%w : %s n'est pas un dossier", ErrInvalid, path)
	}
	for _, dir := range forbidden {
		if within(real, dir) {
			return "", fmt.Errorf("%w : %s ne contient pas de fichiers à copier", ErrInvalid, path)
		}
	}
	return real, nil
}

// Check vérifie deux dossiers et rend leurs chemins réels.
func Check(source, destination string) (string, string, error) {
	src, err := directory(source)
	if err != nil {
		return "", "", err
	}
	dst, err := directory(destination)
	if err != nil {
		return "", "", err
	}
	if src == "/" {
		return "", "", fmt.Errorf("%w : choisissez un dossier, pas tout le Pi", ErrInvalid)
	}
	if !slices.ContainsFunc(destinations, func(dir string) bool { return within(dst, dir) }) {
		return "", "", fmt.Errorf("%w : la destination doit être sur un disque USB (/mnt, /media), dans /home, /srv ou les volumes des services", ErrInvalid)
	}
	if within(dst, src) || within(src, dst) {
		return "", "", fmt.Errorf("%w : un dossier ne peut pas être copié dans lui-même ni dans un dossier qui le contient", ErrInvalid)
	}
	return src, dst, nil
}

func newID() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprint(time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// Add ajoute une copie de source dans destination.
func (m *Manager) Add(source, destination string, nightly bool) (Job, error) {
	src, dst, err := Check(source, destination)
	if err != nil {
		return Job{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, job := range m.jobs {
		if job.Source == src && job.Destination == dst {
			return Job{}, fmt.Errorf("%w : cette copie existe déjà", ErrInvalid)
		}
	}
	job := Job{ID: newID(), Source: src, Destination: dst, Nightly: nightly}
	m.jobs = append(m.jobs, job)
	if err := m.save(); err != nil {
		m.jobs = m.jobs[:len(m.jobs)-1]
		return Job{}, err
	}
	return job, nil
}

func (m *Manager) index(id string) int {
	return slices.IndexFunc(m.jobs, func(job Job) bool { return job.ID == id })
}

// SetNightly fait (ou ne fait plus) la copie chaque nuit.
func (m *Manager) SetNightly(id string, nightly bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.index(id)
	if i < 0 {
		return ErrNotFound
	}
	m.jobs[i].Nightly = nightly
	return m.save()
}

// Remove retire une copie de la liste ; les fichiers déjà copiés restent.
func (m *Manager) Remove(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.index(id)
	if i < 0 {
		return ErrNotFound
	}
	if m.running == id {
		return ErrBusy
	}
	m.jobs = slices.Delete(m.jobs, i, i+1)
	return m.save()
}

// mounts : point de montage et type de chaque système de fichiers monté.
func (m *Manager) mounts() map[string]string {
	path := m.MountsFile
	if path == "" {
		path = "/proc/self/mounts"
	}
	result := map[string]string{}
	file, err := os.Open(path)
	if err != nil {
		return result
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if fields := strings.Fields(scanner.Text()); len(fields) >= 3 {
			result[strings.ReplaceAll(fields[1], `\040`, " ")] = fields[2]
		}
	}
	return result
}

// fsType : type du système de fichiers qui porte path (le point de montage le plus proche).
func fsType(mounts map[string]string, path string) string {
	best, kind := "", ""
	for mount, t := range mounts {
		if within(path, mount) && len(mount) >= len(best) {
			best, kind = mount, t
		}
	}
	return kind
}

// args : options de rsync. Jamais --delete : rien n'est effacé dans la
// destination (choix de l'utilisateur du 2026-12-11). Vers exFAT, FAT32 ou NTFS, ni
// propriétaires, ni droits, ni liens : seulement les fichiers et leurs dates,
// à 2 secondes près (précision de FAT).
func args(kind, source, destination string) []string {
	// NE PAS ajouter --delete : la copie n'ajoute que des fichiers.
	options := []string{"-aH"}
	if kind == "exfat" || kind == "vfat" || kind == "ntfs3" {
		options = []string{"-rt", "--modify-window=2"}
	}
	return append(options, "--partial", "--", source, destination+"/")
}

func rsync(ctx context.Context, args []string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "rsync", args...)
	cmd.Stdout = io.Discard
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	return []byte(stderr.String()), err
}

// unplugged : point de montage d'un disque USB par lequel passe path, s'il n'est pas monté.
func (m *Manager) unplugged(mounts map[string]string, path string) string {
	for _, mount := range m.Mounts {
		if _, ok := mounts[mount]; within(path, mount) && !ok {
			return mount
		}
	}
	return ""
}

// copy fait une copie et rend son résultat.
func (m *Manager) copy(ctx context.Context, job Job) Outcome {
	outcome := Outcome{Start: m.clock()}
	finish := func(ok bool, message string) Outcome {
		outcome.End, outcome.OK, outcome.Message = m.clock(), ok, message
		return outcome
	}
	mounts := m.mounts()
	for _, path := range []string{job.Source, job.Destination} {
		if m.unplugged(mounts, path) != "" {
			return finish(false, "Le disque USB de "+path+" n'est pas branché.")
		}
	}
	if _, _, err := Check(job.Source, job.Destination); err != nil {
		return finish(false, strings.TrimPrefix(err.Error(), ErrInvalid.Error()+" : "))
	}
	run := m.Rsync
	if run == nil {
		run = rsync
	}
	out, err := run(ctx, args(fsType(mounts, job.Destination), job.Source, job.Destination))
	var exit *exec.ExitError
	switch {
	case err == nil:
		return finish(true, "")
	// Code 24 : des fichiers ont disparu pendant la copie (service en marche) ; le reste est copié.
	case errors.As(err, &exit) && exit.ExitCode() == 24:
		return finish(true, "")
	case errors.As(err, &exit) && exit.ExitCode() == 23:
		return finish(false, "Certains fichiers n'ont pas pu être copiés : "+firstLine(out))
	case errors.As(err, &exit) && exit.ExitCode() == 11:
		return finish(false, "La destination est pleine ou ne répond plus : "+firstLine(out))
	default:
		m.logf("copie %s vers %s : %v : %s", job.Source, job.Destination, err, out)
		return finish(false, "La copie a échoué : "+firstLine(out))
	}
}

func firstLine(out []byte) string {
	for line := range strings.SplitSeq(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return "rsync n'a rien dit"
}

// claim réserve la copie id ; faux si une copie est déjà en cours.
func (m *Manager) claim(id string) (Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.index(id)
	if i < 0 {
		return Job{}, ErrNotFound
	}
	if m.running != "" {
		return Job{}, ErrBusy
	}
	m.running = id
	return m.jobs[i], nil
}

func (m *Manager) record(id string, outcome Outcome) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.running = ""
	if i := m.index(id); i >= 0 {
		m.jobs[i].Last = &outcome
		if err := m.save(); err != nil {
			m.logf("copies : %v", err)
		}
	}
}

// Run fait la copie id jusqu'au bout et rend son résultat.
func (m *Manager) Run(ctx context.Context, id string) (Outcome, error) {
	job, err := m.claim(id)
	if err != nil {
		return Outcome{}, err
	}
	outcome := m.copy(ctx, job)
	m.record(id, outcome)
	return outcome, nil
}

// Start lance la copie id en arrière-plan, dans Context.
func (m *Manager) Start(id string) error {
	job, err := m.claim(id)
	if err != nil {
		return err
	}
	ctx := m.Context
	if ctx == nil {
		ctx = context.Background()
	}
	go func() { m.record(id, m.copy(ctx, job)) }()
	return nil
}

// nightly fait, une fois par nuit à l'heure Hour, les copies cochées.
func (m *Manager) nightly(ctx context.Context) {
	now := m.clock()
	day := now.Format(time.DateOnly)
	m.mu.Lock()
	due := now.Hour() == m.Hour && m.night != day
	if due {
		m.night = day
	}
	var ids []string
	for _, job := range m.jobs {
		if job.Nightly {
			ids = append(ids, job.ID)
		}
	}
	m.mu.Unlock()
	if !due {
		return
	}
	for _, id := range ids {
		if _, err := m.Run(ctx, id); err != nil {
			m.logf("copie de la nuit %s : %v", id, err)
		}
	}
}

// Loop fait les copies de la nuit jusqu'à la fin de ctx.
func (m *Manager) Loop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.nightly(ctx)
		}
	}
}
