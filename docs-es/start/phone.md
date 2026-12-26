# En su teléfono

## La aplicación ConfigMagic para Android e iOS

Hay una pequeña aplicación ConfigMagic para teléfonos. No ejecuta Fossil en el teléfono, cosa que los teléfonos no permiten; es un envoltorio de las páginas que sirve su servidor. Añade la dirección que le dio su administrador (`https://…`, solo direcciones web sencillas), inicia sesión como siempre y usa la wiki, los tickets y el sitio de administración de abajo. La aplicación recuerda sus servidores y su sesión y abre el último servidor usado. Menú: **Servidores** (**Inicio** en Android, desde la v0.2.1) vuelve a la lista, y **Recargar**, o tirar de la página desde arriba, la actualiza. Las descargas se abren en el navegador del teléfono, y solo se cargan páginas `https`.

**La aplicación Android** (desde la v0.2.2) lee sus proyectos en el servidor: no se copia nada al teléfono, y solo el inicio de sesión es una página web. Inicie sesión, elija un proyecto y todo lo que hay en él se muestra en pantallas de Android: historial, archivos, ramas, etiquetas, tickets, wiki y foro, en la medida en que su cuenta en ese proyecto pueda leerlos. Tire hacia abajo para preguntar de nuevo al servidor. En un proyecto, el menú ☰ puede abrir la interfaz propia de Fossil en el navegador del teléfono; también tiene **Administración de ConfigMagic** (para sus administradores) y **acceso a proyectos protegidos**, y la flecha en un círculo de arriba cierra el proyecto. En la pantalla inicial, el menú tiene el cambio de idioma (EN, FR, RU), sus proyectos, proyecto nuevo (en el navegador del teléfono), ajustes, iniciar o cerrar sesión y los sitios de ConfigMagic. El servidor debe usar `configmagic-server` v0.2.2 o posterior. También puede escribir tickets: crear uno, comentar y cambiar su título, estado o tipo, en la medida en que sus permisos de Fossil en el proyecto lo permitan (un texto que parece una contraseña se rechaza). Desde la v0.2.4 puede además crear y editar páginas wiki en Markdown, y abrir un archivo del proyecto con el visor del teléfono o guardar una copia (hasta 50 MB). Si alguien cambió una página mientras usted la editaba, la suya no se guarda encima de la del otro. Desde la v0.2.6 el final de una página wiki tiene **Cambiar el nombre o mover** y **Eliminar la página**. Una carpeta es el principio de un nombre (`Servidores/web1`), así que mover es cambiar el nombre; los enlaces de las demás páginas wiki del proyecto se corrigen después de que usted vea cuáles (no los enlaces de tickets, foro ni archivos). Una página eliminada sale de la wiki y su historial permanece en el proyecto: su texto se puede recuperar desde las páginas de Fossil. Cambiar el nombre requiere el permiso de crear páginas wiki. La página por la que se abre un proyecto no se puede renombrar ni eliminar, y una página con archivos adjuntos no se puede renombrar. Desde la v0.3.4, **Descargas** lista las descargas del proyecto (los archivos sin versiones de Fossil, como instaladores): abra una o guarde una copia y, con permiso, añada un archivo (20 MB como máximo) o elimine uno. Editar archivos, confirmar y sincronizar se hacen en un ordenador.

La pantalla inicial sigue a la del escritorio: **Iniciar sesión en el Hub** mientras no lo haya hecho, el Hub en uso (tóquelo para cambiarlo) y los proyectos en tarjetas **Público**, **Protegido** y **Privado**, con los recientes encima. La persona y el engranaje de arriba a la derecha son su cuenta y los ajustes. En un proyecto abierto, el engranaje reúne su administración y, desde la v0.4.4, **Interfaz de Fossil** abre las páginas de Fossil en el navegador del teléfono.

- **Android:** descargue `ConfigMagic-android.apk` desde la [página de versiones](https://github.com/chris2fr/configmagic/releases) y ábralo (Android le pide permitir la instalación desde ese origen). No está en Play Store. Desde la versión 0.3.0 la aplicación **se actualiza sola**: cuando sale una versión nueva, su pantalla inicial ofrece **Instalarla**, y **Ajustes → Buscar actualizaciones** lo pregunta en cualquier momento. La descarga de GitHub, la comprueba con las sumas de la versión y Android le pregunta antes de instalar. **Si viene de la 0.2.10 o anterior:** desinstale una vez la aplicación antigua, instale la nueva y vuelva a iniciar sesión.
- **iOS:** `ConfigMagic-ios-unsigned.ipa` solo se compila bajo petición y no está firmado, así que no se puede instalar tal cual: vuelva a firmarlo con su propio Apple ID (por ejemplo con AltStore o Sideloadly) o compílelo desde `mobile/ios` en Xcode. Vea `mobile/README.md` en el código.

La aplicación Android se ha instalado y usado en teléfonos reales ([cómo instalarla](../download.md#android)); la aplicación iOS no se ha ejecutado en un teléfono real. Sin la aplicación, lo que funciona en un teléfono es la web:

## Leer y editar la wiki y los tickets

Abra la dirección de su proyecto (por ejemplo `https://hub.configmagic.com/f/sviatlana`) en el navegador del teléfono e inicie sesión. Las páginas de Fossil funcionan en una pantalla pequeña: cronología, wiki, tickets, archivos. Añada la página a la pantalla de inicio desde el menú del navegador para abrirla de un toque.

## Administrar un servidor

El sitio de administración (vea [Administración técnica](../admin/index.md)) está pensado para teléfonos: botones grandes, una columna, inglés y francés, y claro u oscuro según el teléfono. Abra su dirección, inicie sesión, elija un proyecto y añada personas o restablezca una contraseña.

Para instalarlo como una aplicación: en Chrome (Android) elija *Añadir a pantalla de inicio* o *Instalar aplicación*; en Safari (iOS), *Compartir → Añadir a pantalla de inicio*. Sigue necesitando la red y su inicio de sesión.

## Lo que no funciona en un teléfono

- Carpetas de trabajo y sincronización de archivos: use un ordenador.
- Las contraseñas mostradas una sola vez (cuentas nuevas, restablecimientos) solo aparecen en la página; cópielas o entréguelas enseguida.

Las aplicaciones de teléfono solo funcionan con sitios alojados (ver y editar wiki y tickets, administrar), no con carpetas locales.

## Situaciones

**En el tren, alguien pregunta «¿cuál es la dirección del servidor de copias?»** Abra la aplicación (o la dirección del proyecto en el navegador), busque en la wiki, lea. Nada que descargar.

**Un compañero nuevo necesita acceso y usted está lejos de su mesa.** Abra el sitio de administración, elija el proyecto, añada su correo; restablezca una contraseña si se ha quedado fuera. La contraseña se muestra una sola vez en la página: entréguela enseguida.

**Ve un error en una página.** Edítela desde el teléfono como en un ordenador: texto corto, un comentario que diga por qué, Guardar.

**Necesita los archivos.** El teléfono sirve para leer, escribir páginas wiki y tickets y administrar. Los archivos y la sincronización se hacen en un ordenador.

## La wiki en Android

Las páginas wiki se listan de la más reciente a la más antigua, con la fecha del último cambio; **Ordenar por nombre** las pone en orden alfabético. El servidor debe ser de la versión 0.3.0 o posterior; si no, se listan por nombre.

## El foro en Android

En la aplicación Android, abra un proyecto y luego **Foro**: lea los temas, empiece uno con **Nuevo tema** o responda bajo un tema. El mensaje se publica con su nombre a través de su servidor, y se aplican los permisos y la moderación de Fossil.

Solo ve los botones con los permisos de foro: `2` (leer), `3` (publicar), `4` (publicar sin moderación). Los desarrolladores los reciben de la cuenta `developer` del proyecto (vea [el sitio de administración](../admin/site.md)). Sin `4`, un mensaje espera a un moderador. Bajo un mensaje puede **Editar** o **Eliminar** el suyo (un administrador, cualquiera), y un **Moderador** tiene **Aprobar** y **Rechazar** sobre lo que espera.

## El chat en Android

Con la versión 0.3.0 en el teléfono y el servidor, el menú de un proyecto tiene **Chat** para quienes tienen el permiso de chat de Fossil (`C`; los administradores lo tienen). Los mensajes se actualizan cada pocos segundos mientras la pantalla está abierta. No hay notificaciones, y los adjuntos solo muestran su nombre.
