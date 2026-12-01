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

// Code natif iPhone de l'application (contrat : lib/natif.dart), dans ce
// fichier déjà connu du projet Xcode (un fichier de plus demanderait de
// modifier Runner.xcodeproj). Canal de méthodes « com.pi_appliance.app/pi »,
// canal d'événements « com.pi_appliance.app/reseau ». NE PAS changer un nom
// ici sans changer lib/natif.dart et PiPlugin.kt (Android).

import Flutter
import Network
import NetworkExtension
import Security
import UIKit

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)
    if let registrar = engineBridge.pluginRegistry.registrar(forPlugin: "PiPlugin") {
      PiPlugin.register(with: registrar)
    }
  }
}

class PiPlugin: NSObject, FlutterPlugin, FlutterStreamHandler {
  private static let keyTag = "com.pi_appliance.app.cle".data(using: .utf8)!

  /// Wi-Fi du Pi configuré par l'application (retiré par quitterWifiPi).
  private var joinedSsid: String?
  private var backgroundTask: UIBackgroundTaskIdentifier = .invalid
  private var monitor: NWPathMonitor?

  static func register(with registrar: FlutterPluginRegistrar) {
    let plugin = PiPlugin()
    let methods = FlutterMethodChannel(name: "com.pi_appliance.app/pi", binaryMessenger: registrar.messenger())
    registrar.addMethodCallDelegate(plugin, channel: methods)
    FlutterEventChannel(name: "com.pi_appliance.app/reseau", binaryMessenger: registrar.messenger())
      .setStreamHandler(plugin)
  }

  func handle(_ call: FlutterMethodCall, result: @escaping FlutterResult) {
    let args = call.arguments as? [String: Any] ?? [:]
    switch call.method {
    case "rejoindreWifiPi":
      joinWifi(ssid: args["ssid"] as? String, prefix: args["prefixe"] as? String ?? "pi-appliance", result: result)
    case "quitterWifiPi":
      if let ssid = joinedSsid { NEHotspotConfigurationManager.shared.removeConfiguration(forSSID: ssid) }
      joinedSsid = nil
      result(nil)
    case "lierWifi":
      result(true)
    case "debutSuivi":
      // Quelques dizaines de secondes en arrière-plan, accordées par le système.
      if backgroundTask == .invalid {
        backgroundTask = UIApplication.shared.beginBackgroundTask(withName: "pi-appliance") { [weak self] in
          self?.endBackground()
        }
      }
      result(nil)
    case "finSuivi":
      endBackground()
      result(nil)
    case "clePublique":
      do {
        let (x, y) = try publicKey()
        result(["x": x, "y": y])
      } catch {
        result(FlutterError(code: "cle", message: error.localizedDescription, details: nil))
      }
    case "signer":
      do {
        result(try sign(args["message"] as? String ?? ""))
      } catch {
        result(FlutterError(code: "cle", message: error.localizedDescription, details: nil))
      }
    case "oublierCle":
      SecItemDelete(keyQuery() as CFDictionary)
      result(nil)
    default:
      result(FlutterMethodNotImplemented)
    }
  }

  private func endBackground() {
    if backgroundTask != .invalid {
      UIApplication.shared.endBackgroundTask(backgroundTask)
      backgroundTask = .invalid
    }
  }

  // MARK: Wi-Fi de configuration du Pi

  private func joinWifi(ssid: String?, prefix: String, result: @escaping FlutterResult) {
    let configuration: NEHotspotConfiguration
    if let ssid = ssid, !ssid.isEmpty {
      configuration = NEHotspotConfiguration(ssid: ssid)
    } else {
      configuration = NEHotspotConfiguration(ssidPrefix: prefix)
    }
    configuration.joinOnce = true
    NEHotspotConfigurationManager.shared.apply(configuration) { error in
      if let error = error as NSError?, error.domain == NEHotspotConfigurationErrorDomain {
        switch NEHotspotConfigurationError(rawValue: error.code) {
        case .alreadyAssociated:
          break
        case .userDenied:
          result(FlutterError(code: "refuse", message: error.localizedDescription, details: nil))
          return
        default:
          result(FlutterError(code: "introuvable", message: error.localizedDescription, details: nil))
          return
        }
      } else if let error = error {
        result(FlutterError(code: "autre", message: error.localizedDescription, details: nil))
        return
      }
      // iOS répond parfois sans erreur alors qu'aucun Wi-Fi n'a été rejoint :
      // vérifier le Wi-Fi actuel.
      NEHotspotNetwork.fetchCurrent { network in
        DispatchQueue.main.async {
          guard let current = network?.ssid,
                current == ssid || (ssid == nil && current.hasPrefix(prefix)) else {
            result(FlutterError(code: "introuvable", message: "Aucun Wi-Fi du Pi rejoint.", details: nil))
            return
          }
          self.joinedSsid = current
          result(current)
        }
      }
    }
  }

  // MARK: Réseau du téléphone

  func onListen(withArguments arguments: Any?, eventSink events: @escaping FlutterEventSink) -> FlutterError? {
    let monitor = NWPathMonitor()
    monitor.pathUpdateHandler = { path in
      let kind: String
      if path.status != .satisfied && !path.usesInterfaceType(.wifi) {
        kind = "aucun"
      } else if path.usesInterfaceType(.wifi) {
        kind = "wifi"
      } else if path.usesInterfaceType(.cellular) {
        kind = "mobile"
      } else {
        kind = "autre"
      }
      DispatchQueue.main.async { events(kind) }
    }
    monitor.start(queue: DispatchQueue(label: "com.pi_appliance.app.reseau"))
    self.monitor = monitor
    return nil
  }

  func onCancel(withArguments arguments: Any?) -> FlutterError? {
    monitor?.cancel()
    monitor = nil
    return nil
  }

  // MARK: Clé du téléphone (Secure Enclave)

  private func keyQuery() -> [String: Any] {
    [
      kSecClass as String: kSecClassKey,
      kSecAttrApplicationTag as String: PiPlugin.keyTag,
      kSecAttrKeyType as String: kSecAttrKeyTypeECSECPrimeRandom,
    ]
  }

  private func privateKey() throws -> SecKey {
    var query = keyQuery()
    query[kSecReturnRef as String] = true
    var item: CFTypeRef?
    if SecItemCopyMatching(query as CFDictionary, &item) == errSecSuccess, let found = item {
      return found as! SecKey
    }
    var attributes: [String: Any] = [
      kSecAttrKeyType as String: kSecAttrKeyTypeECSECPrimeRandom,
      kSecAttrKeySizeInBits as String: 256,
    ]
    var privateAttributes: [String: Any] = [
      kSecAttrIsPermanent as String: true,
      kSecAttrApplicationTag as String: PiPlugin.keyTag,
    ]
    #if !targetEnvironment(simulator)
    // Secure Enclave : la clé secrète ne quitte jamais la puce.
    attributes[kSecAttrTokenID as String] = kSecAttrTokenIDSecureEnclave
    if let access = SecAccessControlCreateWithFlags(
      nil, kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly, .privateKeyUsage, nil) {
      privateAttributes[kSecAttrAccessControl as String] = access
    }
    #else
    privateAttributes[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
    #endif
    attributes[kSecPrivateKeyAttrs as String] = privateAttributes
    var error: Unmanaged<CFError>?
    guard let key = SecKeyCreateRandomKey(attributes as CFDictionary, &error) else {
      throw error!.takeRetainedValue() as Error
    }
    return key
  }

  /// Coordonnées x et y de la clé publique, en base64url sans « = ».
  private func publicKey() throws -> (String, String) {
    guard let pub = SecKeyCopyPublicKey(try privateKey()) else { throw PiError.key }
    var error: Unmanaged<CFError>?
    guard let data = SecKeyCopyExternalRepresentation(pub, &error) as Data?, data.count == 65 else {
      throw PiError.key
    }
    // 04 ‖ x ‖ y
    return (PiPlugin.b64(data.subdata(in: 1..<33)), PiPlugin.b64(data.subdata(in: 33..<65)))
  }

  /// Signature r‖s sur 64 octets, comme WebCrypto (auth.verifyDevice).
  private func sign(_ message: String) throws -> String {
    var error: Unmanaged<CFError>?
    guard let der = SecKeyCreateSignature(
      try privateKey(), .ecdsaSignatureMessageX962SHA256, Data(message.utf8) as CFData, &error) as Data? else {
      throw error!.takeRetainedValue() as Error
    }
    return PiPlugin.b64(try PiPlugin.derToRaw(der))
  }

  enum PiError: Error { case key, signature }

  static func b64(_ data: Data) -> String {
    data.base64EncodedString()
      .replacingOccurrences(of: "+", with: "-")
      .replacingOccurrences(of: "/", with: "_")
      .replacingOccurrences(of: "=", with: "")
  }

  /// SEQUENCE { INTEGER r, INTEGER s } (DER) vers r‖s.
  static func derToRaw(_ der: Data) throws -> Data {
    let bytes = [UInt8](der)
    var i = 0
    func length() throws -> Int {
      guard i < bytes.count else { throw PiError.signature }
      let first = Int(bytes[i]); i += 1
      if first < 0x80 { return first }
      var n = 0
      for _ in 0..<(first & 0x7f) {
        guard i < bytes.count else { throw PiError.signature }
        n = (n << 8) | Int(bytes[i]); i += 1
      }
      return n
    }
    func integer() throws -> Data {
      guard i < bytes.count, bytes[i] == 0x02 else { throw PiError.signature }
      i += 1
      let n = try length()
      guard i + n <= bytes.count else { throw PiError.signature }
      var value = Array(bytes[i..<(i + n)]); i += n
      while value.count > 1 && value[0] == 0 { value.removeFirst() }
      guard value.count <= 32 else { throw PiError.signature }
      return Data(repeating: 0, count: 32 - value.count) + Data(value)
    }
    guard !bytes.isEmpty, bytes[0] == 0x30 else { throw PiError.signature }
    i = 1
    _ = try length()
    return try integer() + integer()
  }
}
