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
import 'package:pi_appliance/console.dart';
import 'package:pi_appliance/veille.dart';

void main() {
  group('veille de fin d\'installation', () {
    late List<Object> reponses; // true, false, ou une erreur levée
    late int perdu;
    late Veille veille;

    setUp(() {
      reponses = [];
      perdu = 0;
      veille = Veille(
        check: () async {
          final r = reponses.removeAt(0);
          if (r is bool) return r;
          throw r;
        },
        onPerdu: () => perdu++,
      );
    });

    Future<void> ticks(List<Object> r) async {
      reponses.addAll(r);
      for (var i = 0; i < r.length; i++) {
        await veille.tick();
      }
    }

    test('Pi qui n\'a jamais répondu : rien', () async {
      await ticks([false, false, false, false]);
      expect(perdu, 0);
    });

    test('trois échecs de suite après une réponse : prévient une fois', () async {
      await ticks([true, false, StateError('réseau'), false, false]);
      expect(perdu, 1);
    });

    test('console qui redémarre (deux échecs puis réponse) : rien', () async {
      await ticks([true, false, false, true, false, false]);
      expect(perdu, 0);
    });

    test('« Rester sur cet écran » : attend trois nouveaux échecs', () async {
      await ticks([true, false, false, false]);
      veille.reprendre();
      await ticks([false, false]);
      expect(perdu, 1);
      await ticks([false]);
      expect(perdu, 2);
    });
  });

  testWidgets('écran de fin : téléphone appairé', (tester) async {
    var retour = 0;
    var rester = 0;
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: FinInstallation(paired: true, onRetour: () => retour++, onRester: () => rester++),
        ),
      ),
    );
    expect(find.text('Le Pi a rejoint le réseau de la maison'), findsOneWidget);
    expect(find.textContaining('Le Pi est dans « Mes Pi »'), findsOneWidget);
    await tester.tap(find.text('Revenir à Mes Pi'));
    await tester.tap(find.text('Rester sur cet écran'));
    expect((retour, rester), (1, 1));
  });

  testWidgets('écran de fin : pas appairé, « Ajouter un Pi »', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: FinInstallation(paired: false, onRetour: () {}, onRester: () {}),
        ),
      ),
    );
    expect(find.textContaining('puis « Ajouter un Pi »'), findsOneWidget);
  });

  testWidgets('écran de fin : gardé dans « Mes Pi », pas encore appairé', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: FinInstallation(paired: false, saved: true, onRetour: () {}, onRester: () {}),
        ),
      ),
    );
    expect(find.textContaining('Le Pi est dans « Mes Pi »'), findsOneWidget);
    expect(find.textContaining('« Ajouter un Pi »'), findsNothing);
  });
}
