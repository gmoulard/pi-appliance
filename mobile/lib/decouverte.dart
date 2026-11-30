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

// Recherche des Pi sur le réseau de la maison : avahi annonce la console en
// `_https._tcp`, port 443, avec `path=/pi-appliance/`
// (system/etc/avahi/services/pi-appliance.service). Sert aussi à retrouver
// l'adresse IP d'un Pi quand le téléphone ne résout pas `<nom>.local` (Android).

import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:nsd/nsd.dart' as nsd;

import 'api.dart';
import 'pi.dart';

/// Un Pi trouvé : son nom mDNS et les adresses où sa console répond.
class Found {
  const Found(this.host, this.addresses);

  /// Nom de la machine, `salon.local`.
  final String host;

  /// Adresses de la console : `https://<nom>.local/pi-appliance`, puis par IP.
  final List<String> addresses;
}

bool _isConsole(nsd.Service s) {
  final path = s.txt?['path'];
  return path != null && utf8.decode(path, allowMalformed: true).startsWith('/pi-appliance');
}

String _hostUrl(String host) => host.contains(':') ? '[$host]' : host;

/// Cherche les consoles pi-appliance pendant [duration].
Future<List<Found>> discover({Duration duration = const Duration(seconds: 4)}) async {
  final found = <String, Found>{};
  final nsd.Discovery discovery;
  try {
    discovery = await nsd.startDiscovery('_https._tcp', ipLookupType: nsd.IpLookupType.any);
  } on nsd.NsdError {
    return [];
  }
  void collect() {
    for (final s in discovery.services) {
      if (!_isConsole(s)) continue;
      var host = s.host ?? '';
      if (host.endsWith('.')) host = host.substring(0, host.length - 1);
      final addresses = <String>[
        if (host.isNotEmpty) 'https://${_hostUrl(host)}/pi-appliance',
        for (final ip in s.addresses ?? const <InternetAddress>[])
          if (!ip.isLinkLocal) 'https://${_hostUrl(ip.address)}/pi-appliance',
      ];
      if (addresses.isNotEmpty) found[host.isNotEmpty ? host : addresses.first] = Found(host, addresses);
    }
  }

  discovery.addListener(collect);
  await Future<void>.delayed(duration);
  discovery.removeListener(collect);
  collect();
  await nsd.stopDiscovery(discovery);
  return found.values.toList();
}

/// Adresse de la console de [pi] qui répond, avec sa réponse api/hello :
/// la maison d'abord, puis la maison par l'adresse IP trouvée par mDNS, puis
/// internet. Null si rien ne répond.
Future<(String, Hello)?> reach(Pi pi) async {
  Future<(String, Hello)?> tryBase(String base) async {
    final api = PiApi(base);
    try {
      final hello = await api.hello(timeout: const Duration(seconds: 3));
      if (pi.id.isNotEmpty && hello.id.isNotEmpty && hello.id != pi.id) return null; // un autre Pi
      return (base, hello);
    } on ApiError {
      return null;
    } finally {
      api.close();
    }
  }

  final home = await tryBase(pi.local);
  if (home != null) return home;
  final host = Uri.tryParse(pi.local)?.host ?? '';
  for (final f in await discover(duration: const Duration(seconds: 3))) {
    if (f.host != host) continue;
    for (final base in f.addresses.skip(1)) {
      final byIp = await tryBase(base);
      if (byIp != null) return byIp;
    }
  }
  if (pi.internet != null) return tryBase(pi.internet!);
  return null;
}
