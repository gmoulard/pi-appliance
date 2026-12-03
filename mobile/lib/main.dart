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
import 'charte.dart';
import 'natif.dart';
import 'nouveau.dart';
import 'pi.dart';
import 'version.dart';

void main() {
  runApp(const PiApplianceApp());
}

class PiApplianceApp extends StatelessWidget {
  const PiApplianceApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'pi-appliance',
      debugShowCheckedModeBanner: false,
      theme: theme(),
      themeMode: ThemeMode.light,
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
      Liens.ecouter(_lien);
    }
  }

  /// Lien d'ajout ouvert hors de l'application (code QR de « Mon Pi » lu par
  /// l'appareil photo, lien partagé) : même ajout que « Scanner le code QR ».
  /// Un autre lien vers la page de l'application ouvre seulement la liste.
  Future<void> _lien(String text) async {
    final link = AddLink.parse(text);
    if (link == null || !mounted) return;
    await addPi(context, link.pi, code: link.code, replace: false);
    await _reload();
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
      appBar: AppBar(
        toolbarHeight: 64,
        title: const Logo(),
        actions: [
          IconButton(
            tooltip: "Version de l'application",
            icon: const Icon(Icons.info_outline),
            onPressed: () => showInfo(context, 'Application pi-appliance : ${texteVersion()}.'),
          ),
        ],
      ),
      body: pis == null
          ? const Center(child: CircularProgressIndicator())
          : pis.isEmpty
              ? _Vide(onAdd: () => _push(const Ajout()), onNew: () => _push(const Nouveau()))
              : RefreshIndicator(
                  onRefresh: _reload,
                  child: ListView(
                    padding: const EdgeInsets.fromLTRB(16, 8, 16, 112),
                    children: [
                      Bandeau(
                        titre: 'Mes Pi',
                        texte: pis.length == 1 ? 'Un Pi sur ce téléphone. Touchez-le pour ouvrir sa console.' : '${pis.length} Pi sur ce téléphone. Touchez-en un pour ouvrir sa console.',
                      ),
                      const SizedBox(height: 20),
                      for (final pi in pis) ...[
                        _CartePi(
                          pi: pi,
                          onTap: () async {
                            await openPi(context, pi);
                            await _reload();
                          },
                          onMenu: (choice) => _menu(pi, choice),
                        ),
                        const SizedBox(height: 12),
                      ],
                    ],
                  ),
                ),
      floatingActionButtonLocation: FloatingActionButtonLocation.centerFloat,
      floatingActionButton: pis == null || pis.isEmpty
          ? null
          : Padding(
              padding: const EdgeInsets.symmetric(horizontal: 16),
              child: BoutonPrincipal(label: 'Ajouter un Pi', icon: Icons.add, onPressed: () => _push(const Ajout())),
            ),
    );
  }
}

class _CartePi extends StatelessWidget {
  const _CartePi({required this.pi, required this.onTap, required this.onMenu});
  final Pi pi;
  final VoidCallback onTap;
  final ValueChanged<String> onMenu;

  @override
  Widget build(BuildContext context) {
    final (couleur, _) = teinte(pi.key);
    final host = Uri.tryParse(pi.local)?.host ?? pi.local;
    return Carte(
      onTap: onTap,
      padding: const EdgeInsets.fromLTRB(16, 14, 4, 14),
      child: Row(
        children: [
          Tuile(icon: Icons.home_outlined, couleur: couleur),
          const SizedBox(width: 14),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(pi.name.isEmpty ? host : pi.name, style: Theme.of(context).textTheme.titleMedium),
                const SizedBox(height: 2),
                Adresse(host),
                const SizedBox(height: 6),
                Etat(
                  texte: pi.paired
                      ? 'Téléphone appairé${pi.account != null ? ' · compte ${pi.account}' : ''}'
                      : 'Connexion par mot de passe',
                  couleur: pi.paired ? vert : const Color(0xFFB57F00),
                ),
              ],
            ),
          ),
          PopupMenuButton<String>(
            tooltip: 'Plus',
            icon: const Icon(Icons.more_vert, color: aubergine),
            onSelected: onMenu,
            itemBuilder: (_) => [
              if (pi.services.isNotEmpty) const PopupMenuItem(value: 'services', child: Text('Services')),
              if (pi.paired) const PopupMenuItem(value: 'desappairer', child: Text('Désappairer')),
              const PopupMenuItem(value: 'retirer', child: Text('Retirer de la liste')),
            ],
          ),
        ],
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
        padding: const EdgeInsets.fromLTRB(20, 8, 20, 24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text.rich(
              const TextSpan(children: [
                TextSpan(text: 'Votre serveur, '),
                TextSpan(text: 'à la maison.', style: TextStyle(color: framboise)),
              ]),
              style: Theme.of(context).textTheme.headlineSmall?.copyWith(fontSize: 32),
            ),
            const SizedBox(height: 16),
            const Bandeau(
              titre: 'Vos Pi dans la poche',
              texte: 'Cette application installe vos Raspberry Pi et ouvre leur console sans mot de passe, à la maison comme sur internet.',
              icone: Symbole(size: 44),
            ),
            const SizedBox(height: 28),
            Text('Aucun Pi pour l\'instant', textAlign: TextAlign.center, style: Theme.of(context).textTheme.titleLarge),
            const SizedBox(height: 8),
            const Text(
              'Installez un Pi qui vient d\'être branché, ou ajoutez un Pi déjà installé avec le code QR de « Mon Pi ».',
              textAlign: TextAlign.center,
            ),
            const SizedBox(height: 28),
            BoutonPrincipal(onPressed: onNew, icon: Icons.power, label: 'Installer un nouveau Pi', sombre: true),
            const SizedBox(height: 14),
            BoutonSecondaire(onPressed: onAdd, icon: Icons.add, label: 'Ajouter un Pi déjà installé'),
          ],
        ),
      ),
    );
  }
}
