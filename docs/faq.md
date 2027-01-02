# Questions fréquentes

Les réponses courtes ; le détail est dans le [guide](guide-utilisateur.html). Chaque application a aussi ses questions fréquentes sur [sa page](services/).

## Avant de commencer

### Quel Raspberry Pi choisir ?

L'image est validée sur Raspberry Pi 3 B+ et Raspberry Pi 4. Elle est aussi destinée au Pi 5 et au Pi Zero 2 W, pas encore essayés. Il faut une carte micro-SD de 16 Go ou plus. La mémoire décide du nombre d'applications : la console dit, avant chaque installation, ce qu'il en restera.

### Est-ce prêt pour tous les jours ?

Pas encore : c'est une version expérimentale. Plusieurs fonctions restent à essayer sur du vrai matériel ; la page [Avancement](todo/TODO.html) les liste. Gardez une autre copie de vos fichiers importants.

### Faut-il savoir utiliser la ligne de commande ?

Non : après l'écriture de la carte SD, tout se fait depuis la console, dans le navigateur. Voir les [captures d'écran](captures.html). La commande `pia` existe pour [qui préfère le terminal](guide-utilisateur.html#ligne-de-commande).

### Puis-je vendre ou modifier pi-appliance ?

Le code est public, sous licence CC BY-NC-ND 4.0 avec des permissions supplémentaires : pas d'usage commercial sans accord, et les versions modifiées ne se publient que pour les proposer au projet. Le texte qui fait foi est [la licence](https://github.com/gmoulard/pi-appliance/blob/main/LICENSE).

## Premier démarrage

### Le portail ne s'ouvre pas sur mon téléphone

Vérifiez que le téléphone est bien sur le Wi-Fi `pi-appliance-XXXX`, puis ouvrez vous-même `https://10.42.0.1/pi-appliance/`. Ce Wi-Fi reste ouvert 24 heures au plus. Voir [Ce qui se passe au premier démarrage](guide-utilisateur.html#premier-demarrage).

### Le navigateur dit que la connexion n'est pas privée

C'est normal à la maison : le Pi protège la connexion avec son propre certificat, que le navigateur ne connaît pas. Choisissez « Paramètres avancés », puis « Continuer », après avoir vérifié que vous êtes sur votre réseau et à l'adresse de votre Pi.

### L'adresse en `.local` ne s'ouvre pas

Certains téléphones Android et ordinateurs Windows ne trouvent pas ces adresses. Utilisez l'adresse IP du Pi, donnée par votre box : `https://<adresse du Pi>/pi-appliance/`. Voir [Retrouver la console](guide-utilisateur.html#retrouver-la-console).

## Comptes et mots de passe

### J'ai oublié le mot de passe de la console

Touchez **Mot de passe oublié ?** sur l'écran de connexion, si l'[envoi des e-mails](guide-utilisateur.html#envoi-des-e-mails) est réglé. Sinon, le premier administrateur dépose un fichier vide nommé `reset` sur la carte SD : services, données et autres comptes sont gardés. Voir [Le fichier reset](guide-utilisateur.html#fichier-reset).

### Mon mot de passe du Pi ne marche pas dans une application

Plusieurs applications ont leur propre compte administrateur, dont la console choisit le mot de passe. Il est dans les **Réglages avancés** du service. Voir [Retrouver le mot de passe d'une application](guide-utilisateur.html#mots-de-passe-des-applications).

## Internet

### Qui peut voir mes services depuis internet ?

Personne tant que le Pi n'a pas d'adresse internet et que les ports de la box sont fermés. Ensuite, « Qui peut l'ouvrir », sur la fiche de chaque service, décide : la maison seulement, les personnes qui ont un compte, ou tout le monde. Voir [Ouvrir ses services depuis internet](guide-utilisateur.html#services-sur-internet).

### Faut-il ouvrir des ports sur ma box ?

Oui, 80 et 443, pour un accès depuis internet. Le Pi peut le demander lui-même à la box, avec votre accord. Voir [Ouvrir les ports de la box](guide-utilisateur.html#ouvrir-les-ports). À la maison, rien n'est à ouvrir.

## Fichiers et sauvegardes

### Où sont mes fichiers ?

Sur la carte SD du Pi, ou sur un disque USB si vous l'avez choisi dans « Mon Pi » pour y placer les données des services. Ils ne partent ailleurs que si vous réglez une sauvegarde en ligne ou chez un proche, toutes deux chiffrées.

### Comment sauvegarder ?

Branchez un disque USB et choisissez-le pour les sauvegardes dans « Mon Pi » : elles se font chaque nuit, chiffrées. Prenez de préférence un autre disque que celui des données, pour garder une copie si celui-ci tombe en panne. La restauration n'a pas encore été essayée sur un vrai Pi.

### Comment déposer les pages de mon site ?

Par Nextcloud, par FileBrowser Quantum ou directement sur le Pi. Voir [Déposer les fichiers d'un site](guide-utilisateur.html#fichiers-site) et [les limites du dépôt par Nextcloud](guide-utilisateur.html#limites-depot-nextcloud).

## En cas de problème

### Un service ne s'ouvre plus

Regardez la pastille de sa fiche dans « Mes services » : orange ou rouge, touchez **Redémarrer**. Si cela ne suffit pas, ouvrez le [diagnostic du Pi](guide-utilisateur.html#diagnostic).

### La console ne répond plus

Essayez `https://<nom du Pi>.local:8443/pi-appliance/diagnostic`, la console de secours. Si rien ne répond, débranchez puis rebranchez l'alimentation du Pi.

### Une nouvelle version me gêne

La carte **Versions de la console** de « Mon Pi » réinstalle une version plus ancienne ; vos services et leurs données sont gardés. Voir [Changer de version](guide-utilisateur.html#versions-de-la-console).

### Ma question n'est pas ici

Écrivez à [admin@pi-appliance.com](mailto:admin@pi-appliance.com), ou ouvrez une demande sur [GitHub](https://github.com/gmoulard/pi-appliance/issues).
