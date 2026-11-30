# Application mobile pi-appliance

L'application pi-appliance, pour Android et iPhone, installe un Pi qui vient d'être branché et ouvre la console de vos Pi sans mot de passe.

<p id="lien-ajout" hidden><strong>Vous venez de lire le code QR de « Mon Pi ».</strong> Installez d'abord l'application ci-dessous, puis ouvrez-la et touchez « Ajouter un Pi », « Scanner le code QR » : le téléphone sera ajouté et appairé au Pi.</p>

## Ce qu'elle fait

- **Installer un nouveau Pi** : le téléphone rejoint lui-même le Wi-Fi du Pi (« pi-appliance-… »), sans passer par les réglages, puis ouvre l'assistant de mise en route.
- **Ajouter un Pi déjà installé** : en scannant le code QR de la carte « Application mobile » de « Mon Pi », en cherchant les Pi sur le réseau de la maison, ou en tapant son adresse.
- **Ouvrir la console sans mot de passe** : une fois le téléphone appairé, une clé gardée dans la puce de sécurité du téléphone remplace le mot de passe. Elle ne quitte jamais le téléphone.
- **Ouvrir vos services** (Nextcloud, site web…) à la maison et, s'ils y sont ouverts, depuis internet.

## L'installer

- **Android** : bientôt sur le Play Store. En attendant, une version d'essai est construite à chaque changement par le workflow [« Application mobile »](https://github.com/gmoulard/pi-appliance/actions/workflows/mobile.yml) (fichier `pi-appliance-essai.apk`, téléchargement avec un compte GitHub).
- **iPhone** : bientôt sur l'App Store (iOS 16 ou plus récent).

L'application est sous la même licence que pi-appliance, et son code est dans le dossier [`mobile/`](https://github.com/gmoulard/pi-appliance/tree/main/mobile) du dépôt. Elle remplace l'application web proposée jusqu'au 30 novembre 2026.

<script>
  // Lien du code QR de « Mon Pi » (https://www.pi-appliance.com/app/#add?…,
  // spécification 5.2) ouvert sans l'application : le dire.
  if (location.hash.indexOf("#add?") === 0) document.getElementById("lien-ajout").hidden = false;
</script>
