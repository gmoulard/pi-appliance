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

// Les Pi connus de l'application, gardés sur le téléphone (shared_preferences),
// et le lien d'ajout du code QR de « Mon Pi » (spécification 5.2).

import 'dart:convert';

import 'package:shared_preferences/shared_preferences.dart';

/// Un service du Pi qui a une page web (api/hello, paramètre `s` du lien).
class Service {
  const Service(this.name, this.address, {this.internet});
  final String name;
  final String address;
  final String? internet;

  Map<String, Object?> toJson() => {'name': name, 'address': address, if (internet != null) 'internet': internet};

  static Service fromJson(Map<String, Object?> m) =>
      Service(m['name'] as String? ?? '', m['address'] as String? ?? '', internet: m['internet'] as String?);
}

/// Adresse du Pi sur son Wi-Fi de configuration (spécification 5.1) : jamais
/// gardée comme adresse de la maison.
const setupHost = '10.42.0.1';

/// Adresse de la console d'après le nom du Pi dans la maison, `https://<nom>.local/pi-appliance`.
String homeAddress(String name) => 'https://$name.local/pi-appliance';

/// Adresse de la console d'après une adresse IP (entre crochets en IPv6).
String ipAddress(String ip) => 'https://${ip.contains(':') ? '[$ip]' : ip}/pi-appliance';

class Pi {
  Pi({
    required this.id,
    required this.name,
    required this.local,
    this.localIp,
    this.internet,
    this.internetIp,
    this.services = const [],
    this.paired = false,
    this.account,
    this.version,
  });

  /// Identifiant stable du Pi (16 caractères hexadécimaux), vide s'il n'en a pas.
  final String id;
  String name;

  /// Adresse de la console à la maison par son nom, `https://<nom>.local/pi-appliance`.
  String local;

  /// Adresse IP du Pi dans la maison (`192.168.1.20`), si elle est connue :
  /// essayée quand le téléphone ne trouve pas `<nom>.local`.
  String? localIp;

  /// Adresse de la console sur internet (par son nom), s'il en a une.
  String? internet;

  /// Adresse IP publique derrière le nom sur internet, notée par le
  /// téléphone. Gardée pour information : la console sur internet ne s'ouvre
  /// que par son nom (certificat et aiguillage de Traefik).
  String? internetIp;
  List<Service> services;

  /// Téléphone appairé : connexion par la clé du téléphone, sans mot de passe.
  bool paired;
  String? account;
  String? version;

  /// Clé dans la liste : l'identifiant, sinon l'adresse de la maison.
  String get key => id.isNotEmpty ? id : local;

  /// Adresses de la console à essayer, dans l'ordre : nom dans la maison, IP
  /// dans la maison, nom sur internet.
  List<String> get bases => {
        if (local.isNotEmpty) local,
        if (localIp != null && localIp!.isNotEmpty) ipAddress(localIp!),
        if (internet != null && internet!.isNotEmpty) internet!,
      }.toList();

  /// Copie, avec un autre identifiant ou un autre appairage.
  Pi copy({String? id, bool? paired, String? account}) => Pi(
        id: id ?? this.id,
        name: name,
        local: local,
        localIp: localIp,
        internet: internet,
        internetIp: internetIp,
        services: services,
        paired: paired ?? this.paired,
        account: account ?? this.account,
        version: version,
      );

  // Clés local_ip et internet_ip absentes des Pi gardés par les versions
  // précédentes de l'application : lues comme inconnues.
  Map<String, Object?> toJson() => {
        'id': id,
        'name': name,
        'local': local,
        if (localIp != null) 'local_ip': localIp,
        if (internet != null) 'internet': internet,
        if (internetIp != null) 'internet_ip': internetIp,
        'services': [for (final s in services) s.toJson()],
        'paired': paired,
        if (account != null) 'account': account,
        if (version != null) 'version': version,
      };

  static Pi fromJson(Map<String, Object?> m) => Pi(
        id: m['id'] as String? ?? '',
        name: m['name'] as String? ?? '',
        local: m['local'] as String? ?? '',
        localIp: m['local_ip'] as String?,
        internet: m['internet'] as String?,
        internetIp: m['internet_ip'] as String?,
        services: [
          for (final s in (m['services'] as List<Object?>? ?? const []))
            if (s is Map) Service.fromJson(s.cast<String, Object?>()),
        ],
        paired: m['paired'] as bool? ?? false,
        account: m['account'] as String?,
        version: m['version'] as String?,
      );
}

/// Contenu du lien d'ajout `https://www.pi-appliance.com/app/#add?…` (5.2 ;
/// `https://app.pi-appliance.com/#add?…` des consoles 0.2.9 et avant).
class AddLink {
  const AddLink({required this.pi, this.code});
  final Pi pi;

  /// Code d'appairage (paramètre `c`, code QR seulement).
  final String? code;

  /// Lit le lien ; null si ce n'est pas un lien d'ajout de pi-appliance.
  static AddLink? parse(String text) {
    final at = text.indexOf('#add?');
    if (at < 0) return null;
    // Comme URLSearchParams : un nom peut revenir (un « s » par service).
    final params = <String, List<String>>{};
    try {
      for (final part in text.substring(at + '#add?'.length).split('&')) {
        if (part.isEmpty) continue;
        final eq = part.indexOf('=');
        final name = Uri.decodeQueryComponent(eq < 0 ? part : part.substring(0, eq));
        final value = eq < 0 ? '' : Uri.decodeQueryComponent(part.substring(eq + 1));
        params.putIfAbsent(name, () => []).add(value);
      }
    } on ArgumentError {
      return null;
    }
    final local = params['l']?.first ?? '';
    if (!local.startsWith('https://')) return null;
    final services = <Service>[];
    for (final s in params['s'] ?? const <String>[]) {
      final comma = s.indexOf(',');
      if (comma > 0) services.add(Service(s.substring(0, comma), s.substring(comma + 1)));
    }
    final code = params['c']?.first;
    return AddLink(
      pi: Pi(
        id: params['id']?.first ?? '',
        name: params['n']?.first ?? Uri.parse(local).host.replaceAll('.local', ''),
        local: local,
        internet: params['w']?.first,
        services: services,
      ),
      code: (code == null || code.isEmpty) ? null : code,
    );
  }
}

/// Liste des Pi gardée sur le téléphone.
class PiStore {
  static const _key = 'pis';

  static Future<List<Pi>> load() async {
    final prefs = await SharedPreferences.getInstance();
    final raw = prefs.getString(_key);
    if (raw == null) return [];
    try {
      return [
        for (final m in jsonDecode(raw) as List<Object?>)
          if (m is Map) Pi.fromJson(m.cast<String, Object?>()),
      ];
    } on FormatException {
      return [];
    }
  }

  static Future<void> save(List<Pi> pis) async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(_key, jsonEncode([for (final p in pis) p.toJson()]));
  }

  /// Ajoute le Pi, ou remplace celui qui a la même clé (gardant l'appairage
  /// et les adresses si [pi] n'en dit rien). [unpaired] : le téléphone vient
  /// d'être désappairé, l'appairage gardé est oublié.
  static Future<List<Pi>> put(Pi pi, {bool unpaired = false}) async {
    final pis = await load();
    final i = pis.indexWhere((p) => p.key == pi.key || (pi.id.isNotEmpty && p.local == pi.local && p.id.isEmpty));
    if (i >= 0) {
      if (!unpaired && !pi.paired && pis[i].paired) {
        pi.paired = true;
        pi.account ??= pis[i].account;
      }
      pi.localIp ??= pis[i].localIp;
      pi.internet ??= pis[i].internet;
      pi.internetIp ??= pis[i].internetIp;
      pis[i] = pi;
    } else {
      pis.add(pi);
    }
    pis.sort((a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()));
    await save(pis);
    return pis;
  }

  static Future<List<Pi>> remove(Pi pi) async {
    final pis = await load()
      ..removeWhere((p) => p.key == pi.key);
    await save(pis);
    return pis;
  }
}
