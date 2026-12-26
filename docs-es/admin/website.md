# Cambiar el sitio web

El sitio web del Hub, en `/www/`, está hecho con archivos guardados en el proyecto propio del Hub. Usted cambia un archivo, lo confirma, sincroniza, y el sitio queda al día. No hay nada más que compilar ni que subir.

## Quién puede

Una persona administradora del Hub. Estas páginas llevan la propia dirección del Hub: mientras otra cuenta pueda confirmar en el proyecto del Hub, o administrarlo, el Hub deja de usar ese proyecto para `/www/`. **Hub Admin → Settings** muestra esas cuentas.

## Obtener los archivos

El proyecto del Hub está en `https://<su hub>/f/hub`.

1. En la aplicación de escritorio, elija **Clonar por dirección** y dé esa dirección.
2. O solo con Fossil, con un token de sincronización del Hub:

```bash
fossil clone https://<su correo>@<su hub>/f/hub hub.fossil
```

## Cambiar una página

1. Abra la carpeta del proyecto y edite un archivo bajo `src/hub/www/`.
2. Confírmelo, en la pestaña **Local** de la aplicación o con `fossil commit`. Un archivo nuevo hay que añadirlo antes (**Añadir archivos**, o `fossil add <archivo>`).
3. Sincronice. El sitio cambia enseguida.

## Dónde va cada cosa

| En el proyecto | En el sitio |
|---|---|
| `src/hub/www/en/`, `fr/`, `es/` | cada idioma, en `/www/es/` y así; una página que falte en un idioma se toma de `en/` |
| `src/hub/www/es/services.md` | `/www/es/services` |
| `index.md` o `index.tmpl` | la portada de su carpeta |
| `menu.md` | los enlaces arriba de cada página, en su orden |
| `src/hub/static/` | imágenes, tipos de letra y hojas de estilo, en `/static/…`; `site.css` da estilo a las páginas |

Sin carpeta `src/hub/www/`, basta un `README.md` en la raíz del proyecto para un sitio de una página.

## Las páginas

Una página es **Markdown** (`.md`): su primer título la nombra. Se enlaza otra página por su nombre sin `.md`, por ejemplo `[Servicios](services)`.

Una página también puede ser una **plantilla Go** (`.tmpl`), cuando debe tener en cuenta quién lee. Recibe `.Lang`, `.Email` y `.Projects` (cada uno con `.Name`, `.Description`, `.Visibility`, `.Role`, `.URL`), y `{{define "title"}}…{{end}}` le pone título.

En estas páginas no se ejecutan scripts, y el HTML escrito en una página Markdown se omite. Se puede animar con CSS o con una imagen SVG animada.

## Comprobar

**Hub Admin** muestra los enlaces que no llevan a ninguna parte. Para probar un cambio antes de que nadie lo vea, ejecute un Hub en su ordenador con `configmagic-hub --localhost`.

## El aspecto

Para cambiar colores y cabeceras, vea los temas en [el programa servidor](server.md): archivos en `src/hub/skin/` y luego **Construir desde las fuentes** en Hub Admin.
