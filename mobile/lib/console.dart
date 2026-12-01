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

// La console du Pi (ou un service) dans l'application. Session ouverte par la
// clé du téléphone : son cookie est posé dans la vue web avant le chargement.
// Pas encore appairé : bouton « Appairer ce téléphone », qui demande un code
// d'appairage à la session ouverte par mot de passe (api/device/code), puis
// appaire (api/device/pair). Installation par le Wi-Fi de configuration :
// pas de mise à jour à l'appairage (ce Wi-Fi n'a pas internet, l'assistant
// met le Pi à jour d'office une fois sur le réseau de la maison) ; quand le Pi
// ne répond plus (il a fermé ce Wi-Fi), écran « Le Pi a rejoint le réseau de
// la maison ».

import 'package:flutter/material.dart';
import 'package:flutter_inappwebview/flutter_inappwebview.dart';

import 'actions.dart';
import 'api.dart';
import 'charte.dart';
import 'miseajour.dart';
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
    this.service,
    this.setup = false,
  });

  final Pi pi;

  /// Adresse ouverte : la console (`…/pi-appliance`) ou un service.
  final String base;

  /// Cookie de session à poser avant le chargement.
  final String? token;
  final String? title;

  /// Service ouvert (au lieu de la console) ; son adresse internet sert si
  /// celle de la maison ne répond pas.
  final Service? service;

  /// Installation d'un nouveau Pi, par son Wi-Fi de configuration : le
  /// téléphone le quitte en fermant l'écran.
  final bool setup;

  @override
  State<Console> createState() => _ConsoleState();
}

class _ConsoleState extends State<Console> {
  InAppWebViewController? _web;
  bool _ready = false;
  bool _triedInternet = false;
  double _progress = 0;
  Veille? _veille;

  /// Le Pi a fermé son Wi-Fi de configuration (installation seulement).
  bool _fin = false;

  String get _start => widget.service != null ? widget.base : '${widget.base}/';

  @override
  void initState() {
    super.initState();
    _prepare();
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

  /// Appaire le téléphone avec la session ouverte dans la vue web.
  Future<void> _pair() async {
    final cookie = await CookieManager.instance().getCookie(url: WebUri('${widget.base}/'), name: sessionCookie);
    if (!mounted) return;
    final token = cookie?.value as String?;
    if (token == null || token.isEmpty) {
      showError(context, ApiError('session'));
      return;
    }
    final session = await busy(context, 'Appairage du téléphone…', () async {
      final api = PiApi(widget.base);
      try {
        final hello = await api.hello();
        applyHello(widget.pi, hello);
        // Installation par le Wi-Fi de configuration : le Pi sera ensuite à
        // son adresse de la maison, <nom>.local.
        if (Uri.parse(widget.pi.local).host == Uri.parse(widget.base).host && !widget.pi.local.contains('.local')) {
          widget.pi.local = 'https://${hello.name}.local/pi-appliance';
        }
        final code = await api.deviceCode(token);
        return pairPi(widget.pi, widget.base, code.code, piId: code.piId);
      } finally {
        api.close();
      }
    });
    if (session == null || !mounted) return;
    await _putCookie(session.token);
    setState(() {});
    if (!mounted) return;
    showInfo(context, 'Téléphone appairé : la console s\'ouvrira désormais sans mot de passe.');
    // NE PAS proposer la mise à jour pendant l'installation : le Wi-Fi de configuration n'a pas internet.
    if (!widget.setup) await stepUpdate(context, widget.pi, widget.base, session.token);
    if (mounted) await _web?.reload();
  }

  @override
  Widget build(BuildContext context) {
    final console = widget.service == null;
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
            Expanded(child: Text(widget.title ?? widget.pi.name, overflow: TextOverflow.ellipsis)),
          ]),
          actions: [
            IconButton(tooltip: 'Recharger', icon: const Icon(Icons.refresh), onPressed: () => _web?.reload()),
            if (console && widget.pi.services.isNotEmpty)
              IconButton(tooltip: 'Services', icon: const Icon(Icons.apps), onPressed: () => showServices(context, widget.pi)),
          ],
          bottom: _progress < 1
              ? PreferredSize(preferredSize: const Size.fromHeight(2), child: LinearProgressIndicator(value: _progress))
              : null,
        ),
        body: _fin
            ? FinInstallation(
                paired: widget.pi.paired,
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
                ),
                onWebViewCreated: (controller) => _web = controller,
                onProgressChanged: (_, progress) => setState(() => _progress = progress / 100),
                // Certificat fait par le Pi lui-même : accepté pour les seules
                // adresses de la maison (api.dart, isHomeHost).
                onReceivedServerTrustAuthRequest: (_, challenge) async => ServerTrustAuthResponse(
                  action: isHomeHost(challenge.protectionSpace.host)
                      ? ServerTrustAuthResponseAction.PROCEED
                      : ServerTrustAuthResponseAction.CANCEL,
                ),
                onReceivedError: (controller, request, error) async {
                  final internet = widget.service?.internet;
                  if (request.isForMainFrame != true || internet == null || _triedInternet) return;
                  _triedInternet = true; // loin de la maison : adresse internet du service
                  await controller.loadUrl(urlRequest: URLRequest(url: WebUri(internet)));
                },
              ),
        bottomNavigationBar: console && !widget.pi.paired && !_fin
            ? SafeArea(
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(16, 10, 16, 14),
                  child: BoutonPrincipal(
                    onPressed: _pair,
                    icon: Icons.phonelink_lock,
                    label: 'Appairer ce téléphone',
                  ),
                ),
              )
            : null,
      ),
    );
  }
}

/// Le Pi a fermé son Wi-Fi de configuration : il est passé sur le réseau de
/// la maison. La suite de l'assistant se fait depuis « Mes Pi ».
class FinInstallation extends StatelessWidget {
  const FinInstallation({super.key, required this.paired, required this.onRetour, required this.onRester});

  /// Téléphone appairé : le Pi est déjà dans « Mes Pi ».
  final bool paired;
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
