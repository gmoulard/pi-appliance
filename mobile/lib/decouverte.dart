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

Future<Hello> _hello(String base) async {
  final api = PiApi(base);
  try {
    return await api.hello(timeout: const Duration(seconds: 3));
  } finally {
    api.close();
  }
}

/// Adresse de la console de [pi] qui répond, avec sa réponse api/hello. Les
/// adresses gardées sont essayées l'une après l'autre, chacune quelques
/// secondes : nom dans la maison (`<nom>.local`), adresse IP dans la maison,
/// puis les adresses trouvées par mDNS (nouvelle adresse IP, Pi renommé),
/// puis le nom sur internet. Null si rien ne répond. [hello] et [find] :
/// remplacés dans les tests.
Future<(String, Hello)?> reach(
  Pi pi, {
  Future<Hello> Function(String base) hello = _hello,
  Future<List<Found>> Function()? find,
}) async {
  final tried = <String>{};
  // [sameId] : la réponse doit porter l'identifiant du Pi (Pi d'un autre nom).
  Future<(String, Hello)?> tryBase(String base, {bool sameId = false}) async {
    if (!tried.add(base)) return null;
    try {
      final answer = await hello(base);
      if (sameId && answer.id != pi.id) return null;
      if (pi.id.isNotEmpty && answer.id.isNotEmpty && answer.id != pi.id) return null; // un autre Pi
      return (base, answer);
    } on ApiError {
      return null;
    }
  }

  final internet = pi.internet;
  for (final base in pi.bases) {
    if (base == internet) continue;
    final reached = await tryBase(base);
    if (reached != null) return reached;
  }
  // mDNS : le Pi de ce nom d'abord, puis, si le Pi a un identifiant, les
  // autres (renommé ; l'identifiant écarte un autre Pi).
  final host = Uri.tryParse(pi.local)?.host ?? '';
  final found = [...await (find ?? () => discover(duration: const Duration(seconds: 3)))()];
  found.sort((a, b) => (a.host == host ? 0 : 1).compareTo(b.host == host ? 0 : 1));
  for (final f in found) {
    if (f.host != host && pi.id.isEmpty) continue;
    for (final base in f.addresses) {
      final reached = await tryBase(base, sameId: f.host != host);
      if (reached != null) return reached;
    }
  }
  if (internet != null && internet.isNotEmpty) return tryBase(internet);
  return null;
}
