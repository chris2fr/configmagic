# Local, Público, Protegido, Privado

Un proyecto de ConfigMagic es un archivo de repositorio Fossil. Dos preguntas dicen de qué clase es: **dónde está** y, cuando está en un Hub, **quién puede verlo**.

## Dónde está: Local, en el Hub, o ambos

- **Local:** una copia en su ordenador. No necesita cuenta ni servidor, y nadie más la ve.
- **En el Hub:** un proyecto en `hub.configmagic.com` (o en su propio servidor). Siempre es **Público**, **Protegido** o **Privado**.
- **Ambos:** su copia Local está enlazada con un proyecto del Hub, y los dos intercambian cambios:
    - **de forma suelta**, cuando pulsa **Sincronizar** (sincronización automática desactivada), o
    - **de forma estrecha**, en cada confirmación y cada cierto tiempo (sincronización automática activada).

Un proyecto Local se puede enlazar después con el Hub (**Enlazar con el Hub**), y un proyecto del Hub se puede copiar a su ordenador (**Clonar**). La aplicación del teléfono no guarda copia: solo muestra proyectos del Hub.

## Quién puede ver un proyecto del Hub

| | Público | Protegido | Privado |
|---|---|---|---|
| Quién sabe que existe | cualquiera | cualquiera | solo su gente |
| Leer archivos, wiki, tickets, foro | cualquiera | su gente | su gente |
| Abrir tickets, comentar, escribir en el foro | cualquiera con sesión iniciada | su gente | su gente |
| Escribir páginas wiki, cambiar archivos | su gente | su gente | su gente |

*Su gente* son las direcciones y dominios de la lista del proyecto; lo que puede hacer cada uno lo deciden sus permisos en el proyecto. **Privado** es el valor predeterminado. **Protegido** es para un grupo cuyo trabajo puede conocerse pero no leerse: durante un tiempo se llamó *Grupo*.

Estas son las reglas desde la v0.4.4. Cómo fijarlas, y los detalles: [el sitio de administración](admin/site.md#private-protected-or-public).
