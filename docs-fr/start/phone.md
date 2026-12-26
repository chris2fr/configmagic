# Sur votre téléphone

## L'application ConfigMagic pour Android et iOS

Il existe une petite application ConfigMagic pour téléphones. Elle ne fait pas tourner Fossil sur le téléphone, ce que les téléphones n'autorisent pas ; c'est une coque autour des pages que votre serveur propose. Vous ajoutez l'adresse que votre administrateur vous a donnée (`https://…`, simples adresses web seulement), vous vous connectez comme d'habitude, puis vous utilisez le wiki, les tickets et le site d'administration décrits plus bas. L'application retient vos serveurs et votre connexion, et ouvre le dernier serveur utilisé. Menu : **Serveurs** (**Accueil** sur Android, à partir de v0.2.1) revient à la liste, **Actualiser**, ou un tirage de la page vers le bas depuis le haut, la recharge. Les téléchargements s'ouvrent dans le navigateur du téléphone, et seules les pages `https` sont chargées.

**L’application Android** (à partir de la v0.2.2) lit vos projets sur le serveur : rien n’est copié sur le téléphone, et seule la connexion est une page web. Connectez-vous, choisissez un projet, et tout y est montré sur des écrans Android : historique, fichiers, branches, étiquettes, tickets, wiki et forum, dans la limite de ce que votre compte sur ce projet peut lire. Tirez vers le bas pour redemander au serveur. Dans un projet, le menu ☰ permet d’ouvrir l’interface de Fossil dans le navigateur du téléphone ; il a aussi **Administration ConfigMagic** (pour ses administrateurs) et **l’accès aux projets protégés**, et la flèche dans un cercle en haut ferme le projet. Sur l’écran d’ouverture, le menu a le choix de la langue (EN, FR, RU), vos projets, nouveau projet (dans le navigateur du téléphone), les réglages, la connexion ou déconnexion, et les sites ConfigMagic. Le serveur doit faire tourner `configmagic-server` v0.2.2 ou plus récent. Vous pouvez aussi écrire des tickets : en créer, commenter, changer leur titre, leur état ou leur type, dans la limite de vos droits Fossil sur le projet (un texte qui ressemble à un mot de passe est refusé). À partir de la v0.2.4, vous pouvez aussi créer et modifier des pages wiki, en Markdown, et ouvrir un fichier du projet avec la visionneuse du téléphone ou en enregistrer une copie (jusqu’à 50 Mo). Si quelqu’un d’autre a changé une page pendant que vous la modifiiez, la vôtre n’est pas enregistrée par-dessus la sienne. À partir de v0.2.6, la fin d'une page du wiki propose **Renommer ou déplacer** et **Supprimer la page**. Un dossier est le début d'un nom (`Serveurs/web1`) : déplacer, c'est renommer. Les liens des autres pages du wiki sont corrigés, après vous avoir montré lesquelles (pas ceux des tickets, du forum ni des fichiers). Une page supprimée quitte le wiki et son historique reste dans le projet : on peut reprendre son texte dans les pages de Fossil. Renommer demande le droit de créer des pages. La page sur laquelle s'ouvre un projet ne peut être ni renommée ni supprimée, et une page avec des fichiers joints ne peut pas être renommée. La modification des fichiers, les validations et la synchronisation restent sur un ordinateur. À partir de la v0.3.4, **Téléchargements** liste les téléchargements du projet (les fichiers non versionnés de Fossil, comme des installateurs) : ouvrez-en un ou enregistrez une copie et, si vos droits le permettent, ajoutez un fichier (20 Mo au plus) ou supprimez-en un.

L’écran d’accueil suit celui de l’ordinateur : **Se connecter au Hub** tant que ce n’est pas fait, le Hub utilisé (touchez pour en changer), et les projets en fiches **Publics**, **Protégés** et **Privés**, les récents au-dessus. La silhouette et la roue en haut à droite sont votre compte et les réglages. Dans un projet ouvert, la roue réunit son administration. Dans un projet ouvert, à partir de la v0.4.4, **Fossil UI** ouvre les pages de Fossil dans le navigateur du téléphone.

- **Android :** téléchargez `ConfigMagic-android.apk` sur la [page des versions](https://github.com/chris2fr/configmagic/releases) et ouvrez-le (Android demande d’autoriser l’installation depuis cette source). Elle ne vient pas du Play Store. À partir de la version 0.3.0, l’application **se met à jour elle-même** : quand une nouvelle version est sortie, son écran d’accueil propose de **l’installer**, et **Réglages → Chercher une mise à jour** vérifie à tout moment. L’application la télécharge depuis GitHub, la compare aux sommes de contrôle de la version, et Android vous demande votre accord avant d’installer. **En venant de la 0.2.10 ou d’avant :** désinstallez une fois l’ancienne application, installez la nouvelle et reconnectez-vous.
- **iOS :** `ConfigMagic-ios-unsigned.ipa` n'est construit que sur demande et n'est pas signé : on ne peut pas l'installer tel quel. Resignez-le avec votre propre identifiant Apple (par exemple avec AltStore ou Sideloadly) ou compilez-le depuis `mobile/ios` dans Xcode. Voir `mobile/README.md` dans les sources.

L’application Android a été installée et utilisée sur de vrais téléphones ([comment l’installer](../download.md#android)) ; l’application iOS n’a pas été lancée sur un vrai téléphone. Sans l'application, ce qui marche sur un téléphone, c'est le web :

## Lire et modifier le wiki et les tickets

Ouvrez l'adresse de votre projet (par exemple `https://hub.configmagic.com/f/sviatlana`) dans le navigateur du téléphone et connectez-vous. Les pages de Fossil fonctionnent sur petit écran : chronologie, wiki, tickets, fichiers. Ajoutez la page à l'écran d'accueil depuis le menu du navigateur pour y accéder d'un geste.

## Administrer un serveur

Le site d'administration (voir [Administration technique](../admin/index.md)) est pensé pour les téléphones : gros boutons, une seule colonne, français et anglais, clair ou sombre selon le téléphone. Ouvrez son adresse, connectez-vous, choisissez un projet, puis ajoutez des personnes ou réinitialisez un mot de passe.

Pour l'installer comme une application : dans Chrome (Android), *Ajouter à l'écran d'accueil* ou *Installer l'application* ; dans Safari (iOS), *Partager → Sur l'écran d'accueil*. Il faut toujours le réseau et votre connexion.

## Ce qui ne marche pas sur téléphone

- Les dossiers de travail et la synchronisation des fichiers : utilisez un ordinateur.
- Les mots de passe affichés une fois (nouveaux comptes, réinitialisations) ne sont montrés que sur la page ; copiez-les ou transmettez-les aussitôt.

Les applications pour téléphones ne travaillent qu'avec les sites hébergés (voir et modifier le wiki et les tickets, administrer), pas avec des dossiers locaux.

## Scénarios

**Dans le train, quelqu'un demande « c'est quoi l'adresse du serveur de sauvegarde ? »** Ouvrez l'appli (ou l'adresse du projet dans le navigateur), cherchez dans le wiki, lisez. Rien à télécharger.

**Un nouveau collègue a besoin d'un accès, et vous n'êtes pas à votre bureau.** Ouvrez le site d'administration, choisissez le projet, ajoutez son e-mail ; réinitialisez un mot de passe s'il est bloqué. Le mot de passe est affiché une seule fois sur la page : transmettez-le tout de suite.

**Vous repérez une erreur dans une page.** Modifiez-la depuis le téléphone comme sur un ordinateur : texte court, un commentaire disant pourquoi, Enregistrer.

**Vous avez besoin des fichiers.** Le téléphone sert à lire, écrire des pages de wiki et des tickets, et administrer. Les fichiers et la synchronisation se font sur un ordinateur.

## Le wiki sur Android

Les pages du wiki sont listées les plus récentes d’abord, avec la date du dernier changement ; **Trier par nom** les met dans l’ordre alphabétique. Le serveur doit être en version 0.3.0 ou plus récente, sinon elles sont listées par nom.

## Le forum sur Android

Dans l’application Android, ouvrez un projet, puis **Forum** : lisez les fils, commencez-en un avec **Nouveau fil**, ou répondez sous un fil. Le message est publié sous votre nom par votre serveur, et les droits et la modération de Fossil s’appliquent.

Les boutons n’apparaissent qu’avec les droits du forum : `2` (lire), `3` (écrire), `4` (écrire sans modération). Les développeurs les reçoivent du compte `developer` du projet (voir [le site d’administration](../admin/site.md)). Sans `4`, un message attend une personne modératrice. Sous un message, vous pouvez alors **modifier** ou **supprimer** les vôtres (l’administration, tous), et un **modérateur** peut **approuver** ou **refuser** ce qui attend.

## Le chat sur Android

Avec la version 0.3.0 sur le téléphone et le serveur, le menu d’un projet propose **Chat** aux comptes qui ont le droit de chat de Fossil (`C` ; l’administration l’a). Les messages sont rafraîchis toutes les quelques secondes tant que l’écran est ouvert. Il n’y a pas de notifications, et seul le nom des pièces jointes est affiché.
