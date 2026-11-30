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

// Application installée pi-appliance (TODO-5.31) : liste des Pi du téléphone,
// ajout d'un Pi, installation d'un nouveau Pi, console sans mot de passe
// une fois le téléphone appairé.

import 'package:flutter/material.dart';

import 'actions.dart';
import 'ajout.dart';
import 'nouveau.dart';
import 'pi.dart';

void main() {
  runApp(const PiApplianceApp());
}

/// Couleur principale de la charte (docs/charte-graphique.md).
const framboise = Color(0xFFC71F5D);

class PiApplianceApp extends StatelessWidget {
  const PiApplianceApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'pi-appliance',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(colorScheme: ColorScheme.fromSeed(seedColor: framboise)),
      darkTheme: ThemeData(colorScheme: ColorScheme.fromSeed(seedColor: framboise, brightness: Brightness.dark)),
      home: const Accueil(),
    );
  }
}

class Accueil extends StatefulWidget {
  const Accueil({super.key, this.initial});

  /// Liste de départ (tests) ; sinon lue sur le téléphone.
  final List<Pi>? initial;

  @override
  State<Accueil> createState() => _AccueilState();
}

class _AccueilState extends State<Accueil> {
  List<Pi>? _pis;

  @override
  void initState() {
    super.initState();
    if (widget.initial != null) {
      _pis = widget.initial;
    } else {
      _reload();
    }
  }

  Future<void> _reload() async {
    final pis = await PiStore.load();
    if (mounted) setState(() => _pis = pis);
  }

  Future<void> _push(Widget screen) async {
    await Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => screen));
    await _reload();
  }

  Future<void> _menu(Pi pi, String choice) async {
    switch (choice) {
      case 'services':
        await showServices(context, pi);
      case 'desappairer':
        if (await confirm(context, 'Désappairer ce téléphone ?',
            'Il faudra de nouveau le mot de passe, ou un nouveau code d\'appairage, pour ouvrir la console de « ${pi.name} ».')) {
          if (!mounted) return;
          await unpair(context, pi);
        }
      case 'retirer':
        if (await confirm(context, 'Retirer « ${pi.name} » de la liste ?',
            pi.paired ? 'Le téléphone sera aussi désappairé, si le Pi répond.' : 'Le Pi lui-même ne change pas.')) {
          if (!mounted) return;
          if (pi.paired) await unpair(context, pi, quiet: true);
          await PiStore.remove(pi);
        }
    }
    await _reload();
  }

  @override
  Widget build(BuildContext context) {
    final pis = _pis;
    return Scaffold(
      appBar: AppBar(title: const Text('Mes Pi')),
      body: pis == null
          ? const Center(child: CircularProgressIndicator())
          : pis.isEmpty
              ? _Vide(onAdd: () => _push(const Ajout()), onNew: () => _push(const Nouveau()))
              : RefreshIndicator(
                  onRefresh: _reload,
                  child: ListView(
                    children: [
                      for (final pi in pis)
                        ListTile(
                          leading: Icon(pi.paired ? Icons.verified_user : Icons.dns_outlined),
                          title: Text(pi.name.isEmpty ? pi.local : pi.name),
                          subtitle: Text(pi.paired
                              ? 'Téléphone appairé${pi.account != null ? ' · compte ${pi.account}' : ''}'
                              : 'Connexion par mot de passe'),
                          onTap: () async {
                            await openPi(context, pi);
                            await _reload();
                          },
                          trailing: PopupMenuButton<String>(
                            onSelected: (choice) => _menu(pi, choice),
                            itemBuilder: (_) => [
                              if (pi.services.isNotEmpty) const PopupMenuItem(value: 'services', child: Text('Services')),
                              if (pi.paired) const PopupMenuItem(value: 'desappairer', child: Text('Désappairer')),
                              const PopupMenuItem(value: 'retirer', child: Text('Retirer de la liste')),
                            ],
                          ),
                        ),
                    ],
                  ),
                ),
      floatingActionButton: pis == null || pis.isEmpty
          ? null
          : FloatingActionButton.extended(
              onPressed: () => _push(const Ajout()),
              icon: const Icon(Icons.add),
              label: const Text('Ajouter un Pi'),
            ),
    );
  }
}

class _Vide extends StatelessWidget {
  const _Vide({required this.onAdd, required this.onNew});
  final VoidCallback onAdd;
  final VoidCallback onNew;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(Icons.developer_board, size: 64, color: Theme.of(context).colorScheme.primary),
            const SizedBox(height: 16),
            Text('Aucun Pi pour l\'instant', style: Theme.of(context).textTheme.titleLarge),
            const SizedBox(height: 8),
            const Text(
              'Installez un Pi qui vient d\'être branché, ou ajoutez un Pi déjà installé avec le code QR de « Mon Pi ».',
              textAlign: TextAlign.center,
            ),
            const SizedBox(height: 24),
            FilledButton.icon(onPressed: onNew, icon: const Icon(Icons.power), label: const Text('Installer un nouveau Pi')),
            const SizedBox(height: 12),
            OutlinedButton.icon(onPressed: onAdd, icon: const Icon(Icons.add), label: const Text('Ajouter un Pi déjà installé')),
          ],
        ),
      ),
    );
  }
}
