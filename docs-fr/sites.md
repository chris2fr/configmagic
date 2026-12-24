# Les sites de ConfigMagic

ConfigMagic fait tourner quelques sites sous `configmagic.com`. Cette page dit à quoi sert chacun et comment ils s'articulent.

`hub.configmagic.com` est un seul programme, `configmagic-hub` ([le programme serveur](admin/server.md)) : les projets à `/<nom>/`, l’administration à `/admin/` et les demandes d’accès à `/access/`, avec une seule connexion.

| Site | Ce que c'est | Qui s'en sert |
|---|---|---|
| [www.configmagic.com](https://www.configmagic.com/) | Cette documentation, construite avec MkDocs | Tout le monde |
| `configmagic.configmagic.com` | Le projet de configuration de ConfigMagic lui-même : un projet Fossil qui garde comment ConfigMagic est exploité (procédures, où sont les choses, aucun secret). Son contenu de départ est dans `projects/configmagic/` dans les sources | Les personnes qui exploitent ConfigMagic |
| [public.configmagic.com](https://public.configmagic.com/) | Les projets que tout le monde peut lire, sans connexion | Tout le monde |
| `hub.configmagic.com/admin` | Le [site d'administration](admin/site.md) : comptes, e-mails autorisés, demandes d'accès et thèmes, pour chaque projet | Les administrateurs de projet |
| `hub.configmagic.com` | Un serveur Fossil pour tout un dossier de dépôts : chaque dépôt placé dans `/var/fossil/fossil` y est servi | Les personnes ayant accès à l'un de ces dépôts |
| `hub.configmagic.com/access` | La page de demande : une personne refusée par la barrière demande l'accès | Toute personne refusée |
| `console.configmagic.com` | Modifier les fichiers d'un projet dans un navigateur, sur une copie de travail commune à ceux qui peuvent y écrire (`configmagic-server console`) | Les personnes qui peuvent écrire dans un projet |
| `terrafrik.configmagic.com` | Un projet hébergé à part, avec sa propre liste autorisée | L'équipe TerrAfrik |

Tous commencent par la même barre : les liens entre les sites, celui où vous êtes en gras.

## Comment on atteint un projet

- Un projet sur son propre hôte, comme `terrafrik.configmagic.com`, est un **projet plat** : son nom sur le site d'administration est le nom simple (`terrafrik`) et sa liste autorisée est `terrafrik.txt`.
- Un dépôt du dossier partagé servi par `hub.configmagic.com` est un **projet en sous-dossier** : le site d'administration l'appelle `fossil/<nom>` et sa liste autorisée est `fossil~<nom>.txt` (le `/` s'écrit `~`). Voir [Projets en sous-dossiers](admin/site.md).
- Un seul site d'administration, `hub.configmagic.com/admin`, sert les deux sortes. Un administrateur général voit tous les projets ; un administrateur de projet ne voit que les siens.

## Se connecter et être refusé

Chaque hôte est derrière la même barrière d'authentification unique ([Authentification unique](sso.md)). La barrière laisse passer les personnes de la liste de l'hôte ; pour `hub.configmagic.com`, c'est le fichier tenu par `serve-admin --host-list` : les administrateurs plus les listes des projets `fossil/<nom>`. Être laissé passer par la barrière ne donne **pas** accès à tous les dépôts : il faut aussi un compte Fossil dans ce dépôt, qu'un administrateur crée sous **Utilisateurs**.

Quand la barrière refuse quelqu'un, la page 403 peut montrer **Demander l'accès**. Il mène à `hub.configmagic.com/access`, qui écrit un fichier de demande ; les administrateurs du projet la voient alors sous **Demandes d'accès** sur le site d'administration et l'acceptent ou la refusent ([Demandes d'accès](admin/site.md)). Accepter ajoute l'e-mail à la liste et n'envoie aucun e-mail : prévenez la personne. À partir de v0.2.6, accepter crée aussi le compte Fossil ; avant, créez-le sous **Utilisateurs**.

## Où sont installées les pièces

L'hébergement de ces sites (services, barrière, dossiers, secrets) est tenu hors de ce dépôt. Cette documentation décrit ce que fait ConfigMagic et ce qu'il attend de l'hôte : voir [Déployer](admin/deploy.md) et [Exploitation](admin/operations.md).
