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

// Ajouter un Pi déjà installé : code QR de la carte « Application mobile » de
// « Mon Pi » (avec le code d'appairage : téléphone appairé tout de suite),
// recherche sur le réseau de la maison, ou adresse tapée.

import 'dart:io';

import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';

import 'actions.dart';
import 'api.dart';
import 'console.dart';
import 'decouverte.dart';
import 'pi.dart';

class Ajout extends StatelessWidget {
  const Ajout({super.key});

  Future<void> _scan(BuildContext context) async {
    final text = await Navigator.of(context).push(MaterialPageRoute<String>(builder: (_) => const Scanner()));
    if (text == null || !context.mounted) return;
    final link = AddLink.parse(text);
    if (link == null) {
      showError(context, ApiError('autre', 0, 'Ce code QR ne vient pas de la carte « Application mobile » de « Mon Pi ».'));
      return;
    }
    await addPi(context, link.pi, code: link.code);
  }

  Future<void> _search(BuildContext context) async {
    final base = await Navigator.of(context).push(MaterialPageRoute<String>(builder: (_) => const Recherche()));
    if (base == null || !context.mounted) return;
    await addPi(context, Pi(id: '', name: '', local: base));
  }

  Future<void> _type(BuildContext context) async {
    final controller = TextEditingController();
    final typed = await showDialog<String>(
      context: context,
      builder: (dialog) => AlertDialog(
        title: const Text('Adresse du Pi'),
        content: TextField(
          controller: controller,
          autofocus: true,
          keyboardType: TextInputType.url,
          autocorrect: false,
          decoration: const InputDecoration(hintText: 'salon.local', helperText: 'Nom du Pi, ou son adresse'),
          onSubmitted: (v) => Navigator.pop(dialog, v),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(dialog), child: const Text('Annuler')),
          FilledButton(onPressed: () => Navigator.pop(dialog, controller.text), child: const Text('Ajouter')),
        ],
      ),
    );
    controller.dispose();
    final base = consoleAddress(typed ?? '');
    if (base == null || !context.mounted) return;
    await addPi(context, Pi(id: '', name: '', local: base));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Ajouter un Pi')),
      body: ListView(
        padding: const EdgeInsets.symmetric(vertical: 8),
        children: [
          ListTile(
            leading: const Icon(Icons.qr_code_scanner),
            title: const Text('Scanner le code QR'),
            subtitle: const Text('Dans la console, « Mon Pi », carte « Application mobile ». Le téléphone est aussi appairé.'),
            onTap: () => _scan(context),
          ),
          ListTile(
            leading: const Icon(Icons.wifi_find),
            title: const Text('Chercher sur le réseau de la maison'),
            subtitle: const Text('Le téléphone doit être sur le même Wi-Fi que le Pi.'),
            onTap: () => _search(context),
          ),
          ListTile(
            leading: const Icon(Icons.keyboard),
            title: const Text('Taper son adresse'),
            subtitle: const Text('Par exemple salon.local'),
            onTap: () => _type(context),
          ),
        ],
      ),
    );
  }
}

/// Adresse de la console d'après ce que la personne a tapé : `salon`,
/// `salon.local`, `https://salon.local/pi-appliance/`… Null si vide.
String? consoleAddress(String typed) {
  var text = typed.trim();
  if (text.isEmpty) return null;
  if (!text.contains('://')) text = 'https://$text';
  final uri = Uri.tryParse(text);
  if (uri == null || uri.host.isEmpty) return null;
  final host = uri.host.contains('.') || InternetAddress.tryParse(uri.host) != null ? uri.host : '${uri.host}.local';
  final port = uri.hasPort && uri.port != 443 ? ':${uri.port}' : '';
  return 'https://$host$port/pi-appliance';
}

/// Ajoute [pi] à la liste (après api/hello), l'appaire avec [code] s'il y en
/// a un, puis ouvre sa console.
Future<void> addPi(BuildContext context, Pi pi, {String? code}) async {
  final opened = await busy(context, 'Recherche du Pi…', () async {
    final reached = await reach(pi);
    if (reached == null) throw ApiError('reseau');
    final (base, hello) = reached;
    applyHello(pi, hello);
    final found = Pi(
      id: hello.id,
      name: pi.name,
      local: pi.local,
      internet: pi.internet,
      services: pi.services,
      version: pi.version,
    );
    String? token;
    if (code != null) {
      token = (await pairPi(found, base, code)).token;
    } else {
      await PiStore.put(found);
    }
    return (found, base, token);
  });
  if (opened == null || !context.mounted) return;
  final (found, base, token) = opened;
  showInfo(context, found.paired ? 'Téléphone appairé à « ${found.name} ».' : '« ${found.name} » ajouté.');
  await Navigator.of(context).pushReplacement(MaterialPageRoute<void>(
    builder: (_) => Console(pi: found, base: base, token: token),
  ));
}

/// Lecture du code QR par l'appareil photo ; rend le texte lu.
class Scanner extends StatefulWidget {
  const Scanner({super.key});

  @override
  State<Scanner> createState() => _ScannerState();
}

class _ScannerState extends State<Scanner> {
  final _controller = MobileScannerController(formats: const [BarcodeFormat.qrCode]);
  bool _done = false;

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Code QR de « Mon Pi »')),
      body: MobileScanner(
        controller: _controller,
        onDetect: (capture) {
          final value = capture.barcodes.firstOrNull?.rawValue;
          if (_done || value == null) return;
          _done = true;
          Navigator.pop(context, value);
        },
      ),
    );
  }
}

/// Pi trouvés sur le réseau de la maison ; rend l'adresse de la console choisie.
class Recherche extends StatefulWidget {
  const Recherche({super.key});

  @override
  State<Recherche> createState() => _RechercheState();
}

class _RechercheState extends State<Recherche> {
  List<Found>? _found;

  @override
  void initState() {
    super.initState();
    _search();
  }

  Future<void> _search() async {
    setState(() => _found = null);
    final found = await discover();
    if (mounted) setState(() => _found = found);
  }

  @override
  Widget build(BuildContext context) {
    final found = _found;
    return Scaffold(
      appBar: AppBar(
        title: const Text('Pi de la maison'),
        actions: [IconButton(tooltip: 'Chercher de nouveau', icon: const Icon(Icons.refresh), onPressed: _search)],
      ),
      body: found == null
          ? const Center(child: Column(mainAxisSize: MainAxisSize.min, children: [
              CircularProgressIndicator(),
              SizedBox(height: 16),
              Text('Recherche des Pi…'),
            ]))
          : found.isEmpty
              ? const Padding(
                  padding: EdgeInsets.all(24),
                  child: Text('Aucun Pi trouvé. Vérifiez que le téléphone est sur le Wi-Fi de la maison, '
                      'que le Pi est allumé et relié à la box, puis cherchez de nouveau.'),
                )
              : ListView(children: [
                  for (final f in found)
                    ListTile(
                      leading: const Icon(Icons.dns_outlined),
                      title: Text(f.host.isEmpty ? f.addresses.first : f.host.replaceAll('.local', '')),
                      subtitle: Text(f.host),
                      onTap: () => Navigator.pop(context, f.addresses.first),
                    ),
                ]),
    );
  }
}
