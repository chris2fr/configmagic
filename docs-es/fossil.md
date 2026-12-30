# Por qué Fossil

Configmagic guarda cada cuaderno en [Fossil SCM](https://fossil-scm.org), y eso es lo que lo hace robusto y sencillo: un programa, y un archivo que es suyo. Fossil se presta bien a ello:

| Necesidad | Lo que Fossil le da |
|---|---|
| Un solo sitio para todo | Control de versiones, wiki, tickets, foro e interfaz web en un solo ejecutable y un solo archivo. |
| Fácil de alojar y copiar | Un repositorio es un archivo SQLite. Cópielo y tiene una copia completa. |
| Historial fiable | Las confirmaciones son inmutables y se identifican por hash. El historial nunca se reescribe en silencio, que es lo que se quiere para una auditoría. |
| Funciona sin red, sincroniza después | Totalmente distribuido: confirme en local y `sync` con un servidor cuando pueda. |
| Documentación junto a la configuración | La wiki y los tickets incorporados registran *por qué* se hizo un cambio y *dónde* están las credenciales. |

## Una base de información que puede dominar

El conocimiento sobre la configuración solo sirve si la gente lo mantiene al día. Eso depende de lo pronto que alguien nuevo se sienta cómodo con la herramienta. Fossil se aprende con muy poco, y esa es la principal razón por la que Configmagic se construye sobre él.

- **Un programa, un archivo.** Fossil es un solo ejecutable y cada proyecto es un solo archivo. No hay servidor de base de datos, ni complementos, ni servicio de alojamiento que configurar. Lo que aprende en su portátil es lo que funciona en el servidor.
- **Un puñado de palabras.** Clonar, editar, confirmar, sincronizar, actualizar. La [tabla de palabras](start/index.md#words-you-will-meet) es corta, y la aplicación las convierte en botones.
- **Todo en un sitio.** Historial, wiki, tickets, foro y cronología son la misma herramienta, con el mismo inicio de sesión y la misma búsqueda. Nunca tiene que averiguar cuál de cuatro sistemas tiene la respuesta.
- **Aprender mirando.** Fossil tiene una interfaz web (`configmagic ui`) que muestra cada versión, quién la hizo y por qué. Un principiante puede leer la historia de un proyecto antes de escribir nada.
- **Difícil de romper.** El historial es inmutable y se identifica por hash, así que un error es una versión nueva, no una pérdida. Las ramas permiten probar aparte, y `undo` deshace una fusión.
- **Funciona sin red.** Su copia está completa. Confirme en el tren; sincronice a la vuelta.
- **Fácil de administrar.** Un proyecto es un archivo: cópielo para hacer copia, muévalo a otro servidor o guárdelo sin servirlo para retirarlo. La copia no necesita herramientas especiales, y quien lo lee no necesita Configmagic ([Usar Fossil sin Configmagic](without-configmagic.md)).
- **Un formato estable y documentado.** El archivo es SQLite, uno de los formatos más conocidos y duraderos que existen, así que el conocimiento seguirá legible durante décadas.
- **No solo para programadores.** Un compañero que nunca instale nada puede leer y mejorar la wiki en un navegador ([Acabo de llegar](start/joined.md)).

![Los errores salen baratos: a un cambio equivocado le sigue una versión nueva, nunca una pérdida](img/diagram-recover.svg)

### Un camino de aprendizaje

| Cuándo | Qué hace | Qué necesita saber |
|---|---|---|
| Día 1 | Leer y editar la wiki en un navegador | Nada que instalar |
| Día 2 | Usar la aplicación para clonar, cambiar y sincronizar archivos | Confirmar y Sincronizar |
| Semana 1 | Usar la línea de órdenes, ramas y `undo` | Seis órdenes ([chuleta](start/admin.md#cheat-sheet)) |
| Más tarde | Temas, cuentas y alojamiento | Solo si administra el servidor |

### Las contrapartidas, con franqueza { #honest-trade-offs }

Fossil está menos extendido que Git, así que menos gente lo conoce ya y menos herramientas lo hablan, y no tiene un flujo de «pull requests» como los grandes servicios de alojamiento. Para el *mapa de los sistemas* de un equipo, donde lo principal es que todos puedan leerlo, actualizarlo y confiar en él, esas pérdidas pesan poco y la sencillez pesa mucho. Si un proyecto llega a necesitar Git, Fossil puede exportar su historial.

## Un repositorio por proyecto

Cada proyecto (un sistema, un servidor, un cliente) tiene su propio repositorio, guardado en `~/.configmagic/repos/<proyecto>.fossil`. Un proyecto se puede compartir, copiar o retirar sin tocar los demás.

## Instalar Fossil { #installing-fossil }

**Normalmente no hace falta.** Las descargas para Linux (amd64), macOS y Windows incluyen [Fossil](https://fossil-scm.org) 2.28 y lo desempaquetan la primera vez que se ejecutan. **Solo si** usa una compilación de Linux arm64, o compila Configmagic desde el código, hay que instalar Fossil (el programa le indica la orden para su sistema si falta):

| Sistema | Orden |
|---|---|
| Debian, Ubuntu | `sudo apt install fossil` |
| Fedora, RHEL | `sudo dnf install fossil` |
| Arch | `sudo pacman -S fossil` |
| macOS | `brew install fossil` |
| Windows | `scoop install fossil` o `choco install fossil` |
| Otros | [descargas listas](https://fossil-scm.org/home/uv/download.html) |

Los programas publicados incluyen Fossil 2.28 y solo usan ese. Una compilación que no lo incluye (el paquete Nix, Linux en ARM, `go build` sin `-tags bundled`) usa `CONFIGMAGIC_FOSSIL=/ruta/a/fossil`, el elegido en los Ajustes o el del PATH. Un servidor que aloja proyectos usa Fossil como servidor web y lo necesita instalado; vea [Alojar un proyecto](start/hosting.md).

## Política de secretos

Configmagic documenta **dónde** están las contraseñas y credenciales y **cómo llegar a ellas**, nunca los secretos. Escriba `db_password = ver caja fuerte: kv/prod/db`, no la contraseña. La orden `configmagic commit` busca credenciales y se niega a confirmar nada que lo parezca: una clave privada; el nombre de una contraseña seguido de un valor, en inglés, francés o ruso (`password`, `secret`, `token`, `api_key`, `passphrase`, `mot de passe`, `mdp`, `jeton`, `пароль`…); una contraseña dentro de una dirección (`postgres://user:…@host`); una cabecera de autorización; y las claves habituales de AWS, GitHub, GitLab, Slack, Google y otros. El sitio de administración, el servidor de la aplicación Android y la extensión de VS Code usan la misma comprobación. No puede reconocer todos los secretos: una contraseña sola en una línea, por ejemplo, pasa. Se acepta un valor que **apunta** al secreto: una ruta (`/run/credentials/db`, `~/.config/app/token`), una variable (`$DB_PASSWORD`, `${TOKEN}`, `VAULT_TOKEN`), una referencia (`vault:…`, `file:…`, `op://…`), una llamada (`os.Getenv("X")`), una máscara (`********`), una palabra como `none` o `required`, o un valor que empieza por `example`, `your` o `<`. Si una línea legítima se marca por error, escríbala como una de estas, o indíquenos la línea para que la comprobación la aprenda.

## Un formato abierto

El repositorio es un archivo Fossil corriente, así que siempre puede usarlo sin Configmagic: vea [Usar Fossil sin Configmagic](without-configmagic.md).
