# Exportaciones

Hoy, un ticket, una página del wiki o un hilo del foro se guarda en **Markdown** (con el enlace al original) o se imprime, en papel o en **PDF**, desde las aplicaciones. Ninguna exportación contiene formularios.

## Formatos previstos

El botón de exportar pasa a ser una lista de formatos. Los que aún no están disponibles aparecen en gris.

| Formato | Lo que pide al Hub | Para |
|---|---|---|
| Markdown | nada | ticket, página, hilo (hoy) |
| Markdown con front matter | nada | los mismos, con identificador, estado y fechas como datos |
| Quarto (`.qmd`) | nada: es el archivo fuente | seguir en otro lugar con Quarto |
| TXT, HTML, JSON | nada | leer, publicar, programas |
| ODT, DOCX | Pandoc, opcional | suites ofimáticas |
| Typst | Pandoc, opcional | composición |
| PDF | hoy la impresión de la aplicación; en el Hub, Pandoc y Typst, opcionales | enviar y archivar |
| XLSX, CSV | ningún programa más | solo **listas**: tickets, inventario |

## Reglas

- Lo escrito en un proyecto no es de fiar. Pandoc se ejecuta con `--sandbox`, para que un texto no pueda leer archivos del servidor.
- El Hub nunca ejecuta un archivo Quarto: Quarto ejecuta el código que contiene un documento.
- Una exportación no añade ningún secreto, y los mensajes borrados o pendientes quedan fuera.
