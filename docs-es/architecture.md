# Arquitectura

Un proyecto es un archivo Fossil. Hay copias en un servidor y en ordenadores, y cada copia está entera. Todo lo demás en ConfigMagic es una manera de llegar a una copia. Las razones, en [Por qué ConfigMagic](why.md).

## Las piezas

```mermaid
flowchart TB
  subgraph computer["Su ordenador"]
    app["Aplicación ConfigMagic"]
    cli["orden configmagic"]
    vsc["Extensión de VS Code"]
    local[("project.fossil")]
    folder["carpeta de trabajo"]
  end
  subgraph others["Teléfono o navegador"]
    android["Aplicación Android"]
    browser["Navegador web"]
  end
  subgraph server["Servidor: ConfigMagic Hub"]
    hub["configmagic-hub<br/>/f/ proyectos, /admin/, /public/, /console/"]
    remote[("project.fossil")]
    shared["copia de trabajo de la consola"]
  end
  sso["Inicio de sesión único<br/>OpenID Connect"]

  app --> local
  cli --> local
  vsc --> local
  local <--> folder
  local <-->|"sincronización Fossil por HTTPS"| hub
  android -->|HTTPS| hub
  browser -->|HTTPS| hub
  hub --> remote
  hub --> shared
  shared <--> remote
  hub -.->|"¿quién es usted?"| sso
```

| Pieza | Qué hace |
|---|---|
| `project.fossil` | El proyecto: archivos y su historial, wiki, tickets, foro. Una base de datos SQLite |
| Aplicación, línea de órdenes, VS Code | Trabajan en su propia copia, también sin conexión, y la sincronizan |
| Aplicación Android, navegador | No guardan copia: leen y escriben en el servidor |
| ConfigMagic Hub | Inicia la sesión de las personas, decide quién ve qué y hace que Fossil sirva cada proyecto |
| Consola | Edita archivos en un navegador, en una copia de trabajo que comparten quienes escriben en el proyecto |
| Inicio de sesión único | Dice quién es una persona. El Hub no guarda contraseñas propias para ello |

## Dentro del Hub

El Hub es un solo programa. El ID de un proyecto nunca va al principio de una dirección ([Glosario](glossary.md)); las direcciones anteriores llevan a estas.

```mermaid
flowchart LR
  who["Un navegador"] --> root["/"]
  root -->|"con sesión"| hub["/hub/<br/>sus proyectos"]
  root -->|"visitante"| www["/www/<br/>sitio web"]
  hub --> f["/f/&lt;id&gt;<br/>páginas de Fossil, sincronización"]
  hub --> app["/app/&lt;id&gt;<br/>interfaz de la aplicación"]
  hub --> adm["/app/&lt;id&gt;/admin/<br/>cuentas y permisos"]
  hub --> hadm["/hub/admin/<br/>ConfigMagic"]
  hub --> con["/console/<br/>editar archivos"]
  f --> repo[("project.fossil")]
  app --> repo
  adm --> repo
  con --> repo
```

Los programas usan `/api/` y `/.well-known/configmagic`; un asistente empieza por `/llms.txt`. La API es `/api/me`, `/api/www` (para el sitio web), `/api/projects` (la parte de un proyecto bajo `/api/projects/<id>/`), `/api/hub/` y `/api/connect/`; la sesión está bajo `/auth/`. Las direcciones anteriores, bajo `/admin/api/` entre otras, siguen respondiendo.

## Iniciar sesión

- **Una persona** inicia sesión una vez, con el inicio de sesión único. El sitio web pregunta al Hub quién es, para mostrar su nombre y sus proyectos.
- **Las aplicaciones** inician sesión por el navegador y guardan un token.
- **Un script o un asistente de IA** usa una clave de acceso que abre un solo proyecto.

## Sincronizar

Cada ordenador trabaja en su copia e intercambia con el servidor cuando puede.

```mermaid
sequenceDiagram
  participant A as Ordenador de Alicia
  participant S as Servidor
  participant B as Ordenador de Bruno
  A->>S: clonar
  B->>S: clonar
  Note over A: sin conexión: editar y confirmar
  A->>S: sincroniza, envía sus cambios
  B->>S: sincroniza, recibe los de Alicia
  B->>S: sincroniza, envía sus cambios
  A->>S: sincroniza, recibe los de Bruno
```

Si dos personas cambiaron lo mismo antes de sincronizar, se conservan las dos versiones, para fusionarlas. El chat se queda en el servidor, y las descargas (archivos sin versiones) solo se copian cuando se piden.

## Sin ConfigMagic

```mermaid
flowchart LR
  fossil["fossil<br/>un programa"] --> file[("project.fossil<br/>un archivo")]
  file --> ui["archivos, historial, wiki,<br/>tickets y foro<br/>en su navegador"]
```

Un proyecto de ConfigMagic es un repositorio Fossil corriente: Fossil a secas lo abre, y también puede servirlo a otros ([Fossil sin ConfigMagic](without-configmagic.md)).

## Actualizaciones

Las versiones se publican en GitHub con una lista de sumas de comprobación. La aplicación de escritorio, `configmagic gui` y la aplicación Android descargan una versión más nueva y la comprueban con esa lista. El Hub y el sitio web los despliega quien los administra.

## Para saber más

[Los sitios](sites.md) · [El programa servidor](admin/server.md) · [Inicio de sesión único](sso.md) · [Compilar y publicar](build.md)

<script src="../js/mermaid.min.js"></script>
<script>mermaid.initialize({startOnLoad: true});</script>
