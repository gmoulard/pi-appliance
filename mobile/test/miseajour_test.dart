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

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:pi_appliance/api.dart';
import 'package:pi_appliance/charte.dart';
import 'package:pi_appliance/miseajour.dart';
import 'package:pi_appliance/pi.dart';
import 'package:shared_preferences/shared_preferences.dart';

class FauxPi extends PiApi {
  FauxPi(this.etat) : super('http://faux/pi-appliance');
  final EtatPi etat;

  @override
  Future<void> checkUpdates(String token) async => etat.checks++;

  @override
  Future<Updates> updates(String token) async {
    if (etat.admin == false) throw ApiError('admin', 403, 'Seul un administrateur peut faire cela.');
    if (etat.lectures++ == 0) return Updates(current: etat.current, checking: true);
    if (etat.installe) {
      return Updates(current: etat.current, download: 'downloading', downloadVersion: etat.latest);
    }
    return Updates(
      current: etat.current,
      latest: etat.latest,
      available: etat.latest != etat.current,
      installable: true,
    );
  }

  @override
  Future<String> installAppliance(String token) async {
    etat.installe = true;
    return etat.latest;
  }

  @override
  Future<String> health({Duration timeout = const Duration(seconds: 5)}) async {
    if (!etat.installe) return etat.current;
    etat.santes++;
    if (etat.santes == 1) return etat.current;
    if (etat.santes == 2) throw ApiError('reseau');
    return etat.latest.substring(1);
  }
}

class EtatPi {
  EtatPi({this.current = 'v0.2.9', this.latest = 'v0.2.10', this.admin = true});
  String current;
  String latest;
  bool admin;
  bool installe = false;
  int checks = 0;
  int lectures = 0;
  int santes = 0;
}

Widget ecran(EtatPi etat, Pi pi) => MaterialApp(
      theme: theme(),
      home: MiseAJour(pi: pi, base: 'http://faux/pi-appliance', token: 'jeton', api: (_) => FauxPi(etat), pause: Duration.zero),
    );

Future<void> attendre(WidgetTester tester) async {
  for (var i = 0; i < 20; i++) {
    await tester.pump(const Duration(milliseconds: 10));
  }
}

void main() {
  setUp(() => SharedPreferences.setMockInitialValues({}));

  testWidgets('nouvelle version : installée, puis console revenue avec elle', (tester) async {
    final etat = EtatPi();
    final pi = Pi(id: 'a', name: 'salon', local: 'https://salon.local/pi-appliance', paired: true, version: '0.2.9');
    await tester.pumpWidget(ecran(etat, pi));
    await attendre(tester);
    expect(etat.checks, 1);
    expect(find.text('Nouvelle version'), findsOneWidget);
    expect(find.text('Mettre à jour vers v0.2.10'), findsOneWidget);
    expect(find.text('Plus tard'), findsOneWidget);

    await tester.tap(find.text('Mettre à jour vers v0.2.10'));
    await attendre(tester);
    expect(etat.installe, isTrue);
    expect(find.text('Mise à jour terminée'), findsOneWidget);
    expect(find.text('pi-appliance v0.2.10 est installé : le Pi est à jour.'), findsOneWidget);
    expect(pi.version, '0.2.10');
    expect(find.text('Ouvrir la console'), findsOneWidget);
  });

  testWidgets('déjà à jour', (tester) async {
    final etat = EtatPi(latest: 'v0.2.9');
    await tester.pumpWidget(ecran(etat, Pi(id: 'a', name: 'salon', local: 'https://salon.local/pi-appliance')));
    await attendre(tester);
    expect(find.text('Déjà à jour'), findsOneWidget);
    expect(find.text('Ouvrir la console'), findsOneWidget);
    expect(etat.installe, isFalse);
  });

  testWidgets('compte qui n\'est pas administrateur : étape passée', (tester) async {
    final etat = EtatPi(admin: false);
    await tester.pumpWidget(ecran(etat, Pi(id: 'a', name: 'salon', local: 'https://salon.local/pi-appliance')));
    await attendre(tester);
    expect(find.text('Pas de mise à jour pour l\'instant'), findsOneWidget);
    expect(find.textContaining('administrateur'), findsOneWidget);
    expect(find.text('Réessayer'), findsOneWidget);
  });
}
