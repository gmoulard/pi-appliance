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
}
