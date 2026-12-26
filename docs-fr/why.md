# Pourquoi ConfigMagic, bâti sur Fossil

ConfigMagic est un carnet partageable pour vos projets : ce qui est déployé, comment c’est réglé, qui fait quoi, et où chaque secret est rangé, jamais le secret lui-même. Tout tient en fin de compte dans un seul fichier qui est à vous et que vous maîtrisez. Il est bâti sur [Fossil-SCM](https://fossil-scm.org), le logiciel libre de gestion de versions et de projets fait par les auteurs de SQLite. Cette page dit pourquoi c’est une base sur laquelle compter.

## Un carnet que vous tenez pour ceux avec qui vous travaillez

*« Pourquoi devrais-je m'en servir ? »* La vérité, c'est que personne n'en a besoin. Mais quand quelqu'un d'autre documente pour vous (un prestataire, un consultant, la personne qui s'occupe de vos ordinateurs), l'avoir ne vous coûte rien. Il est là si vous le voulez, et sinon, c'est comme s'il n'existait pas.

**Ce qu'ils y trouvent :**

- comment leurs systèmes, ordinateurs, services et serveurs sont configurés ;
- quels comptes ils ont, et où trouver comment y accéder, les modifier et obtenir leurs identifiants (**les identifiants eux-mêmes n'y sont jamais écrits**) ;
- comment se servir des choses ;
- les scripts de construction et de déploiement (intégration et déploiement continus), avec leurs versions, dans le même projet.

**Comment ils l'ont, sans qu'on le leur impose :**

- **Rien à adopter.** Ils peuvent le lire sur le Hub, dans un navigateur, quand ils en ont besoin.
- **Leur propre copie.** Ils peuvent aussi avoir le projet entier sur leur ordinateur, tenu à jour par la synchronisation, automatiquement s'ils le souhaitent.
- **À eux de la garder.** Si vous cessez de travailler ensemble, leur copie s'ouvre toujours avec Fossil seul, avec son historique. Cela veut dire aussi que ce que vous partagez ne se reprend pas : écrivez-y ce qu'ils peuvent garder.

## Fossil seul suffit

**Un projet ConfigMagic est un dépôt Fossil ordinaire, compatible à 100 %.** Il n'y a ni format ConfigMagic ni conversion. ConfigMagic pourrait un jour disparaître ; vous garderiez l'accès à tout avec deux choses :

- **un programme**, `fossil`, un seul fichier exécutable de [fossil-scm.org](https://fossil-scm.org) ;
- **un fichier**, le `.fossil` de votre projet.

```bash
fossil ui /chemin/vers/mon_projet.fossil
```

Cela ouvre vos fichiers et leur historique, votre wiki, vos tickets et votre forum dans votre navigateur, sur votre ordinateur, sans serveur ni compte chez qui que ce soit ([Fossil sans ConfigMagic](without-configmagic.md)).

**Gardez-les des décennies.** Rangez une copie du programme Fossil à côté des fichiers de vos projets dans vos archives. Fossil est un logiciel libre : aucune société ne peut le retirer ni rendre payante la copie que vous détenez, et SQLite, qui stocke les données, est prévu pour être pris en charge au moins jusqu'en 2050.

## Ce que vous obtenez

- **Industriel.** SQLite est développé avec [Fossil](https://fossil-scm.org), et Fossil range tout dans [SQLite](https://sqlite.org), une base de données présente dans les téléphones, les navigateurs et les avions.
- **Pratique.** Les fichiers avec leurs versions, étiquettes et branches, mais aussi les tickets, le wiki, le forum, le chat et les téléchargements. Git ne copie que les sources ; Fossil garde avec elles les tickets, le wiki et le forum, et les synchronise ensemble.
- **Partout.** Un projet est un seul fichier `.fossil`. Il est sur un serveur, pour l'atteindre de n'importe où dans un navigateur, **et** sur votre ordinateur, pour l'avoir et le garder. La synchronisation propre à Fossil les tient à jour.
- **Libre.** Logiciel libre et gratuit, sans version payante.

## Distribué et partout présent

Votre projet n'est tenu d'être à aucun endroit unique. Chaque copie est un projet entier, avec son historique, et non une fenêtre sur un serveur.

| Où | Ce qui s'y trouve | Sans réseau |
|---|---|---|
| Le serveur (un Hub, ou Fossil seul) | le projet entier, le point de rencontre et la connexion | |
| Vos ordinateurs | le projet entier et un répertoire de travail | lire, modifier, valider, remonter le temps |
| Votre téléphone ou n'importe quel navigateur | rien à installer ni à garder : on lit et écrit sur le serveur | il faut le réseau |

- **Travaillez n'importe où, envoyez plus tard.** Hors ligne, vous enregistrez vos changements sur votre ordinateur ; la synchronisation suivante les envoie et rapporte ceux des autres. À la main, à chaque validation ou à intervalle régulier.
- **Aucun changement ne se perd en silence.** Si deux personnes ont modifié la même chose chacune de leur côté, les deux versions sont gardées, à fusionner.
- **Le serveur n'est pas la seule copie.** Chaque ordinateur qui a un clone est aussi une sauvegarde de ce qu'il a synchronisé, et peut réalimenter un nouveau serveur si l'un disparaît.
- **Vous choisissez l'endroit.** Notre Hub, le vôtre, ou pas de serveur du tout : le même fichier convient à chaque cas.

Certaines choses ne voyagent pas avec l'historique : le **chat** reste sur le serveur, les **téléchargements** (les fichiers non versionnés de Fossil) ne sont copiés que sur demande et n'ont pas d'historique, et les comptes comme les réglages appartiennent à chaque serveur. Un clone ne remplace donc pas la sauvegarde du serveur.

## Pourquoi vous pouvez être rassuré

**Il repose sur des formats et des standards ouverts.**

| Pour | Ce qui est utilisé |
|---|---|
| Le stockage | SQLite, dans le domaine public, avec un format de fichier documenté que la Bibliothèque du Congrès des États-Unis recommande pour la conservation des données |
| L'historique | Le [format documenté de Fossil](https://fossil-scm.org/home/doc/trunk/www/fileformat.wiki) : chaque changement est un enregistrement identifié par une empreinte cryptographique |
| Les pages | Texte simple et Markdown |
| L'accès | HTTP et HTTPS dans n'importe quel navigateur |
| La connexion | OpenID Connect, pour se servir de l'authentification unique que vous avez déjà |

**La simplicité est un choix.** Un programme, un fichier par projet, une base de données dessous. Pas de serveur de base de données, de moteur de wiki ni de suivi de tickets à installer, relier et garder compatibles. Chacun de ces choix retire une chose qui pourrait casser.

**La base est solide.**

- *Technique :* les transactions de SQLite protègent le fichier d'un plantage ou d'une coupure de courant, et Fossil vérifie ce qu'il range.
- *Organisation :* Fossil est entretenu avec SQLite, par une équipe dont le travail quotidien en dépend.
- *Fonctions :* l'historique est gardé : on voit qui a changé quoi, et on peut revenir en arrière.

Ce choix a aussi ses limites : voir [Pourquoi Fossil](fossil.md).

## À quoi ça sert

*Où ai-je mis ça ? C'était quoi, déjà, ce mot de passe ? C'est moi qui ai fait ça ?* ConfigMagic cherche à répondre à ces questions que l'on se pose, à soi, à ses prestataires, à ses collègues et à d'autres. Il a pour ambition de :

1. documenter l'architecture des logiciels et des systèmes déployés ;
2. documenter où sont les mots de passe et comment les obtenir, **sans ranger les mots de passe ni les identifiants eux-mêmes** ;
3. tenir à part les informations de configuration de chaque projet.

Mettez tout au même endroit, avec une démarche commune partagée par au moins trois personnes, et vous tenez quelque chose de vraiment puissant. [Un exemple](start/example.md).

## Comment c'est construit

Au plus simple, Fossil seul donne tout. ConfigMagic ajoute du confort autour du même fichier :

1. **`configmagic`**, une ligne de commande qui enveloppe Fossil ([guide](cli.md)).
2. **L'application ConfigMagic**, pour Linux et Windows ; sous macOS, la même interface s'ouvre dans votre navigateur ([travailler avec les fichiers](start/app.md)).
3. **ConfigMagic Hub** (`configmagic-hub`), un serveur pour un dossier de projets, avec l'authentification unique, la liste de vos projets, l'administration, les demandes d'accès et une console pour modifier les fichiers ([les sites](sites.md)).
4. **L'application Android**, pour lire et écrire sur le serveur depuis un téléphone ([sur votre téléphone](start/phone.md)).
5. **Des extensions** pour [VS Code](start/vscode.md), et pour [Chrome et Firefox](start/browser.md) (premières versions).

L'application et le Hub fonctionnent chacun sans l'autre. Ensemble, chacun garde une copie complète du projet.

![L'utilisateur travaille sur un changement, gardé dans un projet Fossil que d'autres peuvent lire](img/diagram-overview.svg)

Nous faisons tourner un Hub sur [hub.configmagic.com](https://hub.configmagic.com/hub/), que les programmes utilisent sauf si vous en choisissez un autre. C'est un logiciel libre : [vous pouvez avoir le vôtre](start/hosting.md).
