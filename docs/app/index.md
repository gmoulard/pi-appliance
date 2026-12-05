# Application mobile pi-appliance

L'application pi-appliance, pour Android et iPhone, installe un Pi qui vient d'être branché et ouvre la console de vos Pi sans mot de passe.

<p id="lien-ajout" hidden><strong>Vous venez de lire le code QR de « Mon Pi ».</strong> Installez d'abord l'application ci-dessous, puis ouvrez-la et touchez « Ajouter un Pi », « Scanner le code QR » : le téléphone sera ajouté et appairé au Pi.</p>

## Ce qu'elle fait

- **Installer un nouveau Pi** : le téléphone rejoint lui-même le Wi-Fi du Pi (« pi-appliance-… »), sans passer par les réglages, puis ouvre l'assistant de mise en route.
- **Ajouter un Pi déjà installé** : en scannant le code QR de la carte « Application mobile » de « Mon Pi », en cherchant les Pi sur le réseau de la maison, ou en tapant son adresse.
- **Ouvrir la console sans mot de passe** : une fois le téléphone appairé, une clé gardée dans la puce de sécurité du téléphone remplace le mot de passe. Elle ne quitte jamais le téléphone.
- **Ouvrir vos services** (Nextcloud, site web…) dans le navigateur du téléphone, à la maison et, s'ils y sont ouverts, depuis internet.

## L'installer

L'application se télécharge ici, sans passer par le Play Store ni l'App Store. Elle est reconstruite à chaque changement ; toutes les versions sont sur la page [« Application mobile »](https://github.com/gmoulard/pi-appliance/releases/tag/application-mobile) du dépôt (avec les empreintes `SHA256SUMS`).

- **Android** : <a id="lien-apk" href="https://github.com/gmoulard/pi-appliance/releases/tag/application-mobile">télécharger l'APK (<code>pi-appliance-&lt;version&gt;-build&lt;numéro&gt;.apk</code>)</a>, ouvrez le fichier sur le téléphone puis acceptez l'installation d'« applications de sources inconnues » quand le téléphone la demande. Pour la mettre à jour, téléchargez et ouvrez de nouveau le fichier. Il faut Android 7.0 ou plus récent.
  - Si le téléphone répond « Un problème est survenu lors de l'analyse du package » : le fichier est incomplet (il fait environ 66 Mo ; téléchargez-le de nouveau, de préférence en Wi-Fi) ou le téléphone a une version d'Android plus ancienne que la 7.0.
  - Si une version d'essai de l'ancienne application pi-appliance (1.x) est installée, désinstallez-la d'abord : elle n'est pas signée par la même clé, et le téléphone refuse de la remplacer (« Application non installée », « conflit avec un package existant »).
  - Si le téléphone répond « Un problème est survenu avec le fichier » : ouvrez le fichier depuis l'application « Mes fichiers » (dossier « Téléchargements ») plutôt que depuis le navigateur ou la notification de téléchargement ; son nom doit finir par `.apk` (renommez-le s'il finit par `.zip` ou `.bin`).
  - **Samsung** : « Blocage automatique » (Paramètres, Sécurité et confidentialité, Blocage automatique) refuse toute application téléchargée hors des boutiques. Désactivez-le le temps de l'installation, puis réactivez-le.
  - **Sources inconnues** : si le téléphone ne propose rien, autorisez l'application qui ouvre le fichier (« Mes fichiers » ou le navigateur) dans Paramètres, Applications, Accès spécial, Installer des applis inconnues.
  - **Play Protect** peut prévenir que l'application est inconnue : touchez « Plus de détails », puis « Installer quand même ». L'application n'étant pas sur le Play Store, Google ne la connaît pas.
  - Pour vérifier le fichier : <span id="apk-fichier">il fait environ 66 Mo, et son empreinte SHA-256 est dans le fichier [`SHA256SUMS`](https://github.com/gmoulard/pi-appliance/releases/download/application-mobile/SHA256SUMS)</span>. Une application de vérification d'empreintes, ou `sha256sum` suivi du nom du fichier sur un ordinateur, doit donner la même suite de chiffres et de lettres.
- **iPhone** (iOS 16 ou plus récent) : <a id="lien-ipa" href="https://github.com/gmoulard/pi-appliance/releases/tag/application-mobile">télécharger l'IPA (<code>pi-appliance-&lt;version&gt;-build&lt;numéro&gt;-non-signe.ipa</code>)</a>. L'iPhone n'installe que des applications signées : ce fichier se signe et s'installe avec un outil comme AltStore ou Sideloadly, depuis un ordinateur.

[Politique de confidentialité](confidentialite.md) : l'application ne collecte rien sur vous.

L'application est sous la même licence que pi-appliance, et son code est dans le dossier [`mobile/`](https://github.com/gmoulard/pi-appliance/tree/main/mobile) du dépôt. Elle remplace l'application web proposée jusqu'au 30 novembre 2026.

<script>
  // Lien du code QR de « Mon Pi » (https://www.pi-appliance.com/app/#add?…,
  // spécification 5.2) ouvert sans l'application : le dire.
  if (location.hash.indexOf("#add?") === 0) document.getElementById("lien-ajout").hidden = false;
  // Noms des fichiers (version et numéro de build), taille, date et empreinte
  // de l'APK (TODO-5.32), lus sur la version GitHub « application-mobile » ;
  // sans réponse, les liens mènent à cette version et le texte reste.
  fetch("https://api.github.com/repos/gmoulard/pi-appliance/releases/tags/application-mobile")
    .then(function (r) { return r.ok ? r.json() : null; })
    .then(function (version) {
      var assets = (version && version.assets) || [];
      var trouver = function (fin) { return assets.filter(function (a) { return /^pi-appliance-.*-build\d+/.test(a.name) && a.name.slice(-fin.length) === fin; })[0]; };
      var lien = function (id, fichier) {
        if (!fichier) return;
        var a = document.getElementById(id);
        a.href = fichier.browser_download_url;
        a.lastElementChild.textContent = fichier.name;
      };
      var apk = trouver(".apk");
      lien("lien-apk", apk);
      lien("lien-ipa", trouver("-non-signe.ipa"));
      if (!apk || !apk.digest || apk.digest.indexOf("sha256:") !== 0) return;
      var mo = (apk.size / 1048576).toLocaleString("fr-FR", { maximumFractionDigits: 1 });
      var jour = new Date(apk.updated_at).toLocaleDateString("fr-FR", { day: "numeric", month: "long", year: "numeric" });
      var texte = document.getElementById("apk-fichier");
      texte.textContent = "le fichier du " + jour + " fait " + mo + " Mo (" + apk.size.toLocaleString("fr-FR") +
        " octets), et son empreinte SHA-256 est ";
      var code = document.createElement("code");
      code.textContent = apk.digest.slice("sha256:".length);
      code.style.overflowWrap = "anywhere";
      texte.appendChild(code);
    })
    .catch(function () {});
</script>
