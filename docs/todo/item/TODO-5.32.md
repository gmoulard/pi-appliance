# TODO-5.32 — APK 2.0.0 de la page `/app/` impossible à installer sur Android (« Un problème est survenu avec le fichier », signalé par l'utilisateur le 2026-11-30)

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-6
- **Dépend de** : TODO-5.31

## Objectif

APK 2.0.0 de la page `/app/` impossible à installer sur Android (« Un problème est survenu avec le fichier », signalé par l'utilisateur le 2026-11-30). Analyse du fichier publié (build 1015, commit 66802f2, SHA-256 `f56d9bea…93f8`, 68 878 844 octets, identique à `SHA256SUMS`) : fichier complet et sain, `apksigner verify` réussi (signature v2, clé de publication `BD:AD:0A:9D…`), `com.pi_appliance.app` 2.0.0, minSdk 24 (Android 7.0), bibliothèques alignées, pas de `testOnly` : l'APK lui-même n'est pas en cause. Causes restantes, côté téléphone : téléchargement incomplet (66 Mo), Android plus ancien que la 7.0, ou APK d'essai de l'ancienne application installé (pi-appliance-pwa 1.6, même identifiant `com.pi_appliance.app`, signé par une clé de débogage `EB:B0:E1:8B…` : Android refuse de le remplacer par un APK d'une autre clé). Fait : workflow « Application mobile » qui contrôle l'APK signé avant de le livrer (`unzip -t`, `apksigner` : signature v2 par la clé d'empreinte `ANDROID_EMPREINTE`, `aapt2` : identifiant et minSdk 24 au plus), échoue sur `main`/`master` sans les quatre secrets `ANDROID_KEYSTORE…` au lieu de publier l'APK de débogage, et relit les fichiers publiés contre `SHA256SUMS` ; page `/app/` : Android 7.0 au moins, que faire devant « problème lors de l'analyse du package » et désinstaller d'abord une version d'essai 1.x. Précisé par l'utilisateur le 2026-11-30 : téléphone Samsung (One UI 8.5), APK d'essai désinstallé, l'erreur reste. Fait ensuite le 2026-11-30 : signatures v1 (JAR) et v3 en plus de la v2, même clé (`enableV1Signing`, `enableV3Signing` de `mobile/android/app/build.gradle.kts`), exigées par le contrôle du workflow (`apksigner verify --min-sdk-version 21`, sans quoi la v1 n'est pas contrôlée pour un minSdk 24) ; essayé dans Docker (`ghcr.io/cirruslabs/flutter:stable`, APK de publication signé par une clé d'essai) : v1, v2 et v3 vérifiées, `zipalign -c -P 16` passe ; page `/app/` : taille, date et empreinte SHA-256 du fichier publié lues sur la version GitHub (`api.github.com`, champ `digest` ; sans réponse, renvoi à `SHA256SUMS` ; essayé avec Node contre la vraie version), consignes pour « Un problème est survenu avec le fichier » (ouvrir depuis « Mes fichiers », nom en `.apk`), Blocage automatique de Samsung, sources inconnues, Play Protect. Premier passage sur `main` (01fc0d5, 2026-11-30) : APK v1+v2+v3 signé par la bonne clé, mais refusé par le contrôle, qui ne lisait que la ligne `Signer #1 certificate SHA-256 digest` d'`apksigner` ; avec la v3, `apksigner` écrit `V3.0 Signer: certificate SHA-256 digest` : le contrôle lit maintenant les deux formes, et chaque empreinte lue doit être celle de publication. Reste : APK v1+v2+v3 publié par le prochain passage du workflow sur `main` ; installer l'APK publié sur un vrai téléphone Android (ancienne application désinstallée), et noter ici la version d'Android et le message exact si l'erreur persiste.

## Critères d'acceptation

l'APK téléchargé depuis `https://www.pi-appliance.com/app/` s'installe et s'ouvre sur un vrai téléphone Android ; une exécution du workflow sans les secrets sur `main` échoue sans rien publier.

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
