# Guía de la línea de órdenes

`configmagic` es un único ejecutable estático en Go (Linux, macOS, Windows; amd64 y arm64) que envuelve a Fossil. Las descargas incluyen Fossil, así que no hay que instalar nada más; solo la compilación de Linux arm64 y las compilaciones desde el código usan el `fossil` de su `PATH` (vea [Instalar Fossil](fossil.md#installing-fossil)). Para descargarlo e instalarlo, vea [Descarga e instalación](download.md), o compile con `make build`.

## Un solo programa

| Orden | Qué hace |
|---|---|
| `configmagic` | abre la aplicación de escritorio donde esté instalada y haya pantalla |
| `configmagic cli …` o `cmcli …` | la línea de órdenes, sin abrir nunca una ventana |
| `configmagic webapp` | la interfaz gráfica en su navegador (`gui` es la misma) |
| `configmagic deskapp` | la aplicación de escritorio |
| `configmagic hub` | el [servidor](admin/server.md) |
| `man configmagic` | la página de manual (instalada en Linux) |

## Interfaz gráfica

Ejecutar `configmagic` sin argumentos depende de cómo se haya iniciado. Con doble clic (en Windows, o desde un escritorio Linux) abre esta interfaz y termina al cerrar la página. Escrito en un terminal, imprime la ayuda; también `configmagic help`. En macOS un doble clic abre un Terminal, así que muestra la ayuda: escriba `configmagic gui`, o use la aplicación Configmagic.

```bash
configmagic gui
```

Abre en su navegador una interfaz web local: listar y crear proyectos, ver cambios pendientes y diferencias, confirmar (con la comprobación de secretos), recorrer el historial, volver a una versión anterior, y crear, cambiar y fusionar ramas. **Abrir la carpeta** abre la carpeta de trabajo en su gestor de archivos; escriba otro programa (por ejemplo `thunar` o `nautilus --new-window`) en el campo de al lado para usarlo en vez del predeterminado del sistema. Solo escucha en `127.0.0.1`, con un token de un solo uso en la URL que imprime al arrancar.

## Aplicación de escritorio

Una ventana nativa (hecha con [Wails](https://wails.io)) con la misma interfaz que `configmagic gui`, más un selector de carpetas nativo. Descárguela e instálela desde [Descarga e instalación](download.md) (Linux, Windows; macOS bajo petición).

**Abrir existente:** la pantalla de inicio de la aplicación (**Abrir existente**) añade como proyecto una carpeta que ya es una extracción de Fossil (por ejemplo, hecha con `fossil open` a secas). No se copia ni se cambia nada.

## Dónde se guardan las cosas { #where-things-are-stored }

| Qué | Dónde |
|---|---|
| El repositorio Fossil (historial, ramas, usuarios) | `~/.configmagic/repos/<proyecto>.fossil` |
| La carpeta de trabajo (los archivos que edita) | `~/ConfigMagic/<proyecto>/` de forma predeterminada, o la que eligió al crear o clonar |
| Qué proyecto está en qué carpeta, sesiones SSO, elección del programa de carpetas | `~/.configmagic/` |

Fije `CONFIGMAGIC_HOME` para mover `~/.configmagic`. Haga copia del archivo `.fossil` y de la carpeta de trabajo: el historial está en el primero, los cambios sin confirmar en la segunda.

## Primeros pasos

```bash
configmagic init acme              # proyecto nuevo, extracción en ./acme
configmagic init acme --template servers --lang en   # con páginas y archivos que rellenar (v0.2.7)
cd acme
cp /etc/nginx/nginx.conf .
configmagic commit -m "Importar la configuración de nginx"
configmagic diff                   # después de editar
configmagic log                    # historial
configmagic rollback <version>     # extraer una versión anterior
configmagic update                 # volver a la última
configmagic ui                     # recorrer historial, wiki y tickets
```

El nombre de un proyecto nuevo solo tiene letras minúsculas, cifras, `.`, `_` y `-`, y empieza por una letra o una cifra: nombra el proyecto, su archivo de repositorio y su dirección en el servidor. Los proyectos anteriores conservan su nombre.

## Órdenes

| Orden | Para qué |
|---|---|
| `gui [--no-open] [--port N]` | Abrir la interfaz gráfica |
| `autosync on\|off\|check` | Activar o desactivar la sincronización automática; `check` prueba cada paso necesario y dice cuál falla |
| `clone <url> [project] [dir]` | Clonar un repositorio Fossil remoto en un proyecto nuevo |
| `login`, `logout`, `sso` | Entrar en servidores con inicio de sesión único, vea [Inicio de sesión único](sso.md) |
| `init <project> [dir]` | Crear repositorio y extracción de un proyecto. `--template servers`, `estate`, `operations`, `client` u `office` lo empieza con páginas, archivos y tipos de ticket, en el idioma de `--lang` (`en`, `fr`, `ru`) |
| `example [project] [dir]` | Un proyecto lleno de un ejemplo inventado de gestión de la configuración (`--lang en\|fr`) |
| `inventory [--csv]` | Listar lo añadido a este proyecto (ordenadores, equipos, suscripciones, gestores de contraseñas, servidores, servicios), lo que vence antes primero. `--csv` para una hoja de cálculo. |
| `list` | Listar los proyectos de esta máquina |
| `add`, `status`, `diff` | Seguir archivos, ver cambios |
| `commit -m <msg>` / `snapshot` | Añadir y quitar archivos, buscar secretos, confirmar |
| `log` | Cronología de cambios |
| `branch` / `branch new <name>` | Listar ramas, o crear una y cambiar a ella |
| `switch <branch>` | Extraer otra rama (requiere árbol limpio) |
| `merge [--integrate] <branch>` | Fusionar una rama en la actual; el resultado queda sin confirmar. `--integrate` cierra la rama fusionada al confirmar |
| `undo` | Deshacer la última fusión, actualización o reversión |
| `rollback <version>` / `update` / `revert` | Moverse por el historial, descartar cambios |
| `ui` | Interfaz web de Fossil |
| `remote [url]` | Mostrar o fijar el servidor remoto |
| `sync` | Enviar y recibir con el servidor remoto |
| `settings [name [value]]` | Mostrar o cambiar ajustes de Fossil (la interfaz edita `autosync` y los patrones de ignorar, binario y limpieza) |
| `fossil <args>` | Acceso directo a Fossil |

Fije `CONFIGMAGIC_HOME` para cambiar dónde se guardan los repositorios (predeterminado `~/.configmagic`). Fije `CONFIGMAGIC_ALLOW_SECRETS=1` para saltarse la búsqueda de secretos en una sola confirmación.

## Ramas y fusiones

```bash
configmagic branch new tuning      # crear y cambiar
# editar, y luego
configmagic commit -m "más procesos"
configmagic switch trunk
configmagic merge tuning           # preparado, sin confirmar
configmagic commit -m "fusionar tuning"
```

Una fusión con conflictos deja marcas de conflicto en los archivos. `commit` se niega a registrarlas: corrija los archivos y confirme, o ejecute `configmagic undo` para abandonar la fusión. Los nombres de rama pueden tener letras, cifras, `.`, `_`, `/` y `-`.

## Pruebas

```bash
make test    # go test ./... (necesita fossil instalado)
make dist    # compila todas las plataformas en dist/
```

Vea [Compilar y publicar](build.md) para incluir Fossil y publicar una versión.
