# Visual Studio Code

La extensión de ConfigMagic muestra un proyecto en la vista **Control de código fuente** de VS Code: qué cambió, las diferencias, confirmar y sincronizar. Viene con ConfigMagic desde la v0.2.6.

## Instalar

1. Instale la [línea de órdenes `configmagic`](../download.md). La extensión lo hace todo a través de ella.
2. Descargue [`ConfigMagic-vscode.vsix`](https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-vscode.vsix).
3. En VS Code: **Extensiones**, **⋯**, **Instalar desde VSIX…**, y elija el archivo.

Si dice que no encuentra el programa, indique dónde está en el ajuste **configmagic.path**.

## Cada día

Abra la carpeta de un proyecto. En **Control de código fuente**:

- Pulse un archivo para compararlo con la última versión confirmada.
- Escriba qué cambió y por qué, y pulse **Ctrl+Intro**. Se confirma **todo** lo que aparece, incluidos los archivos nuevos y borrados. Un archivo que parece contener una contraseña o una clave se rechaza: escriba en su lugar dónde se guarda el secreto.
- **Sincronizar** intercambia confirmaciones con el servidor. Si hace falta iniciar sesión, use la aplicación o ejecute `configmagic login` una vez. Desde la v0.4.4 ofrece después cambiar la sincronización automática: un aviso si está activada, una pregunta si está desactivada.
- Desde la v0.3.1 el menú **⋯** tiene además **Enviar** (solo enviar), **Recibir** (solo recibir) y **Sincronización automática…**: en cada confirmación, desactivada, o comprobar que puede funcionar. Necesita el programa `configmagic` de la misma versión o posterior.
- Desde la v0.3.1, **Abrir la interfaz de ConfigMagic** (el icono de ventana en el título de Control de código fuente, o **⋯**) muestra toda la interfaz en una pestaña de VS Code. Los enlaces se abren en su navegador.
- El menú **⋯** tiene ramas, actualizar, la dirección del servidor, proyecto nuevo y clonar.

La extensión es nueva: comparar, confirmar, la comprobación de contraseñas y descartar se probaron en una versión de VS Code en el navegador, aún no en Windows ni macOS.
