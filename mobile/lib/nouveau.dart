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

// Installer un Pi qui vient d'être branché : le téléphone rejoint son Wi-Fi de
// configuration (`pi-appliance-XXXX`, ouvert, Pi à 10.42.0.1 ; spécification
// 5.1) sans passer par les réglages, puis ouvre l'assistant de la console.
// Après la création du compte, « Appairer ce téléphone » (code d'appairage
// demandé à la session, à la maison seulement).

import 'package:flutter/material.dart';

import 'actions.dart';
import 'console.dart';
import 'natif.dart';
import 'pi.dart';

/// Adresse de la console sur le Wi-Fi de configuration.
const setupBase = 'https://10.42.0.1/pi-appliance';

class Nouveau extends StatelessWidget {
  const Nouveau({super.key});

  Future<void> _join(BuildContext context) async {
    final ssid = await busy(context, 'Recherche du Wi-Fi du Pi…', () async {
      final name = await Natif.rejoindreWifiPi();
      await Natif.debutSuivi('Installation du Pi', 'Le téléphone est relié au Wi-Fi « $name ».');
      return name;
    });
    if (ssid == null || !context.mounted) return;
    await Navigator.of(context).pushReplacement(MaterialPageRoute<void>(
      builder: (_) => Console(
        pi: Pi(id: '', name: ssid, local: setupBase),
        base: setupBase,
        title: 'Installation de $ssid',
        setup: true,
      ),
    ));
  }

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return Scaffold(
      appBar: AppBar(title: const Text('Installer un nouveau Pi')),
      body: ListView(
        padding: const EdgeInsets.all(24),
        children: [
          Text('1. Branchez le Pi', style: text.titleMedium),
          const Text('Carte SD pi-appliance dans le Pi, puis le câble d\'alimentation. '
              'Attendez 2 à 3 minutes : le Pi ouvre un Wi-Fi à son nom, « pi-appliance-… ».'),
          const SizedBox(height: 16),
          Text('2. Reliez le téléphone au Pi', style: text.titleMedium),
          const Text('Le téléphone vous demande d\'accepter le Wi-Fi du Pi. '
              'Il n\'a pas internet : c\'est normal, le téléphone revient à son Wi-Fi à la fin.'),
          const SizedBox(height: 16),
          Text('3. Suivez l\'assistant', style: text.titleMedium),
          const Text('Choisissez le réseau de la maison et créez votre compte, '
              'puis touchez « Appairer ce téléphone » : la console s\'ouvrira ensuite sans mot de passe.'),
          const SizedBox(height: 32),
          FilledButton.icon(
            onPressed: () => _join(context),
            icon: const Icon(Icons.wifi),
            label: const Text('Rejoindre le Wi-Fi du Pi'),
          ),
        ],
      ),
    );
  }
}
