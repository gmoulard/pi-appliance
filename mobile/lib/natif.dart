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

// Contrat entre Dart et le code natif (Kotlin : android/app/src/main/kotlin/
// com/pi_appliance/app/PiPlugin.kt ; Swift : classe PiPlugin de
// ios/Runner/AppDelegate.swift).
// Canal de méthodes « com.pi_appliance.app/pi », canal d'événements
// « com.pi_appliance.app/reseau ». NE PAS changer un nom ici sans changer les
// deux côtés natifs.

import 'package:flutter/services.dart';

/// Erreur du code natif ; [code] : refuse (la personne a refusé la
/// demande du système), introuvable (aucun Wi-Fi du Pi à portée),
/// indisponible (téléphone ou système trop ancien), delai, cle, autre.
class NatifErreur implements Exception {
  NatifErreur(this.code, this.message);
  final String code;
  final String message;
  @override
  String toString() => 'NatifErreur($code) : $message';
}

/// Clé publique P-256 du téléphone, coordonnées en base64url sans « = ».
class ClePublique {
  const ClePublique(this.x, this.y);
  final String x;
  final String y;

  /// JWK attendue par le Pi (auth.parseDeviceKey).
  String get jwk => '{"kty":"EC","crv":"P-256","x":"$x","y":"$y"}';
}

class Natif {
  static const _methodes = MethodChannel('com.pi_appliance.app/pi');
  static const _reseau = EventChannel('com.pi_appliance.app/reseau');

  static Future<T?> _appel<T>(String methode, [Map<String, Object?>? args]) async {
    try {
      return await _methodes.invokeMethod<T>(methode, args);
    } on PlatformException catch (e) {
      throw NatifErreur(e.code, e.message ?? '');
    } on MissingPluginException {
      throw NatifErreur('indisponible', 'Fonction absente sur ce téléphone.');
    }
  }

  /// Fait rejoindre au téléphone le Wi-Fi de configuration du Pi : [ssid]
  /// exact s'il est connu (Pi déjà installé, Wi-Fi au nom du Pi), sinon le
  /// premier Wi-Fi dont le nom commence par [prefixe]. Le système demande
  /// confirmation. Android : WifiNetworkSpecifier, puis le trafic de
  /// l'application passe par ce Wi-Fi (bindProcessToNetwork) ; iPhone :
  /// NEHotspotConfiguration (joinOnce). Rend le nom du Wi-Fi rejoint.
  static Future<String> rejoindreWifiPi({String? ssid, String prefixe = 'pi-appliance'}) async {
    final nom = await _appel<String>('rejoindreWifiPi', {'ssid': ssid, 'prefixe': prefixe});
    return nom ?? ssid ?? prefixe;
  }

  /// Rend le téléphone à son Wi-Fi habituel (libère la demande Android,
  /// retire la configuration iPhone). Sans effet si rien n'était rejoint.
  static Future<void> quitterWifiPi() => _appel<void>('quitterWifiPi');

  /// Wi-Fi du Pi rejoint dans les réglages du téléphone : Android, le trafic
  /// de l'application passe par le Wi-Fi (bindProcessToNetwork ; rend false
  /// sans Wi-Fi) ; iPhone, rien à faire, rend true. [quitterWifiPi] défait.
  static Future<bool> lierWifi() async => await _appel<bool>('lierWifi') ?? false;

  /// Suivi en arrière-plan : Android, service au premier plan avec une
  /// notification permanente [titre] / [texte] ; iPhone, temps d'exécution
  /// en arrière-plan demandé au système (quelques dizaines de secondes).
  static Future<void> debutSuivi(String titre, String texte) =>
      _appel<void>('debutSuivi', {'titre': titre, 'texte': texte});

  static Future<void> finSuivi() => _appel<void>('finSuivi');

  /// Clé du téléphone, créée au premier appel : Android Keystore (matériel
  /// si possible), iPhone Secure Enclave (Keychain sur le simulateur). La clé
  /// secrète n'est jamais exportable.
  static Future<ClePublique> clePublique() async {
    final m = await _appel<Map<Object?, Object?>>('clePublique');
    if (m == null) throw NatifErreur('cle', 'Clé du téléphone illisible.');
    return ClePublique(m['x'] as String, m['y'] as String);
  }

  /// Signature ECDSA P-256 / SHA-256 de [message] (UTF-8), r‖s sur 64 octets
  /// en base64url sans « = » (format attendu par auth.verifyDevice).
  static Future<String> signer(String message) async {
    final s = await _appel<String>('signer', {'message': message});
    if (s == null) throw NatifErreur('cle', 'Signature impossible.');
    return s;
  }

  /// Efface la clé du téléphone (tous les appairages deviennent inutiles).
  static Future<void> oublierCle() => _appel<void>('oublierCle');

  /// Réseau du téléphone à chaque changement : « wifi », « mobile »,
  /// « aucun » ou « autre ». Le premier événement donne l'état actuel.
  static Stream<String> get reseau =>
      _reseau.receiveBroadcastStream().map((e) => e is String ? e : 'autre');
}

/// Liens d'application (TODO-5.31) : `https://www.pi-appliance.com/app/…`
/// ouvert par le système dans l'application (Android : intent-filter
/// `autoVerify` et `docs/.well-known/assetlinks.json` ; MainActivity.kt).
/// Canal de méthodes « com.pi_appliance.app/lien » : `lienInitial` (Dart vers
/// natif : lien qui a lancé l'application, rendu une seule fois) et `lien`
/// (natif vers Dart : lien reçu, application déjà ouverte). NE PAS changer un
/// nom ici sans changer MainActivity.kt.
class Liens {
  static const _canal = MethodChannel('com.pi_appliance.app/lien');

  /// Appelle [recu] pour le lien qui a lancé l'application, puis pour chaque
  /// lien reçu ensuite, texte entier (`https://…/app/#add?…`). Sans code
  /// natif (iPhone pour l'instant, tests) : rien.
  static Future<void> ecouter(void Function(String lien) recu) async {
    _canal.setMethodCallHandler((call) async {
      if (call.method == 'lien' && call.arguments is String) recu(call.arguments as String);
    });
    try {
      final premier = await _canal.invokeMethod<String>('lienInitial');
      if (premier != null && premier.isNotEmpty) recu(premier);
    } on MissingPluginException {
      // Pas de liens d'application sur ce système.
    } on PlatformException {
      // Idem.
    }
  }
}
