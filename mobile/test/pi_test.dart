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
import 'package:pi_appliance/ajout.dart';
import 'package:pi_appliance/pi.dart';

void main() {
  test('lien d\'ajout du code QR (spécification 5.2)', () {
    const text = 'https://app.pi-appliance.com/#add?c=abc_DEF-123&id=f2b4ee79f5ba587b'
        '&l=https%3A%2F%2Fsalon.local%2Fpi-appliance&n=salon'
        '&s=cloud%2Chttps%3A%2F%2Fcloud-salon.local&s=www%2Chttps%3A%2F%2Fwww-salon.local'
        '&w=https%3A%2F%2Fsalon.pi-appliance.com%2Fpi-appliance';
    final link = AddLink.parse(text)!;
    expect(link.code, 'abc_DEF-123');
    expect(link.pi.id, 'f2b4ee79f5ba587b');
    expect(link.pi.name, 'salon');
    expect(link.pi.local, 'https://salon.local/pi-appliance');
    expect(link.pi.internet, 'https://salon.pi-appliance.com/pi-appliance');
    expect([for (final s in link.pi.services) '${s.name} ${s.address}'],
        ['cloud https://cloud-salon.local', 'www https://www-salon.local']);
  });

  test('lien de la page du site (console 0.2.10 et suivantes)', () {
    final link = AddLink.parse(
        'https://www.pi-appliance.com/app/#add?c=K&id=f2b4ee79f5ba587b&l=https%3A%2F%2Fsalon.local%2Fpi-appliance&n=salon')!;
    expect(link.code, 'K');
    expect(link.pi.local, 'https://salon.local/pi-appliance');
  });

  test('lien sans code ni service', () {
    final link = AddLink.parse(
        'https://app.pi-appliance.com/#add?id=f2b4ee79f5ba587b&l=https%3A%2F%2Fsalon.local%2Fpi-appliance&n=salon')!;
    expect(link.code, isNull);
    expect(link.pi.services, isEmpty);
    expect(link.pi.internet, isNull);
  });

  test('autre code QR refusé', () {
    expect(AddLink.parse('https://exemple.org/'), isNull);
    expect(AddLink.parse('https://app.pi-appliance.com/#add?l=http%3A%2F%2Fsalon.local'), isNull);
    expect(AddLink.parse('https://app.pi-appliance.com/#add?l=%ZZ'), isNull);
  });

  test('adresse tapée', () {
    expect(consoleAddress('salon'), 'https://salon.local/pi-appliance');
    expect(consoleAddress(' salon.local '), 'https://salon.local/pi-appliance');
    expect(consoleAddress('https://salon.local/pi-appliance/'), 'https://salon.local/pi-appliance');
    expect(consoleAddress('192.168.1.20'), 'https://192.168.1.20/pi-appliance');
    expect(consoleAddress(''), isNull);
  });

  test('Pi gardé et relu', () {
    final pi = Pi(
      id: 'f2b4ee79f5ba587b',
      name: 'salon',
      local: 'https://salon.local/pi-appliance',
      services: const [Service('cloud', 'https://cloud-salon.local', internet: 'https://salon.pi-appliance.com/cloud/')],
      paired: true,
      account: 'marie',
    );
    expect(Pi.fromJson(pi.toJson()).toJson(), pi.toJson());
  });

  test('les quatre adresses gardées, et lues d\'un Pi gardé avant elles', () {
    final pi = Pi(
      id: 'f2b4ee79f5ba587b',
      name: 'salon',
      local: 'https://salon.local/pi-appliance',
      localIp: '192.168.1.20',
      internet: 'https://salon.pi-appliance.com/pi-appliance',
      internetIp: '203.0.113.9',
    );
    final relu = Pi.fromJson(pi.toJson());
    expect((relu.localIp, relu.internetIp), ('192.168.1.20', '203.0.113.9'));
    expect(relu.bases, [
      'https://salon.local/pi-appliance',
      'https://192.168.1.20/pi-appliance',
      'https://salon.pi-appliance.com/pi-appliance',
    ]);
    final ancien = Pi.fromJson({'id': 'a', 'name': 'salon', 'local': 'https://salon.local/pi-appliance', 'paired': true});
    expect((ancien.localIp, ancien.internetIp, ancien.paired), (null, null, true));
    expect(ancien.bases, ['https://salon.local/pi-appliance']);
    expect(ipAddress('fd00::5'), 'https://[fd00::5]/pi-appliance');
  });
}
