# Les sites de ConfigMagic

ConfigMagic fait tourner un site web et un serveur sous `configmagic.com`. Cette page dit où se trouve quoi.

Le serveur, `hub.configmagic.com`, est un seul programme, `configmagic-hub` ([le programme serveur](admin/server.md)), avec une seule connexion pour tout ce qu’il sert.

| Adresse | Ce que c’est | Qui s’en sert |
|---|---|---|
| [www.configmagic.com](https://www.configmagic.com/) | Cette documentation, construite avec MkDocs (le hub la sert aussi, à `/www/`, ou [un site fait des fichiers du projet propre au Hub](admin/server.md#site-project)) | Tout le monde |
| [hub.configmagic.com](https://hub.configmagic.com/hub/) | La liste de vos projets ; chacun est à `/f/<nom>/` | Les personnes ayant accès à un projet |
| [hub.configmagic.com/public/](https://hub.configmagic.com/public/) | Les projets que tout le monde peut lire, sans connexion | Tout le monde |
| `hub.configmagic.com/admin` | L’[administration](admin/site.md) : comptes, e-mails autorisés, demandes de permissions et habillages, pour chaque projet | Les administrateurs de projet |
| `hub.configmagic.com/admin/permissions` | Demander l’accès à un projet, ou un nouveau projet | Toute personne connectée |
| `hub.configmagic.com/console/` | Modifier les fichiers d’un projet dans un navigateur, sur une copie de travail commune à ceux qui peuvent y écrire ; elle reprend toutes les 15 minutes les validations des autres quand elle n’a rien de non validé | Les personnes qui peuvent écrire dans un projet |

Tous commencent par la même barre : les liens entre ces lieux, celui où vous êtes en gras.

## Projets et permissions

- Un projet est à `hub.configmagic.com/f/<nom>/`. C’est aussi l’adresse depuis laquelle le cloner.
- Il faut être sur la liste autorisée du projet, ce qui donne un compte Fossil dans celui-ci. Ses administrateurs gèrent les deux à `hub.configmagic.com/admin/p/<nom>`.
- Une personne refusée se voit proposer de **demander l’accès** : la demande apparaît chez les administrateurs du projet, qui l’acceptent ou la refusent ([Demandes d’accès](admin/site.md)). Accepter n’envoie aucun e-mail : prévenez la personne.

## Les anciennes adresses

Avant la v0.4.0, c’étaient des sites séparés : `fossil.`, `admin.`, `acces.`, `public.` et `console.configmagic.com`. Quand un serveur passe au hub, celui-ci peut répondre à ces noms, si bien que les clones, les liens et les applications existants continuent de fonctionner ([Passer des sites séparés au hub](admin/server.md)).

## Où sont installées les pièces

L’hébergement de ces sites (services, dossiers, secrets) est tenu hors de ce dépôt. Cette documentation décrit ce que fait ConfigMagic et ce qu’il attend de l’hôte : voir [Déployer](admin/deploy.md) et [Exploitation](admin/operations.md).

## Connecté sur le site web

Le site affiche **Se connecter** dans sa barre du haut, ou votre nom avec la liste de vos projets. C’est la même connexion que celle du Hub. Votre navigateur interroge directement le Hub : le site lui-même ne garde rien.

Pour votre propre déploiement, lancez le hub avec `--website-origin https://www.example.org` (plusieurs séparés par des virgules). Le site doit être sous le même domaine enregistré que le hub. Tout script exécuté sur ce site peut lire les noms des projets de la personne connectée : ne chargez aucun script venu d’ailleurs.

## Les adresses du hub

| Adresse | Ce que c’est |
|---|---|
| `/` | Connecté : `/hub/`. Sinon le site web, si le hub le sert |
| `/hub/` | Vos projets |
| `/f/<nom>` | Le projet (aussi l’adresse que Fossil clone et synchronise) |
| `/app/<nom>` | L’interface de l’application pour lui |
| `/app/<nom>/admin/` | Ses comptes et droits |
| `/admin/` | Ce que vous administrez : l’entrée de chaque administration |
| `/hub/admin/` | L’administration de ConfigMagic |
| `/console/`, `/www/` | La console, le site web |

Les anciennes adresses fonctionnent toujours. `?lang=fr` (en, es, ru, ar) choisit une langue, qui est retenue.
