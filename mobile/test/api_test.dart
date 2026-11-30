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

import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:pi_appliance/api.dart';
import 'package:pi_appliance/natif.dart';

// Clé EC d'exemple de la RFC 7517 (annexe A.1), comme internal/auth.
const key = ClePublique('f83OJ3D2xF1Bg8vub9tLe1gHMzV76e8Tus9uPHvRVEU', 'x_FEzRu9m36HLN_tue659LNpXW6pCyStikYjKIWI5a0');
const piId = 'f2b4ee79f5ba587b';

void main() {
  test('empreinte RFC 7638 (même vecteur que internal/auth)', () {
    expect(thumbprint(key), 'oKIywvGUpTVTyxMQ3bwIIeQUudfr_CkLMjCE19ECD-U');
  });

  test('numéro à usage unique : 16 octets en base64url', () {
    final n = nonce();
    expect(n.length, 22);
    expect(base64Url.decode('$n=='), hasLength(16));
    expect(nonce(), isNot(n));
  });

  test('adresses de la maison', () {
    for (final host in ['salon.local', '10.42.0.1', '192.168.1.20', '172.20.0.3', 'fd00::1', 'fe80::1', '127.0.0.1']) {
      expect(isHomeHost(host), isTrue, reason: host);
    }
    for (final host in ['salon.pi-appliance.com', '8.8.8.8', '172.32.0.1', '2001:db8::1', 'local']) {
      expect(isHomeHost(host), isFalse, reason: host);
    }
  });

  group('demandes à la console', () {
    late HttpServer server;
    late List<(String, String, Map<String, Object?>)> seen;
    late int status;
    late Map<String, Object?> reply;

    setUp(() async {
      seen = [];
      status = 200;
      reply = {'name': 'marie'};
      server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
      server.listen((request) async {
        final body = await utf8.decoder.bind(request).join();
        seen.add((
          request.uri.path,
          request.headers.value(apiHeader) ?? '',
          body.isEmpty ? <String, Object?>{} : (jsonDecode(body) as Map).cast<String, Object?>(),
        ));
        if (request.uri.path.endsWith('/hello')) {
          request.response.write(jsonEncode({'name': 'salon', 'version': '0.2.9', 'id': piId, 'services': []}));
        } else {
          request.response.statusCode = status;
          if (status == 200) request.response.cookies.add(Cookie(sessionCookie, 'jeton'));
          request.response.write(jsonEncode(reply));
        }
        await request.response.close();
      });
    });

    tearDown(() => server.close(force: true));

    PiApi api() => PiApi('http://127.0.0.1:${server.port}/pi-appliance/', sign: (m) async => 'signe:$m', key: () async => key);

    test('hello', () async {
      final hello = await api().hello();
      expect(hello.name, 'salon');
      expect(hello.id, piId);
      expect(seen.single.$1, '/pi-appliance/api/hello');
    });

    test('appairage', () async {
      final session = await api().pair('CODE', piId);
      expect(session.token, 'jeton');
      expect(session.account, 'marie');
      final (path, header, body) = seen.single;
      expect(path, '/pi-appliance/api/device/pair');
      expect(header, isNotEmpty);
      expect(body['message'], 'appairer|$piId|CODE');
      expect(body['signature'], 'signe:appairer|$piId|CODE');
      expect(body['key'], key.jwk);
      expect(body['code'], 'CODE');
    });

    test('connexion signée', () async {
      await api().login(piId);
      final (path, header, body) = seen.single;
      expect(path, '/pi-appliance/api/device/login');
      expect(header, isNotEmpty);
      expect(body['key'], thumbprint(key));
      final parts = (body['message'] as String).split('|');
      expect(parts, hasLength(4));
      expect(parts.take(2), ['connexion', piId]);
      expect((int.parse(parts[2]) - DateTime.now().millisecondsSinceEpoch ~/ 1000).abs(), lessThan(5));
      expect(parts[3], hasLength(22));
    });

    test('retrait', () async {
      reply = {'revoked': true};
      await api().revoke(piId);
      expect((seen.single.$3['message'] as String).split('|').first, 'retirer');
    });

    test('refus du Pi', () async {
      status = 403;
      reply = {'error': 'heure'};
      await expectLater(api().login(piId), throwsA(isA<ApiError>().having((e) => e.reason, 'reason', 'heure')));
      reply = {'error': 'code'};
      await expectLater(api().pair('X', piId), throwsA(isA<ApiError>().having((e) => e.reason, 'reason', 'code')));
      status = 401;
      reply = {'error': 'Connexion requise.'};
      await expectLater(api().deviceCode('vieux'), throwsA(isA<ApiError>().having((e) => e.reason, 'reason', 'session')));
    });

    test('mises à jour de pi-appliance', () async {
      reply = {
        'checking': false,
        'appliance': {
          'current': 'v0.2.9',
          'latest': 'v0.2.10',
          'available': true,
          'installable': true,
          'download': {'state': 'downloading', 'version': 'v0.2.10'},
        },
        'system': {
          'upgrade': {'state': 'failed', 'version': 'v0.2.8', 'rolled_back': true},
        },
      };
      final u = await api().updates('jeton');
      expect(u.current, 'v0.2.9');
      expect(u.latest, 'v0.2.10');
      expect(u.available && u.installable, isTrue);
      expect(u.busy, isTrue);
      expect(u.target, 'v0.2.10');
      expect(u.rolledBack, isTrue);
      expect(seen.single.$1, '/pi-appliance/api/updates');

      status = 202;
      reply = {'checking': true};
      await api().checkUpdates('jeton');
      expect(seen.last.$1, '/pi-appliance/api/updates/check');
      expect(seen.last.$2, isNotEmpty);
      reply = {'version': 'v0.2.10'};
      expect(await api().installAppliance('jeton'), 'v0.2.10');
      expect(seen.last.$1, '/pi-appliance/api/updates/appliance');
      expect(seen.last.$2, isNotEmpty);

      status = 200;
      reply = {'status': 'ok', 'version': '0.2.10'};
      expect(await api().health(), '0.2.10');
      expect(sameVersion('0.2.10', 'v0.2.10'), isTrue);
      expect(sameVersion('0.2.9', 'v0.2.10'), isFalse);
    });

    test("mise à jour refusée à un compte qui n'est pas administrateur", () async {
      status = 403;
      reply = {'error': 'Seul un administrateur peut faire cela.'};
      await expectLater(api().updates('jeton'),
          throwsA(isA<ApiError>().having((e) => e.reason, 'reason', 'admin').having((e) => e.text, 'text', contains('administrateur'))));
      reply = {'error': 'pi-appliance est à jour.', 'code': 'nothing'};
      status = 409;
      await expectLater(api().installAppliance('jeton'), throwsA(isA<ApiError>().having((e) => e.text, 'text', 'pi-appliance est à jour.')));
    });

    test('Pi injoignable', () async {
      final port = server.port;
      await server.close(force: true);
      await expectLater(
          PiApi('http://127.0.0.1:$port/pi-appliance').hello(), throwsA(isA<ApiError>().having((e) => e.reason, 'reason', 'reseau')));
    });
  });
}
