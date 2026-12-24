# ConfigMagic.com

<img src="img/logo.svg" alt="Le chat de ConfigMagic, coiffé d'un grand chapeau rayé, tenant un bâton lumineux" width="240" style="float:right;margin:0 0 1rem 1rem">

[ConfigMagic.com](https://www.configmagic.com/) est un carnet web pour vos ordinateurs et vos projets, fondé sur [Fossil-SCM](https://fossil-scm.org) : wiki, tickets, forum, chat, fichiers et tout leur historique, dans un seul fichier par projet.

<div class="cm-get" markdown="0">
<a class="cm-dl" href="https://hub.configmagic.com/"><strong>Ouvrir le Hub : vos projets en ligne</strong><span>hub.configmagic.com : les lire, les écrire et les gérer dans un navigateur</span></a>
<a class="cm-dl" href="download/"><strong>⬇ Télécharger et installer</strong><span>Linux, macOS, Windows et votre téléphone</span></a>
</div>

**Installer sous Linux**, en une ligne :

```bash
wget -qO- https://www.configmagic.com/install.sh | sh
```

[Autres systèmes et détails](download.md) · **Nouveau ?** [Par où commencer](start/index.md)

## Pourquoi

Où est-ce que j’ai mis ça ? C’était quoi, ce mot de passe ? C’est moi qui ai fait ça ? ConfigMagic aide à répondre : notez comment vos systèmes sont configurés, et où sont les mots de passe (jamais les mots de passe eux-mêmes), projet par projet.

- **À vous :** un projet est un fichier `.fossil`, sur le serveur et sur votre ordinateur, tenus à jour. Fossil seul l’ouvre, avec ou sans ConfigMagic.
- **Robuste :** Fossil le range dans SQLite, et c’est avec lui que SQLite lui-même est développé.
- **Libre :** logiciel libre et gratuit, sans version payante ([sources](https://github.com/chris2fr/configmagic/)).

## Façons de l’utiliser

| Vous avez… | Utilisez |
|---|---|
| Seulement un navigateur | [Le Hub](https://hub.configmagic.com/), ou [les projets publics](https://hub.configmagic.com/public/) sans vous connecter |
| Un ordinateur | L’[application de bureau](start/app.md), la [ligne de commande](cli.md) ou l’[extension VS Code](start/vscode.md) |
| Un téléphone | L’[application Android](start/phone.md) |
| Des personnes à gérer | Les [pages d’administration](admin/site.md) |
| Votre propre serveur | [ConfigMagic Hub](start/hosting.md) |

## Projets sur notre Hub

- [LesGrandsVoisins](https://hub.configmagic.com/lesgrandsvoisins) et [Essai](https://hub.configmagic.com/essai)
- [TerrAfrik](https://terrafrik.configmagic.com)
- [Demander le vôtre](https://hub.configmagic.com/admin/permissions/new)

## Qui est qui

<table><tr>
<td style="text-align:center"><img src="img/cat.svg" alt="Le chat" width="80"><br><b>Le chat</b><br>est un guide dont le rôle change d'une image à l'autre. Ici, il garde le projet et tout son historique.</td>
<td style="text-align:center"><img src="img/dog.svg" alt="Le chien" width="80"><br><b>Le chien</b><br>c'est vous, l'utilisateur, et aussi ConfigMagic : le programme et le site qui gardent tout en ordre, avec une souris d'ordinateur.</td>
<td style="text-align:center"><img src="img/ladybug.svg" alt="La coccinelle" width="80"><br><b>La coccinelle</b><br>c'est un changement, comme la correction d'un bug : une nouvelle version de quelque chose.</td>
</tr></table>

![L'utilisateur (chien, avec ConfigMagic) travaille sur un changement (coccinelle), gardé dans un projet Fossil que les autres peuvent lire](img/diagram-overview.fr.svg)
