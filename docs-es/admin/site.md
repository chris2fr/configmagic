# Sitio de administración

`configmagic serve-admin` es un pequeño servidor web, un modo del mismo programa que la aplicación. Lista y edita los usuarios Fossil y los correos admitidos de cada proyecto de un servidor. La página está en inglés y francés.

![Un administrador entra por la puerta de acceso al sitio de administración, que añade correos, crea cuentas y anota cada cambio](../img/diagram-access.svg)

```bash
configmagic serve-admin --repos /var/fossil \
    --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt \
    --audit /var/log/configmagic-admin.log \
    --listen 127.0.0.1:8099
```

| Opción | Significado | Predeterminado |
|---|---|---|
| `--repos` | Carpeta con los archivos `.fossil`, también en subcarpetas de hasta tres niveles (obligatoria) | |
| `--emails-dir` | Carpeta con `<proyecto>.txt` (`team~beta.txt` para `team/beta`): correos admitidos, uno por línea, `#` para comentarios | ninguna (lista desactivada) |
| `--admins` | Archivo de administradores globales, un correo por línea | ninguno |
| `--host-list` | Un archivo para una puerta de acceso que solo puede leer una lista: la unión de las listas de los proyectos en subcarpetas y los administradores. Se reescribe al arrancar y tras cada cambio de una de esas listas (y solo si difiere) | ninguno |
| `--requests-dir` | Carpeta donde la página de solicitudes deja un archivo JSON por solicitud. Si se fija, los administradores ven las pendientes y las aceptan o rechazan | ninguna |
| `--audit` | Archivo donde se anota cada cambio | ninguno |
| `--listen` | Dirección. **Manténgala en 127.0.0.1.** | `127.0.0.1:8099` |
| `--user-header` | Cabecera que lleva el correo de la sesión | `X-Forwarded-Email` |
| `--trusted-proxy` | Dirección o rango (`10.0.0.0/8`) autorizado a poner esa cabecera; repetible. **Desde otra dirección se ignora** y la petición se rechaza con 401. Obligatoria cuando `--listen` no es local; se rechaza un rango que cubra todas las direcciones | solo esta máquina |
| `--config` | Un archivo de configuración JSON; una opción dada en la línea de órdenes gana al archivo | ninguno |

**Proyectos en subcarpetas.** Un repositorio en `<repos>/team/beta.fossil` es el proyecto `team/beta` (hasta tres niveles, como un servidor Fossil sobre una carpeta: se sirve en `/team/beta`). Cada parte del nombre debe ser simple: sin punto inicial, sin `..`, sin carpetas alcanzadas por un enlace. Su lista de admitidos es `team~beta.txt`, con `/` escrito `~`. Una puerta de acceso solo lee un archivo, así que para un servidor que sirve una carpeta entera apúntela a `--host-list`: ese archivo se mantiene al día como la unión ordenada de los administradores y las listas de todos los proyectos en subcarpetas (los proyectos sueltos conservan sus puertas y listas y no entran). Las listas por proyecto siguen mandando: cree la cuenta Fossil de cada persona en un repositorio solo si está en su lista, de modo que pasar la puerta no dé acceso a todos los repositorios.

## Lo que hace

- Lista los usuarios Fossil de un proyecto (nombre, permisos, contacto). Los hashes de contraseña nunca se leen.
- Crea una cuenta: el nombre es el correo, el permiso predeterminado es `v`, la categoría de desarrollador de Fossil (ver las funciones abajo; sin administración), la contraseña es aleatoria y se muestra **una vez**.
- Cambia permisos, da una contraseña nueva (se muestra una vez), elimina una cuenta.
- Añade o quita un correo admitido. El archivo se reescribe de una vez, así que nadie ve media lista. Junto a cada correo se indica si ya tiene cuenta.

## Reglas de seguridad

- No se puede rebajar ni eliminar al último administrador de un proyecto.
- Solo los administradores globales conceden el permiso de configuración (`s`) o tocan una cuenta que lo tenga. La primera cuenta de Fossil (a menudo `t` o el nombre del creador) lo tiene.
- `anonymous`, `nobody`, `reader` y `developer` no se pueden eliminar.
- Cada cambio necesita `POST`, un proyecto que administre quien llama y la cabecera `X-Requested-With: configmagic`; los navegadores no la añaden en peticiones entre sitios, lo que bloquea formularios falsificados.
- Los nombres de proyecto deben cumplir `[A-Za-z0-9._-]+` y tener un archivo `<nombre>.fossil`; rutas como `../x` dan 404.
- Los cambios se ejecutan de uno en uno.

## Interfaz de programación

Leer: `GET /api/whoami`, `/api/users?project=P`, `/api/emails?project=P`.
Cambiar (`POST`, cuerpo JSON `{"project","email","caps"}`): `/api/users/create`, `/api/users/caps`, `/api/users/password`, `/api/users/delete`, `/api/emails/add`, `/api/emails/remove`.

Respuestas: 401 sin sesión, 403 no administra ese proyecto, 404 proyecto o cuenta desconocidos, 409 conflicto (la cuenta existe, último administrador).

## Desde la aplicación de escritorio y la interfaz del navegador { #from-the-desktop-app-and-the-browser-gui }

La sección **Cuentas** de un proyecto en la aplicación hace lo mismo que la página de cuentas del sitio: listar, crear (la contraseña se muestra una vez), cambiar permisos, dar una contraseña nueva y eliminar. Habla con el sitio de administración, no con su copia local, porque las cuentas están en el servidor.

1. En **Ajustes**, escriba la dirección del sitio de administración (`https://admin.example.org/`).
2. Inicie sesión una vez en él desde la línea de órdenes, con el mismo servicio que para `clone`: `configmagic login --issuer … --client-id configmagic-cli https://admin.example.org/`.

Se aplican las mismas reglas que en el sitio: solo ve los proyectos que administra y todo se anota en el registro de auditoría. La puerta de acceso del sitio debe aceptar el token de la línea de órdenes (con oauth2-proxy: `--skip-jwt-bearer-tokens` con la audiencia correcta, y un 401 en vez de una redirección cuando se envía un token); si no, la aplicación dice que el sitio «no aceptó el token de sesión».

## Registro de auditoría

Una línea por cambio: hora UTC, quién, proyecto, acción y objetivo (separados por tabuladores). Se anotan los permisos, nunca las contraseñas.

```
2026-12-16T13:20:27Z	boss@example.org	sviatlana	user-create	a@example.org v
```

Crear una cuenta es todo o nada. Fossil da a una cuenta nueva solo sus permisos predeterminados, así que el sitio fija después los permisos, con dos intentos. Si sigue fallando, elimina la cuenta y anota `user-create-failed` (la razón real está en el registro del servicio), para que pueda volver a intentarlo. En el raro caso de que tampoco se pueda eliminar, anota `user-create-incomplete`: la cuenta existe con permisos mínimos, y la elimina o fija sus permisos desde la lista.

## Situaciones

**Llega un compañero.** Elija el proyecto, añada su correo a la lista de admitidos y cree la cuenta ahora (la contraseña se muestra una vez: pásela, o que use el inicio de sesión único) o deje que se cree al entrar por primera vez. Revise los permisos: los predeterminados permiten leer, editar y confirmar, no administrar.

**Alguien olvidó su contraseña.** Abra su cuenta y dé una nueva. Se muestra una vez. Si la gente entra con inicio de sesión único, quizá no necesite contraseña de Fossil.

**Alguien necesita más (o menos) permisos.** Cámbielos en su cuenta. No puede quitar el último administrador de un proyecto, y solo los administradores globales tocan las cuentas de configuración.

**Alguien se va.** Quite su correo de la lista (para que no pueda entrar) y elimine la cuenta. Sus cambios anteriores quedan en el historial, con su nombre.

**Quiero que todos los proyectos tengan el tema nuevo.** Desde la v0.2.6: en **Apariencia**, pulse **Actualizar todos los temas…**. Lista los proyectos que administra con un tema antiguo; confirme, y cada uno conserva su idioma y página de inicio. Un tema editado a mano solo se sustituye si lo marca.

**Nadie encuentra nada con la búsqueda.** Fossil deja la búsqueda desactivada en un repositorio nuevo. En **Búsqueda**, pulse **Activar la búsqueda**. Los proyectos hechos con Configmagic desde la v0.2.6 la tienen activada. Cada persona encuentra solo lo que puede leer.

**¿Quién hizo eso?** El registro de auditoría anota quién cambió qué cuenta o tema, y cuándo. Se anotan los permisos, nunca las contraseñas.

**La creación de una cuenta falló a medias.** El sitio reintenta el paso de los permisos una vez y, si sigue fallando, elimina la cuenta y lo dice, así que basta con reintentar; en el raro caso de que la eliminación también falle, el registro dice `user-create-incomplete` y hay que eliminar o arreglar la cuenta desde la lista.

**Quiero hacerlo desde la aplicación, no desde el sitio.** Fije la dirección del sitio una vez en **Ajustes**, inicie sesión con **Mi cuenta** (o `configmagic login`), abra el proyecto y use su sección **Cuentas**: listar, crear, permisos, contraseña nueva, eliminar, igual que el sitio y anotado en el mismo registro ([detalles](#from-the-desktop-app-and-the-browser-gui)). Si dice que el sitio «no aceptó el token de sesión», la puerta del sitio aún no admite tokens: use el sitio web y avise a quien lleva el servidor.

## Decir a los rechazados dónde pedir acceso

Cuando la puerta de acceso rechaza a alguien, Configmagic puede ofrecer un botón **Pedir acceso…** (e imprimir la dirección en la línea de órdenes) si el rechazo dice dónde pedirlo. Solo lo lee cuando el servidor lo da, y solo conserva una dirección `https` sin usuario ni contraseña:

- una cabecera `Link`: `Link: <https://example.org/ask?service=host&project=name>; rel="https://configmagic.com/rel/request-access"` (también se acepta el corto `rel="request-access"`), o
- para programas, un cuerpo JSON en el 403: `{"error":"access_denied","cause":"gate","request_url":"https://example.org/ask?…"}`.

Ponga en la dirección solo el servidor y el nombre del proyecto, nunca un token ni el correo de la persona. Un rechazo que no diga nada deja el comportamiento de siempre: la persona recibe un texto de solicitud para enviar a quien lleva el servidor. La dirección no se usa para problemas de inicio de sesión, solo para «no permitido».

La página de solicitudes también lista los proyectos públicos y protegidos a quien haya iniciado sesión, con un botón **Pedir** junto a los que no tiene. Un proyecto **privado** solo se nombra a su gente (y a quien ya lo pidió): los demás lo piden escribiendo su nombre.

## Privado, protegido o público { #private-protected-or-public }

Cada proyecto tiene uno de tres ajustes, «Quién puede ver este proyecto» en la página de administración (y `POST /api/visibility/set`, `GET /api/visibility`). Las páginas del hub, la aplicación de escritorio y la de Android usan las mismas tres palabras; en las pestañas, los protegidos aparecen como **Grupo**.

| | Público | Protegido | Privado |
|---|---|---|---|
| Quién sabe que existe | cualquiera | cualquiera | solo su gente |
| Nombre y descripción | cualquiera | cualquiera | solo su gente |
| Leer archivos, wiki, tickets, foro | cualquiera | su gente | su gente |
| Abrir tickets, comentar, publicar en el foro | cualquiera con sesión | su gente | su gente |
| Escribir páginas wiki | su gente | su gente | su gente |
| Cambiar archivos | su gente, con ese permiso | lo mismo | lo mismo |

*Su gente* son las direcciones y dominios de la lista del proyecto; lo que cada cual puede hacer lo deciden los permisos de su cuenta Fossil. **Privado** es lo predeterminado.

**Visitantes de un proyecto público.** Quien ha iniciado sesión y no está en la lista recibe, la primera vez que entra, una cuenta Fossil con su dirección y solo los permisos de abrir un ticket, comentarlo, y leer y publicar en el foro. Sus mensajes esperan a un moderador hasta que uno confíe en esa persona. La cuenta no la pone en la lista. Para dejar fuera a alguien, quite los permisos de su cuenta (si la elimina, podría volver a crearse). Nadie escribe sin iniciar sesión.

El propio repositorio guarda el ajuste, así que va con el archivo: *público* es el usuario `nobody` de Fossil con los permisos de lectura (`gjhorz2`), *protegido* es el ajuste `configmagic-listed` del repositorio, y *privado* no es ninguno (con `nobody` y `anonymous` sin permisos). Un proyecto hecho público antes de la v0.4.4 tiene `gjhorz`, que deja el foro sin leer a quien no ha iniciado sesión: vuelva a ponerlo público para abrirlo. Un administrador del proyecto puede pasar de privado a protegido y viceversa; **hacer público un proyecto, o dejar de serlo, requiere un administrador global**. El cambio se anota en el registro de auditoría.

Un repositorio hecho con Fossil a secas lo puede leer cualquiera aunque nadie lo haya elegido. La página muestra entonces un aviso: el administrador del proyecto puede pulsar **Hacerlo privado**, y un administrador global además **Mantenerlo público**, que quita el aviso.

En la puerta principal, `/` lista lo que el visitante puede ver, en las pestañas **Público**, **Grupo** y **Privado** como la aplicación de escritorio: sin sesión, los proyectos públicos y protegidos y un botón para iniciar sesión (si no hay ninguno, se envía al visitante a iniciar sesión como antes). `/api/projects` añade los proyectos protegidos y públicos en los que la persona no tiene sitio, con `"role": "visitor"` y un campo `"visibility"`.

**Crear un proyecto** con uno de los tres da lo mismo que fijarlo después: un proyecto protegido empieza con su creador solo en la lista. (Antes de la v0.4.4 recibía además `*@*`, que dejaba abrirlo a cualquiera con sesión: quite esa línea de su lista para cerrarlo.)

**Dónde se ve cada uno en las aplicaciones.** La pantalla de inicio del escritorio tiene las pestañas **Público**, **Grupo** y **Privado** (las dos últimas tras iniciar sesión), la aplicación Android las mismas sin **Local**, y un proyecto abierto dice cuál es bajo su nombre. Un proyecto protegido en el que no está aparece en **Grupo** con un botón para pedir entrar.

**Leer sin iniciar sesión.** `/hub/public/` y `/api/public` listan los proyectos que alguien ha *publicado*: `nobody` tiene exactamente esos permisos de lectura y `anonymous` ninguno. Un repositorio legible solo porque Fossil lo hizo así no aparece, aunque Fossil deja leerlo hasta que se haga privado o se mantenga público en la página de administración.

## Un repositorio abierto a todos

Una lista puede tener un comodín, `*@*`, que significa «quien deje pasar el inicio de sesión». Sirve para un repositorio común que cualquiera con cuenta en su proveedor de identidad pueda usar. Solo un **administrador global** puede añadirlo, con **Admitir a todos los que inicien sesión** en la página de administración; es el único comodín además de los patrones de dominio de abajo. Se escribe en la lista del proyecto como cualquier dirección y, para un proyecto en subcarpeta, en el archivo `--host-list`.

Dos cosas que saber. Primera, el comodín es solo el deseo de la lista: una puerta que lee direcciones exactas (como el archivo de correos admitidos de oauth2-proxy) no lo entiende. Donde la lista del servidor tenga `*@*`, configure la puerta para dejar pasar a toda persona con sesión (en oauth2-proxy, `--email-domain='*'`) y quite el archivo para ese servidor. Segunda, la lista del servidor es una sola: abrir la puerta deja llegar a todos a la entrada de **cada** repositorio, así que proteja los privados con sus propias cuentas Fossil (se crea cuenta solo a quien está en la lista de ese repositorio).

### Un dominio entero, o varios

Una lista también puede tener **patrones de dominio**: `*@resdigita.org` admite a quien la sesión identifique con una dirección de ese dominio exacto (no sus subdominios). Ponga un patrón por línea, tantos dominios como use la misma gente: si todos los de resdigita.com tienen además una dirección gv.je, ponga `*@resdigita.org` y `*@gv.je`. Como `*@*`, solo un **administrador global** puede añadirlos (se escriben en el campo «Correos admitidos», con la forma `*@dominio`). Un patrón no crea cuentas Fossil (la persona sigue necesitando una, creada cuando la pida o por un administrador), y la puerta principal, el directorio de proyectos y la página de solicitudes lo respetan. También se escribe en el archivo `--host-list`, con la misma salvedad que `*@*`.

## Solicitudes de acceso { #access-requests }

Quien es rechazado por la puerta puede pedir acceso en una página de solicitudes. Esa página escribe un archivo JSON por solicitud en la carpeta de `--requests-dir` (que debe poder escribir el grupo que ejecuta `serve-admin`, con modo 0660 en los archivos):

```json
{"id":"2026-12-01-ab12","date":"2026-12-01T09:30:00Z","courriel":"alex@example.org","projet":"team/beta","service":"fossil.example.org","message":"free text, 500 characters at most","statut":"attente"}
```

Los administradores del proyecto ven las solicitudes con `statut` `attente` en **Solicitudes de acceso**, en la aplicación (Cuentas) y en la página de administración. **Aceptar** añade el correo a la lista de admitidos (y al archivo `--host-list`), pone `acceptee` y crea al momento la cuenta Fossil con los permisos predeterminados si no existe; **Rechazar** pone `refusee`. Ambas se auditan, reescriben el archivo de una vez y rechazan una solicitud ya respondida. El mensaje se muestra como texto, nunca como marcado. No se envía ningún correo: avise usted, o que lo haga su página de solicitudes. Aceptar no crea por sí solo una cuenta Fossil; hágalo en Usuarios o deje que lo haga el [servicio de cuentas](server.md).

## Solicitudes de proyectos { #project-requests }

Desde la v0.3.1, los administradores de Configmagic (no de un proyecto) ven **Solicitudes de proyectos** arriba de la página de administración: lo que la gente pidió en la página **Proyecto nuevo** y nadie ha respondido. **Aceptar** y el proyecto se crea en minutos, con quien lo pidió como administrador; **Rechazar** cierra la solicitud. Una creación fallida se muestra con la razón.

Lee la carpeta `projets` junto a la de solicitudes `demandes`, ambas escritas por los [servicios de acceso](https://github.com/chris2fr/configmagic/tree/master/services); el sitio debe poder escribir en ella. Aún no se envía correo por una solicitud de proyecto.

## Abrir un proyecto desde la página de administración

Indique al sitio dónde se sirve cada proyecto y la página muestra dos enlaces junto a la lista:

```sh
configmagic-server admin --repos /var/fossil \
  --project-url 'fossil/*=https://configmagic.com/*' \
  --project-url 'terrafrik=https://terrafrik.configmagic.com/'
```

`--project-url PATRÓN=URL` puede repetirse; gana la primera regla que coincida. Un `*` en el patrón representa el resto del nombre; en la dirección, lo que coincidió (en un nombre de servidor ocupa una etiqueta, en una ruta puede llevar barras). Solo se aceptan direcciones `https` (`http` en `localhost`), sin usuario ni contraseña. `/api/whoami` da las `urls` resultantes de los proyectos que administra la persona.

- **Abrir la interfaz de Fossil** abre la dirección del proyecto en una pestaña nueva.
- **Abrir en la aplicación Configmagic** sigue `configmagic://clone?url=<dirección>&name=<nombre>`. La aplicación de escritorio se abre (o pasa al frente) con el formulario de clonación relleno; nunca clona sola, la persona comprueba la dirección y pulsa **Clonar**. La forma corta `configmagic://host/project` significa lo mismo y abre el proyecto directamente cuando ya lo tiene. El instalador de Linux y el de Windows registran el esquema `configmagic://`; en macOS y con el zip de Windows no se registra. Un enlace abre una ventana nueva. `configmagic gui configmagic://…` hace lo mismo en la interfaz del navegador.

## Más: el programa servidor

El archivo de configuración, los sistemas de inicio de sesión (`header`, `bearer`, `oidc`), el servicio de cuentas, la página de solicitudes y el servicio de lista de servidores pertenecen a `configmagic-server`: vea [configmagic-server](server.md).

## Administradores de Configmagic

Dos niveles, separados. Los **administradores de un proyecto** son cuentas de ese proyecto (la función Administrador de abajo). Los **administradores de Configmagic** administran todos los proyectos y gestionan su propia lista al final del sitio:

- los nombrados en el archivo del servidor (`--admins`) permanecen: solo quien lleva el servidor puede quitarlos;
- los demás se añaden y quitan en la página. Cada cambio se anota y, donde hay correo configurado, se avisa a los otros administradores.

Un administrador nuevo también debe estar admitido por la puerta de acceso del sitio. Serlo no da ninguna cuenta en los proyectos.

## Funciones

El sitio da a cada cuenta uno de los nombres propios de Fossil; las letras de Fossil están en **Detalles**.

| Función | Letras | En la gestión de la configuración |
|---|---|---|
| Desarrollador (predeterminada) | `v` | mantiene las fichas y hace cambios |
| Lector | `u` | las consulta: un cliente, un responsable, un auditor |
| Moderador | `v5lq` | un desarrollador que además aprueba mensajes del foro y cambios de wiki y tickets en espera |
| Suscriptor | `7p` | solo se apunta a los avisos por correo, donde el proyecto los envía |
| Anónimo | `p` | sin permiso propio: solo lo que el proyecto da a cualquiera con sesión |
| Administrador | `a` | además gestiona las cuentas del proyecto |

Lo que pueden hacer desarrolladores y lectores se fija **en cada proyecto**, en sus cuentas `developer` y `reader`, y cambia para todos a la vez. Donde una aún tiene el valor inicial de Fossil, Configmagic lo rellena la primera vez que se usa, porque de otro modo en un proyecto privado nadie podría leer:

- `reader`: `ghjorzpC23`, leer y copiar el proyecto, cambiar su contraseña, chatear, leer el foro y publicar en él (los mensajes se revisan antes);
- `developer`: `fghijkmnoprwc234ubCy`, todo lo que puede un lector, y además confirmar archivos, escribir páginas wiki y tickets, publicar en el foro sin moderación, adjuntar archivos y chatear. Quite `4` para que los mensajes se revisen antes. `y` permite a los desarrolladores modificar los archivos sin versiones, que no guardan historial.

Un desarrollador incluye así al lector, y un moderador es un desarrollador que modera el foro.

Para comprobar todos los proyectos a la vez, y actualizar los que aún tienen un valor anterior, ejecute en el Hub, con el usuario propietario de los proyectos (lee `/etc/configmagic/hub.json`; si no, indique `--repos`):

```bash
configmagic-server rights
```

```bash
configmagic-server rights --fix
```

Los tickets tienen una categoría: `app`, `www`, `com`, `admin`, `sysadmin`, `net`, `org`, `info`, `gov`, `misc`. Para dar esa lista a todos los proyectos existentes, en lugar de la suya, añada `--categories` al segundo comando. Un proyecto elige su propia lista en los ajustes de tickets de Fossil (`ticket-common`, `subsystem_choices`).

Un valor que haya fijado usted nunca se cambia. Las cuentas que ya tienen sus letras las conservan: elija la función de nuevo para cambiarlas.

Cuando hay correo configurado (`notify`), a quien pidió acceso se le comunica la respuesta.

## Claves de acceso

Para dejar entrar a un script o un asistente en **un proyecto** por poco tiempo, sin darle su contraseña ni un token de sincronización: elija el proyecto y en **Claves de acceso** escoja **Solo lectura** o **Lectura y escritura**, la duración (1 hora, 1 día, 7 días), diga para qué es y **Crear una clave**. Se muestra una vez. El nombre de usuario que la acompaña es `key`:

```sh
fossil clone --httpauth key:cmk_… https://your.server/project project.fossil
```

- Una clave de lectura puede copiar y leer; Fossil rechaza sus cambios. Una de escritura puede cambiar páginas, archivos y tickets, nunca administrar.
- No abre nada más: ni el sitio de administración ni otro proyecto.
- **Revocar** la detiene al momento. También deja de valer cuando quien la creó ya no administra el proyecto.
- Los cambios hechos con una clave de escritura quedan a nombre del usuario escrito en la copia, y llegan al servidor como `cm-key-write`.

Las claves aparecen donde el servidor acepta tokens de sincronización, y la puerta delante de Fossil debe preguntar a `/auth/check` (el módulo NixOS lo hace). Las cuentas `cm-key-read` y `cm-key-write` se crean en el proyecto la primera vez.

Paso a paso, para un agente de IA: [Agentes de IA y scripts](../start/agents.md).

## Papelera

Una persona administradora de Configmagic puede mover un proyecto a la papelera desde **Hub Admin → Settings**, escribiendo su nombre para confirmar. Deja de listarse, abrirse y sincronizarse, y su nombre sigue reservado. No se pierde nada: **Restaurar** lo devuelve. Su archivo se guarda en la carpeta `.trash` de la carpeta de repositorios; borrarlo del todo se hace a mano en el servidor.
