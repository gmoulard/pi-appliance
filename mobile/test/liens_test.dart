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

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_appliance/natif.dart';
import 'package:pi_appliance/pi.dart';

// Liens d'application (TODO-5.31) : contrat du canal avec MainActivity.kt.
void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const canal = MethodChannel('com.pi_appliance.app/lien');
  const lien = 'https://www.pi-appliance.com/app/#add?c=K&id=f2b4ee79f5ba587b&l=https%3A%2F%2Fsalon.local%2Fpi-appliance&n=salon';
  final messager = TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger;

  tearDown(() => messager.setMockMethodCallHandler(canal, null));

  test('lien qui a lancé l\'application, puis lien reçu ensuite', () async {
    messager.setMockMethodCallHandler(canal, (call) async => call.method == 'lienInitial' ? lien : null);
    final recus = <String>[];
    await Liens.ecouter(recus.add);
    expect(recus, [lien]);

    // Application déjà ouverte : le code natif appelle « lien ».
    const autre = 'https://www.pi-appliance.com/app/#add?id=1&l=https%3A%2F%2Fcuisine.local%2Fpi-appliance&n=cuisine';
    await messager.handlePlatformMessage(
      'com.pi_appliance.app/lien',
      const StandardMethodCodec().encodeMethodCall(const MethodCall('lien', autre)),
      (_) {},
    );
    expect(recus, [lien, autre]);
    final ajout = AddLink.parse(recus.last)!;
    expect(ajout.pi.name, 'cuisine');
    expect(ajout.code, isNull);
  });

  test('sans lien ni code natif : rien', () async {
    final recus = <String>[];
    await Liens.ecouter(recus.add);
    expect(recus, isEmpty);
    messager.setMockMethodCallHandler(canal, (call) async => null);
    await Liens.ecouter(recus.add);
    expect(recus, isEmpty);
  });
}
