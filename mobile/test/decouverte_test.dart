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

import 'package:flutter_test/flutter_test.dart';
import 'package:pi_appliance/api.dart';
import 'package:pi_appliance/decouverte.dart';
import 'package:pi_appliance/pi.dart';

const local = 'https://salon.local/pi-appliance';
const localIp = 'https://192.168.1.20/pi-appliance';
const internet = 'https://salon.pi-appliance.com/pi-appliance';

Pi salon() => Pi(id: 'abc', name: 'salon', local: local, localIp: '192.168.1.20', internet: internet);

void main() {
  late List<String> tried;
  late Map<String, String> answers; // adresse → identifiant du Pi qui répond

  Future<Hello> hello(String base) async {
    tried.add(base);
    final id = answers[base];
    if (id == null) throw ApiError('reseau');
    return Hello(name: 'salon', version: 'v0.3.6', id: id, services: const []);
  }

  setUp(() {
    tried = [];
    answers = {};
  });

  test('nom dans la maison d\'abord', () async {
    answers[local] = 'abc';
    final reached = await reach(salon(), hello: hello, find: () async => []);
    expect(reached?.$1, local);
    expect(tried, [local]);
  });

  test('nom de la maison muet : adresse IP de la maison', () async {
    answers[localIp] = 'abc';
    final reached = await reach(salon(), hello: hello, find: () async => fail('mDNS inutile'));
    expect(reached?.$1, localIp);
    expect(tried, [local, localIp]);
  });

  test('adresse IP changée : celle trouvée par mDNS, puis internet', () async {
    answers['https://192.168.1.31/pi-appliance'] = 'abc';
    final found = [Found('salon.local', [local, 'https://192.168.1.31/pi-appliance'])];
    final reached = await reach(salon(), hello: hello, find: () async => found);
    expect(reached?.$1, 'https://192.168.1.31/pi-appliance');
    expect(tried, [local, localIp, 'https://192.168.1.31/pi-appliance']);

    tried = [];
    answers = {internet: 'abc'};
    expect((await reach(salon(), hello: hello, find: () async => found))?.$1, internet);
    expect(tried, [local, localIp, 'https://192.168.1.31/pi-appliance', internet]);
  });

  test('Pi renommé : retrouvé par mDNS à son identifiant, pas un autre Pi', () async {
    answers['https://garage.local/pi-appliance'] = 'abc';
    answers['https://cuisine.local/pi-appliance'] = 'autre';
    answers['https://vieux.local/pi-appliance'] = ''; // console sans identifiant
    final found = [
      Found('cuisine.local', ['https://cuisine.local/pi-appliance']),
      Found('vieux.local', ['https://vieux.local/pi-appliance']),
      Found('garage.local', ['https://garage.local/pi-appliance']),
    ];
    final reached = await reach(salon()..internet = null, hello: hello, find: () async => found);
    expect(reached?.$1, 'https://garage.local/pi-appliance');
  });

  test('rien ne répond', () async {
    expect(await reach(salon(), hello: hello, find: () async => []), isNull);
    expect(tried, [local, localIp, internet]);
  });
}
