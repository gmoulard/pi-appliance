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
import 'package:pi_appliance/actions.dart';
import 'package:pi_appliance/api.dart';
import 'package:pi_appliance/pi.dart';

void main() {
  test('adresse internet de la console reprise de api/hello', () {
    final pi = Pi(id: 'abc', name: 'pi-vdl', local: 'https://pi-vdl.local/pi-appliance');
    applyHello(pi, Hello.fromJson({'name': 'pi-vdl', 'version': 'v0.3.2', 'id': 'abc', 'services': [], 'internet': 'https://vdl.moulard.org/pi-appliance'}));
    expect(pi.internet, 'https://vdl.moulard.org/pi-appliance');
    applyHello(pi, Hello.fromJson({'name': 'pi-vdl', 'version': 'v0.3.2', 'id': 'abc', 'services': []}));
    expect(pi.internet, 'https://vdl.moulard.org/pi-appliance');
  });

  Hello hello(String name, {String? localIp}) =>
      Hello.fromJson({'name': name, 'version': 'v0.3.6', 'id': 'abc', 'services': [], 'local_ip': ?localIp});

  test('adresse IP de la maison reprise de api/hello et de l\'adresse jointe', () {
    final pi = Pi(id: 'abc', name: 'salon', local: 'https://salon.local/pi-appliance');
    applyHello(pi, hello('salon', localIp: '192.168.1.20'));
    expect(pi.localIp, '192.168.1.20');
    expect(pi.local, 'https://salon.local/pi-appliance');
    // Console d'avant local_ip, jointe par son adresse IP (mDNS).
    applyHello(pi, hello('salon'), base: 'https://192.168.1.31/pi-appliance');
    expect(pi.localIp, '192.168.1.31');
    // Une adresse d'internet n'est pas une adresse de la maison.
    applyHello(pi, hello('salon'), base: 'https://salon.pi-appliance.com/pi-appliance');
    expect(pi.localIp, '192.168.1.31');
    expect(pi.bases, ['https://salon.local/pi-appliance', 'https://192.168.1.31/pi-appliance']);
  });

  test('installation : l\'adresse du Wi-Fi de configuration devient <nom>.local', () {
    final pi = Pi(id: 'abc', name: 'pi-appliance-ab12', local: 'https://10.42.0.1/pi-appliance');
    applyHello(pi, hello('salon', localIp: '10.42.0.1'), base: 'https://10.42.0.1/pi-appliance');
    expect(pi.local, 'https://salon.local/pi-appliance');
    expect(pi.localIp, isNull);
  });

  test('adresse tapée par IP, puis Pi renommé', () {
    final pi = Pi(id: 'abc', name: '', local: 'https://192.168.1.20/pi-appliance');
    applyHello(pi, hello('salon'));
    expect((pi.local, pi.localIp), ('https://salon.local/pi-appliance', '192.168.1.20'));
    applyHello(pi, hello('garage'));
    expect(pi.local, 'https://garage.local/pi-appliance');
    // Sans identifiant, l'adresse est la clé du Pi : inchangée.
    final old = Pi(id: '', name: 'salon', local: 'https://salon.local/pi-appliance');
    applyHello(old, hello('garage'));
    expect(old.local, 'https://salon.local/pi-appliance');
  });

  test('adresses IP gardées', () {
    for (final ip in ['192.168.1.20', '10.0.0.5', 'fd00::5']) {
      expect(keptLocalIp(ip), isTrue, reason: ip);
    }
    for (final ip in ['10.42.0.1', '127.0.0.1', 'fe80::1', '8.8.8.8', 'salon.local']) {
      expect(keptLocalIp(ip), isFalse, reason: ip);
    }
  });
}
