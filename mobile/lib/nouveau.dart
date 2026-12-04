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
// Dès la création du compte, le Pi est gardé dans « Mes Pi » (adresse
// <nom>.local, identifiant) et le téléphone appairé tout seul (console.dart,
// _autoPair). Si le téléphone ne sait pas
// rejoindre ce Wi-Fi lui-même, il est rejoint dans les réglages et
// l'application y fait passer son trafic (sans quoi Android l'envoie par les
// données mobiles, ce Wi-Fi n'ayant pas internet).

import 'package:flutter/material.dart';

import 'actions.dart';
import 'charte.dart';
import 'console.dart';
import 'natif.dart';
import 'pi.dart';

/// Adresse de la console sur le Wi-Fi de configuration.
const setupBase = 'https://$setupHost/pi-appliance';

class Nouveau extends StatelessWidget {
  const Nouveau({super.key});

  Future<void> _join(BuildContext context) async {
    final ssid = await busy(context, 'Recherche du Wi-Fi du Pi…', () async {
      final name = await Natif.rejoindreWifiPi();
      await Natif.debutSuivi('Installation du Pi', 'Le téléphone est relié au Wi-Fi « $name ».');
      return name;
    });
    if (ssid == null || !context.mounted) return;
    await _open(context, ssid);
  }

  /// Wi-Fi du Pi rejoint dans les réglages du téléphone.
  Future<void> _joinedInSettings(BuildContext context) async {
    final ok = await busy(context, 'Connexion au Wi-Fi du Pi…', () async {
      if (!await Natif.lierWifi()) return false;
      await Natif.debutSuivi('Installation du Pi', 'Le téléphone est relié au Wi-Fi du Pi.');
      return true;
    });
    if (ok == null || !context.mounted) return;
    if (!ok) {
      showInfo(context, 'Le téléphone n\'est relié à aucun Wi-Fi. Rejoignez « pi-appliance-… » dans ses réglages, puis revenez ici.');
      return;
    }
    await _open(context, 'Pi');
  }

  Future<void> _open(BuildContext context, String ssid) => Navigator.of(context).pushReplacement(MaterialPageRoute<void>(
        builder: (_) => Console(
          pi: Pi(id: '', name: ssid, local: setupBase),
          base: setupBase,
          title: 'Installation de $ssid',
          setup: true,
        ),
      ));

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Installer un nouveau Pi')),
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.fromLTRB(20, 8, 20, 24),
          children: [
            const Bandeau(
              titre: 'Moins de 15 minutes',
              texte: 'De la carte SD à un Pi prêt à l\'emploi : le téléphone vous guide à chaque étape.',
              icone: Symbole(size: 44),
            ),
            const SizedBox(height: 20),
            const Etape(
              numero: 1,
              titre: 'Branchez le Pi',
              texte: 'Carte SD pi-appliance dans le Pi, puis le câble d\'alimentation. '
                  'Attendez 2 à 3 minutes : le Pi ouvre un Wi-Fi à son nom, « pi-appliance-… ».',
            ),
            const SizedBox(height: 12),
            const Etape(
              numero: 2,
              titre: 'Reliez le téléphone au Pi',
              texte: 'Le téléphone vous demande d\'accepter le Wi-Fi du Pi. '
                  'Il n\'a pas internet : c\'est normal, le téléphone revient à son Wi-Fi à la fin.',
            ),
            const SizedBox(height: 12),
            const Etape(
              numero: 3,
              titre: 'Suivez l\'assistant',
              texte: 'Choisissez le réseau de la maison et créez votre compte. '
                  'Le Pi est alors gardé dans « Mes Pi » et le téléphone s\'y relie tout seul : '
                  'sa console s\'ouvrira ensuite sans mot de passe.',
            ),
            const SizedBox(height: 12),
            const Etape(
              numero: 4,
              titre: 'Revenez à « Mes Pi »',
              texte: 'Quand le Pi passe sur le réseau de la maison, le téléphone vous le dit. '
                  'Ouvrez le Pi depuis « Mes Pi » pour finir l\'assistant : il met le Pi à jour, en quelques minutes.',
            ),
            const SizedBox(height: 28),
            BoutonPrincipal(
              onPressed: () => _join(context),
              icon: Icons.wifi,
              label: 'Rejoindre le Wi-Fi du Pi',
            ),
            const SizedBox(height: 12),
            BoutonSecondaire(
              onPressed: () => _joinedInSettings(context),
              icon: Icons.settings,
              label: 'Wi-Fi du Pi rejoint dans les réglages',
            ),
          ],
        ),
      ),
    );
  }
}
