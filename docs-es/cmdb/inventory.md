# CMDB: añadir, listar, cambiar

En la aplicación es una función **alfa**, desactivada al principio: active **CMDB (alfa)** en los **Ajustes de ConfigMagic** o en la pestaña **Ajustes** de un proyecto (versión 0.3.1); vale para todos sus proyectos. Después abra el proyecto y vaya a **Base → Local → CMDB** (está en la copia de este ordenador, no del lado del servidor). Lo que escribe en el formulario se guarda como borrador en su ordenador hasta que pulse **Guardar** o **Borrar**.

## Añadir

**Añadir…**, elija qué es, póngale nombre y responda lo que sepa. Una respuesta vacía queda como `…` para rellenar después. Pulse **Guardar**. ConfigMagic escribe un archivo como `computers/laptop-reception.md`. **Confirme** para conservarlo.

**Un acceso** es distinto: añade una línea a la página wiki *Access* (sistema, cómo entrar, dónde se guardan las credenciales).

## Listar

La pantalla **CMDB** lo lista todo, primero lo que vence antes; las fechas pasadas en rojo. **Mostrar** limita la lista a un tipo.

La fecha de la lista es la más temprana de **Renew before**, **Warranty until** y **Planned for**. Escriba `2027-03-31` (o `31.03.2027`). Una fecha que no se puede leer se señala, no se ignora.

Una ficha cuyo **Status** empieza por *Done*, *Closed*, *Cancelled* o *Rejected* ha terminado: sus fechas ya no se muestran.

## Cambiar

Pulse un nombre de la lista, cambie las respuestas y confirme. Solo se reescriben las líneas que cambió.

También puede editar el archivo con cualquier editor. La pantalla CMDB solo lee las líneas escritas `- Nombre: valor`, así que deje los nombres de la izquierda como están.

## Para una hoja de cálculo

En la carpeta del proyecto:

```bash
configmagic inventory --csv > inventory.csv
```

Una fila por ficha: tipo, nombre, archivo, próxima fecha, días que faltan y una columna por cada pregunta.

## Contraseñas

Escriba la herramienta, la caja fuerte o carpeta, quién tiene acceso y qué hacer si se pierde. Nunca la contraseña. ConfigMagic rechaza lo que reconoce como contraseña o clave, **no todo**.
