# TODO-5.48 — Application mobile sur Google Play (demande de l'utilisateur du 2026-12-06 : « enregistre avec moi l'application pi-applance dans play.google.com ») ; lève, pour Android …

- **Section du TODO** : 5. Site www.pi-appliance.com (13)
- **Lot** : LOT-30
- **Dépend de** : TODO-5.31

## Objectif

Application mobile sur Google Play (demande de l'utilisateur du 2026-12-06 : « enregistre avec moi l'application pi-applance dans play.google.com ») ; lève, pour Android, la décision du 2026-11-30 « distribution par le site seulement » (l'APK du site reste). Guide : [google-play.md](../../etudes/google-play.md). Fait le 2026-12-06 : guide ([google-play.md](../../etudes/google-play.md)) ; compte Play Console existant (celui de NautiLink, compte personnel) ; application « pi-appliance » (`com.pi_appliance.app`, gratuite) créée avec l'utilisateur ; page de confidentialité `https://www.pi-appliance.com/app/confidentialite.html` (`docs/app/confidentialite.md`) ; déclarations enregistrées : règles de confidentialité, informations de connexion (compte de démonstration `test` sur `https://issy.moulard.org/pi-appliance/`, Pi pi-issy1 ; mot de passe saisi par l'utilisateur, à changer après la revue de Google), annonces (aucune), classification (PEGI 3, contact `guillaume@moulard.org`), cible (18 ans et plus), sécurité des données (aucune donnée collectée ni partagée), applis gouvernementales, fonctionnalités financières et santé (non) ; catégorie « Outils » et coordonnées publiques ; brouillon de la fiche (nom, description courte et complète) ; icône 512, image de présentation 1024×500 et 5 captures de téléphone recadrées (`docs/etudes/google-play-images/`), envoyées dans la fiche, qui est « Prête à être envoyée pour examen » (éléments d'IA signalés) ; AAB signé de l'exécution 47294006792 (2.2.0, build 1045) téléchargé dans `play-aab/` (exclu de Git) ; marche à suivre de l'envoi en test fermé ; test fermé « Alpha » configuré (France, liste « Testeurs pi-appliance » avec tom@moulard.org, commentaires à `guillaume@moulard.org`, AAB 1045 importé en brouillon). Reste : déclaration « services de premier plan » (`FOREGROUND_SERVICE_CONNECTED_DEVICE`, service `SuiviService` d'installation d'un Pi) qui exige un lien de vidéo YouTube de démonstration, bloquante pour la release ; envoyer la release à Google pour examen (Play App Signing accepté) ; 11 testeurs de plus (12 au total) pendant 14 jours ; demande d'accès à la production ; clé de signature de Google ajoutée à `assetlinks.json` ; mot de passe du compte de démonstration changé après la revue.

## Critères d'acceptation

l'application s'installe depuis la fiche Google Play sur un téléphone Android, s'ouvre et ajoute un Pi par code QR ; le lien du code QR s'ouvre dans l'application (`pm get-app-links` : `verified`).

## Validation humaine attendue

Action reclassée de `[~]` en `[?]` le 2026-12-22 sur demande de l'utilisateur. Suites automatiques du dépôt (Go, scripts du système, application mobile) relancées et passées le 2027-01-02. Ce qu'une personne doit constater figure dans les critères d'acceptation ci-dessus et dans le texte de l'action (« Objectif », « Notes de l'ancien format ») : à préciser ici (quoi, sur quel appareil, par qui) à la prochaine revue.

## Compte rendu

Fiche créée le 2026-12-22 par migration du TODO à l'ancien format (note technique de gestion, §5.2) : l'état de l'action est dans la ligne du [TODO](../TODO.md) ; le texte d'origine de l'action est repris tel quel dans « Objectif ».
