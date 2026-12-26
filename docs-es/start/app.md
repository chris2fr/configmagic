# Trabajar con archivos: la aplicación

Use la aplicación cuando quiera los **archivos** del proyecto en su ordenador: configuración, scripts, documentos. Los edita con sus herramientas habituales y luego comparte sus cambios.

![El ciclo: clonar, editar, confirmar (los secretos se rechazan), sincronizar, repetir](../img/diagram-files.svg)

## 1. Instalar

Descargue desde la [página de versiones](https://github.com/chris2fr/configmagic/releases).

| Sistema | Descarga | Después |
|---|---|---|
| Windows | `ConfigMagic-windows-amd64-setup.exe` (instalador), o `ConfigMagic-windows-amd64.zip` | Ejecute el instalador; o descomprima y abra `ConfigMagic.exe`. Windows puede avisar de un editor desconocido: *Más información → Ejecutar de todas formas*. |
| Windows sobre Arm (PC Snapdragon, Windows en un Mac con Parallels) | `ConfigMagic-windows-amd64-setup.exe` | Los mismos pasos. Windows 11 lo ejecuta por emulación; no hay compilación de escritorio nativa para Arm. La línea de órdenes sí tiene una (`configmagic-windows-arm64.exe`) |
| macOS | `configmagic-darwin-arm64` (Apple silicon) o `configmagic-darwin-amd64` (Intel) | Por ahora las versiones no incluyen la aplicación de ventana para Mac: ejecute `configmagic gui`, la misma interfaz en su navegador ([cómo](../download.md#macos)). |
| Linux | `ConfigMagic-linux-amd64.tar.gz` | Descomprima y ejecute `./install.sh`. ConfigMagic aparece en su menú. En Manjaro/Arch ejecute antes `sudo pacman -S webkit2gtk-4.1`. |

Las aplicaciones aún no están firmadas, de ahí los avisos. La descarga incluye el programa Fossil que necesita en Linux, Windows y macOS (también la línea de órdenes).

## La ventana

La pantalla de inicio tiene los proyectos en pestañas: **Local** (los de este ordenador, cada uno diciendo si se sincroniza con un proyecto del Hub y cómo), **Público**, **Grupo** y **Privado** (los del Hub; los dos últimos tras iniciar sesión). Cada pestaña tiene lo que se puede hacer en ella: **Proyecto nuevo**, **Abrir carpeta**, **Importar archivo**, **Clonar por dirección**, **Pedir un proyecto nuevo**. Encima está el Hub con el que trabaja la aplicación (hub.configmagic.com salvo que lo cambie). Arriba a la derecha, el engranaje son los **Ajustes de ConfigMagic** y la persona es **Mi cuenta** (sus proyectos y enlaces útiles). Hasta que inicie sesión se muestra un gran botón **Iniciar sesión en el Hub**; la aplicación funciona sin él, y mejor con él. Al apuntar a un botón, la barra de abajo dice lo que hace.

Un proyecto también tiene pantalla de inicio: sus vistas (tickets, wiki, archivos, historial, etc., [más abajo](#what-local-and-remote-show)); el nombre del proyecto lleva de vuelta a ella. El **engranaje** de arriba a la derecha abre los ajustes del proyecto, con las pestañas **General**, **Project Admin**, **Sincronizar** y **Ajustes locales**, con el icono **sincronizar** al lado, y **← ConfigMagic** arriba a la izquierda. Arriba, **Remoto** es el proyecto en el servidor y **Local** la copia de este ordenador (un proyecto se abre en **Remoto**). Un proyecto que solo está en el servidor tiene **Clonar** en su pestaña **Local**; uno sin servidor tiene **Enlazar con el Hub** en su pestaña **Remoto**. **Abrir carpeta con**, para usar otro programa con la carpeta de este proyecto, está en la pestaña **Ajustes locales**.

En la pantalla de inicio, una lista abre los proyectos clonados en este ordenador; otra, **Disponibles en el servidor**, lista los del servidor que aún no están aquí. Al elegir uno se muestra **Remoto**, con **Clonar desde el servidor** y lo que tiene el servidor.

**Nombres.** El nombre de un proyecto es su clave en todas partes: en la lista, como nombre de su archivo `.fossil`, en el servidor y en sus páginas de acceso. Solo tiene letras minúsculas, cifras, `_` `-` `.`, y empieza por una letra o una cifra; los campos no dejan escribir otra cosa. Su título, en **Archivo Fossil → Detalles**, es texto libre.

## 2. Copiar un proyecto a su ordenador

Si el proyecto está detrás del inicio de sesión del equipo, **inicie sesión una vez primero**: el gran botón **Iniciar sesión en el Hub** de la pantalla de inicio, y apruebe en el navegador. Una sesión sirve para todos los sitios de ConfigMagic. Para otro servidor, abra allí **Otro servidor**.

Sus proyectos del servidor aparecen en **Público**, **Grupo** y **Privado** cuando ha iniciado sesión ([qué significan los tres](../admin/site.md#private-protected-or-public)). Un proyecto que solo está en el servidor ofrece, en su pestaña **Local**, **Clonar** y **Abrir un archivo .fossil existente**, para una copia que ya tenga; un archivo que resulte ser de otro proyecto se añade sin dirección de servidor. Para clonar por dirección, escriba antes el nombre del proyecto: la dirección de abajo se rellena sola (`https://hub.configmagic.com/f/` seguido del nombre, por ejemplo `https://hub.configmagic.com/f/sviatlana`). Los nombres pasan a ser nombres de archivo en minúsculas (letras, cifras, `.` `_` `-`). Para clonar de otro servidor, edite la dirección, o cambie de Hub en **Ajustes → Ajustes de todo el Hub → Nombre de dominio del Hub**. Después **Clonar**; el proyecto aparece en la lista.

Si la carpeta o el archivo de repositorio de un proyecto desaparece de su ordenador, abra el proyecto y vaya a su pestaña **Remoto**. **Restaurar desde el archivo** vuelve a abrir la carpeta a partir del archivo de repositorio cuando sigue ahí (con lo que aún no había enviado); si no, **Clonar desde el servidor** trae el proyecto de nuevo.

Para empezar un proyecto que aún no existe en el servidor, pulse **Nuevo** en la pestaña **Local** y marque **Pedir también crearlo en el Hub** (o use *Sitios → Crear un proyecto en el servidor*). Abre en su navegador la página de creación del servidor; cuando esté creado, vuelva y clónelo por su nombre.

**Gestionar la lista.** *Archivo → Gestionar proyectos…* muestra todos los proyectos que conoce la aplicación (la lista se guarda en `~/.configmagic/groups.json`). Puede cambiar el nombre de un proyecto, apuntarlo a otra carpeta (tras moverla a mano, por ejemplo) u olvidarlo. Olvidar solo lo quita de la lista; la carpeta y el repositorio siguen en el disco. Un proyecto cuya carpeta ha desaparecido se señala.

En la pestaña **Remoto** de un proyecto sin servidor, pulse **Enlazar con el Hub**. Busca en el Hub el mismo proyecto (todas las copias de un repositorio llevan la misma firma): si está y puede usarlo, su copia se enlaza; si no puede, se pide acceso; si no está, se abre la solicitud para crearlo.

**En sentido contrario.** Para un proyecto empezado en su máquina, ábralo y en **engranaje → Sincronización** pulse **Crearlo en el servidor…**; cuando exista pulse **Enviar**: se manda todo. El proyecto debe ser nuevo en el servidor: Fossil se niega a enviar un proyecto a otro del servidor con distinta identidad. Para trabajar en un proyecto que ya existe allí, clónelo.

**Project Admin** tiene **Cuentas**, **Solicitudes de acceso** y, para administradores, **Abrir en hub.configmagic.com/admin**. **Sincronizar** reúne la sincronización automática, la dirección del proyecto en el servidor, **Enviar** y **Recibir**.

**La dirección del servidor.** **Sincronizar** solo pide el nombre del proyecto en el servidor: lo demás se forma a partir del nombre de dominio del Hub (**Ajustes → Ajustes de todo el Hub**, hub.configmagic.com salvo que lo cambie). Escriba un nombre y pulse **Fijar remoto**.

Si ya tiene un proyecto en su ordenador, use la pestaña **Abrir carpeta** para una carpeta, o **Importar archivo** para un archivo `.fossil`.

## 3. Cambiar archivos

**Local → Archivos** muestra su carpeta de trabajo junto a los archivos del proyecto:

- **Archivos** la muestra carpeta a carpeta, diciendo qué ha cambiado, se ha añadido o no forma parte del proyecto. **Abrir carpeta** la abre en su gestor de archivos, para editar como siempre.
- **Añadir** lista los archivos que aún no forman parte del proyecto. Una confirmación los deja fuera hasta que los añada.
- **Confirmar** lista lo que cambió; **Ver diferencias** muestra exactamente qué.
- **Ramas y etiquetas** cambia, crea y fusiona ramas, pone una etiqueta en la última confirmación y va a una versión anterior.

**Archivo Fossil** es el archivo de repositorio detrás de la carpeta: **Interfaz de Fossil**, **Guardar como** (una copia), **Mover**, **Usar otro archivo** (otra copia del mismo proyecto, como una de seguridad) y su título, descripción, usuario predeterminado y archivos ignorados.

## 4. Guardar una versión (Confirmar)

En **Confirmar**, escriba un mensaje corto diciendo **por qué** («añadir el servidor de copias al inventario») y pulse **Confirmar**.

ConfigMagic busca antes contraseñas y claves. Si le detiene, nombra el archivo: sustituya el secreto por una nota de *dónde se guarda* y confirme de nuevo.

## 5. Compartir (Sincronizar)

En **Remoto**, desde la v0.4.5, lo que mira se actualiza solo cuando cambia en el servidor, y los mensajes del chat llegan según se envían; nada se redibuja mientras escribe.

Pulse el icono **Sincronizar**, arriba a la derecha, para enviar sus versiones al servidor y recibir las de los demás, desde cualquier pestaña; aparece cuando el proyecto tiene servidor. Deje el puntero sobre él para leer cómo se sincroniza solo; cámbielo en la ventana del engranaje. Al pulsarlo también pregunta si quiere cambiar la sincronización automática. En **engranaje → Sincronización**, **Enviar** solo envía y **Recibir** solo recibe. Sin dirección de servidor, **Local** tiene **Configurar remoto**. Con **Sincronización automática** en **Sincronizar en cada confirmación**, ocurre en cada confirmación; **Sincronizar en ambos sentidos** además recibe cada cierto intervalo mientras ConfigMagic está abierto.

Si dice que su copia está atrasada, pulse **Volver a la última**, revise el resultado, confirme si hace falta y sincronice de nuevo.

La **sincronización automática** se fija por proyecto, en **engranaje → Sincronizar** o al clonar; necesita una copia de trabajo, su archivo de repositorio y un servidor, y la ventana dice cuál falta. Si no funciona, **Comprobar la sincronización automática** prueba cada cosa que necesita y dice cuál falla. Si su servidor pide su propia contraseña de Fossil, escríbala en **engranaje → Sincronizar**, en **Este proyecto necesita su propia contraseña**.

Una copia nueva se sincroniza en ambos sentidos cada 15 minutos de forma predeterminada.

## 6. Mirar, deshacer, volver atrás

- **Historial**, en **Local** o **Remoto**, lista las últimas confirmaciones, tickets, páginas wiki y mensajes del foro.
- **Ir a la versión** (en **Local → Archivos**, en **Ramas y etiquetas** de la carpeta de trabajo) vuelve a una anterior; **Volver a la última** regresa.
- Una rama permite probar algo aparte. **Fusionar** lo trae; el resultado queda sin guardar para que lo revise, y **Deshacer la última fusión** lo abandona.
- **Interfaz de Fossil** (arriba de **Local**) abre la interfaz web completa de Fossil de su copia.

## Ajustes y menús

**Ajustes de ConfigMagic** (o **Archivo → Ajustes**, Ctrl+,) fija el idioma, el tema, la carpeta donde se copian los proyectos nuevos, su gestor de archivos y qué Fossil usar. **Abrir en el navegador** muestra la misma interfaz en una pestaña. **Ctrl+W** (Cmd+W) cierra la ventana. La aplicación avisa cuando hay una versión más reciente; se puede desactivar.

## Quitar un proyecto de este ordenador

En **General**, en **Este ordenador**: **Quitar de la lista** lo olvida y deja sus archivos; **Eliminar la copia local** borra sus archivos y el archivo de repositorio. Antes dice qué se perdería (trabajo sin confirmar, trabajo nunca enviado al servidor) y vuelve a preguntar. Los archivos que no forman parte del proyecto se quedan. No se toca nada del servidor.

El botón **↻** junto a las listas de proyectos las vuelve a leer. La barra de abajo dice lo que hace el botón bajo el puntero.

## Idioma

La interfaz está en inglés, francés, ruso, árabe (desde la versión 0.3.0 en el escritorio, de derecha a izquierda) y español (EN | FR | RU | AR | ES en la pantalla de inicio).

## Situaciones

**El primer día.** Instale, inicie sesión una vez si el proyecto lo pide, **Clone** el proyecto, **Abrir carpeta**, mire. No ha cambiado nada y nada puede ir mal.

**Cada día.** Edite archivos con sus herramientas y luego en la aplicación: **Cambios pendientes** muestra lo que cambió, **Confirmar** con un mensaje que diga *por qué*, **Sincronizar**. Tres clics y un compañero tiene su cambio.

**Estoy sin red.** Todo funciona salvo **Sincronizar**: editar, confirmar, mirar el historial. Las confirmaciones se guardan en su ordenador; la próxima **Sincronización** las envía todas. Con la sincronización automática, ocurre sola en cuanto haya conexión.

**Se rechazó la confirmación.** El archivo parece contener una contraseña o clave. Sustitúyala por una nota de dónde se guarda y confirme de nuevo. Si el secreto era real, dé por hecho que quedó expuesto y cámbielo ([por qué](admin.md#if-a-secret-was-committed-by-mistake)).

**Sincronizar dice que estoy atrasado.** Alguien guardó antes un cambio. **Volver a la última**, revise, confirme si hace falta y sincronice. No se pierde nada suyo.

**Quiero probar algo arriesgado.** Cree una **rama** («probar-nuevo-diseño») y trabaje en ella; si sale bien, **Fusiónela** (el resultado queda sin guardar para que lo revise); si no, **Deshacer la última fusión** o simplemente vuelva a cambiar.

**Necesito una versión anterior.** **Historial** muestra los últimos cambios. En **Local → Archivos**, en **Ramas y etiquetas** de la carpeta de trabajo, **Ir a la versión** vuelve a una; **Volver a la última** regresa.

**El aspecto del proyecto.** El tema de ConfigMagic se aplica desde dos sitios (previsualice antes, restaure cuando quiera): **engranaje → Ajustes locales → Tema** cambia solo el archivo de repositorio de su ordenador, y **engranaje → General → Tema**, para administradores, cambia el proyecto del servidor para todos. Vea [Temas](../admin/skins.md).

**Gestionar personas.** Si su administrador lo ha configurado, **engranaje → Project Admin → Cuentas** lista quién tiene cuenta, crea una, cambia permisos, da una contraseña nueva o la elimina, desde la propia aplicación. El sitio de administración es `https://hub.configmagic.com/admin`, o `/admin` en el Hub indicado en los **Ajustes** ([Sitio de administración](../admin/site.md#from-the-desktop-app-and-the-browser-gui)). **engranaje → Project Admin → Solicitudes de acceso** lista quién espera entrar, para aceptar o rechazar. **Abrir en hub.configmagic.com/admin** muestra el proyecto en ese sitio.

**«Acceso denegado» al clonar o sincronizar.** El servidor respondió, pero no para usted. La aplicación muestra a quién vio (su correo y cuenta de Fossil, por su sesión), qué se rechazó (leer, copiar, enviar cambios) y una solicitud preparada. **Copie la solicitud** y envíela a quien lleva ese servidor, que le añadirá en el [sitio de administración](../admin/site.md). Si en cambio dice que la sesión no se aceptó, use **Mi cuenta** de nuevo y compruebe su contraseña de Fossil si guarda una.

## El engranaje del proyecto

En un proyecto abierto, el engranaje ofrece sus **ajustes**, **Project Admin** a quien lo administra y, en la página `/app/` del Hub, **Abrir en la aplicación ConfigMagic**. Las páginas web del proyecto (tema 30) tienen el mismo engranaje entre el idioma y su cuenta, con **Hub Admin** para los administradores del Hub.

## Imprimir, compartir, invitar

En un proyecto abierto, el icono de impresora (o Ctrl+P, ⌘P en Mac) abre la ventana de impresión de su sistema (que también puede guardar en PDF); lo que está leyendo se imprime en negro sobre blanco, sin los controles. El icono de compartir envía por correo la dirección de esa vista en el servidor, la copia o la pasa a otra aplicación: solo se abre para quienes pueden leer el proyecto.

Quienes administran el proyecto encuentran también **Invitar…**. Escriba nombres o direcciones de correo; un nombre solo recibe el dominio de su propia dirección. Cada persona recibe una cuenta de **Lector** o **Desarrollador** (una cuenta existente conserva su rol) y después se abre su programa de correo con el mensaje para enviar.

## Actualizaciones

La aplicación busca una versión nueva una vez al día (se puede desactivar en **Ajustes**) y muestra que hay una versión nueva. Púlselo, o **Ajustes → Buscar actualizaciones ahora**: la versión se descarga de GitHub, se comprueba con su lista de sumas y se instala. En Windows se abre el instalador; en Linux el programa se sustituye y se reinicia. Donde no es posible (copia portátil en Windows, instalación para todos los usuarios en Linux, macOS), recibe la página de descarga o la orden que hay que ejecutar. La aplicación Android hace lo mismo, con el instalador de Android.

## En el navegador

`https://hub.configmagic.com/app/` (desde la v0.4.6) es la misma interfaz para sus proyectos del Hub, sin instalar nada: el lado **Remoto** y el **Chat**. Lo que necesita una copia en su equipo no está.

## Lo que muestran Local y Remoto { #what-local-and-remote-show }

Al pasar de **Local** a **Remoto** y viceversa se conserva la vista en la que está (desde la v0.4.6); el **Chat** es una pestaña propia a la derecha del todo, presente cuando el proyecto tiene servidor; al salir de ella vuelve a la vista en la que estaba.

**Local** y **Remoto** muestran el historial, archivos, ramas, etiquetas, tickets, wiki, foro y chat del proyecto en la propia aplicación, y permiten escribir tickets, páginas wiki, mensajes del foro y del chat. La pestaña dice dónde:

La wiki lista sus páginas de la más reciente a la más antigua; elija **Por nombre** para tenerlas en orden alfabético. El **Chat** tiene su propia pestaña, para el chat del servidor.

Mientras ConfigMagic está abierto, pregunta una vez por minuto al servidor de cada proyecto por mensajes de chat nuevos, y lo dice con un aviso, una cuenta 💬 junto al proyecto y una marca en **Chat**. No avisa con la aplicación cerrada.

- **Remoto** (el predeterminado cuando el proyecto tiene servidor): el servidor, con su sesión y sus permisos allí. El servidor debe ejecutar `configmagic-server` v0.3.0 para el chat y v0.2.2 o posterior para el resto.
- **Local**: la copia de este ordenador, tal como estaba en la última sincronización. Es su archivo, así que todo está permitido; lo que escriba queda a nombre del usuario predeterminado del proyecto y llega al servidor con la siguiente sincronización (enseguida si la sincronización automática está activada). El servidor puede rechazar lo que sus permisos allí no permitan. No hay chat: Fossil no lo sincroniza.

Los archivos se editan en la carpeta de trabajo, junto a **Local → Archivos**. Los adjuntos y los informes de tickets están en las páginas propias de Fossil.
