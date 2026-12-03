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

void main() {
  final console = Uri.parse('https://salon.local/pi-appliance');

  test('la console reste dans l\'application', () {
    expect(opensInBrowser(Uri.parse('https://salon.local/pi-appliance/'), console), isFalse);
    expect(opensInBrowser(Uri.parse('https://salon.local/pi-appliance'), console), isFalse);
    expect(opensInBrowser(Uri.parse('https://salon.local/'), console), isFalse);
    expect(opensInBrowser(Uri.parse('https://salon.pi-appliance.com/pi-appliance/'), console), isFalse);
    expect(opensInBrowser(Uri.parse('about:blank'), console), isFalse);
  });

  test('les services s\'ouvrent dans le navigateur', () {
    expect(opensInBrowser(Uri.parse('https://cloud-salon.local/'), console), isTrue);
    expect(opensInBrowser(Uri.parse('https://salon.local/hugo/'), console), isTrue);
    expect(opensInBrowser(Uri.parse('https://www.salon.pi-appliance.com/'), console), isTrue);
    expect(opensInBrowser(Uri.parse('https://salon.local/pi-appliance2/'), console), isTrue);
  });
}
