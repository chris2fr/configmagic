# Travailler avec les fichiers : l'application

Utilisez l'application quand vous voulez les **fichiers** du projet sur votre ordinateur : configuration, scripts, documents. Vous les modifiez avec vos outils habituels, puis vous partagez vos changements.

![La boucle : cloner, modifier, valider (les secrets sont refusés), synchroniser, recommencer](../img/diagram-files.fr.svg)

## 1. Installer

Téléchargez depuis la [page des versions](https://github.com/chris2fr/configmagic/releases).

| Système | Téléchargement | Ensuite |
|---|---|---|
| Windows | `ConfigMagic-windows-amd64-setup.exe` (installateur), ou `ConfigMagic-windows-amd64.zip` | Lancez l’installateur ; ou décompressez et ouvrez `ConfigMagic.exe`. Windows peut signaler un éditeur inconnu : *Informations complémentaires → Exécuter quand même*. |
| Windows sur Arm (PC Snapdragon, Windows sur Mac avec Parallels) | `ConfigMagic-windows-arm64-setup.exe`, ou `ConfigMagic-windows-arm64.zip` | Mêmes étapes. Version native avec Fossil inclus ; l'auteur ne l'a pas encore lancée sur du vrai matériel Arm. La version amd64 fonctionne aussi, par l'émulation de Windows. |
| macOS | `ConfigMagic-macos-universal.zip` | Décompressez, puis **clic droit sur l'application → Ouvrir** la première fois. |
| Linux | `ConfigMagic-linux-amd64.tar.gz` | Décompressez et lancez `./install.sh`. ConfigMagic apparaît dans votre menu. Sous Manjaro/Arch, faites d'abord `sudo pacman -S webkit2gtk-4.1`. |

Les applications ne sont pas encore signées, d'où ces avertissements. Le téléchargement inclut le programme Fossil dont elle a besoin sous Linux, Windows et macOS.

## La fenêtre

À gauche, vos projets, puis **Mon compte**, **Ouvrir un existant** (l’écran d’accueil), **Cloner depuis le serveur**, **Importer un fichier** et **Nouveau projet**, puis **Réglages de ConfigMagic** et **Ouvrir dans le navigateur**. **☰** masque et affiche cette colonne.

Un projet a quatre onglets : **Dossier** (votre dossier de travail : modifications, branches, historique), **Base** (ce que contient le projet, voir plus bas), **Distant** (le serveur : adresse, connexion, synchronisation, son historique à la dernière synchronisation) et **Paramètres** (son aspect, les comptes, et **Ouvrir le dossier avec**, pour ouvrir le dossier de ce projet avec un autre programme).

## 2. Copier un projet sur votre ordinateur

Si le projet est derrière la connexion de l'équipe, **connectez-vous d'abord une fois** : **Mon compte**, le premier bouton à gauche, puis **Se connecter**, et approuvez dans le navigateur. Une seule connexion vaut pour tous les sites de ConfigMagic. Pour un autre serveur, ouvrez-y **Un autre serveur**.

Appuyez sur **Cloner depuis le serveur**, à gauche. Vos projets sur le serveur y sont listés une fois connecté. Pour cloner par son adresse, saisissez d'abord le nom du projet : l'adresse en dessous se remplit seule (`https://fossil.configmagic.com/` suivi du nom, par exemple `https://fossil.configmagic.com/sviatlana`). Les noms deviennent de simples noms de fichier en minuscules (lettres, chiffres, `.` `_` `-`). Pour cloner depuis un autre serveur, modifiez l'adresse, ou changez le serveur de départ dans **Réglages → Serveur pour Cloner**. Puis **Cloner** ; le projet apparaît dans la liste.

Pour démarrer un projet qui n'existe pas encore sur le serveur, appuyez sur **Créer sur le serveur…** (aussi *Sites → Créer un projet sur le serveur*). La page de création du serveur s'ouvre dans votre navigateur ; une fois le projet créé, revenez le cloner par son nom.

**Gérer la liste.** *Fichier → Gérer les projets…* montre tous les projets connus de l'application (la liste est dans `~/.configmagic/groups.json`). Vous pouvez renommer un projet, l'orienter vers un autre dossier (après avoir déplacé le dossier à la main, par exemple) ou l'oublier. Oublier ne fait que l'enlever de la liste ; le dossier et le dépôt restent sur le disque. Un projet dont le dossier a disparu est signalé.

**Dans l'autre sens.** Pour un projet commencé sur votre poste, ouvrez-le, puis dans son onglet **Distant** appuyez sur **Le créer sur le serveur…**, et une fois créé sur **Publier sur le serveur** : l'adresse est proposée d'après le nom du projet, et tout est envoyé. Le projet doit être nouveau sur le serveur : Fossil refuse d'envoyer un projet vers un projet du serveur d'identité différente. Pour travailler sur un projet qui y existe déjà, clonez-le.

Si vous avez déjà un projet sur votre ordinateur, utilisez **Ouvrir un existant** pour un dossier, ou **Importer un fichier** pour un fichier `.fossil`.

## 3. Modifier des fichiers

Dans l’onglet **Dossier** du projet, cliquez sur **Ouvrir le dossier** pour ouvrir le dossier de travail du projet dans votre gestionnaire de fichiers. Modifiez les fichiers comme d'habitude. De retour dans ConfigMagic, **Modifications en attente** liste ce que vous avez changé ; **Voir les différences** montre précisément quoi.

## 4. Enregistrer une version (Valider)

Saisissez un court message qui dit **pourquoi** (« ajout du serveur de sauvegarde à l'inventaire ») et appuyez sur **Valider**.

ConfigMagic vérifie d'abord l'absence de mots de passe et de clés. S'il vous arrête, il nomme le fichier : remplacez le secret par une note disant *où il est rangé*, puis validez de nouveau.

## 5. Partager (Synchroniser)

Appuyez sur **Synchroniser** pour envoyer vos versions au serveur et recevoir celles des autres. Avec **Synchronisation automatique** réglée sur **À la validation**, cela se fait à chaque validation ; **Dans les deux sens** reçoit aussi à l’intervalle choisi, tant que ConfigMagic est ouvert.

S'il dit que votre copie est en retard, appuyez sur **Revenir à la dernière**, vérifiez le résultat, validez si besoin, et synchronisez de nouveau.

La **Synchronisation automatique** se règle par projet, dans l’onglet **Distant** ou au clonage. Si elle ne marche pas, **Vérifier l’auto-sync**, au même endroit, essaie une à une les choses nécessaires et dit laquelle échoue. Si votre serveur demande un mot de passe Fossil à part, saisissez-le dans le même onglet sous **Ce projet demande son propre mot de passe**.

## 6. Regarder, annuler, revenir en arrière

- **Historique**, au bas de l’onglet **Dossier**, liste les dernières validations, les tickets, les pages wiki et les messages du forum, chacun avec un lien. **Aller à une version** revient à une version antérieure ; **Revenir à la dernière** y retourne.
- Les **Branches** permettent d'essayer à part. **Fusionner** les ramène ; le résultat reste non enregistré pour que vous le vérifiiez, et **Annuler la dernière fusion** l'abandonne.
- **Ouvrir l'interface Fossil** ouvre l'interface web complète de Fossil pour votre copie (chronologie, wiki, tickets, navigateur de fichiers).

## Paramètres et menus

**Réglages de ConfigMagic** (ou **Fichier → Paramètres**, Ctrl+,) règle la langue, le thème, le dossier où les nouveaux projets sont copiés, votre gestionnaire de fichiers et le Fossil à utiliser. **Ouvrir dans le navigateur** montre la même interface dans un onglet. **Ctrl+W** (Cmd+W) ferme la fenêtre. L’application signale la sortie d’une nouvelle version ; on peut le désactiver.

## Langue

L'interface existe en anglais, en français et en russe (EN | FR | RU en haut du menu latéral).

## Scénarios

**Premier jour.** Installez, connectez-vous une fois si le projet l'exige, **Clonez** le projet, **Ouvrez le dossier**, regardez autour de vous. Vous n'avez encore rien changé et rien ne peut mal tourner.

**Tous les jours.** Modifiez les fichiers avec vos outils habituels, puis dans l'application : **Changements en attente** montre ce que vous avez changé, **Valider** avec un message disant *pourquoi*, **Synchroniser**. Trois clics, et un collègue a votre changement.

**Je suis hors ligne.** Tout marche sauf **Synchroniser** : modifier, valider, regarder l'historique. Les validations sont gardées sur votre ordinateur ; la **Synchronisation** suivante les envoie toutes. Avec la **Synchronisation automatique** activée, cela se fait tout seul dès que vous êtes en ligne.

**La validation a été refusée.** Le fichier semble contenir un mot de passe ou une clé. Remplacez-le par une note de l'endroit où il est gardé, validez à nouveau. Si le secret était réel, considérez-le comme exposé et changez-le ([pourquoi](admin.md#si-un-secret-a-ete-valide-par-erreur)).

**La synchro dit que je suis en retard.** Quelqu'un a enregistré un changement avant vous. **Revenir à la dernière**, vérifiez le résultat, validez si besoin, synchronisez à nouveau. Rien de vous n'est perdu.

**Je veux essayer quelque chose de risqué.** Créez une **branche** (« essai-nouvelle-structure »), travaillez dessus ; si c'est bien, **Fusionnez** (le résultat est laissé non validé pour que vous le vérifiiez), sinon **Annuler la dernière fusion** ou revenez simplement.

**J'ai besoin d'une version plus ancienne.** **Historique** montre les derniers changements ; **Aller à une version** y retourne ; **Revenir à la dernière** revient.

**L'aspect du projet.** La section **Thème** de l’onglet **Paramètres** applique le thème ConfigMagic à un projet (aperçu d'abord, rétablissement à tout moment) : voir [Thèmes](../admin/skins.md).

**Gérer les personnes.** Si votre administrateur l'a mis en place, la section **Comptes** du projet liste qui a un compte, en crée un, change les droits, donne un nouveau mot de passe ou supprime, depuis l'application elle-même. Réglez d'abord l'adresse du site d'administration dans **Réglages** ([Site d'administration](../admin/site.md#depuis-lapplication-de-bureau-et-linterface-web)).

**« Accès refusé » au clonage ou à la synchronisation.** Le serveur a répondu, mais pas en votre faveur. L'application montre qui il a vu (votre e-mail et votre compte Fossil, d'après votre connexion), ce qui a été refusé (lire, copier, envoyer des changements) et une demande toute prête. **Copiez la demande** et envoyez-la à la personne qui gère ce serveur ; elle vous ajoute dans le [site d'administration](../admin/site.md). Si c'est la connexion qui n'a pas été acceptée, utilisez à nouveau **Mon compte**, et vérifiez votre mot de passe Fossil si vous en gardez un.

## L’onglet Base

À partir de la version 0.2.11, **Base** montre dans l’application l’historique, les fichiers, les branches, les étiquettes, les tickets, le wiki, le forum et la discussion du projet, et permet d’écrire des tickets, des pages wiki, des messages du forum et de la discussion. Le commutateur en haut dit où :

- **Distant** (par défaut quand le projet a un serveur) : le serveur, avec votre connexion et vos droits là-bas. Le serveur doit faire tourner `configmagic-server` v0.2.11 pour la discussion, v0.2.2 ou plus récent pour le reste.
- **Local** : la copie de cet ordinateur, à la dernière synchronisation. C’est votre fichier, donc tout est permis ; ce que vous écrivez est enregistré au nom de l’utilisateur par défaut du projet et part au serveur à la prochaine synchronisation (tout de suite si la synchronisation automatique est activée). Le serveur peut refuser ce que vos droits là-bas ne permettent pas. Pas de discussion : Fossil ne la synchronise pas.

La modification des fichiers reste dans l’onglet **Dossier**. Les pièces jointes et les rapports de tickets sont dans les pages de Fossil.
