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

package com.pi_appliance.app

import android.content.Intent
import android.os.Bundle
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    // Liens d'application (TODO-5.31, AndroidManifest.xml) : canal
    // « com.pi_appliance.app/lien » (contrat : classe Liens de lib/natif.dart).
    // NE PAS changer un nom ici sans changer lib/natif.dart.
    private var liens: MethodChannel? = null

    /// Lien qui a lancé l'application, rendu une seule fois à Dart.
    private var premier: String? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        // Pas après une recréation de l'activité : le lien a déjà été pris.
        if (savedInstanceState == null) premier = lien(intent)
        super.onCreate(savedInstanceState)
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        flutterEngine.plugins.add(PiPlugin())
        liens = MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "com.pi_appliance.app/lien").also {
            it.setMethodCallHandler { call, result ->
                if (call.method == "lienInitial") {
                    result.success(premier)
                    premier = null
                } else {
                    result.notImplemented()
                }
            }
        }
    }

    // Application déjà ouverte (launchMode singleTop) : lien passé à Dart.
    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        lien(intent)?.let { liens?.invokeMethod("lien", it) }
    }

    /// Adresse entière, « #add?… » compris, sans décodage (dataString).
    private fun lien(intent: Intent?): String? =
        if (intent?.action == Intent.ACTION_VIEW) intent.dataString else null
}
