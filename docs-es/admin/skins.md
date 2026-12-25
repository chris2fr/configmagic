# Temas

Un *tema* (skin) de Fossil es el aspecto de las páginas web de un proyecto: cabecera, pie y estilo. Se guarda **dentro de cada repositorio**, así que hay que aplicarlo una vez a cada proyecto. ConfigMagic trae un tema, `configmagic-multilingual`: francés, inglés y árabe (de derecha a izquierda), claro y oscuro, adaptado al teléfono, con un selector de idioma (FR | EN | عربي) y un índice wiki inicial por idioma.

![La vista previa no escribe nada; aplicar guarda el tema anterior como copia; restaurar los intercambia](../img/diagram-skin.svg)

## Aplicar

En un ordenador que tenga el proyecto:

```bash
configmagic skin list
configmagic skin apply sviatlana --lang fr --wiki
```

Dentro de la carpeta de un proyecto puede omitir el nombre: `configmagic skin apply --lang fr` (y `skin status`, `skin restore`) actúa sobre el proyecto de esa carpeta. Fuera de cualquier proyecto, sin nombre y sin `--repo`, lo dice y se detiene.

En la aplicación de escritorio y en `configmagic gui`, abra un proyecto y use **engranaje → Administración local → Tema** (el archivo de repositorio de este ordenador) o **engranaje → Administración del Hub → Tema** (el proyecto en el servidor, para sus administradores): la línea de estado, el idioma, las páginas wiki iniciales, la página de inicio, **Vista previa**, **Aplicar el tema** y **Restaurar el tema anterior**, lo mismo que las órdenes.

En un servidor, sobre un archivo de repositorio:

```bash
configmagic skin apply --repo /var/fossil/sviatlana.fossil --lang fr --sso-logout /logout --wiki
```

O en el sitio de administración: elija el proyecto, **Apariencia**, escoja el idioma y **Aplicar el tema multilingüe**. El campo **Página de inicio** es `--index-page` (propone el inicio de la wiki inicial, `/doc/trunk/README.md` y `/home`; déjelo vacío para no cambiar la dirección raíz del proyecto), y la línea de estado muestra adónde lleva `/`. Arranque `serve-admin` con `--skin-sso-logout /logout` (la dirección que cierra la sesión en toda la cadena, ver abajo) para que el tema muestre un enlace de cierre que funcione.

| Opción | Significado |
|---|---|
| `--lang fr\|en\|ar` | Idioma predeterminado (los visitantes pueden cambiarlo; se recuerda) |
| `--sso-logout URL` | Con inicio de sesión único, dónde se cierra la sesión. Use `/logout` en el servidor del proyecto si su servidor web lo lleva a la cadena completa (salida del proxy y después de Keycloak). El `/oauth2/sign_out` del proxy solo borra su cookie, y la sesión de Keycloak aún abierta vuelve a meter a la persona. El tema oculta entonces el enlace Login de Fossil. Debe empezar por `/` o `https://` |
| `--wiki` | Crear además `fr/Index`, `en/Index`, `ar/Index` si no existen. Las páginas existentes no se cambian |
| `--index-page RUTA` | Fijar además lo que muestra la dirección raíz `/` del proyecto, por ejemplo `/wiki?name=en/Index` o `/doc/trunk/README.md`. Una ruta del proyecto que empiece por una sola `/`. Es el valor `index-page` de Fossil, una fila de la tabla de configuración del repositorio (Admin → Configuration → Home page fija la misma). Sin la opción no se toca. `skin restore` devuelve el valor anterior, o lo quita, solo si lo puso esta aplicación |
| `--skin NOMBRE`, `--dir CARPETA` | Otro tema incluido, o una carpeta con `header.txt`, `footer.txt`, `css.txt`, `details.txt` |
| `--repo ARCHIVO` | Un archivo de repositorio en vez de un proyecto |

Aplicar de nuevo sustituye el tema (cabecera, pie, estilo) por el incluido. Los cambios hechos en las páginas Admin → Skins de Fossil se sobrescriben; guarde su variante con `--dir`.

## Seguimiento: estado, vista previa, copia

El tema vive dentro de cada proyecto, en sus ajustes de Fossil, así que ConfigMagic guarda allí un pequeño registro.

```
configmagic skin status <proyecto>              # qué está aplicado y si está al día
configmagic skin apply <proyecto> --dry-run     # qué cambiaría; no se escribe nada
configmagic skin restore <proyecto>             # devolver el tema que había
```

- **Sello.** Cada `skin apply` anota el nombre del tema, su versión (el archivo `VERSION` de la carpeta; `custom` para una carpeta dada con `--dir`), una huella de sus archivos y el idioma. `skin status` lo compara con el tema que lleva su programa ConfigMagic, así que tras actualizar ConfigMagic puede ver qué proyectos tienen *actualización disponible*. El sitio de administración muestra la misma línea en **Apariencia**.
- **Editado a mano.** Si alguien cambió el tema en el editor de Fossil después de aplicarlo, `skin status` lo dice (el sitio de administración también), porque aplicar de nuevo sustituye esos cambios.
- **Copia.** Antes de cambiar nada, `skin apply` guarda el tema que había tal como lo escribe `fossil configuration export skin` (no solo cabecera, pie, CSS y detalles, sino también el JavaScript, logotipo, fondo e icono de un tema hecho a mano), más el sello anterior. Se guarda una copia; aplicar un tema idéntico al actual no la sustituye. `skin restore` lo devuelve (con `fossil configuration reset skin` y luego `import`) y guarda el sustituido como nueva copia, así que ejecutarlo dos veces va y vuelve. El sitio de administración tiene **Restaurar el tema anterior**.
- **Vista previa.** `--dry-run` (el botón **Previsualizar los cambios**) indica, para cabecera, pie, CSS y detalles, si cada uno es nuevo, cambiado o igual, qué tema y versión hay y cuál vendría, y qué páginas wiki se crearían. No se escribe nada.

El registro son dos filas más en la tabla `config` del proyecto (`configmagic-skin` y `configmagic-skin-backup`). Fossil las ignora. Restaurar un proyecto que no tenía tema propio le devuelve el aspecto predeterminado de Fossil. Restaurar nunca elimina las páginas wiki creadas con `--wiki`.

## Convenciones de contenido

- Las páginas wiki de un idioma se llaman `fr/…`, `en/…`, `ar/…`; la lista muestra las del idioma del visitante y ofrece «todos los idiomas».
- El menú Inicio abre `docs/<idioma>/home.md` en trunk cuando el proyecto lo tiene; si no, la página de inicio de Fossil.

Fossil no tiene traducciones propias. El tema sustituye las palabras de las páginas de **foro, tickets y wiki** en francés y árabe, solo donde coinciden exactamente y nunca en lo que la gente escribió; lo que no conoce sigue en inglés, como las demás pantallas (cronología, archivos, ajustes). Un proyecto conserva su tema antiguo hasta que aplique el nuevo (**Apariencia** en el sitio de administración).

## Situaciones

**La primera vez en un proyecto.** `configmagic skin apply --dry-run <proyecto>` lista lo que cambiaría y no escribe nada. Si está bien, `configmagic skin apply --lang fr --wiki <proyecto>`. El aspecto anterior se guarda como copia.

**Una versión nueva de ConfigMagic trae un tema más nuevo.** `configmagic skin status <proyecto>` dice que está atrasado. Aplique de nuevo; la copia se renueva, así que aún puede volver atrás.

**No queda bien.** `configmagic skin restore <proyecto>` devuelve el anterior. Ejecútelo otra vez y vuelve al nuevo: restaurar intercambia y no se pierde nada.

**Alguien editó el tema a mano.** `skin status` dice «editado a mano desde». Aplicar sobrescribe esos cambios (la copia los conserva), así que mire antes con `--dry-run`.

**Quiero que la gente llegue a una página concreta.** `--index-page /wiki?name=en/Index` fija además lo que muestra `/`. Es opcional; sin ella la página de inicio no se toca, y restaurar solo la deshace si la puso esa aplicación.

**Prefiero hacer clic.** Los mismos cuatro pasos (estado, vista previa, aplicar, restaurar) están en el sitio de administración en **Apariencia** y en la sección **Tema** de la aplicación.
