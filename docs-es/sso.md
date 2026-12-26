# Servidores con inicio de sesión único

Algunos servidores Fossil, como `terrafrik.configmagic.com`, están detrás de un proxy de acceso (oauth2-proxy con Keycloak). `fossil clone` a secas no puede pasar, porque Fossil no sabe iniciar sesión con OpenID Connect. `configmagic` sí: inicia la sesión por usted y habla con el servidor a través de un pequeño proxy local que añade su token.

![Iniciar sesión una vez: aprueba un código en el navegador, ConfigMagic guarda el token y lo añade a las peticiones](img/diagram-sso.svg)

## Uso

Inicie sesión una vez por servidor (la primera vez hay que decir dónde está el servicio):

```bash
configmagic login --issuer https://keycloak.example/realms/main --client-id configmagic-cli \
                  --fossil-user alice https://terrafrik.configmagic.com/
```

Imprime un código y una dirección web (y la abre). Apruebe el acceso en el navegador. Con `--fossil-user` además pide su contraseña de Fossil de ese servidor, sin mostrarla; fije `CONFIGMAGIC_FOSSIL_PASSWORD` para darla sin pregunta.

Mientras espera, repite la dirección y el código cada minuto, con el tiempo restante. En un servidor sin navegador (SSH, un contenedor) use `--no-browser` y abra la dirección en otro aparato.

Si la página dice **«You are already authenticated as different user … Please sign out first»** (ya ha iniciado sesión como otro usuario), su navegador tiene abierta la sesión del servicio de otra persona. Ciérrela (en Keycloak, la página de cuenta de ese realm) o abra la dirección en una ventana privada. La orden imprime este consejo con la primera dirección y en cada recordatorio.

### Desde la aplicación

La aplicación de escritorio y la interfaz del navegador tienen un gran botón **Iniciar sesión en el Hub** en la pantalla de inicio. Púlselo: la aplicación abre la página de aprobación en su navegador, muestra el código, el tiempo restante y el mismo consejo, y **Cancelar el inicio de sesión** lo detiene. Para otro servidor, abra **Otro servidor** e indique su dirección, el servicio de inicio de sesión (emisor) y el nombre de cliente; los demás servidores se listan allí, con **Cerrar sesión**. Si un servidor pide su propia contraseña de Fossil, escríbala en la pestaña **Remoto** del proyecto, en **Este proyecto necesita su propia contraseña** (equivale a `--fossil-user` y la pregunta de contraseña). Un acceso hecho en la aplicación y uno hecho con `configmagic login` son el mismo.

Si `clone` o `sync` acaban con **«502 Bad Gateway»**, la petición no llegó al servidor: el relé local de ConfigMagic no pudo conectar. Ahora imprime antes la razón real en su terminal, por ejemplo «could not reach host: … (el servidor respondió mal al saludo seguro: quizá no tiene sitio o certificado para ese nombre)». Compruebe la dirección; un proyecto que no existe en ese servidor da este tipo de error.

Después, nada cambia en su forma de trabajar:

```bash
configmagic clone https://terrafrik.configmagic.com/ terrafrik
cd terrafrik && configmagic commit -m "..." && configmagic sync
```

`configmagic sso` lista sus sesiones y `configmagic logout <host>` quita una. La interfaz del navegador y la aplicación de escritorio usan la misma sesión para clonar y sincronizar, pero el acceso en sí se hace por ahora desde la línea de órdenes.

## Un solo inicio de sesión { #one-sign-in }

Con un hub, un solo inicio de sesión en el navegador sirve para las páginas web, la aplicación de escritorio, `configmagic login` (en un clic: la página del hub pide aprobar el programa), la aplicación Android y, mediante la línea de órdenes, la extensión de VS Code.

Un código que teclear en el servicio de acceso solo se usa donde ningún navegador de la misma máquina puede responder (SSH, contenedor), o con un servidor que no es un hub. Para tener **un solo cliente Keycloak** también ahí, cree un único cliente *público*, por ejemplo `configmagic`:

- **Standard flow** activado, con PKCE `S256`, dirección de retorno `https://<hub>/auth/callback`;
- **OAuth 2.0 Device Authorization Grant** activado;
- un **mapeador de audiencia** que añada `configmagic` al token de acceso;
- en el hub, `client_id: "configmagic"` para el sistema `oidc`, y el mismo nombre como `audience` del sistema `bearer` y como `discovery.client_id`.

Un cliente público no tiene secreto: el inicio de sesión web queda protegido solo por PKCE.

## Cómo funciona

1. `login` ejecuta la **concesión de autorización de dispositivo** de OAuth: usted aprueba un código corto en el navegador, así que no hay que registrar ninguna dirección de retorno.
2. `clone` y `sync` arrancan un proxy en `127.0.0.1` mientras dura la orden. Añade `Authorization: Bearer <token>` a cada petición y hace pasar por él cualquier redirección. Los tokens se renuevan solos.
3. La cuenta de Fossil sigue aplicándose. Fossil comprueba la contraseña dentro de sus mensajes de sincronización, así que se pasa su usuario y contraseña de Fossil a Fossil solo para esa orden.
4. El remoto se recuerda como la dirección real (sin credenciales) y se desactiva la sincronización automática del clon, porque Fossil a secas no podría pasar la puerta.

## Lo que el servidor debe aceptar

He probado todo el lado del programa contra un Keycloak y una puerta simulados. **No** he podido probar su Keycloak ni su oauth2-proxy reales, así que compruebe en el servidor:

- **Un cliente Keycloak** para el programa: público (sin secreto), con *OAuth 2.0 Device Authorization Grant* activado. Llámelo como quiera y páselo como `--client-id`.
- **Tokens en los que confíe el proxy.** La audiencia del token debe incluir la que espera oauth2-proxy, y debe llevar el dato del correo, porque el acceso es por lista de correos admitidos. En Keycloak suele ser un mapeador de audiencia y el ámbito `email` (pase `--scopes "openid email"`).
- **oauth2-proxy debe aceptar tokens bearer.** Que yo sepa son la opción `--skip-jwt-bearer-tokens` y `--oidc-extra-audience` para el cliente nuevo. Compruebe los nombres en la documentación de su versión. Si rechaza el token de acceso, pruebe `--bearer id_token`.
- En la instalación `flakeops`, las rutas son el módulo `fossil-terrafrik-sso` y el cliente Keycloak «terrafrik».

## Lo que se guarda, y los riesgos

- **Los tokens y su contraseña de Fossil se guardan en el llavero del sistema** cuando lo hay: el llavero de macOS, el Administrador de credenciales de Windows, o un Secret Service en Linux (GNOME Keyring, KWallet, KeePassXC; requiere el programa `secret-tool` de `libsecret-tools` y una sesión de escritorio). `~/.configmagic/sso.json` guarda entonces solo lo que no es secreto: emisor, nombre de cliente, caducidad y su nombre de usuario de Fossil.
- **Sin llavero** (un servidor, un contenedor, una sesión SSH, o un llavero bloqueado o que se niega), todo queda en `~/.configmagic/sso.json`, legible solo por usted, con los tokens y la contraseña en texto plano, como en versiones anteriores. `configmagic sso` y el final de `configmagic login` dicen cuál se usa. Nunca se pierde una sesión porque un llavero la rechace, y un `sso.json` antiguo pasa al llavero la próxima vez que se lee.
- `CONFIGMAGIC_KEYRING=off` nunca usa el llavero. `CONFIGMAGIC_KEYRING=require` se niega a guardar la sesión en otro sitio, así que la falta de llavero es un error y no una vuelta silenciosa al archivo.
- Una sesión muy larga (más de unos 8 KB de tokens) no cabe en el llavero de Linux y se queda en el archivo.
- Un llavero protege de una carpeta personal copiada, una copia de seguridad, un disco robado y otras cuentas de la máquina. No protege de un programa que se ejecute como usted y pregunte al llavero; en Linux cualquier programa de su sesión puede.
- Mientras dura una sincronización, el proxy local acepta peticiones solo en `127.0.0.1` y solo con un prefijo de ruta aleatorio, así que otro programa de la máquina no puede tomar prestado el token.
- Los errores y la salida ocultan cualquier contraseña de una URL.

## Situaciones

**Valores predeterminados.** La ventana de acceso y `configmagic login` empiezan con un servidor, un servicio y un nombre de cliente que trae la compilación: `https://hub.configmagic.com/`, `https://key.resdigita.org/realms/master` y `configmagic-cli`. Son sugerencias: cambie cualquiera, y un servidor en el que ya entró conserva los suyos. `configmagic login` sin dirección entra en el servidor predeterminado. Una compilación puede sustituirlos, o vaciarlos, con `-ldflags "-X github.com/chris2fr/configmagic/internal/core.DefaultServer=https://… -X github.com/chris2fr/configmagic/internal/core.DefaultIssuer=https://… -X github.com/chris2fr/configmagic/internal/core.DefaultClientID=…"` (para la aplicación: `wails build -ldflags "…"`). Son direcciones públicas y un nombre de cliente público, nunca secretos.

**Primer acceso a un servidor.** `configmagic login --issuer … --client-id … https://host/`: imprime la dirección y el código, abre la página y los repite cada minuto con el tiempo restante. Apruebe en el navegador y termina solo.

**En un servidor sin navegador.** Añada `--no-browser` y abra la dirección en otro aparato.

**La página dice «already authenticated as different user».** Su navegador tiene la sesión de otra persona en el servicio. Ciérrela o use una ventana privada.

**Clonar falla con 502.** El relé no alcanzó el servidor; imprime por qué (vea [Línea de órdenes e inicio de sesión](start/admin.md)). Un servidor con una sesión que no ha configurado devuelve una redirección, que el programa notifica en vez de seguir.

**Usar la aplicación.** Tras un acceso por línea de órdenes, la aplicación clona y sincroniza con el mismo token.

**Dejar una máquina.** `configmagic logout <host>` quita el token y la contraseña de Fossil guardada.

**Usar el sitio de administración desde la aplicación.** La sección **Cuentas** llama al sitio de administración con el mismo token. Solo funciona si la puerta de ese sitio acepta tokens bearer; si no, informa de que el token no se aceptó.
