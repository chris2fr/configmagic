# Logos et langage visuel

Ce que veut dire chaque dessin de Configmagic, et comment ils se combinent.

## Le logo : le chat

![Le chat de Configmagic au chapeau rayé, avec son bâton](img/logo.svg){ width="140" } ![La tête du chat](img/icon.svg){ width="72" }

Le chat, c’est Configmagic : le guide, au haut chapeau rayé, sur une carte argentée à filet vert pâle. Le **logo entier** (chat et bâton) sert au site, au README et à la fenêtre À propos ; la **tête** sert d’icône à l’application, à l’extension de navigateur, à l’extension VS Code et à l’onglet du navigateur. À 16 pixels, la tête n’a pas de carte.

Les originaux sont dans `branding/` ; `scripts/make-logo.py` écrit les copies (voir `branding/README.md`).

## Les quatre animaux

| | Animal | Son sujet |
|---|---|---|
| ![Coccinelle](img/ladybug.svg){ width="56" } | Coccinelle | les premiers pas ; dans les images, un changement à trouver |
| ![Chat](img/cat.svg){ width="56" } | Chat | un projet |
| ![Souris](img/mouse.svg){ width="56" } | Souris | demander : un accès, un projet |
| ![Chien](img/dog.svg){ width="56" } | Chien | l’administration ; dans les images, vous au travail |

Chaque vue montre son animal, et chaque animal ouvre une courte page d’aide (**F1** ou **?**).

## Les marques de projet : où est un projet

La marque d’un projet se lit par couches : sa **forme** dit où il est, sa **couleur** et sa **lettre ou son logo** disent de quel projet il s’agit, et le **signe à côté** dit qui peut le lire.

| Marque | Où est le projet |
|---|---|
| ![Un dossier : seulement sur cet ordinateur](img/mark-here.svg){ width="44" } | Un dossier : seulement sur cet ordinateur |
| ![Un cylindre : seulement sur le Hub](img/mark-hub.svg){ width="44" } | Un cylindre : seulement sur le Hub |
| ![Un dossier debout dans un cylindre : les deux, synchronisés](img/mark-synchronised.svg){ width="44" } | Un dossier debout dans un cylindre : les deux, synchronisés |

La couleur est celle que le projet a choisie ; sinon son nom en donne une, la même partout. Le logo propre d’un projet remplace la lettre. Les contours sont foncés en thème clair et clairs en thème sombre ; le dessus du cylindre est un peu plus clair, sauf derrière la languette du dossier.

## Qui peut le lire

Un signe et une couleur chacun. Dans les listes le signe est plein ; à côté du nom d’un projet ouvert il est au trait.

| Signe | Sens |
|---|---|
| ![Local (gris, écran blanc) : seulement sur cet ordinateur, sans serveur](img/sign-local.svg){ width="28" } | Local (gris, écran blanc) : seulement sur cet ordinateur, sans serveur |
| ![Public (globe vert) : tout le monde peut lire](img/sign-public.svg){ width="28" } | Public (globe vert) : tout le monde peut lire |
| ![Protégé (groupe jaune) : toute personne connectée](img/sign-protected.svg){ width="28" } | Protégé (groupe jaune) : toute personne connectée |
| ![Privé (cadenas rouge) : seulement les personnes de sa liste](img/sign-private.svg){ width="28" } | Privé (cadenas rouge) : seulement les personnes de sa liste |

## Les emplacements de l’onglet Bienvenue

Les mêmes formes et couleurs : un dossier pour cet ordinateur, un cylindre pour le Hub, vert, jaune et rouge pour public, protégé et privé.

| | Emplacement |
|---|---|
| ![Mes projets : un cylindre rayé des quatre couleurs](img/place-mine.svg){ width="28" } | Mes projets : un cylindre rayé des quatre couleurs |
| ![Local : un dossier blanc](img/place-local.svg){ width="28" } | Local : un dossier blanc |
| ![Publics : un cylindre vert](img/place-public.svg){ width="28" } | Publics : un cylindre vert |
| ![Protégés : un cylindre jaune](img/place-protected.svg){ width="28" } | Protégés : un cylindre jaune |
| ![Privés : un cylindre rouge](img/place-private.svg){ width="28" } | Privés : un cylindre rouge |

## Comment une copie suit le Hub

| Signe | Sens |
|---|---|
| ![Synchronise à intervalle régulier](img/sync-every.svg){ width="28" } | Synchronise à intervalle régulier |
| ![Synchronise à chaque validation (flèches avec un point)](img/sync-commit.svg){ width="28" } | Synchronise à chaque validation (flèches avec un point) |
| ![Synchronisation automatique désactivée](img/sync-off.svg){ width="28" } | Synchronisation automatique désactivée |
| ![Le dossier manque](img/sync-missing.svg){ width="28" } | Le dossier manque |
| ![Seulement sur cet ordinateur](img/sign-local.svg){ width="28" } | Seulement sur cet ordinateur |

## Barre d’outils

| | Bouton |
|---|---|
| ![Nouveau projet](img/tool-new.svg){ width="24" } | Nouveau projet |
| ![Ouvrir un dossier](img/tool-open.svg){ width="24" } | Ouvrir un dossier |
| ![Cloner](img/tool-clone.svg){ width="24" } | Cloner |
| ![Importer un fichier](img/tool-import.svg){ width="24" } | Importer un fichier |
| ![Synchroniser](img/tool-sync.svg){ width="24" } | Synchroniser |
| ![Valider](img/tool-commit.svg){ width="24" } | Valider |
| ![Chat](img/tool-chat.svg){ width="24" } | Chat |
| ![Interface Fossil](img/tool-fossil.svg){ width="24" } | Interface Fossil |
| ![Déplacer dans une autre fenêtre](img/tool-window.svg){ width="24" } | Déplacer dans une autre fenêtre |

## Autres signes

- Le **petit squelette de poisson** d’un bouton **Interface Fossil** est le logo de Fossil : il marque la sortie de Configmagic vers les pages de Fossil.
- Le **filet vert** sous la barre de menus est sur tous les sites Configmagic.
- Sur le téléphone, les projets viennent du Hub : ils portent la marque au cylindre.

## Règles

- Un seul sens par forme et par couleur : un nouveau dessin ne réemploie pas le vert, le jaune ou le rouge pour autre chose.
- Un signe n’est jamais la seule façon de dire quelque chose : chacun a une info-bulle et un nom pour les lecteurs d’écran.
- La même marque pour le même projet partout : onglets, listes, titre du projet.
