# Ce que fait chaque partie

Configmagic a quatre façons principales d'atteindre un projet, et une [extension VS Code](start/vscode.md) pour qui travaille dans cet éditeur. Elles partagent les mêmes projets et le même historique, mais chacune est bonne pour des choses différentes.

![Quatre façons d'entrer : Fossil natif, l'application de bureau, le site d'administration et l'appli mobile atteignent le même projet](img/diagram-ways.fr.svg)

| Partie | Ce que c'est | Où ça tourne |
|---|---|---|
| **Fossil natif** | Les pages web de Fossil (et le programme `fossil`) sur le serveur, ou sur votre ordinateur avec `configmagic ui` | Dans un navigateur |
| **Bureau** | L'application de bureau Configmagic, et `configmagic gui`, qui est la même fenêtre dans votre navigateur | Sur votre ordinateur |
| **Admin** | Le site d'administration (`configmagic serve-admin`, ou `configmagic-server` : voir [le programme serveur](admin/server.md)) | Dans un navigateur, pensé aussi pour les téléphones |
| **Application mobile** | L'application Android, avec ses propres écrans. L'application iPhone n'est pas prête | Sur votre téléphone |

Dans les tableaux, **Oui** veut dire que ça le fait, **En partie** est expliqué dans la case, et **Non** veut dire qu'il faut une autre partie. La [ligne de commande](cli.md) sait tout faire ce que fait la colonne Bureau, et plus.

## Nouveau dans la v0.6.16

- Les liens vers les tickets, les messages du forum et les pages de wiki s’ouvrent dans l’application.
- Une discussion s’ouvre sur son dernier message.
- Les clés d’accès sont aussi acceptées comme jeton porteur.

## Nouveau dans la v0.6.15

- Coffres de mots de passe (KeePass) lus et écrits dans Configmagic, sur ordinateur et Android.
- « me » peut être chiffré sur le disque, sous Linux, macOS et Windows.
- Le Hub peut écouter sur un socket Unix.
- « Code » et « Téléchargements », limites sur les gros fichiers et taille de chaque projet.

## Nouveau dans la v0.6.14

- L’adresse d’un serveur suffit pour s’y connecter : il donne son service de connexion et le nom du client.
- Les listes peuvent être triées, et les tickets filtrés.
- **Fichier → Exporter…** : un projet en fichier .fossil, ou vers un serveur.
- Le message de synchronisation montre son déroulement et se ferme tout seul.

## Nouveau dans la v0.6.13

- Les fichiers non versionnés un par un : chacun est comparé à celui du serveur et envoyé ou récupéré séparément ; rien ne s’échange tout seul.
- Les demandes en attente s’affichent sur la page d’accueil du Hub et sur l’écran de départ de l’application.
- Sur la page d’accueil du Hub, les projets viennent en premier et la carte entière d’un projet l’ouvre ; **Ouvrir dans l’application** remplace Local.
- Fossil UI s’ouvre déjà connecté, depuis l’application de bureau.
- Le projet propre au Hub, `hub`, est public.
- `configmagic deskapp` ouvre l’application de bureau.
- Les Emplacements de l’application commencent par **Accueil** et **Récents**.

## Nouveau dans la v0.6.12

- Un avertissement sur un projet dont le serveur utilise une autre version de Fossil ; les deux versions figurent dans ses réglages de synchronisation.
- Une barre d’outils qui suit l’onglet, de nouveaux menus (Fichier, Édition, Affichage, Administration, Aide), un projet fait des fichiers d’un dossier et de nouvelles marques de projet : dossier, cylindre, ou dossier debout dans un cylindre.
- Des onglets dans l’application de bureau et l’application web : Bienvenue et un par projet, déplaçables dans une fenêtre à part. Bienvenue présente les emplacements : Mes projets, Local, Hub (publics, protégés, privés).
- Un seul programme : `configmagic webapp`, `configmagic hub`, `configmagic deskapp`, `cmcli` pour la ligne de commande ; sans commande, il ouvre l’application de bureau là où elle est installée. Une page de manuel (`man configmagic`).
- La page du Hub commence par un tableau de bord : des chiffres et l’activité récente de vos projets.
- Une clé d’accès en écriture peut utiliser le chat du projet.
- Un bouton **copier** sur chaque bloc de code du site du Hub.

## Nouveau dans la v0.6.11

- **Mon compte** propose un **Fuseau horaire** (Europe/Paris par défaut) : les applications web, de bureau et Android affichent les heures dans ce fuseau, et le Hub le garde pour vos autres appareils. Les pages de Fossil restent en UTC.
- Les programmes publiés n’utilisent que le Fossil 2.28 qu’ils contiennent.
- Une validation passe quand la synchronisation automatique de Fossil est refusée mais que vous êtes connecté.

## Nouveau dans la v0.6.10

- L’administration web est aussi en arabe.
- Dans l’application, un bouton **Se connecter** remplace l’erreur des onglets Utilisateurs et Demandes d’accès ; un projet sans serveur n’a pas ces onglets.
- Dans l’application Android, chaque projet a sa couleur d’icône, avec sa lettre ou son logo.
- Dans l’application Android, le signe de qui peut lire chaque projet est aligné à droite.

## Nouveau dans la v0.6.9

- Les détails d’un ticket se replient, et à partir de trois remarques, **Tout replier** et **Tout déplier** se placent au-dessus ; une remarque repliée montre sa première ligne. Dans les applications, les messages du forum se replient de même.
- Un export Markdown donne le lien vers son original ([Exports](exports.md)).
- Chaque projet a sa couleur d’icône, et peut avoir un logo : **roue dentée → Général** dans l’application, pour un fichier de cet ordinateur comme pour un projet du Hub, ou **Project Admin → Général** sur le Hub. Ils restent dans le projet (la page wiki `configmagic.json` et un fichier non versionné).
- Un assistant IA peut lire un projet par [MCP](mcp.md).
- Sur la page d’accueil du Hub, l’onglet **Local** donne l’application pour votre système.

## Fichiers et versions

| Fonction | Fossil natif | Bureau | Admin | Appli mobile |
|---|---|---|---|---|
| Parcourir les fichiers, l’historique, les branches et les étiquettes | Oui | Oui : **Local** (votre copie) et **Distant** (le serveur) | Non | Oui ; les fichiers s’ouvrent ou s’enregistrent, sans être modifiés |
| Voir le dossier de travail fichier par fichier, avec ce qui est modifié ou pas encore ajouté | Non | Oui | Non | Non |
| Copier un projet sur votre ordinateur (clone), ou ouvrir un projet que vous avez déjà | Non | Oui ; les projets du serveur que vous n’avez pas encore sont listés | Non | Non |
| Retrouver un projet dont le dossier ou le fichier a disparu | Non | Oui | Non | Non |
| Modifier les fichiers de travail avec vos outils | Non | Oui (ouvrir le dossier de travail) | Non | Non |
| Ajouter de nouveaux fichiers au projet | Avec le programme `fossil` | Oui, à part de la validation | Non | Non |
| Voir les changements en attente et les différences exactes | Oui, sur le serveur | Oui, sur votre ordinateur | Non | Non |
| Valider, avec la vérification qui refuse mots de passe et clés | En partie : le programme `fossil` valide, mais sans la vérification de Configmagic | Oui | Non | Non |
| Créer une branche, changer, fusionner, annuler la dernière fusion ; étiqueter une version | En partie : avec le programme `fossil` | Oui | Non | Non |
| Revenir à une version antérieure, ou à la dernière | Oui | Oui | Non | Non |
| Synchroniser avec le serveur (y compris derrière la connexion unique) | En partie : `fossil sync` marche, mais pas derrière la passerelle de connexion | Oui | Non | Non |
| Enregistrer une copie du fichier de dépôt, le déplacer ou en utiliser une autre copie | Avec le programme `fossil` | Oui | Non | Non |
| Démarrer un nouveau projet | Non | Oui | Non | Non |
| Le commencer avec des pages, des fichiers et des types de tickets (à partir de v0.2.7) | Non | Oui | Non | Non |
| « Ajouter… » un serveur, un service ou un accès avec un court formulaire (à partir de v0.2.7) | Non | Oui | Non | Non |

## Wiki, tickets et discussion

| Fonction | Fossil natif | Bureau | Admin | Appli mobile |
|---|---|---|---|---|
| Lire et modifier le wiki, par date ou par nom | En partie : par nom | Oui (v0.3.0), avec la vérification qui refuse les mots de passe | Non | Oui, avec la même vérification |
| Renommer ou supprimer une page du wiki | Non | Oui (v0.3.0) | Non | Oui (v0.2.6) |
| Créer et suivre des tickets | Oui | Oui (v0.3.0), avec la même vérification | Non | Oui, avec la même vérification |
| Forum : lire, écrire, répondre, modifier, supprimer, approuver | Oui | Oui (v0.3.0), selon vos droits | Non | Oui (v0.2.9), selon vos droits |
| Chat en direct | Oui | Oui (v0.3.0), sur le serveur | Non | Oui (v0.3.0) |
| Recherche | Oui | Non : utilisez **Open Local Fossil UI** | Non | Non |

## Apparence (thèmes)

| Fonction | Fossil natif | Bureau | Admin | Appli mobile |
|---|---|---|---|---|
| Choisir parmi les thèmes intégrés de Fossil | Oui | Non | Non | Non |
| Appliquer le thème Configmagic (français, anglais, arabe ; accessible ; mise en page téléphone) | En partie : un administrateur Fossil peut coller les fichiers du thème à la main | Oui | Oui | Non |
| Voir quel thème et quelle version a un projet, et s'il est à jour | Non | Oui | Oui | Non |
| Mettre à jour tous les thèmes anciens d'un coup (à partir de v0.2.6) | Non | Non | Oui | Non |
| Prévisualiser les changements sans rien écrire | Non | Oui | Oui | Non |
| Rétablir le thème précédent | Non | Oui | Oui | Non |
| Choisir ce que `/` affiche (page d'accueil) | En partie : un réglage de Fossil | Oui | Oui | Non |
| Créer les pages wiki de départ | Non | Oui | Oui | Non |

## Personnes et accès

| Fonction | Fossil natif | Bureau | Admin | Appli mobile |
|---|---|---|---|---|
| Lister les comptes d'un projet | Oui (*Admin → Users* de Fossil, pour ses administrateurs) | En partie : demande l'adresse du site d'administration et une connexion (voir plus bas) | Oui | Oui, par le site d'administration |
| Créer un compte, avec un mot de passe généré affiché une seule fois | Oui, avec un mot de passe que vous choisissez | En partie (voir plus bas) | Oui | Oui |
| Changer les droits d'un compte | Oui | En partie (voir plus bas) | Oui | Oui |
| Donner un nouveau mot de passe | Oui | En partie (voir plus bas) | Oui | Oui |
| Supprimer un compte | Oui | En partie (voir plus bas) | Oui | Oui |
| Tenir la liste des adresses e-mail autorisées à se connecter | Non | Non | Oui | Oui |
| Règles de sécurité (le dernier administrateur ne peut pas être retiré ; seuls les administrateurs globaux touchent aux comptes de configuration) | Non | Appliquées par le site d'administration | Oui | Appliquées par le site d'administration |
| Journal d'audit de chaque changement | Non | Le site d'administration l'écrit | Oui | Le site d'administration l'écrit |

**Bureau et comptes :** **roue → Hub Admin → Comptes** et **→ Demandes d’accès** passent par le site d’administration, car les comptes sont sur le serveur. C’est `https://configmagic.com/admin`, sauf si les **Réglages** en désignent un autre ; connectez-vous une fois avec le bouton **Mon compte** (ou `configmagic login`). Cela ne marche que si la passerelle de connexion du site accepte le jeton de cette connexion ; sinon l’application le dit.

## À l'usage

| Fonction | Fossil natif | Bureau | Admin | Appli mobile |
|---|---|---|---|---|
| Demande une installation | Non | Oui | Non | Oui |
| Marche sans réseau | Non (seulement `configmagic ui` sur votre copie locale) | Oui, sauf synchronisation et comptes | Non | Non |
| Se mettre à jour | Non | Dit qu’une nouvelle version est sortie | Non | Android : la télécharge et l’installe (v0.3.0) |
| Se mettre à jour | Non | Dit qu’une nouvelle version est sortie | Non | Android : la télécharge et l’installe (v0.3.0) |
| Anglais, français et russe ; arabe sur ordinateur (v0.3.0) | En partie : le thème Configmagic ajoute le français et l'arabe | Oui | Oui, sans l’arabe | Oui, sans l’arabe |
| Clair et sombre | Oui, avec le thème Configmagic | Oui, suit le système ou votre choix | Oui | Oui, suit le système |
| Clavier et lecteurs d'écran | Oui, avec le thème Configmagic (vérifié avec des outils automatiques) | Oui (vérifié avec des outils automatiques et l'arbre d'accessibilité de la fenêtre) | Pas encore vérifié | Pas encore vérifié |
| Connexion avec l'authentification unique de l'équipe | Oui, dans le navigateur | Oui, avec le bouton **Mon compte** (ou la ligne de commande) | Oui, dans le navigateur | Oui |

## Ce qui n'est pas prouvé

- Personne n’a encore essayé l’application iPhone.
- Les écrans d’un projet sur ordinateur sont testés dans un navigateur, pas encore dans la fenêtre de bureau sur chaque système.
- Les écrans **Comptes**, **Demandes d’accès** et **Thème** (distant) de l’application de bureau marchent contre une passerelle simulée dans les tests ; il faut que la vraie passerelle accepte les connexions de l’application ou de la ligne de commande.
- Les programmes pour Windows sur Arm n’ont pas tourné sur un vrai matériel Arm, et les versions macOS et Windows n’ont pas été testées par l’auteur sur ces systèmes.
- Personne n’a utilisé de lecteur d’écran sur aucune d’elles.

## Aide

Chaque vue a son animal, et chaque animal une courte page : la coccinelle pour commencer, le chat pour un projet, la souris pour demander, le chien pour l’administration. Appuyez sur **F1**, utilisez **?** dans la barre du haut, ou touchez l’animal. En français, anglais et espagnol ; sur l’ordinateur, la page s’ouvre dans sa propre fenêtre (depuis v0.6.5).

## Laquelle utiliser ?

- Lire ou écrire le wiki, les tickets ou le forum : **Fossil natif** dans un navigateur, l’onglet **Local** ou **Distant** de l’application de **Bureau**, ou l’**application mobile**.
- Travailler sur des fichiers : **Bureau** (ou la ligne de commande).
- Donner un accès, réinitialiser un mot de passe, changer l’aspect d’un projet : **Admin** (ou l’onglet Réglages du projet dans **Bureau**).
- Sur votre téléphone : l’**application mobile** ou le navigateur ; utilisez un ordinateur pour les fichiers.
