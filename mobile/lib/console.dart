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

// La console du Pi dans l'application (ses services s'ouvrent dans le
// navigateur du téléphone). Session ouverte par la
// clé du téléphone : son cookie est posé dans la vue web avant le chargement.
// Pas encore appairé : dès qu'une session est ouverte par mot de passe dans la
// vue web (cookie de session, regardé après chaque page chargée et toutes les
// 3 secondes), le téléphone s'appaire tout seul, sans bouton : code
// d'appairage demandé à cette session (api/device/code), puis api/device/pair ;
// le Pi est d'abord gardé dans « Mes Pi » (adresse <nom>.local et identifiant).
// Refusé (loin de la maison sans double authentification, session expirée) :
// rien n'est dit, nouvel essai à la page suivante. Installation par le Wi-Fi
// de configuration : quand le Pi ne répond plus (il a fermé ce Wi-Fi), écran
// « Le Pi a rejoint le réseau de la maison ».

import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_inappwebview/flutter_inappwebview.dart';

import 'actions.dart';
import 'api.dart';
import 'charte.dart';
import 'natif.dart';
import 'pi.dart';
import 'veille.dart';

class Console extends StatefulWidget {
  const Console({
    super.key,
    required this.pi,
    required this.base,
    this.token,
    this.title,
    this.setup = false,
  });

  final Pi pi;

  /// Adresse de la console (`…/pi-appliance`).
  final String base;

  /// Cookie de session à poser avant le chargement.
  final String? token;
  final String? title;

  /// Installation d'un nouveau Pi, par son Wi-Fi de configuration : le
  /// téléphone le quitte en fermant l'écran.
  final bool setup;

  @override
  State<Console> createState() => _ConsoleState();
}

class _ConsoleState extends State<Console> {
  InAppWebViewController? _web;
  bool _ready = false;
  double _progress = 0;
  Veille? _veille;

  /// Le Pi a fermé son Wi-Fi de configuration (installation seulement).
  bool _fin = false;

  /// Le Pi de cette console ; remplacé par celui qui porte son identifiant
  /// quand il est gardé dans « Mes Pi » (installation).
  late Pi _pi = widget.pi;

  /// Le Pi est gardé dans « Mes Pi » (installation : une fois le compte créé).
  bool _saved = false;

  /// Appairage automatique : regard sur le cookie de session, essai en cours,
  /// session refusée (réessayée à la page suivante).
  Timer? _guet;
  bool _pairing = false;
  String? _refused;

  String get _start => '${widget.base}/';

  @override
  void initState() {
    super.initState();
    _saved = !widget.setup;
    _prepare();
    if (!_pi.paired) _guet = Timer.periodic(const Duration(seconds: 3), (_) => _autoPair());
    if (widget.setup) {
      _veille = Veille(check: _repond, onPerdu: () {
        if (mounted) setState(() => _fin = true);
      })
        ..start();
    }
  }

  Future<bool> _repond() async {
    final api = PiApi(widget.base);
    try {
      await api.hello(timeout: const Duration(seconds: 3));
      return true;
    } finally {
      api.close();
    }
  }

  @override
  void dispose() {
    _guet?.cancel();
    _veille?.stop();
    if (widget.setup) {
      Natif.quitterWifiPi().catchError((_) {});
      Natif.finSuivi().catchError((_) {});
    }
    super.dispose();
  }

  Future<void> _prepare() async {
    if (widget.token != null) await _putCookie(widget.token!);
    if (mounted) setState(() => _ready = true);
  }

  Future<void> _putCookie(String token) async {
    final uri = Uri.parse(widget.base);
    await CookieManager.instance().setCookie(
      url: WebUri('${uri.scheme}://${uri.host}${uri.hasPort ? ':${uri.port}' : ''}/pi-appliance/'),
      name: sessionCookie,
      value: token,
      path: '/pi-appliance',
      isSecure: true,
      isHttpOnly: true,
      sameSite: HTTPCookieSameSitePolicy.STRICT,
    );
  }

  /// Appaire le téléphone, sans rien demander, dès qu'une session est ouverte
  /// par mot de passe dans la vue web ; garde d'abord le Pi dans « Mes Pi ».
  /// La session de la vue web reste celle du mot de passe : pas de
  /// rechargement, l'assistant continue.
  Future<void> _autoPair() async {
    if (_pi.paired || _pairing || _fin || !_ready || !mounted) return;
    _pairing = true;
    String? token;
    try {
      final cookie = await CookieManager.instance().getCookie(url: WebUri('${widget.base}/'), name: sessionCookie);
      token = cookie?.value as String?;
      if (token == null || token.isEmpty || token == _refused) return;
      final api = PiApi(widget.base);
      final Hello hello;
      try {
        hello = await api.hello();
      } finally {
        api.close();
      }
      // Installation : le Pi prend son identifiant ; son adresse de la maison
      // devient <nom>.local (applyHello), celle du Wi-Fi de configuration
      // n'est pas gardée.
      final pi = _pi.id.isEmpty && hello.id.isNotEmpty ? _pi.copy(id: hello.id) : _pi;
      applyHello(pi, hello, base: widget.base);
      await PiStore.put(pi);
      if (!mounted) return;
      setState(() {
        _pi = pi;
        _saved = true;
      });
      final code = await _code(token);
      await pairPi(pi, widget.base, code.code, piId: code.piId);
      _guet?.cancel();
      if (!mounted) return;
      setState(() {});
      showInfo(context, 'Téléphone appairé : « ${pi.name} » s\'ouvrira désormais sans mot de passe.');
    } catch (_) {
      // Loin de la maison sans double authentification, session expirée, Pi
      // qui ne répond pas : rien à dire, nouvel essai à la page suivante.
      _refused = token;
    } finally {
      _pairing = false;
    }
  }

  Future<DeviceCode> _code(String token) async {
    final api = PiApi(widget.base);
    try {
      return await api.deviceCode(token);
    } finally {
      api.close();
    }
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (didPop, _) async {
        if (didPop) return;
        final web = _web;
        if (web != null && await web.canGoBack()) {
          await web.goBack();
        } else if (context.mounted) {
          Navigator.of(context).pop();
        }
      },
      child: Scaffold(
        appBar: AppBar(
          titleSpacing: 0,
          title: Row(children: [
            const Symbole(size: 28),
            const SizedBox(width: 10),
            Expanded(child: Text(widget.title ?? _pi.name, overflow: TextOverflow.ellipsis)),
          ]),
          actions: [
            IconButton(tooltip: 'Recharger', icon: const Icon(Icons.refresh), onPressed: () => _web?.reload()),
            if (_pi.services.isNotEmpty)
              IconButton(tooltip: 'Services', icon: const Icon(Icons.apps), onPressed: () => showServices(context, _pi)),
          ],
          bottom: _progress < 1
              ? PreferredSize(preferredSize: const Size.fromHeight(2), child: LinearProgressIndicator(value: _progress))
              : null,
        ),
        body: _fin
            ? FinInstallation(
                paired: _pi.paired,
                saved: _saved,
                onRetour: () => Navigator.of(context).pop(),
                onRester: () {
                  _veille?.reprendre();
                  setState(() => _fin = false);
                  _web?.reload();
                },
              )
            : !_ready
            ? const Center(child: CircularProgressIndicator())
            : InAppWebView(
                initialUrlRequest: URLRequest(url: WebUri(_start)),
                initialSettings: InAppWebViewSettings(
                  javaScriptEnabled: true,
                  sharedCookiesEnabled: true,
                  thirdPartyCookiesEnabled: false,
                  supportZoom: false,
                  useShouldOverrideUrlLoading: true,
                ),
                shouldOverrideUrlLoading: (_, action) async {
                  final uri = action.request.url;
                  if (uri == null || !opensInBrowser(uri, Uri.parse(widget.base))) return NavigationActionPolicy.ALLOW;
                  if (context.mounted) await openInBrowser(context, uri.toString());
                  return NavigationActionPolicy.CANCEL;
                },
                onWebViewCreated: (controller) => _web = controller,
                onProgressChanged: (_, progress) => setState(() => _progress = progress / 100),
                // Page chargée : session peut-être ouverte par mot de passe,
                // appairage essayé (de nouveau, même après un refus).
                onLoadStop: (_, _) {
                  _refused = null;
                  _autoPair();
                },
                // Certificat fait par le Pi lui-même : accepté pour les seules
                // adresses de la maison (api.dart, isHomeHost).
                onReceivedServerTrustAuthRequest: (_, challenge) async => ServerTrustAuthResponse(
                  action: isHomeHost(challenge.protectionSpace.host)
                      ? ServerTrustAuthResponseAction.PROCEED
                      : ServerTrustAuthResponseAction.CANCEL,
                ),
              ),
      ),
    );
  }
}

/// Le Pi a fermé son Wi-Fi de configuration : il est passé sur le réseau de
/// la maison. La suite de l'assistant se fait depuis « Mes Pi ».
class FinInstallation extends StatelessWidget {
  const FinInstallation({super.key, required this.paired, this.saved = false, required this.onRetour, required this.onRester});

  /// Téléphone appairé : le Pi est dans « Mes Pi » et s'ouvre sans mot de passe.
  final bool paired;

  /// Pi gardé dans « Mes Pi » (compte créé), sans appairage.
  final bool saved;
  final VoidCallback onRetour;
  final VoidCallback onRester;

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      child: ListView(
        padding: const EdgeInsets.fromLTRB(20, 16, 20, 24),
        children: [
          const Bandeau(
            titre: 'Le Pi a rejoint le réseau de la maison',
            texte: 'Il a fermé son Wi-Fi d\'installation : le téléphone revient à son Wi-Fi habituel.',
            icone: Symbole(size: 44),
          ),
          const SizedBox(height: 20),
          Text(
            paired
                ? 'Le Pi est dans « Mes Pi ». Touchez « Revenir à Mes Pi », puis ouvrez-le pour finir l\'assistant : '
                    'test du réseau et mise à jour du Pi.'
                : saved
                ? 'Le Pi est dans « Mes Pi ». Touchez « Revenir à Mes Pi », puis ouvrez-le et connectez-vous avec '
                    'votre mot de passe pour finir l\'assistant : le téléphone sera appairé en même temps.'
                : 'Touchez « Revenir à Mes Pi », puis « Ajouter un Pi » : le téléphone le retrouve sur le réseau '
                    'de la maison. Connectez-vous avec votre mot de passe pour finir l\'assistant.',
          ),
          const SizedBox(height: 28),
          BoutonPrincipal(onPressed: onRetour, icon: Icons.home, label: 'Revenir à Mes Pi'),
          const SizedBox(height: 12),
          BoutonSecondaire(onPressed: onRester, icon: Icons.refresh, label: 'Rester sur cet écran'),
        ],
      ),
    );
  }
}
