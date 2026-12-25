# Architecture

Un projet est un fichier Fossil. Il en existe des copies sur un serveur et sur des ordinateurs, et chaque copie est entière. Tout le reste de ConfigMagic est une façon d'atteindre une copie. Pour les raisons de ce choix, voir [Pourquoi ConfigMagic](why.md).

## Les éléments

```mermaid
flowchart TB
  subgraph computer["Votre ordinateur"]
    app["Application ConfigMagic"]
    cli["commande configmagic"]
    vsc["extension VS Code"]
    local[("projet.fossil")]
    folder["répertoire de travail"]
  end
  subgraph others["Téléphone ou navigateur"]
    android["Application Android"]
    browser["Navigateur web"]
  end
  subgraph server["Serveur : ConfigMagic Hub"]
    hub["configmagic-hub<br/>projets /f/, /admin/, /public/, /console/"]
    remote[("projet.fossil")]
    shared["copie de travail de la console"]
  end
  sso["Authentification unique<br/>OpenID Connect"]

  app --> local
  cli --> local
  vsc --> local
  local <--> folder
  local <-->|"synchronisation Fossil en HTTPS"| hub
  android -->|HTTPS| hub
  browser -->|HTTPS| hub
  hub --> remote
  hub --> shared
  shared <--> remote
  hub -.->|"qui êtes-vous ?"| sso
```

| Élément | Son rôle |
|---|---|
| `projet.fossil` | Le projet : les fichiers et leur historique, le wiki, les tickets, le forum. Une base SQLite |
| Application, ligne de commande, VS Code | Travaillent sur votre copie, même hors ligne, et la synchronisent |
| Application Android, navigateur | Ne gardent pas de copie : ils lisent et écrivent sur le serveur |
| ConfigMagic Hub | Connecte les personnes, décide qui voit quoi, et fait servir chaque projet par Fossil |
| Console | Modifie les fichiers dans un navigateur, sur une copie de travail que partagent ceux qui peuvent écrire |
| Authentification unique | Dit qui est la personne. Le Hub ne garde pas de mots de passe pour cela |

## La synchronisation

Chaque ordinateur travaille sur sa copie et échange avec le serveur quand il le peut.

```mermaid
sequenceDiagram
  participant A as Poste d'Alice
  participant S as Serveur
  participant B as Poste de Bob
  A->>S: clone
  B->>S: clone
  Note over A: hors ligne : elle modifie et valide
  A->>S: synchronise, envoie ses changements
  B->>S: synchronise, reçoit ceux d'Alice
  B->>S: synchronise, envoie les siens
  A->>S: synchronise, reçoit ceux de Bob
```

Si deux personnes ont modifié la même chose avant de synchroniser, les deux versions sont gardées, à fusionner. Le chat reste sur le serveur, et les téléchargements (fichiers non versionnés) ne sont copiés que sur demande.

## Sans ConfigMagic

```mermaid
flowchart LR
  fossil["fossil<br/>un programme"] --> file[("projet.fossil<br/>un fichier")]
  file --> ui["fichiers, historique, wiki,<br/>tickets et forum<br/>dans votre navigateur"]
```

Un projet ConfigMagic est un dépôt Fossil ordinaire : Fossil seul l'ouvre, et peut aussi le servir à d'autres ([Fossil sans ConfigMagic](without-configmagic.md)).

## Pour aller plus loin

[Les sites](sites.md) · [Le programme serveur](admin/server.md) · [Authentification unique](sso.md) · [Compiler et publier](build.md)

<script src="../js/mermaid.min.js"></script>
<script>mermaid.initialize({startOnLoad: true});</script>
