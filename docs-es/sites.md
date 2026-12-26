# Los sitios de ConfigMagic

ConfigMagic tiene un sitio web y un servidor bajo `configmagic.com`. Esta página dice dónde está cada cosa.

El servidor, `hub.configmagic.com`, es un solo programa, `configmagic-hub` ([el programa servidor](admin/server.md)), con un único inicio de sesión para todo lo que hay en él.

| Dirección | Qué es | Quién lo usa |
|---|---|---|
| [www.configmagic.com](https://www.configmagic.com/) | Esta documentación, construida con MkDocs (el hub también la sirve, en `/www/`, o [un sitio hecho a partir de uno de sus proyectos](admin/server.md#site-project)) | Todos |
| [hub.configmagic.com](https://hub.configmagic.com/hub/) | La lista de sus proyectos; cada uno está en `/f/<nombre>/` | Quienes tienen acceso a un proyecto |
| [hub.configmagic.com/public/](https://hub.configmagic.com/public/) | Los proyectos que cualquiera puede leer, sin iniciar sesión | Todos |
| `hub.configmagic.com/admin` | [Administración](admin/site.md): cuentas, correos admitidos, solicitudes de permiso y temas, de cada proyecto | Administradores de proyectos |
| `hub.configmagic.com/admin/permissions` | Pedir acceso a un proyecto, o uno nuevo | Cualquiera con sesión iniciada |
| `hub.configmagic.com/console/` | Cambiar en un navegador los archivos de un proyecto, en una copia de trabajo que comparten quienes escriben en él; recoge las confirmaciones de los demás cada 15 minutos cuando no hay nada sin confirmar | Quienes pueden escribir en un proyecto |

Todos empiezan con la misma barra: los enlaces entre estos lugares, con el actual en negrita.

## Proyectos y permisos

- Un proyecto está en `hub.configmagic.com/f/<nombre>/`. Esa es también la dirección desde la que clonarlo.
- Una persona tiene que estar en la lista de admitidos del proyecto, lo que le da una cuenta Fossil en él. Sus administradores gestionan ambas cosas en `hub.configmagic.com/admin/p/<nombre>`.
- A quien se rechaza se le ofrece **pedir acceso**: la solicitud aparece a los administradores del proyecto, que la aceptan o la rechazan ([Solicitudes de acceso](admin/site.md)). Aceptar no envía ningún correo: avise a la persona.

## Las direcciones anteriores

Antes de la v0.4.0 eran sitios separados: `fossil.`, `admin.`, `acces.`, `public.` y `console.configmagic.com`. Cuando un servidor pasa al hub puede responder a esos nombres, para que los clones, enlaces y aplicaciones existentes sigan funcionando ([Pasar desde los sitios separados](admin/server.md)).

## Dónde se configuran las piezas

El alojamiento de estos sitios (servicios, carpetas, secretos) se guarda fuera de este repositorio. Esta documentación describe lo que hace ConfigMagic y lo que espera del servidor: vea [Despliegue](admin/deploy.md) y [Explotación](admin/operations.md).

## Sesión iniciada en el sitio web

El sitio muestra **Iniciar sesión** en la barra superior, o su nombre con la lista de sus proyectos. Es la misma sesión que la del Hub. Su navegador pregunta directamente al Hub: el sitio no guarda nada.

Para su propio despliegue, inicie el hub con `--website-origin https://www.example.org` (varios separados por comas). El sitio debe estar bajo el mismo dominio registrado que el hub. Cualquier script que se ejecute en ese sitio puede leer los nombres de los proyectos de la persona conectada: no cargue scripts ajenos.

## Las direcciones del hub

| Dirección | Qué es |
|---|---|
| `/` | Con sesión: `/hub/`. Si no, el sitio web, si el hub lo sirve |
| `/hub/` | Sus proyectos |
| `/f/<nombre>` | El proyecto (también la dirección que Fossil clona y sincroniza) |
| `/app/<nombre>` | La interfaz de la aplicación para él |
| `/app/<nombre>/admin/` | Sus cuentas y permisos |
| `/admin/` | Lo que usted administra: la entrada a cada administración |
| `/hub/admin/` | La administración de ConfigMagic |
| `/console/`, `/www/` | La consola, el sitio web |

Las direcciones anteriores siguen funcionando. `?lang=fr` (en, es, ru, ar) elige un idioma, que se recuerda.
