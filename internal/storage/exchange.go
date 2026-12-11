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

package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Disque d'échange (spécification 4, TODO-2.110) par exchange-disk.sh : un
// disque USB en exFAT ou FAT32, lisible par Windows et Mac, ouvert dans le
// service Partage réseau ; un disque dans un autre format est formaté en exFAT,
// avec accord.

const (
	// ExchangeScript est le script installé par l'image.
	ExchangeScript = "/usr/local/lib/pi-appliance/exchange-disk.sh"
	// ExchangeMount : point de montage du disque d'échange (EXCHANGE_MOUNT d'exchange-disk.sh).
	ExchangeMount = "/mnt/pi-appliance-echange/disque"
)

// ExchangeTarget : le disque d'échange choisi, branché (Mounted) ou non.
type ExchangeTarget struct {
	UUID       string  `json:"uuid"`
	FSType     string  `json:"fstype"`
	Device     *string `json:"device"`
	Mounted    bool    `json:"mounted"`
	Mountpoint string  `json:"mountpoint"`
}

// ExchangeStatus : réponse de « exchange-disk.sh status » ; Disks ne contient
// ni le disque des données ni celui des sauvegardes.
type ExchangeStatus struct {
	Disks  []Disk          `json:"disks"`
	Target *ExchangeTarget `json:"target"`
}

// Exchange parle à exchange-disk.sh.
type Exchange struct {
	Runner Runner
}

func (e *Exchange) run(ctx context.Context, timeout time.Duration, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, err := e.Runner.Run(ctx, nil, args...)
	if err != nil {
		var failure Failure
		if json.Unmarshal(out, &failure) == nil && failure.Code != "" {
			return nil, failure
		}
		return nil, fmt.Errorf("exchange-disk.sh %s : %w", args[0], err)
	}
	return out, nil
}

func (e *Exchange) Status(ctx context.Context) (ExchangeStatus, error) {
	out, err := e.run(ctx, timeout, "status")
	if err != nil {
		return ExchangeStatus{}, err
	}
	var status ExchangeStatus
	if err := json.Unmarshal(out, &status); err != nil {
		return ExchangeStatus{}, fmt.Errorf("exchange-disk.sh status : réponse illisible : %w", err)
	}
	if status.Disks == nil {
		status.Disks = []Disk{}
	}
	return status, nil
}

// Use ouvre une partition exFAT ou FAT32 comme disque d'échange, sans rien y effacer.
func (e *Exchange) Use(ctx context.Context, partition string) error {
	if !devicePattern.MatchString(partition) {
		return fmt.Errorf("%w : partition inconnue", ErrInvalid)
	}
	_, err := e.run(ctx, time.Minute, "use", partition)
	return err
}

// Format efface un disque, y crée une partition exFAT et l'ouvre.
func (e *Exchange) Format(ctx context.Context, disk string) error {
	if !devicePattern.MatchString(disk) {
		return fmt.Errorf("%w : disque inconnu", ErrInvalid)
	}
	_, err := e.run(ctx, 10*time.Minute, "format", disk)
	return err
}

// Eject démonte le disque pour qu'on le débranche ; il reste choisi et sera
// remonté au rebranchement.
func (e *Exchange) Eject(ctx context.Context) error {
	_, err := e.run(ctx, time.Minute, "eject")
	return err
}

// Forget ne garde plus ce disque comme disque d'échange, sans rien y effacer.
func (e *Exchange) Forget(ctx context.Context) error {
	_, err := e.run(ctx, time.Minute, "forget")
	return err
}
