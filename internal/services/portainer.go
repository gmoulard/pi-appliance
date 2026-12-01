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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Portainer ne relit pas son mot de passe après sa première installation
// (--admin-password-file) : la console le change par son API, en se
// connectant avec l'ancien (TODO-2.86). Le conteneur est joint sur son
// adresse du réseau Docker, port 9000 (HTTP), jamais publié.

var portainerClient = &http.Client{Timeout: 20 * time.Second}

// portainerAddress : adresse de l'API de Portainer d'un service (changée par les tests).
var portainerAddress = func(ctx context.Context, m *Manager, name string) (string, error) {
	output, err := m.compose(ctx, name, "ps", "--quiet", "portainer")
	id := strings.TrimSpace(string(output))
	if err != nil || id == "" {
		return "", fmt.Errorf("Portainer ne tourne pas : démarrez-le d'abord (%s)", trimOutput(output, err))
	}
	output, err = m.Runner.Run(ctx, m.serviceDir(name), "inspect", "--format", "{{range .NetworkSettings.Networks}}{{.IPAddress}} {{end}}", strings.Fields(id)[0])
	if err != nil {
		return "", fmt.Errorf("adresse de Portainer illisible : %s", trimOutput(output, err))
	}
	for _, ip := range strings.Fields(string(output)) {
		return "http://" + ip + ":9000", nil
	}
	return "", errors.New("Portainer n'a pas d'adresse sur le réseau Docker")
}

func portainerCall(ctx context.Context, method, url, token string, body any, reply any) (int, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		reader = bytes.NewReader(data)
	}
	request, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return 0, err
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := portainerClient.Do(request)
	if err != nil {
		return 0, fmt.Errorf("Portainer ne répond pas : %w", err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(response.Body, 1<<16))
	if reply != nil && response.StatusCode < 300 {
		if err := json.Unmarshal(raw, reply); err != nil {
			return response.StatusCode, fmt.Errorf("réponse de Portainer illisible : %w", err)
		}
	}
	return response.StatusCode, nil
}

func (m *Manager) portainerPassword(ctx context.Context, name, old, value string) error {
	base, err := portainerAddress(ctx, m, name)
	if err != nil {
		return err
	}
	var login struct {
		JWT string `json:"jwt"`
	}
	status, err := portainerCall(ctx, http.MethodPost, base+"/api/auth", "", map[string]string{"username": "admin", "password": old}, &login)
	if err != nil {
		return err
	}
	if status == http.StatusUnprocessableEntity || status == http.StatusUnauthorized || status == http.StatusForbidden {
		return fmt.Errorf("%w : Portainer refuse le mot de passe connu de la console ; s'il a été changé dans Portainer, changez-le aussi dans Portainer", ErrInvalid)
	}
	if status != http.StatusOK || login.JWT == "" {
		return fmt.Errorf("Portainer a refusé la connexion (code %d)", status)
	}
	var me struct {
		ID int `json:"Id"`
	}
	status, err = portainerCall(ctx, http.MethodGet, base+"/api/users/me", login.JWT, nil, &me)
	if err != nil {
		return err
	}
	if status != http.StatusOK || me.ID == 0 {
		return fmt.Errorf("compte admin de Portainer illisible (code %d)", status)
	}
	status, err = portainerCall(ctx, http.MethodPut, fmt.Sprintf("%s/api/users/%d/passwd", base, me.ID), login.JWT, map[string]string{"password": old, "newPassword": value}, nil)
	if err != nil {
		return err
	}
	if status != http.StatusNoContent && status != http.StatusOK {
		return fmt.Errorf("Portainer a refusé le nouveau mot de passe (code %d)", status)
	}
	return nil
}
