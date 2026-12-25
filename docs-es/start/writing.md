# Qué escribir

Un proyecto responde a una pregunta para el siguiente: **«¿qué es esto, dónde está y a quién pregunto?»**

## La única regla

Escriba **dónde** se guarda un secreto y **cómo obtenerlo**, nunca el secreto.

| Sí | No |
|---|---|
| `Contraseña de la base de datos: caja fuerte del equipo, carpeta Producción, entrada "db-main". Pida acceso a Álex.` | `Contraseña de la base de datos: s3cret!` |
| `SSH al servidor: clave guardada en la caja fuerte, entrada "ops-key".` | Una clave privada pegada |
| `Token de API: creado en el panel del proveedor, en Ajustes → API; responsable Sam.` | El token |

ConfigMagic busca credenciales y se niega a guardar un texto que lo parezca. Si protesta por algo inofensivo, redáctelo de otro modo; anule la comprobación solo si está seguro.

## Una estructura sugerida

Puede cambiarla, pero una costumbre compartida hace que los proyectos sean fáciles de leer para todos.

| Página o archivo | Qué contiene |
|---|---|
| **Inicio** (wiki) | Un párrafo: qué es el proyecto, de quién es, cómo localizarle. |
| **Arquitectura** | Qué funciona dónde, cómo se conectan las partes (una lista o un diagrama sencillo). |
| **Acceso** | Para cada sistema: cómo entrar, **dónde se guardan las credenciales**, quién puede dar acceso. |
| **Contactos** | Responsables, proveedores, teléfonos de asistencia, escalado. |
| **Procedimientos** | Cómo hacer las tareas habituales: renovar un certificado, restaurar una copia, añadir un usuario. |
| **Decisiones** | Por qué las cosas son como son, con fechas. |
| `config/` (archivos) | Los archivos de configuración reales, versión a versión. |
| **Tickets** | Cosas que arreglar o decidir. |

Listas para copiar: [páginas para rellenar](templates.md) para la página de inicio, un servidor, el acceso, un procedimiento, un incidente, un proveedor, alguien que llega o se va.

## Buenas costumbres

- Escriba para un compañero que nunca lo ha visto. Desarrolle las siglas una vez.
- Ponga fecha a lo que caduca («comprobado 2026-12»).
- Confirme a menudo, con un mensaje que diga **por qué**.
- Si cambia un sistema, cambie su página el mismo día.
- Cuando alguien se va, revise en la página *Acceso* a qué podía llegar.

## Empezar un proyecto

1. En la aplicación: **Nuevo proyecto**, dele un nombre corto (letras minúsculas, cifras, `.`, `_`, `-`). Desde la v0.2.7, **Empezar con** puede rellenarlo: servidores y servicios, un cliente, o una asociación u oficina pequeña. Obtiene una página de inicio, páginas que completar donde vea `…`, archivos de ejemplo y tipos de ticket adecuados. Todo es suyo para cambiarlo o borrarlo.

Desde la v0.2.7, **Añadir…** en la pantalla **CMDB** del proyecto (**Local → CMDB**, desde la v0.3.1) escribe un servidor, un servicio o un acceso nuevo a partir de un formulario corto. Un servidor o un servicio se convierte en un archivo, que se confirma con el resto; un acceso, en una línea de la página Acceso.

2. Rellene los **Detalles** (nombre visible y descripción) para que se le reconozca.
3. Escriba la página de inicio y las páginas sugeridas arriba.
4. Pida a quien administra el servidor que lo aloje ([Alojar un proyecto](hosting.md)).

## Situaciones

**He encontrado una contraseña en un archivo.** No la deje ahí ni la confirme. Cambie primero la contraseña (désela por expuesta) y luego sustitúyala en el archivo por dónde se guarda la nueva: «caja fuerte: kv/prod/db, pida acceso al equipo de plataforma». ConfigMagic rechaza las confirmaciones que parecen secretos, así que se detendrá antes de guardarla.

**¿Dónde va un procedimiento de operación?** En la wiki, una página por tarea («renovar el certificado TLS»), con el *porqué* antes del *cómo*. Enlácela desde la página del servidor para que quien llegue allí la encuentre.

**¿De quién es esto?** Toda página que describe un sistema dice a quién preguntar y cómo localizarle. Una página sin responsable es lo primero que hay que arreglar.

**Empiezo un proyecto nuevo.** Haga una página de qué es, dónde funciona, de quién es y dónde se guardan sus secretos, antes que nada. Todo lo demás es más fácil de añadir a un proyecto ya descrito.

## Ordenadores, suscripciones y demás

Para sus propios ordenadores, los de una familia o los de una organización pequeña: empiece el proyecto con **Ordenadores y suscripciones**, o use cualquier proyecto.

1. **Local → CMDB**, **Añadir…**: un ordenador, un equipo, una suscripción, un gestor de contraseñas o caja fuerte, un servidor, un servicio o un acceso. Cada respuesta es una línea de un pequeño archivo de texto que puede editar después.
2. La misma pantalla **CMDB** los lista todos, con la renovación o el fin de garantía más próximos primero. Las fechas pasadas van en rojo. Escriba las fechas como `2027-03-31`.
3. Para una hoja de cálculo, en la carpeta del proyecto: `configmagic inventory --csv > inventory.csv`.

**Las contraseñas se quedan en su gestor de contraseñas.** Escriba solo dónde se guarda cada una: la herramienta, la caja fuerte o carpeta, quién tiene acceso y qué hacer si se pierde. ConfigMagic rechaza lo que reconoce como contraseña o clave, no todo.

Nada le envía recordatorios: abra la pantalla CMDB, o la lista, una vez al mes.

## Llevar la informática: cambios, incidentes, versiones

Empiece un proyecto con **Operaciones informáticas**. Su wiki dice cómo se trata cada cosa, y **Añadir…** escribe una ficha para cada una: un cambio, un incidente, un problema, una versión, una campaña de pruebas, un entorno, un servidor o servicio, una parte de la arquitectura. La pantalla **CMDB** las lista; elija un tipo en **Mostrar**.

- La fecha **Planned for** (prevista) de una ficha aparece en la lista hasta que su **Status** (estado) empieza por Done, Closed, Cancelled o Rejected.
- Use los tickets para el trabajo del día y la conversación; use una ficha para lo que querrá volver a leer.
- Son páginas y archivos que rellenar. ConfigMagic no exige aprobaciones, no envía alertas ni mide plazos.

## Pedidos

Un cliente aprueba un conjunto, a menudo con un precio: eso es un **pedido**. **Añadir…**, un pedido: el cliente, qué incluye, los cambios que abarca (por sus nombres), el importe y cuándo se ofreció. Cuando el cliente diga que sí, abra **CMDB**, pulse el nombre del pedido, ponga **Status** en Approved y rellene **Approved by**, **Approved on** y **Proof of approval** (dónde se guarda la oferta firmada o el correo). Confirme: el historial muestra entonces quién lo anotó y cuándo.

Esto registra una aprobación, no la recoge: el cliente firma o responde como hoy. No hay facturas, pagos ni totales; `configmagic inventory --csv` da los importes a una hoja de cálculo.

La guía completa: [Gestión de la configuración (CMDB)](../cmdb/index.md).
