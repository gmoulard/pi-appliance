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

import "fmt"

// DokuWikiApp : wiki dont les comptes sont ceux du Pi quand il est réservé aux
// personnes qui ont un compte (greffon authpiappliance du manifeste, TODO-2.97).
const DokuWikiApp = "dokuwiki"

// dokuwikiEnvironment : le greffon croit Remote-User seulement derrière la
// vérification d'accès de la console, qui remplace toujours cet en-tête.
// NE PAS étendre au-delà de NeedsAccount : sans vérification d'accès devant, un visiteur poserait Remote-User lui-même.
func dokuwikiEnvironment(access string) map[string]any {
	return map[string]any{"PI_COMPTES_DU_PI": fmt.Sprint(NeedsAccount(access))}
}
