# Lo que hace cada parte

Configmagic tiene cuatro maneras principales de llegar a un proyecto, y una [extensión de VS Code](start/vscode.md) para quienes trabajan en ese editor. Comparten los mismos proyectos y el mismo historial, pero cada una es buena para cosas distintas.

![Cuatro entradas: Fossil nativo, la aplicación de escritorio, el sitio de administración y la aplicación de teléfono llegan al mismo proyecto](img/diagram-ways.svg)

| Parte | Qué es | Dónde funciona |
|---|---|---|
| **Fossil nativo** | Las páginas web propias de Fossil (y el programa `fossil`) en el servidor, o en su ordenador con `configmagic ui` | En un navegador |
| **Escritorio** | La aplicación de escritorio Configmagic, y `configmagic gui`, que es la misma ventana en su navegador | En su ordenador |
| **Administración** | El sitio de administración (`configmagic serve-admin`, o `configmagic-server`: vea [el programa servidor](admin/server.md)) | En un navegador, pensado también para teléfonos |
| **Móvil** | La aplicación Android, con sus propias pantallas. La de iPhone no está lista | En su teléfono |

En las tablas, **Sí** significa que lo hace, **En parte** se explica en la nota y **No** significa que use otra parte. La [línea de órdenes](cli.md) hace todo lo de la columna Escritorio y más.

## Nuevo en v0.6.16

- Los enlaces a tickets, mensajes del foro y páginas de wiki se abren dentro de la aplicación.
- Una conversación se abre en su último mensaje.
- Las claves de acceso también se aceptan como token bearer.

## Nuevo en v0.6.15

- Cofres de contraseñas (KeePass) leídos y escritos en Configmagic, en el escritorio y Android.
- «me» puede cifrarse en el disco, en Linux, macOS y Windows.
- El Hub puede escuchar en un socket Unix.
- «Código» y «Descargas», límites para archivos grandes y el tamaño de cada proyecto.

## Nuevo en v0.6.14

- Basta la dirección de un servidor para iniciar sesión: él indica su servicio de acceso y el nombre del cliente.
- Las listas se pueden ordenar y los tickets filtrar.
- **Archivo → Exportar…**: un proyecto como archivo .fossil, o a un servidor.
- El mensaje de sincronización muestra cómo va y se cierra solo.

## Nuevo en v0.6.13

- Archivos sin versión uno a uno: cada archivo se compara con el del servidor y se envía o se trae por separado; nada se intercambia solo.
- Las solicitudes pendientes aparecen en la portada del Hub y en la pantalla de inicio de la aplicación.
- En la portada del Hub, los proyectos van primero y la tarjeta entera de un proyecto lo abre; **Abrir en la aplicación** sustituye a Local.
- Fossil UI se abre con la sesión ya iniciada, desde la aplicación de escritorio.
- El proyecto propio del Hub, `hub`, es público.
- `configmagic deskapp` abre la aplicación de escritorio.
- Los lugares de la aplicación empiezan por **Inicio** y **Recientes**.

## Nuevo en v0.6.12

- Un aviso en un proyecto cuyo servidor usa otra versión de Fossil; ambas versiones figuran en sus ajustes de sincronización.
- Una barra de herramientas que sigue a la pestaña, menús nuevos (Archivo, Editar, Ver, Administración, Ayuda), un proyecto hecho con los archivos de una carpeta y nuevas marcas de proyecto: carpeta, cilindro o carpeta en pie dentro de un cilindro.
- Pestañas en la aplicación de escritorio y la web: Bienvenida y una por proyecto, que se pueden llevar a su propia ventana. Bienvenida muestra los lugares: Mis proyectos, Local, Hub (públicos, protegidos, privados).
- Un solo programa: `configmagic webapp`, `configmagic hub`, `configmagic deskapp`, `cmcli` para la línea de órdenes; sin orden, abre la aplicación de escritorio donde esté instalada. Una página de manual (`man configmagic`).
- La página del Hub empieza con un panel: cifras y actividad reciente de sus proyectos.
- Una clave de acceso con escritura puede usar el chat del proyecto.
- Un botón **copiar** en cada bloque de código del sitio del Hub.

## Nuevo en v0.6.11

- **Mi cuenta** tiene una **Zona horaria** (Europe/Paris por defecto): las aplicaciones web, de escritorio y Android muestran las horas en ella, y el Hub la guarda para sus otros dispositivos. Las páginas de Fossil siguen en UTC.
- Los programas publicados solo usan el Fossil 2.28 que incluyen.
- Una confirmación funciona cuando la sincronización automática de Fossil es rechazada pero usted ha iniciado sesión.

## Nuevo en v0.6.10

- La administración web está también en árabe.
- En la aplicación, un botón **Iniciar sesión** sustituye al error de las pestañas Usuarios y Solicitudes de acceso; un proyecto sin servidor no tiene esas pestañas.
- En la aplicación Android, cada proyecto tiene su color de icono, con su letra o su logotipo.
- En la aplicación Android, el signo de quién puede leer cada proyecto está alineado a la derecha.

## Nuevo en v0.6.9

- Los detalles de un ticket se pliegan y, a partir de tres comentarios, **Plegar todo** y **Desplegar todo** aparecen encima; un comentario plegado muestra su primera línea. En las aplicaciones, los mensajes del foro se pliegan igual.
- Una exportación en Markdown da el enlace al original ([Exportaciones](exports.md)).
- Cada proyecto tiene su color de icono y puede tener un logotipo: **engranaje → General** en la aplicación, tanto para un archivo de este equipo como para un proyecto del Hub, o **Project Admin → General** en el Hub. Se guardan en el proyecto (la página wiki `configmagic.json` y un archivo sin versiones).
- Un asistente de IA puede leer un proyecto con [MCP](mcp.md).
- En la portada del Hub, la pestaña **Local** da la aplicación para su sistema.

## Trabajar con archivos y versiones

| Función | Fossil nativo | Escritorio | Administración | Móvil |
|---|---|---|---|---|
| Explorar archivos, historial, ramas y etiquetas | Sí | Sí: **Local** (su copia) y **Remoto** (el servidor) | No | Sí; los archivos se pueden abrir o guardar, no cambiar |
| Ver la carpeta de trabajo archivo por archivo, con lo cambiado o no añadido | No | Sí | No | No |
| Copiar un proyecto a su ordenador (clonar), o abrir uno que ya tiene | No | Sí; se listan los proyectos del servidor que aún no tiene | No | No |
| Recuperar un proyecto cuya carpeta o archivo ha desaparecido | No | Sí | No | No |
| Editar los archivos de trabajo con sus herramientas | No | Sí (abra la carpeta de trabajo) | No | No |
| Añadir archivos nuevos al proyecto | Con el programa `fossil` | Sí, aparte de confirmar | No | No |
| Ver los cambios pendientes y las diferencias exactas | Sí, en el servidor | Sí, en su ordenador | No | No |
| Confirmar, con la comprobación que rechaza contraseñas y claves | En parte: el programa `fossil` confirma, pero sin la comprobación de Configmagic | Sí | No | No |
| Crear una rama, cambiar, fusionar, deshacer la última fusión; etiquetar una versión | En parte: con el programa `fossil` | Sí | No | No |
| Volver a una versión anterior, o a la última | Sí | Sí | No | No |
| Sincronizar con el servidor (también detrás de inicio de sesión único) | En parte: `fossil sync` funciona, pero no tras la puerta de acceso | Sí | No | No |
| Guardar una copia del archivo de repositorio, moverlo o usar otra copia | Con el programa `fossil` | Sí | No | No |
| Empezar un proyecto | No | Sí | No | No |
| Empezarlo con páginas, archivos y tipos de ticket (desde la v0.2.7) | No | Sí | No | No |
| «Añadir…» un servidor, servicio o acceso desde un formulario corto (desde la v0.2.7) | No | Sí | No | No |

## Wiki, tickets y debate

| Función | Fossil nativo | Escritorio | Administración | Móvil |
|---|---|---|---|---|
| Leer y editar la wiki, por fecha o por nombre | En parte: por nombre | Sí (v0.3.0), con la comprobación que rechaza contraseñas | No | Sí, con la misma comprobación |
| Renombrar o eliminar una página wiki | No | Sí (v0.3.0) | No | Sí (v0.2.6) |
| Crear y seguir tickets | Sí | Sí (v0.3.0), con la misma comprobación | No | Sí, con la misma comprobación |
| Foro: leer, publicar, responder, editar, eliminar, aprobar | Sí | Sí (v0.3.0), según sus permisos | No | Sí (v0.2.9), según sus permisos |
| Chat | Sí | Sí (v0.3.0), en el servidor | No | Sí (v0.3.0) |
| Buscar | Sí | No: use **Abrir la interfaz local de Fossil** | No | No |

## Apariencia (temas)

| Función | Fossil nativo | Escritorio | Administración | Móvil |
|---|---|---|---|---|
| Elegir entre los temas propios de Fossil | Sí | No | No | No |
| Aplicar el tema de Configmagic (francés, inglés, árabe; accesible; diseño para teléfono) | En parte: un administrador de Fossil puede pegar los archivos a mano | Sí | Sí | No |
| Ver qué tema y versión tiene un proyecto, y si está al día | No | Sí | Sí | No |
| Actualizar de una vez todos los temas antiguos (desde la v0.2.6) | No | No | Sí | No |
| Previsualizar los cambios sin escribir nada | No | Sí | Sí | No |
| Restaurar el tema anterior | No | Sí | Sí | No |
| Elegir lo que muestra `/` (página de inicio) | En parte: un ajuste de Fossil | Sí | Sí | No |
| Crear las páginas wiki iniciales | No | Sí | Sí | No |

## Personas y acceso

| Función | Fossil nativo | Escritorio | Administración | Móvil |
|---|---|---|---|---|
| Listar las cuentas de un proyecto | Sí (*Admin → Users* de Fossil, para sus administradores) | En parte: necesita la dirección del sitio de administración y una sesión (ver abajo) | Sí | Sí, a través del sitio de administración |
| Crear una cuenta, con una contraseña generada que se muestra una vez | Sí, con una contraseña que usted elige | En parte (ver abajo) | Sí | Sí |
| Cambiar los permisos de una cuenta | Sí | En parte (ver abajo) | Sí | Sí |
| Dar una contraseña nueva | Sí | En parte (ver abajo) | Sí | Sí |
| Eliminar una cuenta | Sí | En parte (ver abajo) | Sí | Sí |
| Mantener la lista de correos admitidos para iniciar sesión | No | No | Sí | Sí |
| Reglas de seguridad (no se puede quitar el último administrador; solo los administradores globales tocan las cuentas de configuración) | No | Las aplica el sitio de administración | Sí | Las aplica el sitio de administración |
| Registro de auditoría de cada cambio | No | Lo anota el sitio de administración | Sí | Lo anota el sitio de administración |

**Escritorio y cuentas:** **engranaje → Administración del Hub → Cuentas** y **→ Solicitudes de acceso** funcionan a través del sitio de administración, porque las cuentas están en el servidor. Es `https://configmagic.com/admin` salvo que los **Ajustes** nombren otro; inicie sesión una vez con el botón **Mi cuenta** (o `configmagic login`). Solo funciona cuando la puerta de acceso del sitio acepta el token de esa sesión; si no, la aplicación lo dice.

## Su uso

| Función | Fossil nativo | Escritorio | Administración | Móvil |
|---|---|---|---|---|
| Requiere instalación | No | Sí | No | Sí |
| Funciona sin red | No (solo `configmagic ui` sobre su copia local) | Sí, salvo sincronizar y cuentas | No | No |
| Se actualiza solo | No | Avisa cuando hay versión nueva | No | Android: la descarga e instala (v0.3.0) |
| Inglés, francés y ruso; árabe en el escritorio (v0.3.0); español (v0.4.6) | En parte: el tema de Configmagic añade francés y árabe | Sí | Sí, sin árabe | Sí, sin árabe |
| Claro y oscuro | Sí, con el tema de Configmagic | Sí, sigue al sistema o su elección | Sí | Sí, sigue al sistema |
| Uso con teclado y lectores de pantalla | Sí, con el tema de Configmagic (comprobado con herramientas automáticas) | Sí (comprobado con herramientas automáticas y el árbol de accesibilidad de la ventana) | Aún sin comprobar | Aún sin comprobar |
| Iniciar sesión con el inicio de sesión único de su equipo | Sí, en el navegador | Sí, con el botón **Mi cuenta** (o la línea de órdenes) | Sí, en el navegador | Sí |

## Lo que no está demostrado

- Nadie ha probado la aplicación de iPhone.
- Las pantallas de proyecto de la aplicación de escritorio se prueban en un navegador, aún no en la ventana de escritorio de cada sistema.
- Las pantallas **Cuentas**, **Solicitudes de acceso** y **Tema** remoto de la aplicación de escritorio funcionan contra una puerta simulada en las pruebas; necesitan que la puerta real acepte sesiones desde la aplicación o la línea de órdenes.
- Los programas para Windows sobre Arm no se han ejecutado en equipos Arm reales, y el autor no ha probado las compilaciones de macOS y Windows en esos sistemas.
- Nadie ha usado un lector de pantalla en ninguna de ellas.

## Ayuda

Cada vista tiene su animal, y cada animal una página corta: la mariquita para empezar, el gato para un proyecto, el ratón para pedir, el perro para la administración. Pulse **F1**, use **?** en la barra de arriba o toque el animal. En español, inglés y francés; en el ordenador la página se abre en una ventana propia (desde v0.6.5).

## ¿Cuál debo usar?

- Leer o escribir la wiki, los tickets o el foro: **Fossil nativo** en un navegador, la pestaña **Local** o **Remoto** de la aplicación de **Escritorio**, o la aplicación **Móvil**.
- Trabajar con archivos: **Escritorio** (o la línea de órdenes).
- Dar acceso a alguien, restablecer una contraseña, cambiar el aspecto de un proyecto: **Administración** (o la pestaña **Remoto** del proyecto en **Escritorio**).
- En el teléfono: la aplicación **Móvil** o el navegador; para los archivos use un ordenador.
