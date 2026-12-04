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

// Demandes de l'application à la console du Pi : api/hello, puis appairage,
// connexion et retrait du téléphone en JSON (spécification 8.1, « Application
// installée », TODO-5.31). Messages signés : « appairer|<id>|<code> »,
// « connexion|<id>|<heure>|<numéro> », « retirer|<id>|<heure>|<numéro> ».

import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:crypto/crypto.dart';

import 'natif.dart';
import 'pi.dart';

/// En-tête exigé par la console sur toute demande de l'API qui modifie
/// (internal/console/console.go, apiHeader). NE PAS le retirer.
const apiHeader = 'X-Pi-Appliance';

/// Nom du cookie de session de la console (internal/console/console.go).
const sessionCookie = 'pi_session';

/// Adresse de la maison : le Pi y présente un certificat qu'il a fait lui-même
/// (spécification 8.4), accepté là seulement. Sur internet, le certificat de
/// Let's Encrypt est vérifié normalement.
bool isHomeHost(String host) {
  if (host.endsWith('.local')) return true;
  final ip = InternetAddress.tryParse(host);
  if (ip == null) return false;
  if (ip.isLoopback || ip.isLinkLocal) return true;
  if (ip.type == InternetAddressType.IPv4) {
    final b = ip.rawAddress;
    return b[0] == 10 || (b[0] == 172 && b[1] >= 16 && b[1] < 32) || (b[0] == 192 && b[1] == 168);
  }
  return (ip.rawAddress[0] & 0xfe) == 0xfc; // fc00::/7
}

/// Refus de la console ; [reason] : code, inconnu, heure, essais, refus (8.1),
/// ou reseau (le Pi ne répond pas).
class ApiError implements Exception {
  ApiError(this.reason, [this.status = 0, this.message = '']);
  final String reason;
  final int status;
  final String message;

  /// La raison en langage courant, avec ce qu'il faut faire.
  String get text => switch (reason) {
        'code' => 'Ce code d\'appairage a expiré ou a déjà servi. Affichez un nouveau code dans « Mon Pi ».',
        'inconnu' => 'Ce téléphone n\'est plus appairé à ce Pi. Connectez-vous avec votre mot de passe : il sera appairé de nouveau.',
        'heure' => 'L\'heure du téléphone n\'est pas juste. Réglez-la (heure automatique), puis réessayez.',
        'essais' => 'Trop d\'essais. Attendez quelques minutes, puis réessayez.',
        'reseau' => 'Le Pi ne répond pas. Vérifiez que le téléphone est sur le même réseau que le Pi.',
        'session' => 'Connectez-vous d\'abord à la console avec votre mot de passe.',
        _ => message.isNotEmpty ? message : 'Le Pi a refusé la demande.',
      };

  @override
  String toString() => 'ApiError($reason, $status) : $message';
}

/// Réponse de api/hello.
class Hello {
  const Hello({required this.name, required this.version, required this.id, required this.services, this.internet, this.localIp});
  final String name;
  final String version;
  final String id;
  final List<Service> services;
  final String? internet;

  /// Adresse IP du Pi dans la maison (consoles après la 0.3.5, demandes
  /// venues de la maison seulement).
  final String? localIp;

  static Hello fromJson(Map<String, Object?> m) => Hello(
        name: m['name'] as String? ?? '',
        version: m['version'] as String? ?? '',
        id: m['id'] as String? ?? '',
        services: [
          for (final s in (m['services'] as List<Object?>? ?? const []))
            if (s is Map) Service.fromJson(s.cast<String, Object?>()),
        ],
        internet: m['internet'] as String?,
        localIp: m['local_ip'] as String?,
      );
}

/// Session ouverte par le Pi : valeur du cookie et nom du compte.
class Session {
  const Session(this.token, this.account);
  final String token;
  final String account;
}

/// Code d'appairage rendu par api/device/code.
class DeviceCode {
  const DeviceCode(this.code, this.piId, this.expires);
  final String code;
  final String piId;
  final DateTime expires;
}

class Updates {
  const Updates({
    required this.current,
    this.latest = '',
    this.available = false,
    this.installable = false,
    this.checking = false,
    this.error = '',
    this.download,
    this.downloadMessage = '',
    this.downloadVersion = '',
    this.upgrade,
    this.upgradeVersion = '',
    this.rolledBack = false,
  });

  final String current;
  final String latest;
  final bool available;

  final bool installable;
  final bool checking;

  final String error;

  final String? download;
  final String downloadMessage;
  final String downloadVersion;

  final String? upgrade;
  final String upgradeVersion;
  final bool rolledBack;

  bool get busy => download == 'downloading' || upgrade == 'starting' || upgrade == 'running';

  String get target => download == 'downloading' ? downloadVersion : upgradeVersion;

  static Updates fromJson(Map<String, Object?> m) {
    final appliance = (m['appliance'] as Map?)?.cast<String, Object?>() ?? const {};
    final download = (appliance['download'] as Map?)?.cast<String, Object?>();
    final system = (m['system'] as Map?)?.cast<String, Object?>();
    final upgrade = (system?['upgrade'] as Map?)?.cast<String, Object?>();
    return Updates(
      current: appliance['current'] as String? ?? '',
      latest: appliance['latest'] as String? ?? '',
      available: appliance['available'] as bool? ?? false,
      installable: appliance['installable'] as bool? ?? false,
      checking: m['checking'] as bool? ?? false,
      error: appliance['error'] as String? ?? '',
      download: download?['state'] as String?,
      downloadMessage: download?['message'] as String? ?? '',
      downloadVersion: download?['version'] as String? ?? '',
      upgrade: upgrade?['state'] as String?,
      upgradeVersion: upgrade?['version'] as String? ?? '',
      rolledBack: upgrade?['rolled_back'] as bool? ?? false,
    );
  }
}

bool sameVersion(String a, String b) =>
    a.isNotEmpty && b.isNotEmpty && (a.startsWith('v') ? a.substring(1) : a) == (b.startsWith('v') ? b.substring(1) : b);

String thumbprint(ClePublique key) {
  final canonical = '{"crv":"P-256","kty":"EC","x":"${key.x}","y":"${key.y}"}';
  return base64UrlNoPad(sha256.convert(utf8.encode(canonical)).bytes);
}

String base64UrlNoPad(List<int> bytes) => base64Url.encode(bytes).replaceAll('=', '');

/// Numéro à usage unique : 16 octets aléatoires en base64url.
String nonce() {
  final random = Random.secure();
  return base64UrlNoPad([for (var i = 0; i < 16; i++) random.nextInt(256)]);
}

/// Nom du téléphone donné au Pi (« Mon compte → Appareils »).
String deviceName() => Platform.isIOS ? 'iPhone (application)' : 'Android (application)';

/// Signature du téléphone, remplaçable dans les tests.
typedef Signer = Future<String> Function(String message);
typedef KeyReader = Future<ClePublique> Function();

class PiApi {
  PiApi(String base, {HttpClient? client, Signer? sign, KeyReader? key})
      : base = base.endsWith('/') ? base.substring(0, base.length - 1) : base,
        _client = client ?? newClient(),
        _sign = sign ?? Natif.signer,
        _key = key ?? Natif.clePublique;

  /// Adresse de la console, `https://<nom>.local/pi-appliance`.
  final String base;
  final HttpClient _client;
  final Signer _sign;
  final KeyReader _key;

  static HttpClient newClient() => HttpClient()
    ..connectionTimeout = const Duration(seconds: 5)
    ..badCertificateCallback = (cert, host, port) => isHomeHost(host);

  void close() => _client.close(force: true);

  Future<(int, Map<String, Object?>, List<Cookie>)> _request(String method, String path,
      {Object? body, String? session, Duration timeout = const Duration(seconds: 15)}) async {
    try {
      final request = await _client.openUrl(method, Uri.parse('$base$path')).timeout(timeout);
      request.headers.set(HttpHeaders.acceptHeader, 'application/json');
      if (method != 'GET') request.headers.set(apiHeader, '1');
      if (session != null) request.cookies.add(Cookie(sessionCookie, session));
      if (body != null) {
        request.headers.contentType = ContentType.json;
        request.write(jsonEncode(body));
      }
      final response = await request.close().timeout(timeout);
      final text = await response.transform(utf8.decoder).join().timeout(timeout);
      Map<String, Object?> json = const {};
      if (text.isNotEmpty) {
        try {
          final decoded = jsonDecode(text);
          if (decoded is Map) json = decoded.cast<String, Object?>();
        } on FormatException {
          // Page d'erreur de Traefik, pas du JSON.
        }
      }
      return (response.statusCode, json, response.cookies);
    } on SocketException catch (e) {
      throw ApiError('reseau', 0, e.message);
    } on HandshakeException catch (e) {
      throw ApiError('reseau', 0, e.message);
    } on HttpException catch (e) {
      throw ApiError('reseau', 0, e.message);
    } on TimeoutException {
      throw ApiError('reseau', 0, 'délai dépassé');
    }
  }

  ApiError _error(int status, Map<String, Object?> json) {
    final error = json['error'];
    if (status == 401) return ApiError('session', status, error is String ? error : '');
    if (error is String && const {'code', 'inconnu', 'heure', 'essais', 'refus'}.contains(error)) {
      return ApiError(error, status);
    }
    // NE PAS tester 403 avant les codes ci-dessus : l'appairage refuse aussi en 403 (devices.go).
    if (status == 403) return ApiError('admin', status, error is String ? error : '');
    return ApiError('autre', status, error is String ? error : 'Réponse inattendue du Pi ($status).');
  }

  Session _session(int status, Map<String, Object?> json, List<Cookie> cookies) {
    if (status != 200) throw _error(status, json);
    final cookie = cookies.where((c) => c.name == sessionCookie).firstOrNull;
    if (cookie == null) throw ApiError('autre', status, 'Le Pi n\'a pas ouvert de session.');
    return Session(cookie.value, json['name'] as String? ?? '');
  }

  Future<Hello> hello({Duration timeout = const Duration(seconds: 5)}) async {
    final (status, json, _) = await _request('GET', '/api/hello', timeout: timeout);
    if (status != 200 || json['version'] == null) throw ApiError('reseau', status, 'Pas une console pi-appliance.');
    return Hello.fromJson(json);
  }

  /// Code d'appairage du compte connecté (session [token]) : remplace le code QR.
  Future<DeviceCode> deviceCode(String token) async {
    final (status, json, _) = await _request('POST', '/api/device/code', body: const {}, session: token);
    if (status != 200) throw _error(status, json);
    return DeviceCode(json['code'] as String, json['pi_id'] as String,
        DateTime.tryParse(json['expires'] as String? ?? '') ?? DateTime.now());
  }

  Future<Session> pair(String code, String piId) async {
    final key = await _key();
    final message = 'appairer|$piId|$code';
    final (status, json, cookies) = await _request('POST', '/api/device/pair', body: {
      'code': code,
      'key': key.jwk,
      'name': deviceName(),
      'message': message,
      'signature': await _sign(message),
    });
    return _session(status, json, cookies);
  }

  Future<Map<String, String>> _signed(String action, String piId) async {
    final key = await _key();
    final now = DateTime.now().millisecondsSinceEpoch ~/ 1000;
    final message = '$action|$piId|$now|${nonce()}';
    return {'key': thumbprint(key), 'message': message, 'signature': await _sign(message)};
  }

  Future<Session> login(String piId) async {
    final (status, json, cookies) = await _request('POST', '/api/device/login', body: await _signed('connexion', piId));
    return _session(status, json, cookies);
  }

  Future<void> revoke(String piId) async {
    final (status, json, _) = await _request('POST', '/api/device/revoke', body: await _signed('retirer', piId));
    if (status != 200) throw _error(status, json);
  }

  Future<String> health({Duration timeout = const Duration(seconds: 5)}) async {
    final (status, json, _) = await _request('GET', '/api/health', timeout: timeout);
    final version = json['version'];
    if (status != 200 || version is! String) throw ApiError('reseau', status, 'Pas une console pi-appliance.');
    return version;
  }

  Future<Updates> updates(String token) async {
    final (status, json, _) = await _request('GET', '/api/updates', session: token, timeout: const Duration(seconds: 30));
    if (status != 200) throw _error(status, json);
    return Updates.fromJson(json);
  }

  Future<void> checkUpdates(String token) async {
    final (status, json, _) = await _request('POST', '/api/updates/check', body: const {}, session: token);
    if (status != 202 && status != 200) throw _error(status, json);
  }

  Future<String> installAppliance(String token) async {
    final (status, json, _) = await _request('POST', '/api/updates/appliance', body: const {}, session: token);
    if (status != 202 && status != 200) throw _error(status, json);
    return json['version'] as String? ?? '';
  }
}
