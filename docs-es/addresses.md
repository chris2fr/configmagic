# Las direcciones

Cada dirección del Hub dice primero **dónde** (el Hub mismo, o un proyecto) y después **qué** se hace allí.

```text
/                         → /hub/
/www/                     el sitio web: presenta Configmagic
/hub/                     el inicio del Hub
/hub/app/                 la lista de proyectos, la única
/hub/app/public/          … protected/  private/
/hub/app/new/             pedir un proyecto nuevo
/hub/app/access/          pedir acceso a un proyecto
/hub/app/requests/        lo que usted ha pedido y en qué punto está
/hub/admin/               administrar el Hub
/hub/{wiki,tickets,forum,chat,uv,files,history,branches,tags}
/hub/fossil/…             las páginas de Fossil del proyecto del Hub
/hub/console/…            cambiar los archivos en la copia del servidor
/app/<id>/                trabajar en un proyecto
/app/<id>/{wiki,tickets,forum,chat,uv,files,history,branches,tags}
/app/<id>/admin/          administrar ese proyecto
/app/<id>/console/…       cambiar los archivos en la copia del servidor
/f/<id>/…                 las páginas de Fossil; también la dirección para clonar y sincronizar
/api/…                    JSON, para programas
/auth/…                   inicio de sesión
/admin/                   atajo: sus proyectos, o /hub/admin/
/static/  /.well-known/  /logout  /llms.txt
```

Bajo `/f/` y `/hub/fossil/` los nombres de página son los de Fossil (`wiki`, `timeline`, `brlist`, `uvlist`, `setup`…).

## Qué lleva a qué

| Página | Su única función | Lleva a |
|---|---|---|
| `/www/` | presentar | `/hub/app/` |
| `/hub/` | la entrada | `/hub/app/`, y por su menú las páginas del Hub |
| `/hub/app/` | listar los proyectos | cada proyecto, su administración y su consola, y las dos peticiones |
| `/app/<id>/` | trabajar en un proyecto | sus vistas, `/f/<id>/` |
| `/app/<id>/admin/` | administrar un proyecto | el proyecto |
| `/hub/admin/` | administrar el Hub | la administración de cada proyecto |

Desde `/hub/`, la lista está a un clic; un proyecto, su administración y las dos peticiones, a dos.

## Archivos que no se sincronizan como el resto

| | ¿Viene con un clon y una sincronización? |
|---|---|
| Archivos versionados, wiki, tickets, foro | Sí |
| Archivos adjuntos a un ticket o a una página wiki | Sí: son parte del historial. Quitar uno lo oculta; su contenido queda en el repositorio |
| Archivos sin versionar (`uv`) | **No.** Solo se intercambian cuando se pide (**Enviar** o **Traer** en cada archivo de la vista Archivos sin versión, o `fossil sync --unversioned`). Enviarlos exige el derecho `y` de Fossil, y para cada nombre gana el lado más reciente, borrado incluido. Solo se guarda el último contenido |

## Las direcciones anteriores

Siguen respondiendo y se quitarán en la versión 0.7 o 1.0, lo que llegue antes: `/public/`, `/console/`, `/app/`, `/permissions`, `/access`, `/admin/permissions`, `/admin/api/`, `/api/site`, `/hub-admin/`, `/wiki`, `/tickets`, `/forum`, `/chat`, `/install`.
