# Dans votre navigateur

Un bouton dans la barre d’outils de Chrome ou de Firefox, à partir de v0.3.3. **Une première version**, pas encore dans les boutiques des navigateurs.

Sur la page d’un projet ConfigMagic, il ouvre le projet dans l’application ConfigMagic, ou va à ses tickets, son wiki, son forum, ses fichiers, son historique, ses branches, ses étiquettes ou son chat, ou à ses pages de console et d’administration. Ailleurs, tapez le nom d’un projet. En français, anglais, russe et arabe, selon la langue du navigateur. **Projets publics** ouvre la liste en lecture seule du serveur, sans connexion (à partir de la v0.4.4).

## Chrome, Edge, Chromium

1. Téléchargez [`ConfigMagic-chrome.zip`](https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-chrome.zip) et décompressez-le dans un dossier que vous gardez.
2. Ouvrez `chrome://extensions` et activez le **Mode développeur**.
3. **Charger l’extension non empaquetée**, puis choisissez ce dossier.

## Firefox

1. Téléchargez [`ConfigMagic-firefox.zip`](https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-firefox.zip).
2. Ouvrez `about:debugging#/runtime/this-firefox`.
3. **Charger un module complémentaire temporaire…**, puis choisissez le fichier.

Firefox le retire à sa fermeture.

**Pour de bon :** quand une [version](https://github.com/chris2fr/configmagic/releases) propose `ConfigMagic-firefox.xpi`, signé par Mozilla, téléchargez-le, ouvrez la page **Modules complémentaires et thèmes** de Firefox, puis le menu en forme de roue dentée, **Installer un module depuis un fichier…**. Il ne se met pas à jour tout seul. Une version sans ce fichier ne peut être chargée que comme ci-dessus.

## Ce qu’elle peut voir

Seulement l’adresse de l’onglet où vous êtes, et seulement quand vous appuyez sur le bouton. Elle garde les adresses de votre serveur (à changer dans ses **Réglages**, pour votre propre serveur) et n’envoie rien nulle part.
