# ConfigMagic.com

<img src="img/logo.svg" alt="Le chat de ConfigMagic, coiffé d'un grand chapeau rayé, tenant un bâton lumineux" width="240" style="float:right;margin:0 0 1rem 1rem">

[ConfigMagic](https://www.configmagic.com/) est un carnet partageable et disponible partout, pour une gestion de projet versionnée, fondé sur [Fossil-SCM](https://fossil-scm.org), un logiciel libre de qualité industrielle. L’objectif est une simplicité robuste, où tout tient en fin de compte dans un seul fichier qui est à vous et que vous maîtrisez. Tout sauf les secrets : notez où ils sont rangés, jamais les secrets eux-mêmes.

<div class="cm-get" markdown="0">
<a class="cm-dl" href="https://hub.configmagic.com/hub/"><strong>Ouvrir le Hub : vos projets en ligne</strong><span>hub.configmagic.com : les lire, les écrire et les gérer dans un navigateur</span></a>
<a class="cm-dl" href="download/"><strong>⬇ Télécharger et installer</strong><span>Linux, macOS, Windows et votre téléphone</span></a>
</div>

**Installer sous Linux**, en une ligne :

```bash
wget -qO- https://www.configmagic.com/install.sh | sh
```

[Autres systèmes et détails](download.md) · **Nouveau ?** [Par où commencer](start/index.md) · [Un exemple d’utilisation](start/example.md)

- **À vous :** un projet est un fichier `.fossil`, sur le serveur et sur votre ordinateur, tenus à jour. Fossil seul l’ouvre, avec ou sans ConfigMagic.
- **Robuste :** Fossil le range dans SQLite, et c’est avec lui que SQLite lui-même est développé.
- **Libre :** logiciel libre et gratuit, sans version payante ([sources](https://github.com/chris2fr/configmagic/)).

**[Pourquoi ConfigMagic, bâti sur Fossil](why.md)** : les avantages, les standards ouverts en dessous, et [l’architecture](architecture.md).

<img src="img/scene.svg" alt="Un chien, la patte sur une souris d’ordinateur, le chat ConfigMagic et son bâton lumineux, une souris et une coccinelle dans un pré" width="560" style="display:block;max-width:100%;height:auto;margin:1.5rem auto;padding:0;border:0;background:none;box-shadow:none">

## Façons de l’utiliser

| Vous avez… | Utilisez |
|---|---|
| Seulement un navigateur | [Le Hub](https://hub.configmagic.com/hub/), ou [les projets publics](https://hub.configmagic.com/public/) sans vous connecter |
| Un ordinateur | L’[application de bureau](start/app.md), la [ligne de commande](cli.md) ou l’[extension VS Code](start/vscode.md) |
| Un téléphone | L’[application Android](start/phone.md) |
| Des personnes à gérer | Les [pages d’administration](admin/site.md) |
| Votre propre serveur | [ConfigMagic Hub](start/hosting.md) |

## Configurations hébergées

Un projet est **Local** (sur votre ordinateur), ou sur le Hub : **Public**, **Protégé** ou **Privé** ([ce que chacun veut dire](projects.md)).

Voyez les [projets publics](https://hub.configmagic.com/public/), ou connectez-vous à [hub.configmagic.com](https://hub.configmagic.com/hub/) pour les vôtres.
