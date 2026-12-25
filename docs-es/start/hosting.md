# Alojar un proyecto

Para la persona que administra el servidor. Un proyecto alojado es un archivo de repositorio Fossil servido en su propia dirección, por ejemplo `https://sviatlana.configmagic.com/`. La gente lo abre en un navegador y sincroniza con la aplicación ConfigMagic.

![Un administrador entra por la puerta de acceso al sitio de administración, que añade correos, crea cuentas y registra cada cambio](../img/diagram-access.svg)

## Lo que necesita

- Un servidor con Fossil instalado (el repositorio es un archivo `.fossil`). Instálelo desde los paquetes de su sistema; el programa también lleva su copia, pero un servidor web debe usar un Fossil que usted gestione.
- Un frontal web que termine HTTPS y pase las peticiones a Fossil (Caddy o nginx).
- Un nombre de servidor y un registro DNS para cada proyecto.
- Un método de inicio de sesión (abajo).

## Organización

Ponga cada repositorio en una carpeta (por ejemplo `/var/fossil/<proyecto>.fossil`), legible y escribible por un grupo dedicado, para que quienes envían por SSH también puedan escribir en él (carpeta `2770`, archivo `0660`, `umask 002` en la consola).

Ejecute Fossil solo en la dirección local, un servicio por proyecto en su puerto, con el frontal web delante:

```bash
fossil server /var/fossil/<project>.fossil --localhost --port <port>
```

## Inicio de sesión

Se usan dos modos:

1. **Inicio de sesión único** (recomendado para equipos). El frontal web envía a las personas a su proveedor de identidad (Keycloak con oauth2-proxy, por ejemplo) antes de que lleguen a Fossil. Así nadie necesita una contraseña de Fossil aparte. Cada persona necesita un usuario Fossil dentro del repositorio; la idea es crearlo **automáticamente en el primer inicio de sesión**, con permisos mínimos (leer, wiki y tickets, sin administración). Como eso convierte la lista de personas admitidas en la lista de acceso, manténgala estricta.
2. **Solo cuentas Fossil.** Los usuarios y contraseñas propios de Fossil, gestionados con órdenes `fossil user`. Sencillo, pero alguien tiene que crear cada cuenta.

Para que la aplicación funcione con un servidor protegido por inicio de sesión único, el proveedor de identidad necesita un cliente público con la *concesión de autorización de dispositivo* activada y tokens que el proxy acepte. Los ajustes exactos están en [Inicio de sesión único](../sso.md).

## Sincronizar por SSH { #syncing-over-ssh }

Además de por HTTPS, se puede enviar y recibir por SSH, que Fossil sirve con `fossil test-http` detrás de `ssh`. Requiere una cuenta SSH para cada persona con acceso al archivo del repositorio.

## Permisos en Fossil

Los repositorios nuevos dan lectura al usuario anónimo. Para un proyecto privado, quite los permisos de `nobody` y `anonymous`:

```bash
fossil user capabilities nobody "" -R /var/fossil/<project>.fossil
fossil user capabilities anonymous "" -R /var/fossil/<project>.fossil
```

Dé a los miembros normales permisos de lectura, wiki y tickets, y reserve los de administrador a muy pocas personas.

## Editar archivos en el navegador

La página `/fileedit` de Fossil permite a quienes pueden confirmar editar un archivo de texto en el navegador. Está desactivada hasta que el ajuste `fileedit-glob` del proyecto nombra los archivos (el ajuste se queda en el servidor):

```bash
fossil settings fileedit-glob '*.md,*.wiki,*.txt' -R /var/fossil/<project>.fossil
```

Una edición web no pasa por la aplicación ConfigMagic, así que ponga la comprobación de secretos delante de Fossil **antes** de activarlo. La puerta de ConfigMagic ya la tiene; delante de su propio servidor Fossil, ejecute:

```bash
configmagic-server guard --upstream http://127.0.0.1:<port> --listen 127.0.0.1:8096
```

y apunte el frontal web a `127.0.0.1:8096` en vez de a Fossil. Si Fossil se ejecuta con `--scgi` (nginx `scgi_pass`), añada `--scgi` y dé `--upstream 127.0.0.1:<port>`. Rechaza un guardado cuyo texto o comentario parezca una contraseña o una clave. Para un falso positivo, escriba `configmagic:allow` en esa línea. Solo protege de errores: las páginas wiki, los tickets y los mensajes del foro no se revisan, y quien puede confirmar siempre puede enviar cualquier cosa con Fossil.

## Lista de seguridad

- El proyecto nunca contiene secretos; la aplicación rechaza las confirmaciones que lo parecen.
- Haga copias de los archivos `.fossil` (copiar el archivo es una copia completa).
- Mantenga al día la lista de admitidos del inicio de sesión único y los usuarios de Fossil cuando alguien llega o se va.
- Nunca ponga contraseñas ni claves de servidor en esta documentación: escriba **dónde** se guardan.

## Alojados actualmente

| Proyecto | Dirección | Inicio de sesión |
|---|---|---|
| TerrAfrik | `https://terrafrik.configmagic.com/` | Inicio de sesión único |
| Sviatlana | `https://sviatlana.configmagic.com/` (en preparación) | Inicio de sesión único, usuario creado en el primer inicio |

## Situaciones

**Poner en línea un proyecto nuevo.** Cree el archivo del repositorio (`configmagic init` y copie el `.fossil`, o `fossil new`), dele un nombre de servidor y un registro DNS, apunte el frontal web y aplique el tema ([Temas](../admin/skins.md)). La lista de arriba cubre cada paso; un proyecto no configurado en el servidor responde con un error (como un 502 del relé local), no con una página vacía.

**Dar acceso a alguien.** Añada su correo a la lista de admitidos en el [sitio de administración](../admin/site.md). Entra con su cuenta de siempre y se le crea una en el primer inicio de sesión; también puede crearla usted y fijar sus permisos.

**Alguien se va.** Quite el correo de la lista y elimine la cuenta. El historial permanece: su trabajo sigue atribuido a esa persona.

**Hacer copia, mover o retirar un proyecto.** El repositorio es un archivo. Cópielo para hacer copia; póngalo en otro servidor para moverlo; consérvelo sin servirlo para retirarlo. No hace falta llevar nada más.

**Comprobar qué está alojado.** El sitio de administración lista los proyectos que usted administra. El registro de auditoría anota cada cambio de cuentas y temas.
