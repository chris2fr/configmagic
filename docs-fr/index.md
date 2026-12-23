# ConfigMagic.com

<img src="img/logo.svg" alt="Le chat de ConfigMagic, coiffé d'un grand chapeau rayé, tenant un bâton lumineux" width="240" style="float:right;margin:0 0 1rem 1rem">

[ConfigMagic.com](https://www.configmagic.com/) est un site de gestion de configuration en tout genre !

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
| Seulement un navigateur | Les pages du projet sur [fossil.configmagic.com](https://fossil.configmagic.com/), ou [les projets publics](https://public.configmagic.com/), sans connexion |
| Un ordinateur | L'[application de bureau](start/app.md), la [ligne de commande](cli.md) ou l'[extension VS Code](start/vscode.md) |
| Un téléphone | L'[application Android](start/phone.md) : wiki, tickets, forum, discussion, lecture des fichiers et administration |
| Des personnes à gérer | Le [site d'administration](admin/site.md) |

## Télécharger

Récupérez le programme pour Linux, macOS ou Windows, et l'application pour votre téléphone : voir [Télécharger et installer](download.md).

## Configurations hébergées

Les sites qui composent ConfigMagic (ce site, le site d'administration, le serveur Fossil d'un dossier de dépôts et les autres) sont décrits dans [Les sites de ConfigMagic](sites.md).

Ce sont des configurations gérées d'une manière ou d'une autre.

- Principaux sous le dossier Fossil : <https://fossil.configmagic.com>
  - LesGrandsVoisins : <https://fossil.configmagic.com/lesgrandsvoisins>
  - Essai : <https://fossil.configmagic.com/essai>
  - **Pour créer le vôtre** : <https://acces.configmagic.com/nouveau>
- ConfigMagic : <https://configmagic.configmagic.com>
- TerrAfrik : <https://terrafrik.configmagic.com>
- Chris : <https://chris.configmagic.com>
- Sviatlana : <https://sviatlana.configmagic.com>
