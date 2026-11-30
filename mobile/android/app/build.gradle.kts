plugins {
    id("com.android.application")
    // The Flutter Gradle Plugin must be applied after the Android and Kotlin Gradle plugins.
    id("dev.flutter.flutter-gradle-plugin")
}

android {
    namespace = "com.pi_appliance.app"
    compileSdk = flutter.compileSdkVersion
    ndkVersion = flutter.ndkVersion

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    defaultConfig {
        // TODO: Specify your own unique Application ID (https://developer.android.com/studio/build/application-id.html).
        applicationId = "com.pi_appliance.app"
        // You can update the following values to match your application needs.
        // For more information, see: https://flutter.dev/to/review-gradle-config.
        minSdk = flutter.minSdkVersion
        targetSdk = flutter.targetSdkVersion
        versionCode = flutter.versionCode
        versionName = flutter.versionName
    }

    // Signature de la version publiée : clé créée le 2026-11-30 (TODO-5.31 ;
    // l'ancienne application de pi-appliance-pwa, 1.x, n'a eu que des APK
    // d'essai signés par une clé de débogage : à désinstaller avant celle-ci).
    // Secrets ANDROID_KEYSTORE… du workflow « Application mobile », le
    // fichier .jks décodé dans ANDROID_KEYSTORE_FICHIER. Sans elles : clé de
    // débogage, jamais publiée (le workflow échoue sur main et master).
    val keystore = System.getenv("ANDROID_KEYSTORE_FICHIER")
    signingConfigs {
        if (keystore != null) {
            create("publication") {
                storeFile = file(keystore)
                storePassword = System.getenv("ANDROID_KEYSTORE_PASSWORD")
                keyAlias = System.getenv("ANDROID_KEY_ALIAS")
                keyPassword = System.getenv("ANDROID_KEY_PASSWORD")
                // Signatures v1 (JAR), v2 et v3, même clé : certains
                // installateurs de fabricants refusent un APK en v2 seule
                // (TODO-5.32). Contrôlées par le workflow (apksigner).
                enableV1Signing = true
                enableV2Signing = true
                enableV3Signing = true
            }
        }
    }

    buildTypes {
        release {
            signingConfig = signingConfigs.getByName(if (keystore != null) "publication" else "debug")
        }
    }
}

kotlin {
    compilerOptions {
        jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17
    }
}

flutter {
    source = "../.."
}
