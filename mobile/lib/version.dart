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

const versionAppli = String.fromEnvironment('VERSION_APPLI');
const buildAppli = String.fromEnvironment('BUILD_APPLI');

String texteVersion() =>
    versionAppli.isEmpty ? 'Version de développement' : 'Version $versionAppli${buildAppli.isEmpty ? '' : ', build $buildAppli'}';
