# ConfigMagic.com

[English](../index.md) · **Français**

[ConfigMagic.com](https://www.configmagic.com/) est un site de gestion de configuration en tout genre !

Où ai-je mis ça ? C'était quoi déjà ce mot de passe ? Est-ce que j'ai fait ça ? ConfigMagic essaie de répondre aux questions que nous nous posons, et que nous posons à nos prestataires, à nos collègues et à d'autres. Les ambitions du site :

1. Documenter l'architecture des logiciels et des systèmes informatiques déployés
2. Documenter où sont les mots de passe et comment y accéder (sans stocker les mots de passe ou les identifiants eux-mêmes)
3. Isoler les informations de configuration propres à chaque projet

Je ne suis pas certain de la meilleure façon d'y arriver, mais j'ai le sentiment qu'en mettant tout au même endroit, avec une approche commune partagée par au moins trois personnes, on obtient quelque chose de très puissant.

## Approche actuelle

ConfigMagic gère la configuration avec [Fossil SCM](https://fossil-scm.org). Chaque *projet* a son propre dépôt Fossil autonome, et le programme `configmagic` encadre le travail quotidien, en ligne de commande, dans une interface web ou dans une application de bureau. Voir [Pourquoi Fossil](fossil.md), le [guide en ligne de commande](cli.md) et [Compiler et publier](build.md).

Le dépôt ConfigMagic (site, documentation et outil) est ici :  
[https://github.com/chris2fr/configmagic/](https://github.com/chris2fr/configmagic/)

Le site est construit avec MkDocs.

Un **projet** (le mot de Fossil lui-même) est un magasin de configuration avec son historique, comme une base de données, mais pour les configurations : un dépôt Fossil et un dossier de travail, pour un système, un serveur ou un client. Le programme, l'interface et les commandes travaillent sur des projets.

**Nouveau ici ?** Commencez par [Par où commencer](start/index.md) : un court guide pour chaque type d'utilisateur.

## Télécharger

Récupérez le programme pour Linux, macOS ou Windows sur la [page des versions](https://github.com/chris2fr/configmagic/releases) : l'outil en ligne de commande (qui contient aussi l'interface web) et les applications de bureau.

## Ce qu'il vous faut

ConfigMagic pilote [Fossil](https://fossil-scm.org). Les versions qui incluent Fossil n'ont besoin de rien d'autre ; les autres demandent de l'installer, et vous indiquent la commande pour votre système s'il manque :

| Système | Commande |
|---|---|
| Debian, Ubuntu | `sudo apt install fossil` |
| Fedora, RHEL | `sudo dnf install fossil` |
| Arch, Manjaro | `sudo pacman -S fossil` |
| macOS | `brew install fossil` |
| Windows | `scoop install fossil` ou `choco install fossil` |
| Autre | [téléchargements prêts à l'emploi](https://fossil-scm.org/home/uv/download.html) |

Pour utiliser votre propre Fossil, définissez `CONFIGMAGIC_FOSSIL=/chemin/vers/fossil`.

## Configurations hébergées

Ce sont des configurations gérées d'une manière ou d'une autre.

### TerrAfrik

https://terrafrik.configmagic.com
