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

// Fin de l'installation par le Wi-Fi de configuration : le Pi le ferme quand
// il passe sur le réseau de la maison (spécification 5.1). La veille demande
// régulièrement au Pi s'il répond ; après [seuil] échecs de suite, alors qu'il
// a déjà répondu, elle prévient (écran « Le Pi a rejoint le réseau de la
// maison » de la console).

import 'dart:async';

class Veille {
  Veille({required this.check, required this.onPerdu, this.periode = const Duration(seconds: 5), this.seuil = 3});

  /// Rend true si le Pi répond.
  final Future<bool> Function() check;
  final void Function() onPerdu;
  final Duration periode;

  /// Échecs de suite avant de prévenir : un Pi qui redémarre sa console (mise
  /// à jour) ne répond pas pendant quelques secondes.
  final int seuil;

  Timer? _timer;
  bool _vu = false;
  bool _enCours = false;
  bool _perdu = false;
  int _echecs = 0;

  void start() => _timer ??= Timer.periodic(periode, (_) => tick());

  void stop() {
    _timer?.cancel();
    _timer = null;
  }

  /// Après « Rester sur cet écran » : on attend de nouveau [seuil] échecs.
  void reprendre() {
    _perdu = false;
    _echecs = 0;
  }

  Future<void> tick() async {
    if (_enCours || _perdu) return;
    _enCours = true;
    try {
      bool ok;
      try {
        ok = await check();
      } catch (_) {
        ok = false;
      }
      if (ok) {
        _vu = true;
        _echecs = 0;
      } else if (_vu && ++_echecs >= seuil) {
        _perdu = true;
        onPerdu();
      }
    } finally {
      _enCours = false;
    }
  }
}
