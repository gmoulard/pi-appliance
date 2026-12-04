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

// Gestes communs aux écrans : ouvrir un Pi (connexion par la clé du téléphone
// s'il est appairé), appairer, désappairer, messages.

import 'dart:io';

import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import 'api.dart';
import 'charte.dart';
import 'console.dart';
import 'decouverte.dart';
import 'natif.dart';
import 'pi.dart';

String errorText(Object e) => switch (e) {
      ApiError() => e.text,
      NatifErreur(code: 'refuse') => 'Vous avez refusé la demande du téléphone.',
      NatifErreur(code: 'introuvable') => 'Aucun Wi-Fi de Pi à portée. Rapprochez-vous du Pi et attendez qu\'il ait fini de démarrer (2 à 3 minutes).',
      NatifErreur(code: 'indisponible') => 'Ce téléphone ne sait pas le faire. Rejoignez le Wi-Fi du Pi dans les réglages du téléphone, puis touchez « Wi-Fi du Pi rejoint dans les réglages ».',
      NatifErreur(code: 'cle') => 'La clé de ce téléphone est illisible. Désappairez-le, puis connectez-vous avec votre mot de passe : il sera appairé de nouveau.',
      NatifErreur() => e.message.isNotEmpty ? e.message : 'Le téléphone a refusé.',
      _ => 'Erreur inattendue : $e',
    };

void showError(BuildContext context, Object e) {
  ScaffoldMessenger.of(context)
    ..hideCurrentSnackBar()
    ..showSnackBar(SnackBar(content: Text(errorText(e)), duration: const Duration(seconds: 8)));
}

void showInfo(BuildContext context, String text) {
  ScaffoldMessenger.of(context)
    ..hideCurrentSnackBar()
    ..showSnackBar(SnackBar(content: Text(text)));
}

Future<bool> confirm(BuildContext context, String title, String text) async {
  final ok = await showDialog<bool>(
    context: context,
    builder: (context) => AlertDialog(
      title: Text(title),
      content: Text(text),
      actions: [
        TextButton(onPressed: () => Navigator.pop(context, false), child: const Text('Annuler')),
        FilledButton(onPressed: () => Navigator.pop(context, true), child: const Text('Continuer')),
      ],
    ),
  );
  return ok ?? false;
}

/// Exécute [work] derrière une fenêtre d'attente ; rend null en cas d'erreur,
/// déjà dite à la personne.
Future<T?> busy<T>(BuildContext context, String text, Future<T> Function() work) async {
  final navigator = Navigator.of(context, rootNavigator: true);
  showDialog<void>(
    context: context,
    barrierDismissible: false,
    builder: (_) => PopScope(
      canPop: false,
      child: AlertDialog(
        content: Row(children: [const CircularProgressIndicator(), const SizedBox(width: 20), Expanded(child: Text(text))]),
      ),
    ),
  );
  try {
    return await work();
  } catch (e) {
    if (context.mounted) showError(context, e);
    return null;
  } finally {
    navigator.pop();
  }
}

/// Adresse IP de la maison qu'on peut garder pour joindre le Pi : privée
/// (isHomeHost), ni locale au lien ni de bouclage, pas celle du Wi-Fi de
/// configuration.
bool keptLocalIp(String ip) {
  final address = InternetAddress.tryParse(ip);
  return address != null && !address.isLoopback && !address.isLinkLocal && ip != setupHost && isHomeHost(ip);
}

/// Met à jour [pi] d'après api/hello, reçu à l'adresse [base] : nom, version,
/// services, adresse sur internet, et les deux adresses de la maison (nom
/// `<nom>.local` et adresse IP).
void applyHello(Pi pi, Hello hello, {String? base}) {
  if (hello.name.isNotEmpty) pi.name = hello.name;
  pi.version = hello.version;
  pi.services = hello.services;
  if (hello.internet != null) pi.internet = hello.internet;
  for (final ip in [hello.localIp, if (base != null) Uri.tryParse(base)?.host]) {
    if (ip != null && keptLocalIp(ip)) pi.localIp = ip;
  }
  // Pi joint par une adresse IP (adresse tapée, Wi-Fi de configuration) ou
  // renommé : l'adresse de la maison devient son nom, <nom>.local. Sans
  // identifiant, l'adresse est la clé du Pi dans la liste : inchangée.
  final host = Uri.tryParse(pi.local)?.host ?? '';
  final byIp = InternetAddress.tryParse(host) != null;
  if (byIp && keptLocalIp(host)) pi.localIp = host;
  if (pi.id.isNotEmpty && hello.name.isNotEmpty && host != '${hello.name}.local' && (byIp || host.endsWith('.local'))) {
    pi.local = homeAddress(hello.name);
  }
}

/// Note l'adresse IP publique derrière le nom du Pi sur internet (pour
/// information, `internetIp`) ; rien si elle ne se trouve pas vite.
Future<void> noteInternetIp(Pi pi) async {
  final host = Uri.tryParse(pi.internet ?? '')?.host ?? '';
  if (host.isEmpty) return;
  try {
    final found = await InternetAddress.lookup(host).timeout(const Duration(seconds: 2));
    final ip = found.where((a) => a.type == InternetAddressType.IPv4).firstOrNull ?? found.firstOrNull;
    if (ip != null) pi.internetIp = ip.address;
  } catch (_) {
    // Pas de réponse du DNS : l'adresse gardée reste.
  }
}

/// Ouvre la console de [pi] : connexion par la clé du téléphone s'il est
/// appairé, sinon page de connexion par mot de passe.
Future<void> openPi(BuildContext context, Pi pi) async {
  final opened = await busy(context, 'Recherche de « ${pi.name} »…', () async {
    final reached = await reach(pi);
    if (reached == null) throw ApiError('reseau');
    final (base, hello) = reached;
    applyHello(pi, hello, base: base);
    await noteInternetIp(pi);
    Session? session;
    if (pi.paired && pi.id.isNotEmpty) {
      final api = PiApi(base);
      try {
        session = await api.login(pi.id);
        if (session.account.isNotEmpty) pi.account = session.account;
      } on ApiError catch (e) {
        if (e.reason != 'inconnu') rethrow;
        pi.paired = false; // retiré dans la console : mot de passe
        pi.account = null;
      } finally {
        api.close();
      }
    }
    await PiStore.put(pi, unpaired: !pi.paired);
    return (base, session);
  });
  if (opened == null || !context.mounted) return;
  final (base, session) = opened;
  if (!pi.paired) {
    showInfo(context, 'Connectez-vous avec votre mot de passe : le téléphone sera appairé, la console s\'ouvrira ensuite sans mot de passe.');
  }
  await Navigator.of(context).push(MaterialPageRoute<void>(
    builder: (_) => Console(pi: pi, base: base, token: session?.token),
  ));
}

/// Appaire le téléphone avec [code] à la console [base] de [pi] et l'enregistre.
Future<Session> pairPi(Pi pi, String base, String code, {String? piId}) async {
  final api = PiApi(base);
  try {
    final id = piId ?? pi.id;
    if (id.isEmpty) throw ApiError('refus', 0, 'Ce Pi n\'a pas d\'identifiant : l\'appairage n\'est pas possible.');
    final session = await api.pair(code, id);
    await PiStore.put(pi.copy(id: id, paired: true, account: session.account));
    pi
      ..paired = true
      ..account = session.account;
    return session;
  } finally {
    api.close();
  }
}

/// Retire l'appairage de ce téléphone auprès du Pi. [quiet] : sans message si
/// le Pi ne répond pas (retrait de la liste).
Future<void> unpair(BuildContext context, Pi pi, {bool quiet = false}) async {
  final done = await busy(context, 'Désappairage…', () async {
    final reached = await reach(pi);
    if (reached == null) {
      if (quiet) return true;
      throw ApiError('reseau');
    }
    final api = PiApi(reached.$1);
    try {
      await api.revoke(pi.id);
    } finally {
      api.close();
    }
    pi
      ..paired = false
      ..account = null;
    await PiStore.put(pi, unpaired: true);
    return true;
  });
  if (done == true && context.mounted && !quiet) showInfo(context, 'Ce téléphone n\'est plus appairé à « ${pi.name} ».');
}

// NE PAS ouvrir dans le navigateur la racine de l'adresse de la console : elle renvoie à /pi-appliance/ (adresse nue, pages d'erreur).
bool opensInBrowser(Uri uri, Uri console) {
  if (uri.scheme != 'http' && uri.scheme != 'https') return false;
  if (uri.path == '/pi-appliance' || uri.path.startsWith('/pi-appliance/')) return false;
  return uri.host != console.host || (uri.path != '' && uri.path != '/');
}

Future<void> openInBrowser(BuildContext context, String address) async {
  final uri = Uri.tryParse(address);
  var opened = false;
  try {
    opened = uri != null && await launchUrl(uri, mode: LaunchMode.externalApplication);
  } catch (_) {
    opened = false;
  }
  if (!opened && context.mounted) {
    showError(context, ApiError('autre', 0, "Le navigateur du téléphone n'a pas pu ouvrir $address."));
  }
}

Future<void> showServices(BuildContext context, Pi pi) async {
  await showModalBottomSheet<void>(
    context: context,
    builder: (sheet) => SafeArea(
      child: ListView(
        shrinkWrap: true,
        children: [
          const SizedBox(height: 8),
          ListTile(title: Text('Services de « ${pi.name} »', style: Theme.of(sheet).textTheme.titleLarge)),
          for (final s in pi.services)
            ListTile(
              leading: Tuile(icon: Icons.open_in_new, couleur: teinte(s.name).$1, size: 44),
              title: Text(s.name, style: const TextStyle(fontWeight: FontWeight.w700)),
              subtitle: Adresse(s.internet ?? s.address),
              onTap: () {
                Navigator.pop(sheet);
                openInBrowser(context, s.internet ?? s.address);
              },
            ),
        ],
      ),
    ),
  );
}
