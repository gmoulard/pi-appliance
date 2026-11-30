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

import 'dart:async';

import 'package:flutter/material.dart';

import 'api.dart';
import 'charte.dart';
import 'pi.dart';

enum _Phase { recherche, aJour, disponible, installation, terminee, impossible }

class MiseAJour extends StatefulWidget {
  const MiseAJour({
    super.key,
    required this.pi,
    required this.base,
    required this.token,
    this.api,
    this.pause = const Duration(seconds: 3),
  });

  final Pi pi;

  final String base;

  final String token;

  final PiApi Function(String base)? api;

  final Duration pause;

  @override
  State<MiseAJour> createState() => _MiseAJourState();
}

class _MiseAJourState extends State<MiseAJour> {
  _Phase _phase = _Phase.recherche;
  String _texte = 'Le Pi cherche la dernière version de pi-appliance…';
  String _version = '';
  String _actuelle = '';
  bool _fini = false;

  PiApi _api() => widget.api?.call(widget.base) ?? PiApi(widget.base);

  @override
  void initState() {
    super.initState();
    _actuelle = widget.pi.version ?? '';
    _chercher();
  }

  @override
  void dispose() {
    _fini = true;
    super.dispose();
  }

  void _etat(_Phase phase, String texte) {
    if (!mounted) return;
    setState(() {
      _phase = phase;
      _texte = texte;
    });
  }

  Future<void> _attendre() => Future<void>.delayed(widget.pause);

  Future<void> _chercher() async {
    _etat(_Phase.recherche, 'Le Pi cherche la dernière version de pi-appliance…');
    final api = _api();
    try {
      await api.checkUpdates(widget.token);
      var status = await api.updates(widget.token);
      final debut = DateTime.now();
      while (status.checking && !_fini) {
        if (DateTime.now().difference(debut) > const Duration(minutes: 5)) {
          throw ApiError('autre', 0, 'La recherche des mises à jour prend trop de temps.');
        }
        await _attendre();
        status = await api.updates(widget.token);
      }
      if (_fini) return;
      _actuelle = status.current;
      if (status.busy) {
        _version = status.target;
        await _suivre();
        return;
      }
      if (status.available && status.installable) {
        _version = status.latest;
        _etat(_Phase.disponible,
            'pi-appliance $_version est sortie (le Pi a la version ${status.current}). L\'installation prend quelques minutes ; vos services continuent de fonctionner.');
      } else if (status.available) {
        _etat(_Phase.impossible,
            'pi-appliance ${status.latest} est sortie, mais elle ne s\'installe pas depuis le téléphone : il faut préparer une nouvelle carte SD.');
      } else if (status.error.isNotEmpty) {
        _etat(_Phase.impossible, 'Le Pi n\'a pas pu chercher les mises à jour : ${status.error} Vous pourrez le faire plus tard dans « Mon Pi ».');
      } else {
        _etat(_Phase.aJour, 'Le Pi a déjà la dernière version de pi-appliance (${status.current}).');
      }
    } on ApiError catch (e) {
      _etat(_Phase.impossible,
          '${e.reason == 'reseau' ? 'Le Pi ne répond pas.' : e.text} Vous pourrez mettre le Pi à jour plus tard dans « Mon Pi ».');
    } finally {
      api.close();
    }
  }

  Future<void> _installer() async {
    _etat(_Phase.installation, 'Le Pi commence l\'installation de pi-appliance $_version…');
    final api = _api();
    try {
      final version = await api.installAppliance(widget.token);
      if (version.isNotEmpty) _version = version;
    } on ApiError catch (e) {
      _etat(_Phase.impossible, '${e.text} Vous pourrez réessayer plus tard dans « Mon Pi ».');
      return;
    } finally {
      api.close();
    }
    await _suivre();
  }

  Future<void> _suivre() async {
    _etat(_Phase.installation, 'Téléchargement de pi-appliance $_version…');
    final debut = DateTime.now();
    while (!_fini) {
      await _attendre();
      if (_fini) return;
      final api = _api();
      try {
        String? enService;
        try {
          enService = await api.health();
        } on ApiError {
          enService = null;
        }
        if (enService != null && sameVersion(enService, _version)) {
          widget.pi.version = enService;
          await PiStore.put(widget.pi).catchError((_) => <Pi>[]);
          _etat(_Phase.terminee, 'pi-appliance $_version est installé : le Pi est à jour.');
          return;
        }
        // NE PAS conclure à un échec sur « failed » avant 30 s : l'état d'une installation précédente reste lu jusqu'au début de la nouvelle.
        if (enService == null) {
          _etat(_Phase.installation, 'La console du Pi redémarre avec la nouvelle version…');
        } else {
          Updates? status;
          try {
            status = await api.updates(widget.token);
          } on ApiError {
            status = null;
          }
          if (status != null && status.busy) {
            _etat(
                _Phase.installation,
                status.download == 'downloading'
                    ? 'Téléchargement de pi-appliance $_version…'
                    : 'Installation de pi-appliance $_version… La console du Pi va redémarrer.');
          } else if (status != null && DateTime.now().difference(debut) > const Duration(seconds: 30)) {
            if (status.download == 'failed') {
              _etat(_Phase.impossible, status.downloadMessage.isNotEmpty
                  ? status.downloadMessage
                  : 'Le téléchargement de la nouvelle version a échoué. Rien n\'a été changé ; réessayez plus tard.');
              return;
            }
            if (status.upgrade == 'failed') {
              _etat(_Phase.impossible, status.rolledBack
                  ? 'L\'installation de pi-appliance $_version a échoué : l\'ancienne version a été remise, vos services n\'ont pas changé.'
                  : 'L\'installation de pi-appliance $_version a échoué. Rien n\'a été changé ; réessayez plus tard.');
              return;
            }
          }
        }
      } finally {
        api.close();
      }
      if (DateTime.now().difference(debut) > const Duration(minutes: 20)) {
        _etat(_Phase.impossible, 'La mise à jour prend trop de temps. Regardez dans « Mon Pi », « Mises à jour ».');
        return;
      }
    }
  }

  void _terminer() => Navigator.of(context).pop(_phase == _Phase.terminee);

  @override
  Widget build(BuildContext context) {
    final enCours = _phase == _Phase.recherche || _phase == _Phase.installation;
    final (icone, couleur) = switch (_phase) {
      _Phase.recherche => (Icons.search, teintes[0].$1),
      _Phase.disponible => (Icons.system_update, teintes[1].$1),
      _Phase.installation => (Icons.downloading, teintes[4].$1),
      _Phase.aJour || _Phase.terminee => (Icons.check, teintes[2].$1),
      _Phase.impossible => (Icons.info_outline, framboiseFoncee),
    };
    return PopScope(
      canPop: !enCours || _phase == _Phase.recherche,
      child: Scaffold(
        appBar: AppBar(title: const Text('Dernière étape'), automaticallyImplyLeading: false),
        body: SafeArea(
          child: ListView(
            padding: const EdgeInsets.fromLTRB(20, 8, 20, 24),
            children: [
              Bandeau(
                titre: 'Mettre le Pi à jour',
                texte: 'Le téléphone est appairé à « ${widget.pi.name} ». Pour finir, le Pi prend la dernière version de pi-appliance.',
                icone: const Symbole(size: 44),
              ),
              const SizedBox(height: 20),
              Carte(
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Tuile(icon: icone, couleur: couleur),
                    const SizedBox(width: 14),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(switch (_phase) {
                            _Phase.recherche => 'Recherche…',
                            _Phase.disponible => 'Nouvelle version',
                            _Phase.installation => 'Mise à jour en cours',
                            _Phase.aJour => 'Déjà à jour',
                            _Phase.terminee => 'Mise à jour terminée',
                            _Phase.impossible => 'Pas de mise à jour pour l\'instant',
                          }, style: Theme.of(context).textTheme.titleMedium),
                          const SizedBox(height: 6),
                          Text(_texte, key: const Key('texte-mise-a-jour')),
                          if (_actuelle.isNotEmpty && _phase != _Phase.terminee) ...[
                            const SizedBox(height: 8),
                            Etat(texte: 'Version du Pi : $_actuelle', couleur: _phase == _Phase.aJour ? vert : const Color(0xFFB57F00)),
                          ],
                        ],
                      ),
                    ),
                  ],
                ),
              ),
              if (enCours) ...[
                const SizedBox(height: 20),
                const ClipRRect(borderRadius: BorderRadius.all(Radius.circular(99)), child: LinearProgressIndicator(minHeight: 8)),
                const SizedBox(height: 12),
                const Text('Gardez le téléphone près du Pi et ne débranchez pas le Pi.', style: TextStyle(color: attenue)),
              ],
              const SizedBox(height: 28),
              if (_phase == _Phase.disponible) ...[
                BoutonPrincipal(label: 'Mettre à jour vers $_version', icon: Icons.system_update, onPressed: _installer),
                const SizedBox(height: 12),
                BoutonSecondaire(label: 'Plus tard', onPressed: _terminer),
              ] else if (_phase == _Phase.recherche) ...[
                BoutonSecondaire(label: 'Passer cette étape', onPressed: _terminer),
              ] else if (!enCours) ...[
                BoutonPrincipal(label: 'Ouvrir la console', icon: Icons.arrow_forward, onPressed: _terminer),
                if (_phase == _Phase.impossible) ...[
                  const SizedBox(height: 12),
                  BoutonSecondaire(label: 'Réessayer', icon: Icons.refresh, onPressed: _chercher),
                ],
              ],
            ],
          ),
        ),
      ),
    );
  }
}

Future<bool> stepUpdate(BuildContext context, Pi pi, String base, String token) async {
  final updated = await Navigator.of(context).push(MaterialPageRoute<bool>(
    builder: (_) => MiseAJour(pi: pi, base: base, token: token),
  ));
  return updated ?? false;
}
