# Acabo de llegar

No necesita instalar nada para leer y mejorar un proyecto. Solo un navegador y la dirección del proyecto, que le da la persona que lo lleva (por ejemplo `https://hub.configmagic.com/f/sviatlana`).

![Cuatro pasos con un navegador: iniciar sesión, leer, editar la wiki, abrir un ticket](../img/diagram-join.svg)

## 1. Iniciar sesión

Abra la dirección. Llegará a la página de inicio de sesión del equipo (inicio de sesión único). Entre con su cuenta de siempre. La primera vez se crea automáticamente una cuenta para usted en el proyecto, así que no hay otra contraseña que elegir.

Si se le dice que no tiene acceso, pida a quien administra el servidor que le añada a las personas permitidas.

## 2. Leer

La página de inicio del proyecto enlaza con su **wiki** (notas, cómo está montado) y su **cronología** (qué cambió y quién lo cambió).

## 3. Editar la wiki

1. Abra una página wiki y elija **Edit** (Editar).
2. Cambie el texto. Las frases cortas y claras son las mejores.
3. Añada un breve *comentario de edición* que diga por qué lo cambió, y **Guarde**.

Se conservan todas las versiones, así que un error siempre lo puede deshacer un administrador o restaurando la versión anterior.

## 4. Abrir un ticket

Use **Tickets → New ticket** (Nuevo ticket) para algo que arreglar o decidir («renovar el certificado de…», «¿de quién es este servidor?»). Póngale un título claro y diga qué espera.

## Qué poner y qué dejar fuera

- Ponga: qué existe, dónde funciona, de quién es, cómo localizar a la persona adecuada, **dónde** se guarda una contraseña («en la caja fuerte del equipo, carpeta *Producción*»).
- Nunca ponga: una contraseña, una clave, un token, un código de recuperación. Si ve uno en una página, avise a un administrador para que se quite **y se cambie**.

Vea [Qué escribir](writing.md) para una estructura sugerida.

## Si algo no funciona

| Lo que ve | Qué hacer |
|---|---|
| Sin acceso, o el inicio de sesión se repite | Pregunte a quien administra el servidor. |
| Puede leer pero no editar | Quizá su cuenta aún no tenga permisos de edición. Pregunte al responsable del proyecto. |
| Quiere los archivos, no solo la wiki | Vea [Trabajar con los archivos: la aplicación](app.md). |

## Situaciones

**«¿Dónde se guarda la contraseña de este servidor?»** Abra la wiki del proyecto y busque el nombre del servidor. Una buena página dice *dónde* está el secreto («caja fuerte: kv/prod/db») y *cómo llegar a él*, nunca el secreto. Si la página no lo dice, es un hueco que merece rellenarse: edítela cuando lo sepa, para que el siguiente no tenga que preguntar.

**«He visto algo mal en la wiki.»** Abra la página, **Edit**, corríjalo, escriba en el comentario *por qué* («el equipo se trasladó al armario nuevo») y **guarde**. No necesita permiso de nadie para mejorar una página, y todas las versiones anteriores se conservan.

**«Me he equivocado.»** Abra el **History** (historial) de la página, busque la versión anterior a su cambio, copie su texto en el editor y guarde con el comentario «deshago mi último cambio». De todos modos no se pierde nada. Si salió mal todo un conjunto de cambios, pida ayuda a un administrador.

**«Hay que decidir o arreglar algo, y no es una edición rápida.»** Abra un ticket: un título claro («renovar el certificado de la intranet»), qué espera, a quién afecta. Los tickets mantienen juntos la conversación y el resultado, así que la respuesta se seguirá encontrando dentro de un año.

**«Me dicen que no tengo acceso.»** Ha iniciado sesión pero no está en la lista de personas permitidas del proyecto. Pregunte a quien administra el servidor; un administrador añade su correo y puede volver a intentarlo enseguida ([cómo funciona](../admin/site.md#scenarios)).

**«Solo tengo el teléfono.»** Todo lo de esta página funciona en el navegador del teléfono, y hay una [aplicación para teléfono](phone.md).

**La página «not authorized» de Fossil.** En el navegador, Fossil muestra su propia página, que solo indica el nombre con el que ha iniciado sesión (en la cabecera). Envíe ese nombre, con la dirección del proyecto, a quien administra el servidor. La aplicación y la línea de órdenes lo explican con más detalle al clonar o sincronizar.
