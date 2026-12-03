# Application installée pi-appliance (Android, iPhone)

Application Flutter de pi-appliance (TODO-5.31, spécification 5.2 et 8.1). Elle **remplace** l'application web du dépôt `gmoulard/pi-appliance-pwa` (TODO-5.16, abandonnée le 2026-11-30), dont elle reprend les identifiants : `com.pi_appliance.app` sur Android (même clé de signature, variables `ANDROID_KEYSTORE_FICHIER`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD` ; sans elles, clé de débogage) et `com.pi-appliance.app` sur iPhone. Elle fait ce que la page web ne pouvait pas faire :

- **installer un nouveau Pi** : le téléphone rejoint lui-même le Wi-Fi de configuration `pi-appliance-…`, sans passer par les réglages, puis ouvre l'assistant de la console (`https://10.42.0.1/pi-appliance/`) ; à défaut, Wi-Fi rejoint dans les réglages du téléphone, puis bouton « Wi-Fi du Pi rejoint dans les réglages » (Android : trafic de l'application forcé sur le Wi-Fi) ; quand le Pi ferme ce Wi-Fi pour passer sur le réseau de la maison, l'application le voit (il ne répond plus) et propose « Revenir à Mes Pi » ;
- **ajouter un Pi déjà installé** : code QR de la carte « Application mobile » de « Mon Pi » (le téléphone est aussi appairé), recherche sur le réseau de la maison (mDNS `_https._tcp`, `path=/pi-appliance/`), ou adresse tapée ;
- **ouvrir la console sans mot de passe** une fois le téléphone appairé : clé P-256 gardée par le téléphone (Android Keystore, Secure Enclave de l'iPhone), messages signés envoyés à `api/device/login` ;
- **« Appairer ce téléphone »** après une connexion par mot de passe dans la console (par exemple juste après la création du compte au premier démarrage) : code demandé à `api/device/code`, puis `api/device/pair` ; depuis internet, seulement pour un compte avec double authentification ;
- **Services** ouverts dans le navigateur du téléphone (`openInBrowser` de `lib/actions.dart`), comme les liens de la console vers une page qui n'est pas la console (`opensInBrowser`) ;
- **mettre le Pi à jour**, dernière étape de chaque appairage (bouton « Appairer ce téléphone » ou code QR), sauf pendant l'installation (Wi-Fi de configuration sans internet : l'assistant de la console s'en charge une fois à la maison) : le Pi cherche tout de suite la dernière version de pi-appliance sur son canal (`api/updates/check`, puis `api/updates` jusqu'à la fin de la recherche) ; s'il y en a une plus récente qu'il sait installer, « Mettre à jour vers vX.Y.Z » la lance (`api/updates/appliance`) et l'écran suit le téléchargement, l'installation et le redémarrage de la console jusqu'à ce qu'`api/health` rende la nouvelle version (comme l'assistant de la console) ; une installation déjà en cours (assistant du premier démarrage) est suivie au lieu d'être relancée ; « Plus tard », compte qui n'est pas administrateur, pas d'internet, version à flasher : l'étape se passe, la mise à jour reste dans « Mon Pi ».

## Charte graphique

Celle du site et de la console ([docs/charte-graphique.md](../docs/charte-graphique.md)), dans `lib/charte.dart` : couleurs (framboise, aubergine, rose pâle…), symbole « La maison » dessiné par l'application (pas de bibliothèque SVG) suivi du nom « **pi**-appliance », bandeaux framboise, cartes blanches à ombre pleine, boutons en pilule (principal framboise à ombre pleine qui s'enfonce, secondaire rose clair), teinte de chaque Pi tirée de son identifiant comme `tint` de la console, étapes numérotées comme le site. Pas de thème sombre. Icône : le symbole sur fond rose pâle (Android : icônes `mipmap-*` et icône adaptative `mipmap-anydpi-v26`, premier plan `drawable-*/ic_launcher_foreground.png` ; iPhone : `AppIcon.appiconset`), faite depuis `docs/logo/framboise/favicon.svg` avec `rsvg-convert` ; écran de lancement Android rose pâle avec le symbole.

## Fichiers

| Fichier | Rôle |
|---------|------|
| `lib/main.dart` | Liste des Pi (« Mes Pi ») |
| `lib/ajout.dart` | Ajouter un Pi : en tête « Installer un nouveau Pi », puis code QR, recherche, adresse tapée |
| `lib/nouveau.dart` | Installer un nouveau Pi par son Wi-Fi de configuration |
| `lib/console.dart` | Console (ou service) dans une vue web, cookie de session posé, bouton « Appairer ce téléphone » |
| `lib/veille.dart` | Fin de l'installation : le Pi ne répond plus sur son Wi-Fi de configuration |
| `lib/miseajour.dart` | Dernière étape de l'appairage : mise à jour de pi-appliance sur le Pi |
| `lib/charte.dart` | Charte graphique : couleurs, thème, symbole, boutons, cartes, bandeaux |
| `lib/actions.dart` | Ouvrir, appairer, désappairer, messages |
| `lib/api.dart` | Demandes à la console (`api/hello`, `api/device/…`, `api/health`, `api/updates…`), en-tête `X-Pi-Appliance` |
| `lib/decouverte.dart` | Recherche mDNS, adresse qui répond (maison, maison par IP, internet) |
| `lib/pi.dart` | Pi gardés sur le téléphone, lien d'ajout `#add?…` |
| `lib/natif.dart` | Contrat avec le code natif |
| `android/app/src/main/kotlin/com/pi_appliance/app/PiPlugin.kt` | Wi-Fi du Pi (`WifiNetworkSpecifier`), clé (Keystore), réseau |
| `android/app/src/main/kotlin/com/pi_appliance/app/SuiviService.kt` | Service au premier plan pendant l'installation |
| `ios/Runner/AppDelegate.swift` | Classe `PiPlugin` : Wi-Fi du Pi (`NEHotspotConfiguration`), clé (Secure Enclave), réseau |
| `ios/Runner/Runner.entitlements` | Capacités « Hotspot Configuration » et « Access Wi-Fi Information » |

## Certificat du Pi

À la maison, le Pi présente un certificat qu'il a fait lui-même (spécification 8.4). L'application l'accepte **pour les adresses de la maison seulement** (`isHomeHost` de `lib/api.dart` : `.local`, adresses privées et locales), dans ses demandes comme dans la vue web ; sur internet, le certificat est vérifié normalement.

## Workflow « Application mobile »

`.github/workflows/mobile.yml`, à chaque changement de `mobile/` et à la demande : tests, APK d'essai (artefact `pi-appliance-<version>-build<numéro>-android`), APK et AAB signés si les secrets `ANDROID_KEYSTORE`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD` sont posés (les mêmes que dans pi-appliance-pwa), IPA non signée faite sur macOS (iOS 16 au moins, comme l'ancienne application : `NEHotspotNetwork.fetchCurrent` demande iOS 14) (artefact `pi-appliance-<version>-build<numéro>-iphone`). Numéro de build : variable `MOBILE_NUMERO_DEPART` du dépôt (1000 par défaut) plus le numéro d'exécution, au-dessus de ceux de l'ancienne application. Version (`pubspec.yaml`) et numéro de build passés à l'application (`--dart-define=VERSION_APPLI`, `BUILD_APPLI`, `lib/version.dart`) : bouton « i » de « Mes Pi ».

**Publication** (sur `main` ou `master` seulement) : `pi-appliance-<version>-build<numéro>.apk` (signé par la clé de publication, jamais celui de la clé de débogage), `pi-appliance-<version>-build<numéro>-non-signe.ipa` et `SHA256SUMS` joints à la version GitHub `application-mobile` ; version lue dans `pubspec.yaml`, numéro de build du workflow (demande de l'utilisateur du 2026-12-03). Les fichiers d'un build précédent en sont retirés. La page <https://www.pi-appliance.com/app/> (`docs/app/index.md`) lit les noms du moment sur l'API de GitHub ; sans réponse, ses liens mènent à la version `application-mobile`. Pas de Play Store ni d'App Store (décision de l'utilisateur du 2026-11-30). Cette version est une préversion jamais marquée « dernière version », d'étiquette non numérotée : les consoles ne la proposent pas en mise à jour.

## Construire et tester sans installer Flutter

Avec Docker (image `ghcr.io/cirruslabs/flutter:stable`, Flutter 3.44, Android SDK compris), depuis la racine du dépôt :

```sh
docker run --rm -v "$PWD/mobile:/app" -v pi-gradle:/root/.gradle -w /app ghcr.io/cirruslabs/flutter:stable \
  sh -c 'flutter pub get && flutter analyze && flutter test && flutter build apk --debug'
```

Gradle limité à 3 Go si la machine manque de mémoire : ajouter `-Porg.gradle.jvmargs="-Xmx3G -XX:MaxMetaspaceSize=1G"` à `flutter build apk`. L'APK est dans `mobile/build/app/outputs/flutter-apk/app-debug.apk`. L'iPhone demande un Mac avec Xcode (`flutter build ios`).

**Android Gradle 8.13** (`android/settings.gradle.kts`) au lieu du 9.0.1 du modèle de Flutter 3.44 : `flutter_inappwebview_android` 1.1.3, sa dernière version, est refusé par Android Gradle 9 (`proguard-android.txt`). Revenir au 9 quand une version du module le permet.

## Reste à faire

Voir TODO-5.31 dans [docs/todo/TODO.md](../docs/todo/TODO.md) : essai sur un vrai Pi avec un téléphone Android et un iPhone, langues de la console, ouverture du lien `https://www.pi-appliance.com/app/#add?…` par l'application.
