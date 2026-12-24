# ConfigMagic.com

<img src="img/logo.svg" alt="Le chat de ConfigMagic, coiffé d'un grand chapeau rayé, tenant un bâton lumineux" width="240" style="float:right;margin:0 0 1rem 1rem">

[ConfigMagic.com](https://www.configmagic.com/) est un carnet web ubiquitaire fondé sur Fossil-SCM, un système industriel et auto-réplicatif de gestion orientée projets informatiques.

<div class="cm-get" markdown="0">
<a class="cm-dl" href="download/"><strong>⬇ Télécharger et installer</strong><span>Linux, macOS, Windows et votre téléphone</span></a>
<a class="cm-dl" href="https://hub.configmagic.com/"><strong>Ouvrir le Hub : vos projets en ligne</strong><span>hub.configmagic.com : les lire, les écrire et les gérer dans un navigateur</span></a>
</div>

**Installer sous Linux**, en une ligne :

```bash
wget -qO- https://www.configmagic.com/install.sh | sh
```

[Autres systèmes et détails](download.md)

**Industriel** : ConfigMagic est fondé sur Fossil-SCM. Fossil-SCM utilise SQLite et est développé pour le développement du produit SQLite. SQLite est utilisé par Airbus dans ses avions et à peu près partout sur le web. Les choix de conception font que les carnets sont robustes et accessibles avec le simple fossil-scm. Cela donne une certaine garantie : un carnet ConfigMagic peut toujours être ouvert avec Fossil seul.

**Pratique** : ConfigMagic utilise tout Fossil-SCM : tickets, wiki, forum, chat, fichiers non versionnés et gestion du code source avec étiquettes et branches. Contrairement à Git, qui ne réplique que le code source, Fossil synchronise tous les éléments d'un projet : c'est une fonction de base du logiciel. Si vous avez le fichier Fossil de votre carnet, vous avez donc tout, en local, dans ce fichier.

**Ubiquitaire** : ConfigMagic utilise le mécanisme de synchronisation de Fossil-SCM. Un fichier Fossil-SCM de ConfigMagic (.fossil) peut être sur le serveur (accessible de partout par le web) ET sur votre ordinateur, pour que vous l'ayez et le chérissiez. Il contient tout ce qu'il faut et s'ouvre avec l'application Fossil-SCM de base.

**Logiciel libre et open source** : Fossil-SCM vient de SQLite et de sa propre gestion de projet industrielle, en logiciel entièrement libre et open source. Il n'y a pas de version payante. Il est utilisé par de grands acteurs qui respectent la philosophie du libre. Vous avez l'assurance d'un choix durable, sans dépendance à un fournisseur : Fossil-SCM sera toujours là, même si ConfigMagic devait s'arrêter.

## Architecture de ConfigMagic et Fossil-SCM

Au niveau le plus élémentaire, il suffit de télécharger Fossil-SCM pour avoir tout ce qu'il faut.

```bash
fossil ui -R /chemin/vers/mon_fichier.fossil
```

ConfigMagic est en fait une infrastructure plus robuste, pour manipuler commodément ce fichier Fossil-SCM, avec les composants suivants.

1. configmagic (ou configmagic.exe) : un programme en ligne de commande qui encadre fossil (de fossil-scm.org)
2. configmagic-server (ou .exe, mais un meilleur nom serait sans doute configmagic-hub) : un serveur pour plusieurs fichiers .fossil d'un dossier, servis par une interface web avec authentification unique et d'autres fonctions. Il contient les applications suivantes : fossil (« hub » ou « portail » serait peut-être un meilleur nom), qui liste les dépôts Fossil (carnets) accessibles à l'utilisateur ; admin, pour la configuration d'un projet ou de tout ConfigMagic ; acces, pour demander ou autoriser l'accès à des projets, voire créer un nouveau projet ; console, pour modifier des fichiers texte (mais c'est mieux dans ConfigMagic, je pense)
3. ConfigMagic ou ConfigMagic.exe : une application graphique pour Linux, Windows (alpha) et (à l'avenir) Mac, pour travailler avec les projets .fossil.
4. L'application mobile ConfigMagic pour Android (bêta) et (à l'avenir) iOS : essentiellement un accès distant, en lecture et écriture, depuis un téléphone, par le web
5. Les extensions ConfigMagic pour VS Code, Firefox et Chrome : en bêta

L'application cliente ConfigMagic et le Hub ConfigMagic peuvent fonctionner indépendamment l'un de l'autre. Ils vont cependant bien ensemble et garantissent une parfaite duplication.

## Services fournis par ConfigMagic

ConfigMagic fait tourner un configmagic-server ici :

- hub.configmagic.com
- hub.configmagic.com/admin/permissions
- hub.configmagic.com/admin
- hub.configmagic.com/console

Vous pouvez faire tourner votre propre Hub ConfigMagic avec le logiciel open source. Par défaut, les logiciels ConfigMagic que nous distribuons pointent vers notre Hub, mais chacun peut le changer dans les paramètres de l'application.

## À quoi sert ConfigMagic

Où ai-je mis ça ? C'était quoi déjà ce mot de passe ? Est-ce que j'ai fait ça ? ConfigMagic essaie de répondre aux questions que nous nous posons, et que nous posons à nos prestataires, à nos collègues et à d'autres. Les ambitions du site :

1. Documenter l'architecture des logiciels et des systèmes informatiques déployés
2. Documenter où sont les mots de passe et comment y accéder (sans stocker les mots de passe ou les identifiants eux-mêmes)
3. Isoler les informations de configuration propres à chaque projet

Je ne suis pas certain de la meilleure façon d'y arriver, mais j'ai le sentiment qu'en mettant tout au même endroit, avec une approche commune partagée par au moins trois personnes, on obtient quelque chose de très puissant.

## Qui est qui

<table><tr>
<td style="text-align:center"><img src="img/cat.svg" alt="Le chat" width="80"><br><b>Le chat</b><br>est un guide dont le rôle change d'une image à l'autre. Ici, il garde le projet et tout son historique.</td>
<td style="text-align:center"><img src="img/dog.svg" alt="Le chien" width="80"><br><b>Le chien</b><br>c'est vous, l'utilisateur, et aussi ConfigMagic : le programme et le site qui gardent tout en ordre, avec une souris d'ordinateur.</td>
<td style="text-align:center"><img src="img/ladybug.svg" alt="La coccinelle" width="80"><br><b>La coccinelle</b><br>c'est un changement, comme la correction d'un bug : une nouvelle version de quelque chose.</td>
</tr></table>

Le chien, avec ConfigMagic, garde un changement, et il est gardé pour tout le monde, avec son historique.

![L'utilisateur (chien, avec ConfigMagic) travaille sur un changement (coccinelle), gardé dans un projet Fossil que les autres peuvent lire](img/diagram-overview.fr.svg)

## Approche actuelle

ConfigMagic gère la configuration avec [Fossil SCM](https://fossil-scm.org). Chaque *projet* a son propre dépôt Fossil autonome, et le programme `configmagic` encadre le travail quotidien, en ligne de commande, dans une interface web ou dans une application de bureau. Voir [Pourquoi Fossil](fossil.md), le [guide en ligne de commande](cli.md) et [Compiler et publier](build.md).

Sur le serveur, le programme compagnon `configmagic-server` fait tourner le site d'administration, crée les comptes Fossil à partir des listes autorisées, reçoit les demandes d'accès et peut connecter les gens lui-même : voir [configmagic-server](admin/server.md).

Le dépôt ConfigMagic (site, documentation et outil) est ici :  
[https://github.com/chris2fr/configmagic/](https://github.com/chris2fr/configmagic/)

Le site est construit avec MkDocs.

Un **projet** (le mot de Fossil lui-même) est un magasin de configuration avec son historique, comme une base de données, mais pour les configurations : un dépôt Fossil et un dossier de travail, pour un système, un serveur ou un client. Le programme, l'interface et les commandes travaillent sur des projets.

**Nouveau ici ?** Commencez par [Par où commencer](start/index.md) : un court guide pour chaque type d'utilisateur.

## Façons de l'utiliser

| Vous avez… | Utilisez |
|---|---|
| Seulement un navigateur | Les pages du projet sur [hub.configmagic.com](https://hub.configmagic.com/), ou [les projets publics](https://hub.configmagic.com/public/), sans connexion |
| Un ordinateur | L'[application de bureau](start/app.md), la [ligne de commande](cli.md) ou l'[extension VS Code](start/vscode.md) |
| Un téléphone | L'[application Android](start/phone.md) : wiki, tickets, forum, chat, lecture des fichiers et administration |
| Des personnes à gérer | Le [site d'administration](admin/site.md) |

Récupérez le programme pour Linux, macOS ou Windows, et l'application pour votre téléphone : voir [Télécharger et installer](download.md).

## Configurations hébergées

Les sites qui composent ConfigMagic (ce site, le site d'administration, le serveur Fossil d'un dossier de dépôts et les autres) sont décrits dans [Les sites de ConfigMagic](sites.md).

Ce sont des configurations gérées d'une manière ou d'une autre.

- Principaux sous le dossier Fossil : <https://hub.configmagic.com>
  - LesGrandsVoisins : <https://hub.configmagic.com/lesgrandsvoisins>
  - Essai : <https://hub.configmagic.com/essai>
  - **Pour créer le vôtre** : <https://hub.configmagic.com/access/new>
- ConfigMagic : <https://configmagic.configmagic.com>
- TerrAfrik : <https://terrafrik.configmagic.com>
- Chris : <https://chris.configmagic.com>
- Sviatlana : <https://sviatlana.configmagic.com>
