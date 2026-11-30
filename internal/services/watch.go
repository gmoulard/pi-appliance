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

package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Contrôle après le démarrage (TODO-2.76, spécification 6.2) : « docker
// compose up --wait » rend la main dès qu'un conteneur sans contrôle de santé
// est « running », même s'il plante et redémarre en boucle juste après. La
// console regarde donc les conteneurs du service pendant StartupWatch avant de
// dire que le service marche.

const (
	// DefaultStartupWatch : durée d'observation de la console (cmd/pi-appliance).
	DefaultStartupWatch = 10 * time.Second
	// startupPoll : écart le plus long entre deux relevés.
	startupPoll = 2 * time.Second
	// loopRestarts : redémarrages pendant l'observation qui font dire « en boucle » ;
	// un seul est admis (service qui attend sa base, par exemple).
	loopRestarts = 2
)

// snapshot : un relevé des conteneurs d'un service et de leurs redémarrages.
type snapshot struct {
	containers []container
	restarts   map[string]int
}

// observe relève l'état des conteneurs ; faux si Docker ne répond pas ou
// répond de façon illisible (rien à juger).
func (m *Manager) observe(ctx context.Context, name string) (snapshot, bool) {
	output, err := m.compose(ctx, name, "ps", "--all", "--format", "json")
	if err != nil {
		return snapshot{}, false
	}
	containers, err := parsePS(output)
	if err != nil {
		return snapshot{}, false
	}
	snap := snapshot{containers: containers, restarts: map[string]int{}}
	var names []string
	for _, c := range containers {
		if c.Name != "" {
			names = append(names, c.Name)
		}
	}
	if len(names) == 0 {
		return snap, true
	}
	// « docker compose ps » ne donne pas le nombre de redémarrages.
	args := append([]string{"inspect", "--format", "{{.Name}} {{.RestartCount}}"}, names...)
	if output, err := m.Runner.Run(ctx, m.serviceDir(name), args...); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			fields := strings.Fields(line)
			if len(fields) != 2 {
				continue
			}
			if count, err := strconv.Atoi(fields[1]); err == nil {
				snap.restarts[strings.TrimPrefix(fields[0], "/")] = count
			}
		}
	}
	return snap, true
}

// restartedSince : le plus grand nombre de redémarrages d'un conteneur entre deux relevés.
func restartedSince(first, last snapshot) (string, int) {
	worst, most := "", 0
	for _, c := range last.containers {
		before, ok := first.restarts[c.Name]
		after, ok2 := last.restarts[c.Name]
		if ok && ok2 && after-before > most {
			worst, most = c.label(), after-before
		}
	}
	return worst, most
}

func (c container) label() string {
	if c.Service != "" {
		return c.Service
	}
	return strings.TrimPrefix(c.Name, "/")
}

// checkStarted regarde les conteneurs d'un service qui vient de démarrer et
// rend une erreur en langage courant si l'un redémarre en boucle, s'est
// arrêté sur une erreur ou échoue à son contrôle de santé. Sans conteneur
// listé ou sans réponse de Docker, il n'y a rien à juger.
func (m *Manager) checkStarted(ctx context.Context, name string) error {
	first, ok := m.observe(ctx, name)
	if !ok || len(first.containers) == 0 {
		return nil
	}
	last := first
	poll := min(m.StartupWatch/5, startupPoll)
	deadline := time.Now().Add(m.StartupWatch)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return judge(first, last, m.StartupWatch)
		case <-time.After(poll):
		}
		if snap, ok := m.observe(ctx, name); ok && len(snap.containers) > 0 {
			last = snap
		}
		if _, count := restartedSince(first, last); count >= loopRestarts {
			break
		}
	}
	return judge(first, last, m.StartupWatch)
}

func judge(first, last snapshot, window time.Duration) error {
	if service, count := restartedSince(first, last); count >= loopRestarts {
		return fmt.Errorf("le conteneur « %s » redémarre en boucle (%d redémarrages en moins de %s) : il s'arrête sur une erreur juste après son démarrage", service, count, window.Round(time.Second))
	}
	for _, c := range last.containers {
		switch {
		case c.State == "restarting":
			return fmt.Errorf("le conteneur « %s » redémarre en boucle : il s'arrête sur une erreur juste après son démarrage", c.label())
		case c.State == "dead" || (c.State == "exited" && c.ExitCode != 0):
			return fmt.Errorf("le conteneur « %s » s'est arrêté sur une erreur (code %d)", c.label(), c.ExitCode)
		case c.State == "running" && c.Health == "unhealthy":
			return fmt.Errorf("le conteneur « %s » tourne mais échoue à son contrôle de santé", c.label())
		}
	}
	return nil
}
