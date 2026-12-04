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
import 'package:pi_appliance/ajout.dart';
import 'package:pi_appliance/charte.dart';
import 'package:pi_appliance/main.dart';
import 'package:pi_appliance/pi.dart';

void main() {
  testWidgets('sans Pi : installer ou ajouter', (tester) async {
    await tester.pumpWidget(const MaterialApp(home: Accueil(initial: [])));
    expect(find.text('Aucun Pi pour l\'instant'), findsOneWidget);
    expect(find.text('Installer un nouveau Pi'), findsOneWidget);
    expect(find.text('Ajouter un Pi déjà installé'), findsOneWidget);
    // « Installer un nouveau Pi » : bouton principal framboise, pas aubergine.
    final installer = tester.widget<BoutonPrincipal>(find.ancestor(of: find.text('Installer un nouveau Pi'), matching: find.byType(BoutonPrincipal)));
    expect(installer.sombre, isFalse);
  });

  testWidgets('liste des Pi', (tester) async {
    await tester.pumpWidget(MaterialApp(
      home: Accueil(initial: [
        Pi(id: 'a', name: 'salon', local: 'https://salon.local/pi-appliance', paired: true, account: 'marie'),
        Pi(id: 'b', name: 'garage', local: 'https://garage.local/pi-appliance'),
      ]),
    ));
    expect(find.text('salon'), findsOneWidget);
    expect(find.text('Téléphone appairé · compte marie'), findsOneWidget);
    expect(find.text('Connexion par mot de passe'), findsOneWidget);
    expect(find.text('Ajouter un Pi'), findsOneWidget);
    expect(find.text('Installer un nouveau Pi'), findsNothing);
  });

  testWidgets('Ajouter un Pi : « Installer un nouveau Pi » en tête', (tester) async {
    await tester.pumpWidget(const MaterialApp(home: Ajout()));
    final installer = tester.getTopLeft(find.text('Installer un nouveau Pi')).dy;
    expect(installer, lessThan(tester.getTopLeft(find.text('Scanner le code QR')).dy));
    expect(find.ancestor(of: find.text('Installer un nouveau Pi'), matching: find.byType(BoutonPrincipal)), findsOneWidget);
  });
}
