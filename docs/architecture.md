# Architecture

One project is one Fossil file. There are copies of it on a server and on computers, and each copy is whole. Everything else in ConfigMagic is a way to reach a copy. For the reasons behind this, see [Why ConfigMagic](why.md).

## The pieces

```mermaid
flowchart TB
  subgraph computer["Your computer"]
    app["ConfigMagic app"]
    cli["configmagic command"]
    vsc["VS Code extension"]
    local[("project.fossil")]
    folder["working folder"]
  end
  subgraph others["Phone or browser"]
    android["Android app"]
    browser["Web browser"]
  end
  subgraph server["Server: ConfigMagic Hub"]
    hub["configmagic-hub<br/>/f/ projects, /admin/, /public/, /console/"]
    remote[("project.fossil")]
    shared["console working copy"]
  end
  sso["Single sign-on<br/>OpenID Connect"]

  app --> local
  cli --> local
  vsc --> local
  local <--> folder
  local <-->|"Fossil sync over HTTPS"| hub
  android -->|HTTPS| hub
  browser -->|HTTPS| hub
  hub --> remote
  hub --> shared
  shared <--> remote
  hub -.->|"who are you?"| sso
```

| Piece | What it does |
|---|---|
| `project.fossil` | The project: files and their history, wiki, tickets, forum. A SQLite database |
| App, command line, VS Code | Work on your own copy, offline too, and synchronize it |
| Android app, browser | Keep no copy: they read and write on the server |
| ConfigMagic Hub | Signs people in, decides who may see what, and has Fossil serve each project |
| Console | Edits files in a browser, on a working copy the project's writers share |
| Single sign-on | Says who a person is. The Hub keeps no passwords of its own for it |

## Synchronizing

Each computer works on its own copy and exchanges with the server when it can.

```mermaid
sequenceDiagram
  participant A as Alice's computer
  participant S as Server
  participant B as Bob's computer
  A->>S: clone
  B->>S: clone
  Note over A: offline: edit and commit
  A->>S: sync, sends her changes
  B->>S: sync, gets Alice's changes
  B->>S: sync, sends his changes
  A->>S: sync, gets Bob's changes
```

If two people changed the same thing before synchronizing, both versions are kept, to be merged. Chat stays on the server, and downloads (unversioned files) are copied only when asked for.

## Without ConfigMagic

```mermaid
flowchart LR
  fossil["fossil<br/>one program"] --> file[("project.fossil<br/>one file")]
  file --> ui["files, history, wiki,<br/>tickets and forum<br/>in your browser"]
```

A ConfigMagic project is an ordinary Fossil repository: plain Fossil opens it, and can also serve it to others ([Fossil without ConfigMagic](without-configmagic.md)).

## Going further

[The sites](sites.md) · [The server program](admin/server.md) · [Single sign-on](sso.md) · [Building and releasing](build.md)

<script src="../js/mermaid.min.js"></script>
<script>mermaid.initialize({startOnLoad: true});</script>
