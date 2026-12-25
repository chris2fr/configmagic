# Línea de órdenes e inicio de sesión

Para miembros del equipo técnico y administradores. Todo lo que hace la aplicación está también en órdenes `configmagic`. La [guía de la línea de órdenes](../cli.md) da la lista completa.

![Iniciar sesión una vez: aprueba un código en el navegador, ConfigMagic guarda el token y lo añade a las peticiones](../img/diagram-sso.svg)

## Chuleta

```bash
configmagic clone https://hub.configmagic.com/f/sviatlana sviatlana   # copiar un proyecto aquí
cd sviatlana
configmagic status                  # qué cambió
configmagic diff                    # ver los cambios
configmagic commit -m "por qué"     # guardar una versión (busca secretos)
configmagic sync                    # intercambiar cambios con el servidor
configmagic log                     # historial
configmagic gui                     # la interfaz en el navegador
configmagic ui                      # la interfaz web propia de Fossil
```

## Iniciar sesión en servidores con inicio de sesión único

Algunos servidores están detrás del inicio de sesión del equipo. Fossil a secas no puede pasar; ConfigMagic sí. Para todos los sitios de configmagic.com, una vez:

```bash
configmagic login
```

Para otro servidor, una vez por servidor:

```bash
configmagic login --issuer https://<keycloak>/realms/<realm> --client-id <client> \
                  --fossil-user <su-nombre> https://<host>/
```

Imprime un código y una dirección web y la abre. Apruebe el inicio de sesión en el navegador. Después `clone` y `sync` funcionan como siempre, y la aplicación usa la misma sesión. Detalles, requisitos y riesgos: [Inicio de sesión único](../sso.md).

Pida a quien administra el servidor la dirección del emisor y el nombre de cliente.

## Ramas, fusiones, errores

| Quiero… | Haga |
|---|---|
| Probar algo aparte | `configmagic branch new <nombre>` |
| Volver a la línea principal | `configmagic switch trunk` |
| Traer una rama | `configmagic merge <nombre>`, compruebe y luego `configmagic commit -m "..."` |
| Abandonar una fusión | `configmagic undo` |
| Mirar una versión antigua | `configmagic rollback <versión>`, y `configmagic update` para volver |
| Tirar mis cambios de un archivo | `configmagic revert <archivo>` |
| La confirmación fue rechazada (secreto) | Sustituya el secreto por una nota de dónde se guarda y confirme de nuevo. Solo si está seguro: `CONFIGMAGIC_ALLOW_SECRETS=1` para esa única confirmación |
| Sync dice que voy atrasado | `configmagic update`, compruebe, confirme si hace falta, `configmagic sync` |

## Si se confirmó un secreto por error

Dé el secreto por expuesto: **cámbielo primero**. Después pregunte a quien administra el servidor cómo quitar la versión (el historial se conserva a propósito, así que es una acción deliberada del administrador).

## Dónde está cada cosa

Repositorio: `~/.configmagic/repos/<proyecto>.fossil`. Carpeta de trabajo: `~/ConfigMagic/<proyecto>/` de forma predeterminada. Ajustes: `~/.configmagic/`. Haga copia de seguridad del archivo `.fossil` y de su carpeta de trabajo.

## ¿Administra un servidor?

La administración de usuarios y correos, el despliegue y las copias de seguridad están en [Administración técnica](../admin/index.md).

## Situaciones

**Una máquina nueva.** Instale el programa, `configmagic login …` una vez por servidor (imprime una dirección y un código, y los repite cada minuto mientras espera; una sola sesión vale para todos los sitios de configmagic.com) y después `configmagic clone`. Si la página dice que ya ha iniciado sesión como otra persona, cierre esa sesión en el servicio o use una ventana privada ([detalles](../sso.md)).

**El token caducó.** Los tokens duran minutos pero se renuevan solos. Si la sesión en sí ha caducado, la orden lo dice e indica que ejecute `configmagic login` otra vez.

**`clone` acaba con «502 Bad Gateway».** La petición no llegó al servidor. ConfigMagic imprime ahora primero la razón real: un nombre que no se resuelve, nada a la escucha, o un servidor sin certificado para ese nombre (a menudo un proyecto que aún no existe en ese servidor).

**Scripts y comprobaciones.** `configmagic status` y `configmagic diff` no cambian nada y se pueden ejecutar en cualquier sitio sin riesgo. `configmagic log` muestra quién cambió qué y cuándo.

**Solo trabajo por SSH.** Use `configmagic ui` para las páginas web de Fossil sobre su propia copia, o la línea de órdenes; vea [Alojar un proyecto](hosting.md#syncing-over-ssh) para los servidores que admiten SSH.

**Cambié de idea sobre una fusión o una actualización.** `configmagic undo` y compruébelo con `configmagic status`.

**La orden acaba con «Access denied: … may not …».** Nombra a quien vio el servidor, por ejemplo `alice@example.org, Fossil account alice`, qué se rechazó, e imprime una línea que empieza por `>` para enviar a quien administra el servidor, como «Please give alice@example.org access to the project "sviatlana" on example.org». Si el mensaje dice en cambio que no se aceptó la sesión, ejecute `configmagic login` de nuevo.
