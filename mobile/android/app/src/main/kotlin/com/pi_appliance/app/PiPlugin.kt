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

// Code natif Android de l'application (contrat : lib/natif.dart). Canal de
// méthodes « com.pi_appliance.app/pi », canal d'événements
// « com.pi_appliance.app/reseau ». NE PAS changer un nom ici sans changer
// lib/natif.dart et ios/Runner/AppDelegate.swift.

package com.pi_appliance.app

import android.content.Context
import android.content.Intent
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.net.wifi.WifiInfo
import android.net.wifi.WifiNetworkSpecifier
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.os.PatternMatcher
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.security.keystore.StrongBoxUnavailableException
import android.util.Base64
import io.flutter.embedding.engine.plugins.FlutterPlugin
import io.flutter.plugin.common.EventChannel
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel
import java.math.BigInteger
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.PrivateKey
import java.security.Signature
import java.security.interfaces.ECPublicKey
import java.security.spec.ECGenParameterSpec

class PiPlugin : FlutterPlugin, MethodChannel.MethodCallHandler, EventChannel.StreamHandler {
    private lateinit var context: Context
    private lateinit var connectivity: ConnectivityManager
    private lateinit var methods: MethodChannel
    private lateinit var events: EventChannel
    private val main = Handler(Looper.getMainLooper())

    /// Demande du Wi-Fi du Pi en cours (rendue par quitterWifiPi).
    private var piWifi: ConnectivityManager.NetworkCallback? = null
    private var watch: ConnectivityManager.NetworkCallback? = null

    override fun onAttachedToEngine(binding: FlutterPlugin.FlutterPluginBinding) {
        context = binding.applicationContext
        connectivity = context.getSystemService(Context.CONNECTIVITY_SERVICE) as ConnectivityManager
        methods = MethodChannel(binding.binaryMessenger, "com.pi_appliance.app/pi").also { it.setMethodCallHandler(this) }
        events = EventChannel(binding.binaryMessenger, "com.pi_appliance.app/reseau").also { it.setStreamHandler(this) }
    }

    override fun onDetachedFromEngine(binding: FlutterPlugin.FlutterPluginBinding) {
        methods.setMethodCallHandler(null)
        events.setStreamHandler(null)
        leaveWifi()
        onCancel(null)
    }

    override fun onMethodCall(call: MethodCall, result: MethodChannel.Result) {
        try {
            when (call.method) {
                "rejoindreWifiPi" -> joinWifi(call.argument<String>("ssid"), call.argument<String>("prefixe") ?: "pi-appliance", result)
                "quitterWifiPi" -> { leaveWifi(); result.success(null) }
                "lierWifi" -> result.success(bindWifi())
                "debutSuivi" -> {
                    val intent = Intent(context, SuiviService::class.java)
                        .putExtra(SuiviService.TITLE, call.argument<String>("titre") ?: "pi-appliance")
                        .putExtra(SuiviService.TEXT, call.argument<String>("texte") ?: "")
                    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) context.startForegroundService(intent) else context.startService(intent)
                    result.success(null)
                }
                "finSuivi" -> { context.stopService(Intent(context, SuiviService::class.java)); result.success(null) }
                "clePublique" -> {
                    val key = publicKey()
                    result.success(mapOf("x" to b64(fixed(key.w.affineX)), "y" to b64(fixed(key.w.affineY))))
                }
                "signer" -> result.success(b64(sign(call.argument<String>("message") ?: "")))
                "oublierCle" -> { keyStore().deleteEntry(ALIAS); result.success(null) }
                else -> result.notImplemented()
            }
        } catch (e: Exception) {
            result.error(if (call.method == "signer" || call.method == "clePublique") "cle" else "autre", e.message, null)
        }
    }

    // --- Wi-Fi de configuration du Pi -------------------------------------

    private fun joinWifi(ssid: String?, prefix: String, result: MethodChannel.Result) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) {
            result.error("indisponible", "Android 10 ou plus récent est nécessaire.", null)
            return
        }
        leaveWifi()
        val specifier = WifiNetworkSpecifier.Builder().apply {
            if (!ssid.isNullOrEmpty()) setSsid(ssid) else setSsidPattern(PatternMatcher(prefix, PatternMatcher.PATTERN_PREFIX))
        }.build()
        val request = NetworkRequest.Builder()
            .addTransportType(NetworkCapabilities.TRANSPORT_WIFI)
            .removeCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
            .setNetworkSpecifier(specifier)
            .build()
        var replied = false
        fun reply(block: () -> Unit) = main.post { if (!replied) { replied = true; block() } }
        val callback = object : ConnectivityManager.NetworkCallback() {
            override fun onAvailable(network: Network) {
                // Tout le trafic de l'application (Dart, vue web) passe par le Pi.
                connectivity.bindProcessToNetwork(network)
                val name = ssidOf(network) ?: ssid ?: prefix
                reply { result.success(name) }
            }

            override fun onUnavailable() {
                piWifi = null
                reply { result.error("introuvable", "Aucun Wi-Fi du Pi trouvé, ou demande refusée.", null) }
            }

            override fun onLost(network: Network) {
                connectivity.bindProcessToNetwork(null)
            }
        }
        piWifi = callback
        connectivity.requestNetwork(request, callback, 120_000)
    }

    // NE PAS retirer : sur un Wi-Fi sans internet rejoint dans les réglages, Android envoie le trafic par les données mobiles.
    @Suppress("DEPRECATION")
    private fun bindWifi(): Boolean {
        val wifi = connectivity.allNetworks.firstOrNull {
            connectivity.getNetworkCapabilities(it)?.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) == true
        } ?: return false
        return connectivity.bindProcessToNetwork(wifi)
    }

    private fun ssidOf(network: Network): String? {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.S) return null
        val info = connectivity.getNetworkCapabilities(network)?.transportInfo as? WifiInfo ?: return null
        return info.ssid?.trim('"')?.takeIf { it.isNotEmpty() && it != WifiManagerUnknownSsid }
    }

    private fun leaveWifi() {
        connectivity.bindProcessToNetwork(null)
        piWifi?.let { runCatching { connectivity.unregisterNetworkCallback(it) } }
        piWifi = null
    }

    // --- Réseau du téléphone --------------------------------------------

    override fun onListen(arguments: Any?, sink: EventChannel.EventSink) {
        onCancel(null)
        fun send(caps: NetworkCapabilities?) {
            val kind = when {
                caps == null -> "aucun"
                caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) -> "wifi"
                caps.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR) -> "mobile"
                else -> "autre"
            }
            main.post { sink.success(kind) }
        }
        send(connectivity.activeNetwork?.let { connectivity.getNetworkCapabilities(it) })
        val callback = object : ConnectivityManager.NetworkCallback() {
            override fun onCapabilitiesChanged(network: Network, caps: NetworkCapabilities) = send(caps)
            override fun onLost(network: Network) = send(null)
        }
        watch = callback
        connectivity.registerDefaultNetworkCallback(callback)
    }

    override fun onCancel(arguments: Any?) {
        watch?.let { runCatching { connectivity.unregisterNetworkCallback(it) } }
        watch = null
    }

    // --- Clé du téléphone (Android Keystore) ------------------------------

    private fun keyStore(): KeyStore = KeyStore.getInstance(KEYSTORE).apply { load(null) }

    private fun generate(strongBox: Boolean) {
        val spec = KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_SIGN)
            .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
            .setDigests(KeyProperties.DIGEST_SHA256)
            .apply { if (strongBox && Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) setIsStrongBoxBacked(true) }
            .build()
        KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC, KEYSTORE).apply { initialize(spec) }.generateKeyPair()
    }

    private fun publicKey(): ECPublicKey {
        val store = keyStore()
        if (!store.containsAlias(ALIAS)) {
            try {
                generate(strongBox = true) // puce de sécurité séparée, si le téléphone en a une
            } catch (e: StrongBoxUnavailableException) {
                generate(strongBox = false)
            }
        }
        return store.getCertificate(ALIAS).publicKey as ECPublicKey
    }

    /// Signature r‖s sur 64 octets, comme WebCrypto (auth.verifyDevice).
    private fun sign(message: String): ByteArray {
        publicKey() // crée la clé au besoin
        val key = keyStore().getKey(ALIAS, null) as PrivateKey
        val der = Signature.getInstance("SHA256withECDSA").run {
            initSign(key)
            update(message.toByteArray(Charsets.UTF_8))
            sign()
        }
        return derToRaw(der)
    }

    companion object {
        private const val KEYSTORE = "AndroidKeyStore"
        private const val ALIAS = "pi-appliance"
        private const val WifiManagerUnknownSsid = "<unknown ssid>"

        fun b64(bytes: ByteArray): String = Base64.encodeToString(bytes, Base64.URL_SAFE or Base64.NO_PADDING or Base64.NO_WRAP)

        /// Entier sur 32 octets exactement (coordonnée ou moitié de signature).
        fun fixed(n: BigInteger): ByteArray = fixed(n.toByteArray())

        fun fixed(bytes: ByteArray): ByteArray {
            var start = 0
            while (start < bytes.size - 1 && bytes[start] == 0.toByte()) start++
            val trimmed = bytes.copyOfRange(start, bytes.size)
            require(trimmed.size <= 32) { "entier trop long" }
            return ByteArray(32 - trimmed.size) + trimmed
        }

        /// SEQUENCE { INTEGER r, INTEGER s } (DER) vers r‖s.
        fun derToRaw(der: ByteArray): ByteArray {
            var i = 0
            fun length(): Int {
                val first = der[i++].toInt() and 0xff
                if (first < 0x80) return first
                var n = 0
                repeat(first and 0x7f) { n = (n shl 8) or (der[i++].toInt() and 0xff) }
                return n
            }
            fun integer(): ByteArray {
                require(der[i++] == 0x02.toByte()) { "signature mal formée" }
                val n = length()
                return der.copyOfRange(i, i + n).also { i += n }
            }
            require(der[i++] == 0x30.toByte()) { "signature mal formée" }
            length()
            return fixed(integer()) + fixed(integer())
        }
    }
}
