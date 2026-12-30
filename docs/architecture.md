# Architecture

One project is one Fossil file. There are copies of it on a server and on computers, and each copy is whole. Everything else in Configmagic is a way to reach a copy. For the reasons behind this, see [Why Configmagic](why.md).

## The pieces

```mermaid
flowchart TB
  subgraph computer["Your computer"]
    app["Configmagic app"]
    cli["configmagic command"]
    vsc["VS Code extension"]
    local[("project.fossil")]
    folder["working folder"]
  end
  subgraph others["Phone or browser"]
    android["Android app"]
    browser["Web browser"]
  end
  subgraph server["Server: Configmagic Hub"]
    hub["configmagic-hub<br/>/hub/, /f/, /p/, /admin/, /hub/admin/, (console: beta)"]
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
| Configmagic Hub | Signs people in, decides who may see what, and has Fossil serve each project |
| Console (beta, hidden until switched on) | Edits files in a browser, on a working copy the project's writers share |
| Single sign-on | Says who a person is. The Hub keeps no passwords of its own for it |

## Inside the Hub

The Hub is one program. A project’s ID never comes first in an address ([Glossary](glossary.md)); earlier addresses lead to these.

```mermaid
flowchart LR
  who["A browser"] --> root["/"]
  root -->|"signed in"| hub["/hub/<br/>your projects"]
  root -->|"visitor"| www["/www/<br/>website"]
  hub --> f["/f/&lt;id&gt;<br/>Fossil’s pages, sync"]
  hub --> app["/p/&lt;id&gt;<br/>app interface"]
  hub --> adm["/p/&lt;id&gt;/admin/<br/>accounts and rights"]
  hub --> hadm["/hub/admin/<br/>Configmagic itself"]
  hub --> con["/p/&lt;id&gt;/console<br/>edit files (beta)"]
  f --> repo[("project.fossil")]
  app --> repo
  adm --> repo
  con --> repo
```

Programs use `/api/` and `/.well-known/configmagic`; an assistant starts at `/llms.txt`. The API is `/api/me`, `/api/www` (for the website), `/api/projects` (one project’s part under `/api/projects/<id>/`), `/api/hub/` and `/api/connect/`; sign-in is under `/auth/`. The earlier addresses, under `/admin/api/` among others, still answer.

## Signing in

- **A person** signs in once, with single sign-on. The website asks the Hub who they are, to show their name and projects.
- **The apps** sign in through the browser and keep a token.
- **A script or an AI assistant** uses an access key that opens one project, or a few that a
  Hub Admin has named.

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

## Without Configmagic

```mermaid
flowchart LR
  fossil["fossil<br/>one program"] --> file[("project.fossil<br/>one file")]
  file --> ui["files, history, wiki,<br/>tickets and forum<br/>in your browser"]
```

A Configmagic project is an ordinary Fossil repository: plain Fossil opens it, and can also serve it to others ([Fossil without Configmagic](without-configmagic.md)).

## Updates

Releases are published on GitHub with a list of checksums. The desktop app, `configmagic gui` and the Android app fetch a newer release and check it against that list. The Hub and the website are deployed by whoever runs them.

## Going further

[The sites](sites.md) · [The server program](admin/server.md) · [Single sign-on](sso.md) · [Building and releasing](build.md)

<script src="../js/mermaid.min.js"></script>
<script>mermaid.initialize({startOnLoad: true});</script>
