# Télécharger et installer

<p class="cm-get-note">Linux, en une ligne : <code>wget -qO- https://www.configmagic.com/install.sh | sh</code> <button type="button" class="cm-copy"></button> (<a href="#linux">détails</a>).</p>

<div class="cm-get" markdown="0">
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-windows-amd64-setup.exe"><strong>⬇ Installateur Windows</strong><span>ConfigMagic-windows-amd64-setup.exe (à partir de v0.2.0)</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-linux-amd64.tar.gz"><strong>⬇ Installeur Linux</strong><span>ConfigMagic-linux-amd64.tar.gz : décompressez, puis lancez ./install.sh</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-android.apk"><strong>⬇ Application Android</strong><span>ConfigMagic-android.apk : wiki, tickets, forum, chat, lecture des fichiers et administration ; elle se met à jour elle-même</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-vscode.vsix"><strong>⬇ Extension VS Code</strong><span>ConfigMagic-vscode.vsix : les changements du projet, la validation et la synchronisation dans VS Code</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-chrome.zip"><strong>⬇ Extension Chrome</strong><span>ConfigMagic-chrome.zip (à partir de v0.3.3) : d’une page de projet à ses tickets, son wiki, ses fichiers, ou vers l’application</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-firefox.zip"><strong>⬇ Extension Firefox</strong><span>ConfigMagic-firefox.zip (à partir de v0.3.3) : la même, pour Firefox</span></a>
</div>

**Sur Android ?** Suivez le [pas à pas](#android) : votre téléphone va vous avertir.

Les téléchargements **ne sont pas encore signés** : voici [comment les installer](#signatures). Ils contiennent [Fossil](https://fossil-scm.org), il n’y a rien d’autre à installer. La ligne de commande, le serveur et les sommes de contrôle sont sur la [page des versions](https://github.com/chris2fr/configmagic/releases). Extensions : [navigateur](start/browser.md), [VS Code](start/vscode.md) ; [téléphone](start/phone.md). Déjà installé ? [Reliez l’application à configmagic.com](configmagic://configmagic.com).

## Installer les applications non signées { #signatures }

Une signature numérique dit à votre ordinateur qui a fait un programme. Les téléchargements de ConfigMagic ne sont pas encore tous signés : votre système vous avertit ou refuse. **Ne téléchargez que depuis la [page des versions](https://github.com/chris2fr/configmagic/releases)**, [vérifiez le fichier](#verifier), puis :

### Installateur ou zip Windows

1. Si le navigateur retient le téléchargement, ouvrez la liste des téléchargements, puis **…** → **Conserver** (dans Edge, puis **Afficher plus** → **Conserver quand même**).
2. Lancez `ConfigMagic-windows-amd64-setup.exe`.
3. Sur **Windows a protégé votre ordinateur**, choisissez **Informations complémentaires**, puis **Exécuter quand même**.
4. Pour le zip : avant de l’extraire, clic droit → **Propriétés** → cochez **Débloquer** → **OK**.

S’il n’y a pas de bouton **Exécuter quand même**, c’est que [Smart App Control](#smart-app-control) est activé.

### macOS

1. Ouvrez le programme une fois ; macOS refuse.
2. Ouvrez **Réglages Système → Confidentialité et sécurité**, descendez, et choisissez **Ouvrir quand même** (macOS 14 et antérieurs : clic droit sur le programme → **Ouvrir**).

Pour la ligne de commande, ceci fait de même : `xattr -d com.apple.quarantine ~/.local/bin/configmagic`.

### Android { #android }

ConfigMagic n’est pas encore dans un magasin d’applications : vous installez le fichier vous-même et votre téléphone vous avertit deux fois. **N’utilisez que le fichier de la [page des versions](https://github.com/chris2fr/configmagic/releases/latest)** (ou le bouton ci-dessus).

1. Dans le navigateur du téléphone, touchez le bouton de l’**application Android** ci-dessus. Quand le téléchargement est fini, touchez **Ouvrir** (ou retrouvez `ConfigMagic-android.apk` dans **Téléchargements**).
2. Si Android dit que votre navigateur ne peut pas installer d’applications, touchez **Paramètres**, activez **Autoriser cette source**, puis revenez.
3. Touchez **Installer**.
4. **Google Play Protect** peut bloquer : **Appli dangereuse bloquée**. N’appuyez **pas** sur **OK**, qui annule : touchez **Plus de détails**, puis **Installer quand même**.
5. Certains téléphones ajoutent leur propre contrôle. Sur Xiaomi (**Mi Protect**, **Application risquée**, *source d’installation risquée*), touchez **Scanner** ; quand les **tests de sécurité** sont réussis, touchez **Ouvrir**.
6. Dans ConfigMagic, touchez **Se connecter au Hub**, ou ouvrez simplement un projet public.

**Pourquoi ces avertissements ?** Le téléphone ne connaît pas le développeur, puisque l’application ne vient pas du Play Store. Elle est signée avec la clé de ConfigMagic.

**Mises à jour :** l’application propose elle-même les nouvelles versions ; Android vous demande de confirmer et peut avertir à nouveau. S’il dit que l’application ne peut pas être installée par-dessus l’ancienne, désinstallez ConfigMagic, réinstallez et reconnectez-vous.

### Linux

Rien à autoriser : utilisez la ligne en haut de cette page, qui vérifie le téléchargement pour vous.

### Extensions de navigateur et VS Code

- **Chrome, Edge, Chromium :** décompressez, puis `chrome://extensions` → **Mode développeur** → **Charger l’extension non empaquetée**.
- **Firefox :** `about:debugging#/runtime/this-firefox` → **Charger un module complémentaire temporaire…** ; il est retiré à la fermeture de Firefox, sauf si la version contient un `.xpi` signé par Mozilla.
- **VS Code :** Extensions → **⋯** → **Installer à partir d’un VSIX…**.

Détails : [Dans votre navigateur](start/browser.md), [VS Code](start/vscode.md).

`SHA256SUMS.txt` montre qu’un fichier est arrivé tel qu’il a été publié. Il ne dit pas qui l’a fait : c’est ce qu’ajoute une signature.

## Linux

**En une ligne.** Avec `wget` (présent sous Ubuntu et Debian), ou avec `curl` :

```bash
wget -qO- https://www.configmagic.com/install.sh | sh
```

```bash
curl -fsSL https://www.configmagic.com/install.sh | sh
```

Le script télécharge la dernière version, la vérifie avec `SHA256SUMS.txt`, puis demande s’il faut l’installer **pour vous seul** (dans `~/.local`, sans mot de passe) ou **pour tous les utilisateurs** de l’ordinateur (dans `/usr/local`, avec votre mot de passe administrateur). Sur arm64, seul le programme en ligne de commande est installé. Pour répondre d’avance, terminez la ligne par `| sh -s -- --me` ou `| sh -s -- --all-users` au lieu de `| sh`. Pour le lire avant de l’exécuter :

```bash
wget https://www.configmagic.com/install.sh
less install.sh
sh install.sh
```

**L'application de bureau, avec une entrée de menu et une icône.** Le script est `install.sh`, et il se trouve dans l'archive `ConfigMagic-linux-amd64.tar.gz` de la [version](https://github.com/chris2fr/configmagic/releases), pas dans un téléchargement séparé :

```bash
mkdir -p ~/ConfigMagic-install && tar -xzf ConfigMagic-linux-amd64.tar.gz -C ~/ConfigMagic-install
cd ~/ConfigMagic-install && ./install.sh
```

Il installe le programme (`~/.local/bin/ConfigMagic`, avec des majuscules : c'est le nom sous lequel Wayland connaît la fenêtre), la commande `configmagic` (`~/.local/bin/configmagic`, en minuscules), l'icône du chat (SVG et PNG) et l'entrée de menu sous `~/.local`, rafraîchit le cache d'icônes et ouvre les liens `configmagic://` dans l'application. Le script demande s’il faut installer pour vous seul ou pour tous les utilisateurs (`./install.sh --me` ou `./install.sh --all-users` pour le dire d’avance ; pour tous, les fichiers vont dans `/usr/local`). Cherchez ConfigMagic dans votre menu d'applications ; si une ancienne icône s'affiche encore après une mise à jour, fermez et rouvrez votre session. Sur Manjaro/Arch, installez d'abord `webkit2gtk-4.1` (`sudo pacman -S webkit2gtk-4.1`). **KDE Plasma ou GNOME sous Wayland avec une icône générique ?** L'icône de la fenêtre vient de l'entrée de menu qui correspond à l'identifiant d'application annoncé par le programme. Le script installe l'entrée sous le nom `ConfigMagic.desktop`, d'après cet identifiant, retire l'ancienne entrée en minuscules et reconstruit le cache de menu de KDE. Si l'icône reste générique, relancez l'installation, démarrez ConfigMagic, ouvrez la *Console de débogage de KWin* (`qdbus6 org.kde.KWin /KWin org.kde.KWin.showDebugConsole`) : sous *Windows*, cliquez la fenêtre ConfigMagic et notez le `Desktop file name` affiché. Pour le retirer, lancez la commande `rm` que le script affiche à la fin.

**La ligne de commande seule.** Téléchargez `configmagic-linux-amd64` (ou `-arm64`) et placez-le dans votre `PATH` sous le nom `configmagic` :

```bash
install -Dm755 configmagic-linux-amd64 ~/.local/bin/configmagic
configmagic version
```

Si `configmagic version` répond que la commande est introuvable, vérifiez que `~/.local/bin` est dans votre `PATH` et que le nom du fichier est exactement `configmagic`. Le programme serveur, `configmagic-server-linux-amd64`, est destiné aux serveurs, pas à votre ordinateur (voir [configmagic-server](admin/server.md)).

L'application Linux a besoin de WebKitGTK 4.1 (Ubuntu 24.04 ou plus récent, Fedora, Arch). Pour la compiler vous-même, voir [Compiler et publier](build.md).

## Windows

**Installateur** (à partir de la v0.2.0) : lancez `ConfigMagic-windows-amd64-setup.exe`. Il installe pour votre seul compte (sans droits d’administrateur), ajoute ConfigMagic au menu Démarrer (et au bureau si la case reste cochée), ouvre les liens `configmagic://` dans l’application et se désinstalle depuis *Paramètres → Applications* ; vos projets et réglages restent. Il installe aussi la ligne de commande et, si la case reste cochée, l’ajoute à votre `PATH` : ouvrez un nouveau terminal et tapez `configmagic`.

**Sans installer :** décompressez `ConfigMagic-windows-amd64.zip` et lancez `ConfigMagic.exe`.

### Contrôle intelligent des applications { #controle-intelligent }

Si Windows 11 indique que le **Contrôle intelligent des applications a bloqué une application potentiellement dangereuse**, il n’y a pas d’« Exécuter quand même » : il refuse tout programme non signé. La signature est en cours de mise en place. En attendant, le zip, `winget` (ConfigMagic n’y est pas publié) et la compilation depuis les sources **n’y changent rien**, le programme étant tout aussi peu signé. Vous pouvez :

- **utiliser ConfigMagic sous Linux sur le même ordinateur** ([WSL](https://learn.microsoft.com/fr-fr/windows/wsl/install)) : dans le terminal Linux, installez avec la ligne donnée sous Linux, puis lancez `configmagic gui` et ouvrez dans votre navigateur Windows l’adresse affichée. Nous ne l’avons pas essayé sur un ordinateur où ce contrôle est actif ;
- **utiliser votre téléphone** ([application Android](start/phone.md)) ou les pages du projet sur le serveur, dans un navigateur ;
- **désactiver ce contrôle** (*Sécurité Windows → Contrôle des applications et du navigateur*). Cela réduit la protection de l’ordinateur pour tous les programmes, et sur certaines versions de Windows on ne peut pas le réactiver sans réinstaller : nous ne le recommandons pas.

Pour la ligne de commande, téléchargez `configmagic-windows-amd64.exe`, renommez-le `configmagic.exe` et placez-le dans un dossier de votre `PATH`.

## macOS

Téléchargez `configmagic-darwin-arm64` (Apple silicon) ou `configmagic-darwin-amd64` (Intel), puis :

```bash
chmod +x configmagic-darwin-arm64
mkdir -p ~/.local/bin && mv configmagic-darwin-arm64 ~/.local/bin/configmagic
configmagic gui
```

La première fois, macOS peut refuser un programme non signé : autorisez-le comme décrit [plus haut](#signatures), ou lancez `xattr -d com.apple.quarantine ~/.local/bin/configmagic`.

## Nix { #nix }

Avec les flakes activés, ceci lance la ligne de commande, qui ouvre sa fenêtre, Fossil compris :

```bash
nix run github:chris2fr/configmagic
```

Pour essayer un Hub sur sa machine :

```bash
nix run github:chris2fr/configmagic#configmagic-hub -- --localhost
```

L’application de bureau n’est pas empaquetée pour Nix. Modules NixOS : [administration](admin/server.md).

## Vérifier votre téléchargement { #verifier }

Téléchargez `SHA256SUMS.txt` à côté du fichier et lancez, dans le même dossier :

```bash
sha256sum -c --ignore-missing SHA256SUMS.txt
```

(sous macOS : `shasum -a 256 -c SHA256SUMS.txt`, en ignorant les lignes des fichiers que vous n'avez pas téléchargés).

## Mettre à jour

À partir de la v0.4.7, l’application de bureau le fait elle-même : appuyez sur **Nouvelle version disponible**, ou **Réglages → Vérifier les mises à jour maintenant**. `configmagic gui` fait de même.

Téléchargez la version plus récente et installez-la de la même façon ; vos projets restent où ils sont (voir [Où sont rangées les choses](cli.md#ou-sont-rangees-les-choses)). `configmagic version` indique ce que vous utilisez.

**Être prévenu.** L’application signale la sortie d’une nouvelle version (elle interroge GitHub au plus une fois par jour et n’envoie rien sur vous ; désactivable dans les *Réglages*).

## Et ensuite

[Par où commencer](start/index.md) propose un court guide pour chaque type d'utilisateur, et le [guide de la ligne de commande](cli.md) liste toutes les commandes.
