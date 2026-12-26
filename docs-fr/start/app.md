# Travailler avec les fichiers : l'application

Utilisez l'application quand vous voulez les **fichiers** du projet sur votre ordinateur : configuration, scripts, documents. Vous les modifiez avec vos outils habituels, puis vous partagez vos changements.

![La boucle : cloner, modifier, valider (les secrets sont refusés), synchroniser, recommencer](../img/diagram-files.fr.svg)

## 1. Installer

Téléchargez depuis la [page des versions](https://github.com/chris2fr/configmagic/releases).

| Système | Téléchargement | Ensuite |
|---|---|---|
| Windows | `ConfigMagic-windows-amd64-setup.exe` (installateur), ou `ConfigMagic-windows-amd64.zip` | Lancez l’installateur ; ou décompressez et ouvrez `ConfigMagic.exe`. Windows peut signaler un éditeur inconnu : *Informations complémentaires → Exécuter quand même*. |
| Windows sur Arm (PC Snapdragon, Windows sur Mac avec Parallels) | `ConfigMagic-windows-amd64-setup.exe` | Mêmes étapes. Windows 11 l’exécute par émulation ; il n’y a pas de version native de l’application pour Arm. La ligne de commande en a une (`configmagic-windows-arm64.exe`) |
| macOS | `configmagic-darwin-arm64` (puces Apple) ou `configmagic-darwin-amd64` (Intel) | Pas d'application fenêtrée pour Mac dans les versions pour l'instant : lancez `configmagic gui`, la même interface dans votre navigateur ([comment](../download.md#macos)). |
| Linux | `ConfigMagic-linux-amd64.tar.gz` | Décompressez et lancez `./install.sh`. ConfigMagic apparaît dans votre menu. Sous Manjaro/Arch, faites d'abord `sudo pacman -S webkit2gtk-4.1`. |

Les applications ne sont pas encore signées, d'où ces avertissements. Le téléchargement inclut le programme Fossil dont elle a besoin sous Linux, Windows et macOS (la ligne de commande aussi).

## La fenêtre

L’écran d’accueil porte les projets dans des onglets de classeur : **Locaux** (ceux de cet ordinateur, avec pour chacun s’il se synchronise avec un projet du Hub et comment), **Publics**, **Protégés** et **Privés** (ceux du Hub ; les deux derniers une fois connecté). Chaque onglet porte ce qu’on peut y faire : **Nouveau projet**, **Ouvrir un dossier**, **Importer un fichier**, **Cloner depuis une adresse**, **Demander un nouveau projet**. Au-dessus, le Hub avec lequel l’application travaille (hub.configmagic.com, sauf si vous le changez). En haut à droite, la roue est **Réglages de ConfigMagic** et la silhouette **Mon compte** (vos projets et des liens utiles). Tant que vous n’êtes pas connecté, un grand bouton **Se connecter au Hub** est affiché ; l’application fonctionne sans, mieux avec. Le survol d’un bouton dit, dans la barre du bas, ce qu’il fait.

Un projet a lui aussi son écran d’accueil : ses vues (tickets, wiki, fichiers, historique, etc., [plus bas](#ce-que-montrent-local-et-distant)) ; le nom du projet y ramène. La **roue** en haut à droite ouvre les réglages du projet, avec les onglets **Général**, **Project Admin**, **Synchroniser** et **Réglages locaux**, avec l’icône **synchroniser** à côté, et **← ConfigMagic** en haut à gauche. En haut, **Distant** est le projet sur le serveur et **Local** la copie de cet ordinateur (un projet s’ouvre sur **Distant**). Un projet qui n’est que sur le serveur a **Cloner** dans son onglet **Local** ; un projet sans serveur a **Relier au Hub** dans son onglet **Distant**. **Ouvrir le dossier avec**, pour employer un autre programme sur le dossier de ce projet, est dans l’onglet **Réglages locaux**.

Sous **Mon compte** dans le menu, une liste ouvre les projets clonés sur cet ordinateur ; une seconde, **Disponibles sur le serveur**, liste ceux du serveur qui n’y sont pas encore. En choisir un montre **Distant**, avec **Cloner depuis le serveur** et ce que contient le serveur.

**Les noms.** Le nom d’un projet est sa clé partout : dans la liste, comme nom de son fichier `.fossil`, sur le serveur et sur ses pages d’accès. Il ne contient que des minuscules, des chiffres, `_` `-` `.`, et commence par une lettre ou un chiffre ; les champs ne laissent rien taper d’autre. Son titre, sous **Fichier Fossil → Détails**, est libre.

## 2. Copier un projet sur votre ordinateur

Si le projet est derrière la connexion de l'équipe, **connectez-vous d'abord une fois** : le grand bouton **Se connecter au Hub** de l’écran d’accueil, et approuvez dans le navigateur. Une seule connexion vaut pour tous les sites de ConfigMagic. Pour un autre serveur, ouvrez-y **Un autre serveur**.

Vos projets sur le serveur sont listés sous **Publics**, **Protégés** et **Privés** une fois connecté ([ce que les trois veulent dire](../admin/site.md#prive-protege-ou-public)). Un projet qui n’est que sur le serveur propose, dans son onglet **Local**, **Cloner** et **Ouvrir un fichier .fossil existant**, pour une copie que vous avez déjà ; un fichier qui s’avère être un autre projet est ajouté sans adresse de serveur. Pour cloner par son adresse, saisissez d'abord le nom du projet : l'adresse en dessous se remplit seule (`https://hub.configmagic.com/f/` suivi du nom, par exemple `https://hub.configmagic.com/f/sviatlana`). Les noms deviennent de simples noms de fichier en minuscules (lettres, chiffres, `.` `_` `-`). Pour cloner depuis un autre serveur, modifiez l'adresse, ou changez de Hub dans **Réglages → Réglages de tout le Hub → Nom de domaine du Hub**. Puis **Cloner** ; le projet apparaît dans la liste.

Pour démarrer un projet qui n'existe pas encore sur le serveur, appuyez sur **Nouveau** dans l’onglet **Local** et cochez **Demander aussi sa création sur le Hub** (ou *Sites → Créer un projet sur le serveur*). La page de création du serveur s'ouvre dans votre navigateur ; une fois le projet créé, revenez le cloner par son nom.

**Gérer la liste.** *Fichier → Gérer les projets…* montre tous les projets connus de l'application (la liste est dans `~/.configmagic/groups.json`). Vous pouvez renommer un projet, l'orienter vers un autre dossier (après avoir déplacé le dossier à la main, par exemple) ou l'oublier. Oublier ne fait que l'enlever de la liste ; le dossier et le dépôt restent sur le disque. Un projet dont le dossier a disparu est signalé.

Si le dossier ou le fichier de dépôt d’un projet disparaît de votre ordinateur, ouvrez le projet et allez dans son onglet **Distant**. **Restaurer depuis le fichier** rouvre le dossier à partir du fichier de dépôt s’il est toujours là (avec ce qui n’était pas encore envoyé) ; sinon **Cloner depuis le serveur** va rechercher le projet.

Dans l’onglet **Distant** d’un projet qui n’a pas encore de serveur, appuyez sur **Relier au Hub**. ConfigMagic y cherche le même projet (chaque copie d’un dépôt porte la même signature) : s’il y est et que vous y avez droit, votre copie lui est reliée ; sinon l’accès est demandé ; s’il n’y est pas, la demande de création s’ouvre.

**Dans l'autre sens.** Pour un projet commencé sur votre poste, ouvrez-le, puis sous **roue → Synchroniser** appuyez sur **Le créer sur le serveur…**, et une fois créé sur **Envoyer (push)** : tout est envoyé. Le projet doit être neuf sur le serveur : Fossil refuse d’envoyer un projet vers un projet du serveur d’une autre identité. Pour travailler sur un projet qui y existe déjà, clonez-le.

**Project Admin** a **Comptes**, **Demandes d’accès** et, pour les administrateurs, **Ouvrir dans hub.configmagic.com/admin**. **Synchroniser** contient la synchronisation automatique, l’adresse du projet sur le serveur, **Envoyer** et **Recevoir**.

**L’adresse du serveur.** **Synchroniser** ne demande que le nom du projet sur le serveur : le reste est formé à partir du nom de domaine du Hub (**Réglages → Réglages de tout le Hub**, hub.configmagic.com sauf si vous le changez). Tapez un nom et appuyez sur **Définir le serveur**.

Si vous avez déjà un projet sur votre ordinateur, utilisez l’onglet **Ouvrir un dossier** pour un dossier, ou **Importer un fichier** pour un fichier `.fossil`.

## 3. Modifier des fichiers

**Local → Fichiers** montre votre répertoire de travail à côté des fichiers du projet :

- **Fichiers** le montre, un dossier à la fois, en disant ce qui est modifié, ajouté ou hors du projet. **Ouvrir le dossier** l’ouvre dans votre gestionnaire de fichiers, pour modifier comme d’habitude.
- **Ajouter** liste les fichiers qui ne font pas encore partie du projet. Une validation les laisse de côté tant que vous ne les avez pas ajoutés.
- **Valider** liste ce que vous avez changé ; **Voir les différences** montre exactement quoi.
- **Branches et étiquettes** change de branche, en crée, les fusionne, étiquette le dernier commit et revient à une version antérieure.

**Fichier Fossil** est le fichier de dépôt derrière le dossier : **Fossil UI**, **Enregistrer sous** (une copie), **Déplacer**, **Utiliser un autre fichier** (une autre copie du même projet, par exemple une sauvegarde), et son titre, sa description, son utilisateur par défaut et les fichiers ignorés.

## 4. Enregistrer une version (Valider)

Sous **Valider**, écrivez un court message disant **pourquoi** (« ajout du serveur de sauvegarde à l’inventaire ») et validez.

ConfigMagic cherche d’abord les mots de passe et les clés. S’il vous arrête, il nomme le fichier : remplacez le secret par une note disant *où il est conservé*, puis validez de nouveau.

## 5. Partager (Synchroniser)

Sur **Distant**, à partir de la v0.4.5, ce que vous regardez se rafraîchit quand cela change sur le serveur, et les messages du chat arrivent dès leur envoi ; rien n’est redessiné pendant que vous écrivez.

Appuyez sur l’icône **Synchroniser**, en haut à droite, pour envoyer vos versions au serveur et recevoir celles des autres, depuis n’importe quel onglet ; le bouton paraît quand le projet a un serveur. Posez le pointeur dessus pour lire comment le projet se synchronise tout seul ; cela se change dans la fenêtre de la roue. L’appui demande aussi s’il faut modifier la synchronisation automatique. Sous **roue → Synchroniser**, **Envoyer (push)** ne fait qu’envoyer et **Recevoir (pull)** que recevoir. Sans adresse de serveur, **Local** propose **Configurer le serveur distant**. Avec **Synchronisation automatique** réglée sur **Synchroniser à chaque validation**, cela se fait à chaque validation ; **Synchroniser dans les deux sens** reçoit aussi à l’intervalle choisi, tant que ConfigMagic est ouvert.

S'il dit que votre copie est en retard, appuyez sur **Revenir à la dernière**, vérifiez le résultat, validez si besoin, et synchronisez de nouveau.

La **Synchronisation automatique** se règle par projet, sous **roue → Synchroniser** ou au clonage. Si elle ne marche pas, **Vérifier l’auto-sync**, au même endroit, essaie une à une les choses nécessaires et dit laquelle échoue. Si votre serveur demande un mot de passe Fossil à part, saisissez-le sous **roue → Synchroniser**, dans **Ce projet demande son propre mot de passe**.

Par défaut, une nouvelle copie se synchronise dans les deux sens toutes les 15 minutes.

## 6. Regarder, annuler, revenir en arrière

- **Historique**, sur **Local** ou **Distant**, liste les dernières validations, les tickets, les pages wiki et les messages du forum. **Aller à une version** (sous **Local → Fichiers**, dans **Branches et étiquettes** du répertoire de travail) revient à une version antérieure ; **Revenir à la dernière** y retourne.
- Les **Branches** permettent d'essayer à part. **Fusionner** les ramène ; le résultat reste non enregistré pour que vous le vérifiiez, et **Annuler la dernière fusion** l'abandonne.
- **Fossil UI** (en haut de **Local**) ouvre l'interface web complète de Fossil pour votre copie (chronologie, wiki, tickets, navigateur de fichiers).

## Paramètres et menus

**Réglages de ConfigMagic** (ou **Fichier → Paramètres**, Ctrl+,) règle la langue, le thème, le dossier où les nouveaux projets sont copiés, votre gestionnaire de fichiers et le Fossil à utiliser. **Ouvrir dans le navigateur** montre la même interface dans un onglet. **Ctrl+W** (Cmd+W) ferme la fenêtre. L’application signale la sortie d’une nouvelle version ; on peut le désactiver.

## Retirer un projet de cet ordinateur

Dans **Général**, sous **Cet ordinateur** : **Retirer de la liste** l’oublie et laisse ses fichiers ; **Supprimer la copie locale** supprime ses fichiers et son fichier de dépôt. L’application dit d’abord ce qui serait perdu (travail non validé, travail jamais envoyé au serveur) et redemande. Les fichiers qui ne font pas partie du projet restent. Rien n’est touché sur le serveur.

Le bouton **↻**, à côté des listes de projets, les relit. La barre du bas dit ce que fait le bouton sous le pointeur.

## Langue

L'interface existe en anglais, en français, en russe et, à partir de la version 0.3.0 sur ordinateur, en arabe, disposée de droite à gauche (EN | FR | RU | AR sur l’écran d’accueil latéral).

## Scénarios

**Premier jour.** Installez, connectez-vous une fois si le projet l'exige, **Clonez** le projet, **Ouvrez le dossier**, regardez autour de vous. Vous n'avez encore rien changé et rien ne peut mal tourner.

**Tous les jours.** Modifiez les fichiers avec vos outils habituels, puis dans l'application : **Changements en attente** montre ce que vous avez changé, **Valider** avec un message disant *pourquoi*, **Synchroniser**. Trois clics, et un collègue a votre changement.

**Je suis hors ligne.** Tout marche sauf **Synchroniser** : modifier, valider, regarder l'historique. Les validations sont gardées sur votre ordinateur ; la **Synchronisation** suivante les envoie toutes. Avec la **Synchronisation automatique** activée, cela se fait tout seul dès que vous êtes en ligne.

**La validation a été refusée.** Le fichier semble contenir un mot de passe ou une clé. Remplacez-le par une note de l'endroit où il est gardé, validez à nouveau. Si le secret était réel, considérez-le comme exposé et changez-le ([pourquoi](admin.md#si-un-secret-a-ete-valide-par-erreur)).

**La synchro dit que je suis en retard.** Quelqu'un a enregistré un changement avant vous. **Revenir à la dernière**, vérifiez le résultat, validez si besoin, synchronisez à nouveau. Rien de vous n'est perdu.

**Je veux essayer quelque chose de risqué.** Créez une **branche** (« essai-nouvelle-structure »), travaillez dessus ; si c'est bien, **Fusionnez** (le résultat est laissé non validé pour que vous le vérifiiez), sinon **Annuler la dernière fusion** ou revenez simplement.

**J'ai besoin d'une version plus ancienne.** **Historique** montre les derniers changements ; **Aller à une version** y retourne ; **Revenir à la dernière** revient.

**L'aspect du projet.** La section **Thème** de l’onglet **Paramètres** applique le thème ConfigMagic à un projet (aperçu d'abord, rétablissement à tout moment) : voir [Thèmes](../admin/skins.md).

**L’apparence du projet.** Le thème ConfigMagic s’applique à deux endroits (aperçu d’abord, restauration à tout moment) : **roue → Réglages locaux → Thème** ne change que le fichier de dépôt de votre ordinateur, et **roue → Général → Thème**, pour les administrateurs, change le projet sur le serveur pour tout le monde. Voir [Thèmes](../admin/skins.md).

**Gérer les personnes.** Si votre administrateur l'a mis en place, **roue → Project Admin → Comptes** liste qui a un compte, en crée un, change les droits, donne un nouveau mot de passe ou supprime, depuis l'application elle-même. Le site d'administration est `https://hub.configmagic.com/admin`, ou `/admin` sur le Hub nommé dans les **Réglages** ([Site d'administration](../admin/site.md#depuis-lapplication-de-bureau-et-linterface-web)). **roue → Project Admin → Demandes d’accès** liste qui attend pour entrer, à accepter ou refuser. **Ouvrir dans hub.configmagic.com/admin** montre le projet sur ce site.

**« Accès refusé » au clonage ou à la synchronisation.** Le serveur a répondu, mais pas en votre faveur. L'application montre qui il a vu (votre e-mail et votre compte Fossil, d'après votre connexion), ce qui a été refusé (lire, copier, envoyer des changements) et une demande toute prête. **Copiez la demande** et envoyez-la à la personne qui gère ce serveur ; elle vous ajoute dans le [site d'administration](../admin/site.md). Si c'est la connexion qui n'a pas été acceptée, utilisez à nouveau **Mon compte**, et vérifiez votre mot de passe Fossil si vous en gardez un.

## La roue dentée du projet

Dans un projet ouvert, la roue dentée propose ses **réglages**, **Project Admin** à qui l’administre et, sur la page `/app/` du Hub, **Ouvrir dans l’application ConfigMagic**. Les pages web du projet (habillage 29) ont la même roue entre la langue et votre compte, avec **Hub Admin** pour les administrateurs du Hub.

## Imprimer, partager, inviter

Dans un projet ouvert, l’icône d’imprimante (ou Ctrl+P, ⌘P sur Mac) ouvre la fenêtre d’impression de votre système (qui sait aussi enregistrer en PDF) ; ce que vous lisez s’imprime en noir sur blanc, sans les commandes. L’icône de partage envoie par e-mail l’adresse de cette vue sur le serveur, la copie ou la passe à une autre application : elle ne s’ouvre que pour les personnes qui peuvent lire le projet.

Les administrateurs du projet y trouvent aussi **Inviter…**. Saisissez des noms ou des adresses e-mail ; un nom seul reçoit le domaine de votre propre adresse. Chaque personne reçoit un compte de **Lecteur** ou de **Développeur** (un compte existant garde son rôle), puis votre messagerie s’ouvre avec le message à envoyer.

## Mises à jour

L’application cherche une nouvelle version une fois par jour (cela se désactive dans les **Réglages**) et affiche **Nouvelle version disponible**. Appuyez dessus, ou **Réglages → Vérifier les mises à jour maintenant** : la version est téléchargée depuis GitHub, comparée à sa liste de sommes de contrôle, puis installée. Sous Windows le programme d’installation s’ouvre ; sous Linux le programme est remplacé et redémarre. Quand ce n’est pas possible (copie portable sous Windows, installation pour tous les utilisateurs sous Linux, macOS), vous obtenez la page de téléchargement ou la commande à lancer. L’application Android fait de même, avec l’installateur d’Android.

## Dans le navigateur

`https://hub.configmagic.com/app/` (depuis la v0.4.6) est la même interface pour vos projets du Hub, sans rien installer : le côté **Distant** et le **Chat**. Ce qui demande une copie sur votre ordinateur n’y est pas.

## Ce que montrent Local et Distant

Passer de **Local** à **Distant** et inversement garde la vue où vous êtes (depuis la v0.4.6) ; le **Chat** est un onglet à part, tout à droite, présent quand le projet a un serveur ; en le quittant on retrouve la vue où l’on était.

**Local** et **Distant** montrent dans l’application l’historique, les fichiers, les branches, les étiquettes, les tickets, le wiki, le forum et le chat du projet, et permet d’écrire des tickets, des pages wiki, des messages du forum et de la discussion. L’onglet dit où :

Le wiki liste ses pages, les plus récentes d’abord ; choisissez **Par nom** pour l’ordre alphabétique. Le **Chat** a son propre onglet, pour le chat du serveur.

Tant que ConfigMagic est ouvert, il demande une fois par minute au serveur de chaque projet s’il y a de nouveaux messages sur le chat, et le signale par un message, un compteur 💬 à côté du projet et une marque sur **Chat**. Il ne prévient pas quand l’application est fermée.

- **Distant** (par défaut quand le projet a un serveur) : le serveur, avec votre connexion et vos droits là-bas. Le serveur doit faire tourner `configmagic-server` v0.3.0 pour le chat, v0.2.2 ou plus récent pour le reste.
- **Local** : la copie de cet ordinateur, à la dernière synchronisation. C’est votre fichier, donc tout est permis ; ce que vous écrivez est enregistré au nom de l’utilisateur par défaut du projet et part au serveur à la prochaine synchronisation (tout de suite si la synchronisation automatique est activée). Le serveur peut refuser ce que vos droits là-bas ne permettent pas. Pas de discussion : Fossil ne la synchronise pas.

La modification des fichiers se fait dans le répertoire de travail, à côté de **Local → Fichiers**. Les pièces jointes et les rapports de tickets sont dans les pages de Fossil.
