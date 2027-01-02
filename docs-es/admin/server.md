# configmagic-server

`configmagic-server` es el lado servidor de Configmagic en un solo programa: el sitio de administración, la creación de cuentas Fossil a partir de las listas de admitidos, la página «pedir acceso» y la lista de servidor para una puerta de acceso. También inicia la sesión de las personas cuando no hay un proxy que lo haga. Es el programa en el que crece `configmagic serve-admin`: la orden antigua sigue funcionando igual.

> **En qué punto está.** Construido y probado aquí (pruebas de Go, un proveedor OpenID simulado, Fossil 2.28 real), **aún sin ejecutar en un servidor en producción**. Desde la v0.6.12 está dentro del programa único: `configmagic hub` (y `configmagic hub <orden>` para lo que abajo se escribe `configmagic-server <orden>`). Llamado `configmagic-server` o `configmagic-hub`, mediante un enlace o una copia, el programa se comporta como ellos. Falta todavía: TLS y nombres de servidor en la puerta principal, que las aplicaciones lean el descubrimiento y servidores que compartan ajustes. El diseño, con las razones y las decisiones abiertas, está en `design/configmagic-server.md` en el repositorio.

## Para qué sirve

Un servidor aloja muchos proyectos Fossil. Alrededor hay pequeños trabajos que alguien tiene que hacer y que nunca deben filtrar un secreto: saber quién pregunta, mantener la lista de quién puede entrar, crear las cuentas Fossil correspondientes, recoger solicitudes de acceso y dejar que la puerta lea la lista. `configmagic-server` los hace en un sitio, con un archivo de configuración, un registro de auditoría y unas mismas reglas de seguridad, para que un equipo pequeño no necesite una colección de scripts.

## Servicios

| Servicio | Qué hace | Cómo activarlo |
|---|---|---|
| `admin` | El sitio de administración y su API JSON: cuentas, permisos, listas, temas, solicitudes, auditoría. Vea [Sitio de administración](site.md). | Siempre (es el servicio principal) |
| `accounts` | Crea la cuenta Fossil de cada persona de la lista de un proyecto; puede quitar los permisos a quienes salieron de ella. | `--accounts-every 5m` o `services.accounts` |
| `hostlist` | Mantiene al día la lista única que puede leer una puerta de acceso (`--host-list`), también cuando las listas se editan a mano. | `--host-list-every 5m` o `services.hostlist` |
| `requests` | La página pública «pedir acceso». | `--request-page-listen DIR` o `services.requests` |
| `front` | La puerta principal: inicia la sesión, comprueba la lista de cada proyecto y deja que Fossil responda en nombre de la persona. | `--front-listen DIR --state-dir CARPETA` o `services.front` |

Un servicio que se detiene o falla detiene todo el programa (para que el gestor de servicios lo reinicie); `SIGINT` y `SIGTERM` terminan todo limpiamente, acabando las peticiones en curso.

## Inicio rápido

```sh
make build                                  # compila ./configmagic y ./configmagic-server
                                            # (o descargue configmagic-<sistema>-<arquitectura> y nómbrelo configmagic-server)
./configmagic-server check --repos /var/fossil --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt
./configmagic-server run   --repos /var/fossil --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt --audit /var/log/configmagic-admin.log
```

Sin inicio de sesión configurado se comporta como siempre lo hizo `serve-admin`: escucha en `127.0.0.1:8099` y cree la cabecera `X-Forwarded-Email`, **pero solo desde esta máquina** (vea [lo que cambia al actualizar](#moving-from-serve-admin)). Tras un proxy en otra máquina, nómbrelo con `--trusted-proxy`.

## Órdenes

| Orden | Qué hace |
|---|---|
| `run [opciones]` | Arranca los servicios activados (`admin` siempre es uno). `admin` y `serve-admin` son otros nombres. |
| `check [opciones]` | Lee la configuración exactamente como `run`, mira cada ruta, imprime `ok`, `FAIL` o `skip` por elemento y sale con 1 si hay un problema. No arranca ni escribe nada. |
| `accounts sync [--dry-run] [--revoke] [opciones]` | Una pasada del servicio `accounts`, para cron o integración continua. |
| `hostlist write [opciones]` | Escribe una vez el archivo `--host-list`, solo si difiere. |
| `users add\|passwd ARCHIVO CORREO`, `users remove ARCHIVO CORREO`, `users list ARCHIVO` | Gestiona el archivo de usuarios del inicio de sesión `password`. La contraseña se lee del terminal (dos veces) o de la entrada estándar, nunca de la línea de órdenes. |
| `version`, `help` | |

## Ajustes, en la línea de órdenes o en el archivo

Cada ajuste puede ser una opción o una clave del archivo de configuración; **la opción gana al archivo**, y el archivo al valor predeterminado. El archivo es JSON y cada ruta en él apunta a un archivo o carpeta, nunca a un secreto.

| Opción | Clave en el archivo | Significado |
|---|---|---|
| `--config ARCHIVO` | | El archivo de configuración |
| `--repos CARPETA` | `repos` | Carpeta de archivos `<proyecto>.fossil`, subcarpetas incluidas (obligatoria) |
| `--emails-dir CARPETA` | `emails_dir` | Las listas de admitidos, `<proyecto>.txt` |
| `--admins ARCHIVO` | `admins` | Administradores globales, un correo por línea |
| `--audit ARCHIVO` | `audit` | Donde se anota cada cambio |
| `--host-list ARCHIVO` | `host_list` | La lista única para una puerta de acceso |
| `--requests-dir CARPETA` | `requests_dir` | Donde se guardan las solicitudes de acceso |
| `--skin-sso-logout URL` | `skin_sso_logout` | Dirección de cierre de sesión escrita en los temas aplicados |
| `--project-url PATRÓN=URL` (repetible) | `project_urls` | Dirección pública de cada proyecto, para los enlaces de administración |
| `--console-url PATRÓN=URL` (repetible, v0.2.7) | `console_urls` | La página de cada proyecto en la consola, enlazada para quienes pueden escribir |
| `--listen DIRECCIÓN` | `listen` | Dirección del sitio de administración (predeterminada `127.0.0.1:8099`) |
| `--user-header NOMBRE`, `--trusted-proxy DIRECCIÓN` (repetible) | `auth` | El sistema de sesión `header` |
| `--accounts-every D`, `--accounts-revoke` | `services.accounts` | El servicio de cuentas |
| `--host-list-every D` | `services.hostlist` | El servicio de lista de servidor |
| `--request-page-listen DIRECCIÓN` | `services.requests` | La página de solicitudes |
| `--front-listen DIRECCIÓN`, `--front-https`, `--front-max-procs N`, `--state-dir CARPETA` | `services.front`, `state_dir` | La puerta principal |
| | `auth` | Los sistemas de inicio de sesión, en orden (abajo) |

Las duraciones como `5m` deben ser de al menos un minuto. Una configuración que el programa no entiende se rechaza en lugar de usarse a medias.

## Sistemas de inicio de sesión y archivo de configuración

`configmagic-server run --config /etc/configmagic/server.json` lee los mismos ajustes de un archivo JSON; cada ruta en él apunta a un archivo o carpeta:

```json
{
  "listen": "127.0.0.1:8099",
  "repos": "/var/fossil",
  "emails_dir": "/etc/configmagic/emails",
  "admins": "/etc/configmagic/admins.txt",
  "audit": "/var/log/configmagic/audit.log",
  "project_urls": ["fossil/*=https://configmagic.com/*"],
  "auth": [
    { "type": "header", "header": "X-Forwarded-Email", "trusted_proxies": ["127.0.0.1"] }
  ],
  "services": { "admin": { "enabled": true } }
}
```

Las claves son `listen`, `repos`, `emails_dir`, `admins`, `host_list`, `requests_dir`, `audit`, `skin_sso_logout`, `project_urls`, `console_urls`, `auth`, `services`. Una clave desconocida se rechaza (un error de escritura no debe desactivar una protección), y también cualquier clave cuyo nombre contenga `secret`, `password` o `token` y que no sea una referencia (`…_file` o `…_env`): los secretos nunca van en el archivo. Con archivo, falta de lista `auth` es un error: el servidor no arranca sin un sistema de sesión. Hay cuatro por ahora, `header`, `bearer`, `oidc` y `password`; los demás del diseño (`mtls`, `oauth2`, `fossil`) se rechazan con «aún no disponible». Se prueban en el orden listado, gana el primero que reconoce la petición, y una credencial mala la detiene (nunca pasa a un sistema más débil).

**`bearer`** acepta un token de acceso OpenID Connect en `Authorization: Bearer …`, que es lo que tienen las aplicaciones tras **Mi cuenta**. No hace falta proxy para esas peticiones.

```json
{ "type": "bearer", "issuer": "https://sso.example.org/realms/team", "audience": "configmagic", "require_email_verified": true }
```

El servidor obtiene el documento de descubrimiento y las claves de firma del proveedor (o `jwks_url`, si la da) y nada más; las direcciones deben ser `https` (`http` solo en esta máquina). Las claves se guardan diez minutos, y un identificador de clave desconocido provoca como mucho una nueva consulta cada treinta segundos. Un token solo se acepta si está firmado con RS256 o ES256 (nunca `none` ni un secreto compartido), viene exactamente de ese `issuer`, nombra esa `audience`, no ha caducado y lleva el dato `e-mail`; con `require_email_verified` el proveedor debe además decir que la dirección está verificada. La `audience` es obligatoria: configure su proveedor para que los tokens de Configmagic la lleven. Un servidor que solo tiene `bearer` u `oidc` no confía en ninguna cabecera, así que puede escuchar en una dirección pública sin `--trusted-proxy`.

**`oidc`** inicia la sesión él mismo, sin proxy delante (Keycloak, Authentik, Entra, Google…): un navegador que pide la página se envía al proveedor, vuelve con un código y obtiene una sesión.

```json
{ "type": "oidc", "issuer": "https://sso.example.org/realms/team", "client_id": "configmagic",
  "redirect_url": "https://admin.example.org/auth/callback",
  "client_secret_file": "/run/credentials/configmagic.service/oidc",
  "session_key_file": "/run/credentials/configmagic.service/session-key",
  "session_hours": 8, "require_email_verified": true }
```

Registre `redirect_url` (debe acabar en `/auth/callback`) en el proveedor. El flujo es el código de autorización con PKCE (S256), un `state` aleatorio y un `nonce`; el token de identidad se comprueba como un token bearer (firma, emisor, audiencia = `client_id`, fechas) y su nonce debe coincidir. `client_secret_file` (o `client_secret_env`) es opcional: omítalo para un cliente público. `session_key_file` (o `session_key_env`) es obligatorio, al menos 32 bytes que solo conozca el servidor, por ejemplo `openssl rand -base64 48 > session-key` con modo 0600; cambiarlo cierra todas las sesiones. La sesión es una cookie con solo el correo y unos pocos datos, firmada con esa clave, `HttpOnly`, `SameSite=Lax`, `Secure` (y con prefijo `__Host-`) en https, válida `session_hours` (8 de forma predeterminada). Quien tenga la sesión ausente, alterada o caducada simplemente vuelve a iniciarla; las llamadas a la API reciben 401 en vez de redirección. `/auth/logout` cierra la sesión de Configmagic y luego la del proveedor, si este dice dónde (`end_session_endpoint`); registre allí `https://<nombre-del-servidor>/` como dirección de vuelta. Tras un proxy que termina TLS, `redirect_url` sigue siendo la dirección pública https. Solo se admite un sistema `oidc`.

**Cambio de comportamiento.** Antes se creía la cabecera de usuario de cualquiera que alcanzara el puerto. Ahora solo de las direcciones de `trusted_proxies` (`--trusted-proxy`), de forma predeterminada esta máquina (`127.0.0.1`, `::1`). Un proxy en el mismo equipo no necesita nada; uno en otro equipo o en un contenedor debe nombrarse, o toda petición recibe 401.

`configmagic-server check [las mismas opciones]` lee la configuración exactamente como `run`, informa de aquello a lo que apunta (`ok`, `FAIL`, `skip`) y sale con 1 si hay un problema. No arranca ni escribe nada.

**`password`** es para un servidor pequeño sin proveedor de identidad: se entra con un correo y una contraseña guardada en un archivo local, en un formulario (después una cookie de sesión) o con HTTP Basic (lo que envían `fossil clone --httpauth` y los scripts). Las cuentas las crea un administrador; no hay página de registro.

```json
{ "type": "password", "users_file": "/var/lib/configmagic/users", "session_key_file": "/run/credentials/configmagic.service/session-key", "https": true }
```

```bash
configmagic-server users add /var/lib/configmagic/users ann@example.org   # pide la contraseña dos veces
configmagic-server users passwd /var/lib/configmagic/users ann@example.org
configmagic-server users remove /var/lib/configmagic/users ann@example.org
configmagic-server users list /var/lib/configmagic/users
```

El archivo tiene líneas `correo:hash`, modo 0600, solo con hashes **argon2id** (nunca la contraseña); se relee al cambiar, así que no hace falta reiniciar tras `users add`. Las contraseñas tienen al menos 12 caracteres. Tras 5 fallos en 15 minutos el correo se bloquea 15 minutos, y también la dirección del cliente; una dirección desconocida cuesta lo mismo que una contraseña errónea y recibe la misma respuesta. El formulario está en `/auth/login` (`/auth/logout` cierra), rechaza envíos de otros sitios y sale en francés para los navegadores que lo piden. Ponga `"https": true` cuando el sitio se sirva por https (la cookie lleva entonces `Secure` y el prefijo `__Host-`); `session_key_file` y `session_hours` funcionan como en `oidc`. `oidc` y `password` usan ambos `/auth/login`, así que un servidor usa uno de los dos. **Sírvalo por https**, directamente o tras un proxy que termine TLS: si no, las credenciales Basic y el formulario viajan sin cifrar. `configmagic-server check` cuenta los usuarios que encuentra.

## Cuentas a partir de las listas (el servicio `accounts`) { #accounts-from-the-lists-the-accounts-service }

Una persona de la lista de un proyecto necesita una cuenta Fossil antes de poder hacer nada en el repositorio. El servicio de cuentas la crea, así que nadie añade la misma dirección dos veces.

```sh
configmagic-server run --repos /var/fossil --emails-dir /etc/configmagic/emails --accounts-every 5m
configmagic-server accounts sync --repos /var/fossil --emails-dir /etc/configmagic/emails --dry-run
```

En el archivo de configuración: `"services": { "accounts": { "enabled": true, "every": "5m", "revoke_strays": false } }`. `accounts sync` hace una pasada ahora (para cron o integración continua), imprime lo que hizo y sale con 1 si algo falló; `--dry-run` no cambia nada y solo dice lo que pasaría.

- Quien está en la lista y no tiene cuenta recibe una: nombre = su correo, la categoría de desarrollador de Fossil (`v`: lo que puede hacer se fija en la cuenta `developer` del proyecto; sin administración) y una **contraseña aleatoria que nadie ve ni guarda**. Entra por su puerta de acceso u `oidc`, no con esa contraseña. Una cuenta existente nunca se cambia, renombra ni elimina.
- `*@*` no crea nada (no hay a quién nombrar), y una dirección que no sea un correo simple se omite.
- Un proyecto **sin archivo de lista no se toca**: una lista ausente no es una lista vacía.
- Con `--accounts-revoke` (`revoke_strays`), una cuenta cuyo nombre es un correo, que no está en ninguna lista y no es administrador global **pierde todos sus permisos** (la cuenta queda para que el historial conserve su autor, y un administrador puede restaurarlos). Las cuentas con permiso de administrador (`a`) o de configuración (`s`) solo se notifican, nunca se tocan, igual que los nombres que no son correos (`anonymous`, `developer`…). Déjelo desactivado hasta haber leído un `--dry-run`.
- Cada creación y revocación va al registro de auditoría con el actor `accounts`. La pasada se puede repetir sin peligro; una cuenta fallida se notifica y se sigue con las demás.

## La página de solicitudes y la lista de servidor como servicios

**La página de solicitudes.** `--request-page-listen 127.0.0.1:8100` (o `"services": { "requests": { "enabled": true, "listen": "127.0.0.1:8100" } }`, con `--requests-dir`) sirve la página pública «pedir acceso», que escribe los archivos de solicitud descritos en [Solicitudes de acceso](site.md#access-requests), así que no hace falta otro programa. Póngala tras su puerta, en su propio nombre (por ejemplo `acces.example.org`), y dé esa dirección en el enlace `request-access` que envía su página de rechazo. El enlace puede llevar `?project=name&service=host`, que rellenan el formulario.

- La persona debe haber iniciado sesión con los mismos sistemas que el sitio de administración: el correo es el que probó el sistema, **nunca uno escrito en el formulario**.
- El archivo es el que ya lee el sitio de administración (`courriel`, `projet`, `service`, `message`, `statut`), escrito de una vez con modo 0660, así que una página de solicitudes que ya tenga sigue funcionando a su lado.
- Nunca dice si un proyecto existe o si la persona ya está en su lista: en esos casos responde «enviado» y no escribe nada. Igual con una segunda solicitud del mismo proyecto mientras la primera espera.
- Límites: cinco envíos por hora y diez solicitudes en espera por persona, un mensaje de 500 caracteres como máximo en texto plano (se quitan los caracteres de control), y la carpeta deja de admitir solicitudes cien archivos antes del límite del sitio de administración.
- No se envía ningún correo. A la persona se le dice que espere la respuesta de los administradores.

**Avisar a los administradores.** Con un bloque `notify` en el archivo de configuración, cada solicitud nueva se envía por correo a los administradores del proyecto (cuentas con `a` o `s` cuyo nombre es un correo) y a los globales, un mensaje a cada uno:

```json
"notify": { "smtp": "smtp.example.org:587", "from": "configmagic@example.org",
            "user": "configmagic@example.org", "password_file": "/run/secrets/smtp-password" }
```

El puerto 465 es TLS desde el principio; cualquier otro debe ofrecer STARTTLS, salvo que el servidor de correo sea esta máquina. Omita `user` y `password_file` para un relé sin inicio de sesión. La contraseña se lee de su archivo y nunca está en la configuración. Un mensaje que no se puede enviar se anota en el registro del servidor; la solicitud se guarda igualmente.

**La lista de servidor.** El archivo ya se reescribe al arrancar y tras cada cambio hecho en el sitio. `--host-list-every 5m` (o `"services": { "hostlist": { "enabled": true, "every": "5m" } }`) lo reescribe además periódicamente, para listas editadas a mano u otra herramienta; solo se toca si su contenido difiere. `configmagic-server hostlist write --repos … --emails-dir … --admins … --host-list ARCHIVO` lo hace una vez y sale, para cron o integración continua.

## Decir a las aplicaciones quién es el servidor (descubrimiento y directorio de proyectos)

Una aplicación a la que solo se le da la dirección de un servidor puede encontrar el resto. `GET /.well-known/configmagic` es público y responde un pequeño documento JSON:

```json
{ "name": "Team", "server": "configmagic-server", "version": "0.2.0", "api": ["1"],
  "signin": { "type": "oidc", "issuer": "https://sso.example.org/realms/team", "client_id": "configmagic-cli" },
  "admin": "https://admin.example.org/", "request_access": "https://acces.example.org/", "projects": "/api/projects" }
```

Lo sirven el sitio de administración y la página de solicitudes. Se rellena desde el archivo de configuración; todo en él es público por naturaleza (direcciones y un identificador de cliente público), nunca un secreto:

```json
"discovery": { "name": "Team", "admin_url": "https://admin.example.org/",
               "request_url": "https://acces.example.org/", "client_id": "configmagic-cli" }
```

`signin.type` e `issuer` salen de su lista `auth` (primero `oidc`, si no `bearer`, si no `password`, si no `none`); `client_id` es el cliente público que las aplicaciones usan para el acceso por dispositivo. Las direcciones deben ser `https`. `api` lista las versiones de interfaz que habla el servidor; un programa que no habla ninguna lo dice en vez de adivinar.

`GET /api/projects` (con sesión) lista **los proyectos a los que puede llegar la persona**: todos para un administrador global, y para los demás aquellos cuya lista la nombra o tiene `*@*`. Cada entrada tiene `name`, `description` (la propia de Fossil), `role` (`administrator`, `contributor` o `reader`, según los permisos de su cuenta), `account` (si ya la tiene), `clone_url` (de `--project-url`) y `secondary`. Un proyecto al que la persona no puede llegar no se menciona.

Desde un terminal, `configmagic discover https://admin.example.org/` imprime lo que un servidor dice de sí mismo, o dice que no es un servidor Configmagic (aún puede usarse por su dirección). Las aplicaciones de escritorio y teléfono todavía no lo leen.

## La puerta principal (el servicio `front`)

`--front-listen 127.0.0.1:8140 --state-dir /var/lib/configmagic` (o `"services": { "front": { "enabled": true, "listen": "127.0.0.1:8140", "https": true } }` con `"state_dir"`) sirve él mismo todos los proyectos Fossil de `--repos`, **en lugar del proxy, la puerta de acceso y el archivo de lista**. Una petición pasa por cuatro pasos:

1. **¿Quién pregunta?** Deciden los sistemas de `auth`, igual que en el sitio de administración. Sin sesión, 401 (el navegador se envía a iniciarla cuando hay `oidc`).
2. **¿Puede entrar?** Debe estar en la lista del proyecto (o la lista tiene `*@*`) o ser administrador global. Los demás reciben **403**, con una página que ofrece «Pedir acceso» (si `discovery.request_url` está fijado) y, para programas, `{"error":"access_denied","cause":"rights","request_url":…}` y una cabecera `Link: <…>; rel="https://configmagic.com/rel/request-access"` que las aplicaciones ya entienden. Un proyecto inexistente recibe la misma respuesta, así que nadie puede averiguar cuáles existen.
3. **Fossil responde en su nombre.** Fossil se ejecuta como programa CGI con `REMOTE_USER` fijado al correo: la persona entra en su cuenta Fossil **sin contraseña**, con sus permisos y su nombre en la cronología. Si está en la lista y aún no tiene cuenta, Fossil ve al público (lo que puede `nobody`) hasta que el [servicio de cuentas](#accounts-from-the-lists-the-accounts-service) la cree.
4. **Lo que la puerta no transmite:** la cabecera `Authorization` y sus cookies de sesión nunca llegan a Fossil, y una cabecera como `Remote-User` enviada por un cliente sigue siendo una cabecera corriente: solo la puerta fija el `REMOTE_USER` que Fossil lee.

Las rutas son los nombres de proyecto: `https://fossil.example.org/team/beta/timeline` es el proyecto `team/beta` (el nombre más largo, hasta tres partes, que sea un repositorio real). `/` lista los proyectos al alcance de la persona, `/api/projects` y `/.well-known/configmagic` son como en el sitio de administración, y `/logout` va a `/auth/logout` con `oidc`, y si no a `--skin-sso-logout`.

Cosas que saber:

- **La primera petición a un proyecto activa `remote_user_ok`** en ese repositorio (una fila de su tabla `config`; queda en la auditoría como `remote-user-enable` del actor `front`). Si no, Fossil no cree `REMOTE_USER`. Si deja de usar la puerta, puede desactivarlo en Admin → Access del repositorio.
- Las cuentas deben tener contraseña y algún permiso para que Fossil acepte `REMOTE_USER`; el servicio de cuentas las crea así, y una sin permisos (lo que deja `--accounts-revoke`) no puede entrar de esta forma.
- `--front-https` (o `"https": true`) dice a Fossil que se sirve por https, para que sus enlaces lo digan; fíjelo cuando TLS termine en un proxy delante.
- `--front-max-procs` (16 de forma predeterminada) es el máximo de procesos Fossil a la vez; más allá, la petición recibe 503 con `Retry-After`. Cada petición arranca un proceso Fossil, que se detiene cuando el cliente se ha ido y Fossil vuelve a escribir; aún no hay límite total de tiempo, por eso el número está acotado.
- `--state-dir` guarda los scripts de una línea que se dan a Fossil (`cgi/<proyecto>.cgi`, modo 0600) y su carpeta personal. El usuario del servicio debe poder escribir en ella.
- **El cliente propio de Fossil** (`fossil clone`, `configmagic clone`) llega a un proyecto por la puerta cuando la petición lleva una sesión que los sistemas aceptan, como un token `bearer` (las aplicaciones de Configmagic lo envían). Un `fossil clone` a secas con contraseña de Fossil no: la puerta es el control y no comprueba esa contraseña. Con el sistema `password`, en cambio, `fossil clone --httpauth CORREO:CONTRASEÑA https://…/project` funciona: la puerta comprueba la contraseña con el archivo de usuarios y entrega la identidad a Fossil. El 401 que envía lleva un desafío `Basic` cuando ese sistema está activo. Se probó con un `fossil clone` real que se identifica con credenciales HTTP Basic.
- Todavía no sirve TLS, nombres de servidor ni sitios estáticos: póngalo tras su servidor web habitual, o Caddy, y quite solo la puerta de acceso y el archivo de lista.

**Un repositorio hecho con Fossil a secas es público.** `fossil new` deja leer a todos, así que un archivo así, dejado en la carpeta, se abre a los visitantes aunque tenga una lista de admitidos. `configmagic-server check` los nombra con `WARN`. Vea [Privado, protegido o público](site.md#private-protected-or-public).

## Pasar desde `serve-admin` { #moving-from-serve-admin }

`configmagic serve-admin` y `configmagic-server run` toman las mismas opciones y se comportan igual, con un **cambio deliberado**: la cabecera de usuario (`X-Forwarded-Email` o la de `--user-header`) se creía de cualquiera que alcanzara el puerto; ahora solo de los proxies que nombre con `--trusted-proxy`, y de forma predeterminada solo de esta máquina (`127.0.0.1`, `::1`).

- Un proxy en el mismo equipo (Caddy o nginx en la interfaz local): nada que cambiar.
- Un proxy en otro equipo o en un contenedor: añada `--trusted-proxy DIRECCIÓN_O_RANGO`, o toda petición recibe 401.
- Escuchar en una dirección no local exige `--trusted-proxy` cuando la cabecera es la única sesión, y un rango que cubra todas las direcciones (`0.0.0.0/0`) siempre se rechaza.

Para comparar antes de cambiar, ejecute `configmagic-server check` con las opciones de su servicio actual, y `accounts sync --dry-run` antes de dejar que el servicio de cuentas sustituya un script suyo.

## Qué versión ejecuta un servidor { #server-version }

Ejecute versiones publicadas. Como excepción, para una corrección o una prueba, se puede desplegar un commit de `master` cuando sus pruebas pasan. Su versión es entonces la última publicada seguida de diez caracteres del commit, con la forma `vX.Y.Z-patchHASH` (`v0.6.16-patch45653c3f9f`): aquí `-patch` significa después de esa versión, no antes. La búsqueda de actualizaciones de las aplicaciones solo mira los números publicados simples. Publique una versión poco después.

La versión se fija al construir el programa: `-X main.version=...`, o en NixOS `services.configmagic.hub.version`, escrita sin la `v`.

## Reglas de seguridad que cumple

- Escucha solo en local salvo que diga otra cosa; cada sistema de sesión se nombra explícitamente, y ninguno está activo por defecto cuando se usa un archivo de configuración.
- Una cabecera solo se cree de proxies nombrados; un token o cookie malos nunca pasan a un sistema más débil.
- Los secretos son siempre referencias (`_file`, `_env`); un secreto escrito en el archivo se rechaza, y ningún mensaje de error muestra uno.
- Cada POST necesita la cabecera `X-Requested-With`, los cuerpos tienen límite de tamaño y los cambios se escriben de uno en uno.
- El texto libre de las personas (mensajes de solicitud) se guarda y muestra como texto plano.
- No contacta con nada salvo las direcciones de descubrimiento y claves de su proveedor de identidad (y con nada si solo usa `header`).
- Cada cambio está en el registro de auditoría con quién, qué y qué proyecto; los actores `accounts` y el correo con sesión son distintos.

## Lo que aún no está

- Cierre de sesión del lado del proveedor, tokens de renovación y correspondencia de grupos del proveedor con funciones para `oidc`; un enlace de cierre en la página de administración.
- Que las aplicaciones envíen su token al sitio de administración (hoy funciona a través de la puerta o con tokens `bearer` que usted compruebe).
- TLS, nombres de servidor y sitios estáticos en la puerta; que las aplicaciones lean el descubrimiento y el directorio (solo lo hace `configmagic discover`); los sistemas `mtls` y `oauth2`; y servidores que copien ajustes entre sí. Vea el diseño.

## Tokens de sincronización (auto-sync para Fossil a secas)

La sincronización automática de Fossil (una confirmación que envía y recibe sola) necesita que Fossil inicie sesión por sí mismo. Una puerta que quiere un navegador, o un token bearer que caduca en minutos, no se lo permiten. Un **token de sincronización** sí: un secreto largo (`cmt_…`) que pertenece a una persona, vive de 1 a 365 días (90 de forma predeterminada), se puede revocar y que Fossil envía como contraseña de un acceso HTTP Basic (el nombre de usuario es el correo).

Active el sistema añadiéndolo a `auth`, **antes** de `password` si tiene ambos (una contraseña Basic que no empiece por `cmt_` pasa al siguiente):

```json
{ "type": "token", "tokens_file": "/var/lib/configmagic/tokens.json" }
```

Solo se guarda un hash de cada token, en un archivo legible solo por el servidor. El token se muestra una vez. Un token no puede crear ni listar tokens; para eso la persona entra con su cuenta:

| Punto de acceso | Qué hace |
|---|---|
| `POST /api/tokens/new` `{"label","days"}` | Crea un token para la persona con sesión y lo devuelve una vez |
| `GET /api/tokens` | Lista sus tokens vigentes (etiqueta, id, caducidad; nunca el token) |
| `POST /api/tokens/revoke` `{"id"}` | Revoca uno de sus tokens |
| `GET /auth/check` | (ignora la cabecera de correo que pone un proxy; solo lee la credencial) Para una puerta delante de Fossil (`auth_request` de nginx, `forward_auth` de Caddy): `204` y `X-Auth-Request-Email` cuando la petición lleva una credencial válida que el servidor conoce y, si `X-Original-URI` nombra un proyecto, la persona puede llegar a él; `401` con desafío Basic si no; `403` si no puede llegar al proyecto |

En las aplicaciones, elegir en **Sincronización automática** algo distinto de Desactivada (o `configmagic autosync on` en una carpeta de proyecto) pide un token, se lo da a Fossil (`fossil remote scrub` y luego `fossil sync --httpauth correo:token`, que lo recuerda para la copia) y activa la sincronización automática. Desactivarla no borra el token: revóquelo con `/api/tokens/revoke`. Para sustituirlo, active de nuevo.

**La puerta tiene que dejar pasar Basic.** Una puerta como oauth2-proxy acepta un token bearer o una sesión de navegador, no Basic. Donde Fossil esté detrás de una, añada un segundo camino a su lado: las peticiones con `Authorization: Basic` se comprueban con `GET /auth/check` en este servidor, y todo lo demás pasa por la puerta actual. Es un cambio en la configuración del proxy, no en Configmagic, y aquí solo se ha probado contra un Fossil servido por la puerta principal del propio servidor.

## Configmagic Hub: una dirección

`configmagic-hub` (o `configmagic-server hub`) lo sirve todo en un nombre: la lista de proyectos en `/`, cada proyecto en `/f/<nombre>/` con la sesión de la persona, la administración en `/admin/` (un proyecto: `/admin/p/<nombre>`), con las solicitudes de acceso en `/admin/permissions` y los proyectos nuevos en `/admin/permissions/new` (un identificador, un nombre y una descripción; el proyecto nuevo recibe el tema actual, una página wiki `index` en el idioma de la persona y su URL canónica) y, si la activa, la consola en `/console/<nombre>`; sin iniciar sesión, `/hub/public/` muestra los proyectos publicados en solo lectura, y `/www/` sirve un sitio web construido (`--www-dir`). Quien abre una página de administración sin administrar nada en ella es llevado a la página de solicitudes. Toma las opciones de `run`, además: los permisos de un proyecto están en `/admin/p/<name>/permissions`: allí los gestionan sus administradores y allí los piden los demás.

| Opción | Qué hace |
|---|---|
| `--public-url` | La dirección por la que se llega al hub |
| `--root-folder fossil` | Sirve `<repos>/fossil/<nombre>.fossil` en `/f/<nombre>/` |
| `--www-dir` | Sirve esa carpeta, un sitio construido, en `/www/` |
| `--console-state-dir` | Activa la consola, con sus copias de trabajo en esta carpeta |
| `--new-projects` | Permite pedir un proyecto y crea los aceptados (`--requests-dir` debe ser una carpeta llamada `demandes`) |
| `--new-projects-fileedit-glob` | Archivos de un proyecto nuevo que se pueden editar en el navegador |
| `--alpha-websocket` | Alfa, desactivado de forma predeterminada: ofrece a las aplicaciones un WebSocket para actualizaciones en vivo y el chat. El servidor web de delante debe dejar pasar la conexión; cada persona lo activa además en los Ajustes de la aplicación |

```bash
configmagic-hub --config hub.json --public-url https://hub.example.org --root-folder fossil --new-projects
```

La consola puede escribir en todos los repositorios, como el propio hub: aquí no es un servicio aparte sin red, como lo hace el módulo `console`. Un proyecto está **publicado** cuando `nobody` tiene exactamente `gjhorz2` (`gjhorz` antes de la v0.4.4) y `anonymous` nada: un repositorio dejado con los valores de Fossil no se lista. Un proyecto llamado `f` no sería accesible bajo el nombre antiguo del servidor.

### Conectar la aplicación con un clic

En un hub con `--public-url` y tokens de sincronización, la aplicación de escritorio (y `configmagic gui`) entra sin código: abre el hub en el navegador, la persona pulsa **Permitir** y la aplicación recibe su propio token de sincronización, válido 90 días, listado con los demás y anulado al cerrar la sesión en la aplicación. La página de inicio del hub, y un enlace `configmagic://connect?server=https%3A%2F%2Fhub.example.org`, abren la aplicación para ello; la aplicación pregunta antes. No hay que registrar ningún cliente en el servicio de sesión. Cuando el navegador no está en la misma máquina que la aplicación (por SSH, en un contenedor, sin pantalla), la aplicación usa un código que escribir, que necesita el cliente público de `configmagic login`.

### NixOS

El flake tiene un módulo, `nixosModules.hub`, que ejecuta el hub con un host virtual de Caddy delante para HTTPS. El hub inicia la sesión él mismo (el sistema `oidc` de arriba): sin proxy de acceso. Puede convivir con los módulos `admin`, `acces` y `doors`.

```nix
services.configmagic.hub = {
  enable = true;
  hostname = "hub.example.org";
  issuerUrl = "https://id.example.org/realms/x";
  clientId = "configmagic-hub";
  audiencesJetons = ["configmagic-cli"];   # para `configmagic login`
  dossierConfig = "/etc/configmagic";
  depots = "/srv/fossil";
  rootFolder = "fossil";
  nouveauxProjets = true;
  www = "/var/www/site";   # el sitio construido, para /www/
  portHub = 8301;
};
```

Antes de activarlo:

- en el servicio de sesión, un cliente confidencial con la dirección de retorno `https://<nombre>/auth/callback` y `https://<nombre>/` como dirección tras cerrar sesión;
- `<dossierConfig>/hub-oidc-secret` (root, 0600): el secreto de ese cliente (una línea). La clave que firma las sesiones se crea en el primer arranque;
- el archivo de administradores y un grupo `fossil` que pueda escribir los repositorios.

Los tokens y claves hechos en otro sitio de administración no se heredan: el hub guarda los suyos.

**Un solo cliente, y una dirección anterior del hub.** Un único cliente público puede servir al hub y a los programas: se inicia sesión una vez. `anciensNoms.hub` mantiene en servicio una dirección anterior del hub: Fossil y la API responden allí, mientras las páginas y el inicio de sesión del navegador van a la nueva.

```nix
services.configmagic.hub = {
  # …
  clientId = "configmagic";
  clientSecret = false;               # cliente público (PKCE): sin archivo de secreto
  audiencesJetons = ["configmagic"];  # el mismo para `configmagic login`
  anciensNoms.hub = ["hub.example.org"];
};
```

El flake toma `nixpkgs` como entrada; en su flake, `inputs.configmagic.inputs.nixpkgs.follows = "nixpkgs";` conserva el suyo.

### Ejecutar ambos un tiempo

El hub puede convivir con los sitios separados, sobre los mismos repositorios, listas y archivo de administradores, solo bajo su propio nombre (deje sin fijar `anciensNoms` y `reprendre`).

```nix
services.configmagic.jetonsPartages = true;   # un solo juego de tokens de sincronización y claves temporales
services.configmagic.hub.demandes = "/var/lib/configmagic-acces/demandes";   # una sola lista de solicitudes pendientes
```

Con `jetonsPartages`, un token o clave hecho en cualquiera de los dos sitios funciona en ambos: se guardan en `/var/lib/configmagic-jetons`, y lo que cada uno tenía se reúne una vez. Ambos deben compilarse de una versión que tenga la opción. Deje que solo uno cree cuentas a partir de las listas (`comptes` sin fijar mientras lo hagan las puertas) y proyectos nuevos. Conserve la opción tras el cambio.

### Pasar desde los sitios separados

La gente conserva lo que tiene: sus clones, sus tokens de sincronización y claves temporales, las aplicaciones instaladas. Basta un cambio, cuando el hub se haya probado:

```nix
services.configmagic.hub = {
  # …
  anciensNoms = {
    depots = ["fossil.example.org"];
    admin = ["admin.example.org"];
    acces = ["acces.example.org"];
    console = ["console.example.org"];
    publics = ["public.example.org"];
    # la dirección de un solo proyecto (su puerta desactivada)
    projets."essai.example.org" = "essai";
  };
  reprendre = {
    # jetons = "/var/lib/configmagic-admin/jetons.json";   # sin jetonsPartages
    demandes = "/var/lib/configmagic-acces/demandes";
    console = "/var/lib/configmagic-console";   # trabajo sin confirmar
  };
  console = true;
  comptes = "5m";   # las cuentas a partir de las listas, que hasta ahora hacían las puertas
};
```

En el mismo cambio, desactive lo que servía esos nombres (los módulos `admin`, `acces`, `console` y `public` y la entrada `projects` de `doors`); el módulo rechaza un nombre que otro aún sirve. Deje la carpeta de listas y el archivo de administradores donde están, o apunte `listes` y `administrateurs` a ellos.

- **Proyectos:** `fossil.example.org/<nombre>` se responde como `/f/<nombre>`, así que un clon existente no tiene que cambiar nada.
- **Los navegadores** son llevados de las direcciones antiguas a las nuevas e inician sesión una vez.
- **Los programas** que piden las direcciones antiguas reciben respuesta allí, con su token.
- **Tokens, claves, solicitudes pendientes y las copias de la consola** se recogen una vez, cuando el hub arranca por primera vez con `reprendre` fijado: fíjelo para el cambio, no antes.

Para volver atrás, active de nuevo los módulos antiguos y quite estas líneas; el estado antiguo queda intacto. Los tokens hechos en el hub mientras tanto no funcionan en el sitio antiguo.

### En su propia máquina { #localhost }

Para probar o depurar un hub, sin dominio, certificado ni servicio de acceso:

```bash
configmagic-hub --localhost
```

- HTTPS solo en `127.0.0.1:8443`, con un certificado que el hub firma él mismo y conserva. El navegador avisa una vez.
- El programa muestra un enlace. Seguirlo permite a ese navegador iniciar sesión con **cualquier** dirección: `admin@example.test` es el administrador; escriba otra para ver lo que ve un miembro o un desconocido. Trate el enlace como una contraseña.
- Todo (proyectos, listas, certificado) está en `configmagic-hub-localhost`, en su carpeta de configuración, o en `--localhost-dir`.
- A la línea de órdenes hay que indicarle el certificado, en Linux: `SSL_CERT_FILE=<carpeta>/localhost.crt configmagic login https://localhost:8443/`.

Es para depurar, no para dar servicio a otras personas.

### El proyecto propio del Hub { #site-project }

Desde la v0.5.0 el hub tiene un proyecto propio, `hub`, que crea la primera vez que arranca. No figura en la lista de proyectos. Los administradores del Hub tienen en él el Setup de Fossil; y cualquier cuenta con sesión iniciada puede leer su wiki, cuyo inicio enumera los proyectos que puede ver. Lo demás lo conceden ellos.

| Dirección | Qué es |
|---|---|
| `/www/` | el sitio web, hecho con los archivos del proyecto |
| `/hub/` | la lista de proyectos |
| `/hub/app/` | cómo usar las aplicaciones, y sus proyectos para abrirlos en el navegador (o la consola) |
| `/hub/fossil/` | las páginas Fossil del proyecto; su inicio enumera los proyectos que usted puede ver |
| `/hub/wiki`, `/hub/tickets`, `/hub/forum`, `/hub/chat`, `/hub/uv`, `/hub/files` | su wiki, sus tickets, su foro y su chat, bajo el menú del Hub (`/wiki`, `/tickets`, `/forum`, `/chat` llevan allí) |
| `/hub/setup` | su Setup de Fossil |
| `/hub/admin/` | Hub Admin (de Configmagic, no de Fossil) |

Todo proyecto tiene las mismas vistas en `/app/<proyecto>/wiki`, `/tickets`, `/forum`, `/chat`, `/uv` y `/files`.

Una copia del proyecto propio del Hub lleva el nombre del Hub, como `configmagic.com_hub`: cada Hub tiene uno llamado `hub`.

Vistas desde el Hub, las páginas Fossil de ese proyecto llevan el menú del Hub, y el Hub actualiza su tema por sí solo al actualizarse, salvo que se haya modificado a mano.

Estas páginas comparten un menú, que muestra lo que usted puede abrir. El proyecto se sincroniza en `/f/hub` como los demás. Un proyecto suyo que ya se llame `hub` se deja como está, y entonces el hub no tiene el suyo: cámbiele el nombre y reinicie.

#### El sitio web

`/www/` se forma con los archivos Markdown y las imágenes **confirmados en trunk**, en cuanto hay un `README.md` o un `index.md`: una confirmación, o una sincronización, los publica de inmediato. El wiki no forma parte del sitio.

| En el proyecto | En el sitio |
|---|---|
| `index.md`, si no `README.md` | la página de inicio de su carpeta |
| `services.md` | `/www/services` |
| `menu.md` | una lista de enlaces en cada página, en su orden |
| `en/`, `fr/`, `es/` | los idiomas, en `/www/en/`, `/www/fr/`, `/www/es/`; una página que falta en uno se toma de `en/` |
| `.png`, `.jpg`, `.gif`, `.webp`, `.avif`, `.svg`, `.ico` | las imágenes, comunes a todos los idiomas fuera de esas carpetas |

Lo que el proyecto no tiene se sigue sirviendo desde `--www-dir`: los archivos que hay allí conservan su dirección.

**Quién puede escribir.** Estas páginas llevan la dirección del hub: mientras una cuenta que no sea de un administrador del Hub pueda confirmar en el proyecto o administrarlo, el hub no lo usa para `/www/`, y Hub Admin → Ajustes muestra esas cuentas. Los demás pueden tener derechos de wiki, tickets, foro y chat (no el `developer` de Fossil, que incluye confirmar). No se ejecuta nada del proyecto: el HTML escrito en una página y los enlaces con script se descartan, y los scripts de las imágenes SVG se desactivan.

El sitio web se compila a partir del proyecto del Hub cada vez que cambia el tronco. Escríbalo en `src/hub/www/` (`menu.md`, `en/`, `fr/`, `es/`); sin esa carpeta basta un `README.md` en la raíz. Imágenes, tipos de letra y hojas de estilo van en `src/hub/static/` (del Hub) o `src/static/` (compartido), servidos en `/static/…`, y en `src/app/static/` (de los proyectos), en `/static/app/…`. Un `site.css` en los dos primeros da estilo a las páginas. La portada lista también los proyectos que el lector puede ver, y Hub Admin muestra los enlaces que no llevan a ninguna parte.

Los temas se construyen cuando se pide. Ponga los archivos que sustituir (`header.txt`, `footer.txt`, `css.txt`, `details.txt`), o un `extra.css` añadido a la hoja de estilo incluida, en `src/hub/skin/` (el proyecto del Hub) o `src/app/skin/` (los demás proyectos), y pulse **Construir desde las fuentes** en Hub Admin. El proyecto del Hub cambia al momento; los demás se ofrecen en la actualización de todos los temas. Un tema ejecuta código en los proyectos que lo llevan: no se construye nada mientras alguien que no sea Hub Admin pueda cambiar los archivos.

Una página es Markdown (`.md`) o una plantilla de Go (`.tmpl`). La plantilla recibe `.Lang`, `.Email` y `.Projects` (cada uno con `.Name`, `.Description`, `.Visibility`, `.Role`, `.URL`), según lo que el lector puede ver, y `{{define "title"}}…{{end}}` da nombre a la página. Una portada en plantilla lista ella misma los proyectos; a una en Markdown el Hub le añade la lista. Los scripts no se ejecutan en estas páginas.

Un archivo de tema también puede ser una plantilla de Go (`header.txt.tmpl`), convertida en TH1 o CSS al construir. Sus delimitadores son `<% %>`, recibe `.HubName`, `.HubURL` y `.Target` (`hub` o `app`), y `<% th1 .HubName %>` escribe un valor como una sola palabra de TH1. Úselo con moderación: el TH1 solo se sigue mejor.

## Alojado por

Cuando aloja Configmagic para otros, el producto conserva su nombre y usted aparece a su lado, en las páginas del Hub, la aplicación web y las páginas Fossil de los proyectos:

```bash
configmagic-hub --host-name "Les Grands Voisins" --host-logo /etc/host/logo.svg --host-url https://www.example.org …
```

`--host-logo` y `--host-url` son opcionales. Las aplicaciones de escritorio y de teléfono no lo muestran.

## Archivos de ajustes

`configmagic-hub` lee `/etc/configmagic/hub.json` cuando existe y no se da `--config`. Una opción de la línea de órdenes gana, y una clave mal escrita se rechaza. Los ajustes propios del Hub van bajo `"hub"`:

```json
{
  "repos": "/var/fossil",
  "emails_dir": "/etc/configmagic/emails",
  "admins": "/etc/configmagic/admins.txt",
  "state_dir": "/var/lib/configmagic-hub",
  "hub": {
    "public_url": "https://hub.example.org",
    "new_projects": false,
    "host": { "name": "Les Grands Voisins", "url": "https://www.example.org" }
  }
}
```

Sus claves: `public_url`, `root_folder`, `www_dir`, `console_state_dir`, `website_origins`, `new_projects`, `project_templates`, `alpha_websocket`, `new_projects_fileedit_glob`, `brand` (`name`, `logo`, `color`, `url`), `host` (`name`, `logo`, `url`). No se escribe ningún secreto: solo las rutas de los archivos que los contienen.

La consola lanzada sola lee igualmente `/etc/configmagic/console.json` (dentro del Hub, la consola se configura en `hub.json`):

```json
{ "repos": "/var/fossil", "emails_dir": "/etc/configmagic/emails", "state_dir": "/var/lib/configmagic-console", "listen": "unix:/run/configmagic-console/console.sock" }
```

En NixOS los módulos escriben ambos archivos; se cambian con las opciones del módulo.

## Marca blanca

Un Hub puede llevar su propio nombre y colores:

```bash
configmagic-hub --brand-name "Acme Notes" --brand-logo /etc/acme/logo.svg --brand-color "#0a5c36" …
```

| Opción | Qué cambia |
|---|---|
| `--brand-name` | el nombre en la barra superior de cada página |
| `--brand-logo` | la imagen junto a él y en la pestaña del navegador (.svg, .png, .jpg o .webp, 200 KB como máximo) |
| `--brand-color` | el color de las barras, `#rrggbb` |
| `--brand-url` | adónde lleva el nombre (por defecto: la portada del Hub) |

Cubren las páginas del Hub, la administración, la aplicación web y las páginas Fossil de los proyectos con el tema Configmagic. Las aplicaciones de escritorio y de teléfono, los correos, el sitio web y la palabra «Configmagic» dentro de los textos no cambian.
