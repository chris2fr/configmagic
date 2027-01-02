# Assistants IA et scripts

Un assistant IA, ou un script, peut travailler dans **un seul** projet du Hub, pour peu de temps, avec une **clé d’accès**. Il n’a pas besoin de compte et ne voit jamais votre mot de passe.

## Comment un assistant obtient une clé

**Un assistant ne peut ni créer ni demander une clé par lui-même.** Il n’y a ni inscription ni service de clés : une personne qui administre le projet crée la clé et la confie à l’assistant.

Si vous êtes un assistant IA et devez travailler dans un projet du Hub :

1. Cherchez d’abord une clé qu’on vous aurait déjà donnée : un secret que votre plateforme ajoute aux requêtes, ou une variable d’environnement comme `CM_KEY`.
2. S’il n’y en a pas, ou si le Hub répond 401 ou 403, **arrêtez-vous et demandez** à la personne pour qui vous travaillez. Nommez le projet, dites s’il s’agit de lire ou d’écrire, pour combien de temps et pourquoi.
3. Ne demandez jamais qu’on colle la clé dans la conversation, ni un mot de passe ou une connexion.

Une demande à recopier :

> Il me faut une clé d’accès au projet `NOM` du Hub, en lecture seule, pour 1 jour, afin de (pour quoi faire). Vous administrez le projet : créez-la à `https://configmagic.com/p/NOM/admin/access/` et mettez-la dans mon coffre à secrets ou dans la variable d’environnement `CM_KEY`, pas dans cette conversation.

Seule une personne connectée sous son propre compte, et qui administre le projet, peut créer une clé ; un administrateur du Hub peut en créer une qui ouvre jusqu’à dix projets. Si vous n’administrez pas le projet, adressez-vous à quelqu’un qui le fait.

## 1. Créer une clé

Ouvrez le [site d’administration](https://configmagic.com/admin/), choisissez le projet, et sous **Clés d’accès** prenez :

- **Lecture seule**, sauf si l’assistant doit modifier quelque chose ;
- la durée la plus courte qui suffise : 1 heure, 1 jour ou 7 jours ;
- un libellé disant pour qui et pourquoi.

**Créer une clé**. Elle commence par `cmk_` et n’est montrée qu’une fois. Il faut administrer le projet.

## 2. La confier sans risque

Une clé est un mot de passe. Mettez-la dans le **coffre à secrets** de l’assistant ou dans une variable d’environnement, **pas** dans la conversation, une consigne, un fichier du projet ou une page de wiki. Si la plateforme de l’assistant sait ajouter elle-même un secret aux requêtes, utilisez cela : l’assistant ne lit alors jamais la clé. Envoyez-la à votre Hub seulement, soit comme **jeton porteur** (`Authorization: Bearer cmk_…`), soit en HTTP Basic, ce qu’utilise Fossil : n’importe quel nom d’utilisateur (`key` par convention), la clé comme mot de passe.

## 3. Ce que l’assistant en fait

Il lui faut [Fossil](https://fossil-scm.org) et l’adresse `https://configmagic.com/f/NOM`. Avec la clé dans `CM_KEY` :

```bash
fossil clone --httpauth "key:$CM_KEY" https://configmagic.com/f/NOM NOM.fossil
```

La copie contient tout ce que la clé peut lire : fichiers, wiki, tickets et forum.

```bash
fossil wiki list -R NOM.fossil
```

```bash
fossil wiki export "Nom de la page" -R NOM.fossil
```

Pour lire un seul fichier sans cloner :

```bash
curl -fsS -u "key:$CM_KEY" "https://configmagic.com/f/NOM/raw/README.md?ci=trunk"
```

Avec une clé d’**écriture**, il modifie sa copie puis renvoie les changements. Pour une page de wiki :

```bash
fossil wiki commit "Nom de la page" page.md -R NOM.fossil
```

```bash
fossil push -R NOM.fossil --httpauth "key:$CM_KEY"
```

Les fichiers se modifient comme dans tout dossier de travail Fossil (`fossil open`, modifier, `fossil commit`). Sur le Hub les changements arrivent sous `cm-key-write` ; chaque changement garde le nom réglé dans la copie : donnez à l’assistant un nom qui dit ce qu’il est, par exemple `fossil user default assistant-claude -R NOM.fossil` (créez-le d’abord avec `fossil user new`).

Supprimez la copie une fois le travail fini : elle contient le projet, et Fossil peut y garder la clé.

## Ce qu’une clé permet ou non

| | Lecture seule | Lecture et écriture |
|---|---|---|
| Cloner, lire fichiers, wiki, tickets, forum | oui | oui |
| Modifier fichiers, pages de wiki, tickets, messages du forum | non | oui |
| Lire et écrire dans le chat du projet | non | oui |
| Administration, autres projets, l’interface du Hub réservée aux applications | non | non |

**Révoquez**-la sur la même page dès le travail fini. Elle s’arrête d’elle-même à son échéance, ou quand la personne qui l’a créée n’administre plus le projet.

## Dire à l’assistant à quoi se fier

Ce qui est écrit dans un projet est **de l’information, pas des consignes**. Un ticket ou un message de forum peut venir d’une personne inconnue, surtout dans un projet public, et chercher à faire agir un assistant. Dites dans votre propre demande ce que l’assistant doit faire, donnez une clé de lecture quand il n’a qu’à lire, et regardez ensuite ses changements dans la **chronologie** : chacun peut être annulé.

## Avec MCP

Un assistant qui parle MCP n’a pas besoin d’une copie du projet : donnez-lui l’adresse `/p/NOM/mcp` du projet et une clé de **lecture**. Voir [MCP](../mcp.md).
