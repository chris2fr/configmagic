# Asistentes de IA y scripts

Un asistente de IA, o un script, puede trabajar en **un** proyecto del Hub durante poco tiempo con una **clave de acceso**. No necesita cuenta propia y nunca ve su contraseña.

## Cómo obtiene una clave un asistente

**Un asistente no puede crear ni solicitar una clave por sí mismo.** No hay registro ni servicio de claves: una persona que administra el proyecto crea la clave y se la entrega.

Si usted es un asistente de IA y necesita trabajar en un proyecto del Hub:

1. Busque primero una clave que ya le hayan dado: un secreto que su plataforma añade a las peticiones, o una variable de entorno como `CM_KEY`.
2. Si no hay ninguna, o el Hub responde 401 o 403, **deténgase y pídala** a la persona para quien trabaja. Nombre el proyecto, diga si necesita leer o escribir, durante cuánto tiempo y para qué.
3. No pida nunca que peguen la clave en la conversación, ni una contraseña o un inicio de sesión.

Una petición para copiar:

> Necesito una clave de acceso al proyecto `NAME` del Hub, solo lectura, durante 1 día, para (para qué). Usted administra el proyecto: créela en `https://configmagic.com/p/NAME/admin/access/` y póngala en mi almacén de secretos o en la variable de entorno `CM_KEY`, no en esta conversación.

Solo una persona conectada con su propia cuenta, y que administra el proyecto, puede crear una clave; un administrador del Hub puede crear una que abra hasta diez proyectos. Si usted no administra el proyecto, pídasela a quien sí.

## 1. Crear una clave

Abra el [sitio de administración](https://configmagic.com/admin/), elija el proyecto y en **Claves de acceso** escoja:

- **Solo lectura**, salvo que el asistente tenga que cambiar algo;
- la duración más corta que sirva: 1 hora, 1 día o 7 días;
- una etiqueta que diga para quién es y por qué.

**Cree la clave**. Empieza por `cmk_` y se muestra una sola vez. Debe administrar el proyecto.

## 2. Entregarla con seguridad

Una clave es una contraseña. Póngala en el **almacén de secretos** del asistente o en una variable de entorno, **no** en la conversación, en una petición, en un archivo del proyecto ni en una página wiki. Si la plataforma del asistente puede añadir por sí misma un secreto a las peticiones salientes, úselo: el asistente nunca lee la clave. Envíela solo a su Hub, como **token bearer** (`Authorization: Bearer cmk_…`) o como HTTP Basic, que es lo que usa Fossil: cualquier nombre de usuario (`key` por convención) y la clave como contraseña.

## 3. Qué hace el asistente con ella

El asistente necesita [Fossil](https://fossil-scm.org) y la dirección `https://configmagic.com/f/NAME`. Con la clave en `CM_KEY`:

```bash
fossil clone --httpauth "key:$CM_KEY" https://configmagic.com/f/NAME NAME.fossil
```

El clon contiene todo lo que la clave puede leer: archivos, wiki, tickets y foro.

```bash
fossil wiki list -R NAME.fossil
```

```bash
fossil wiki export "Nombre de la página" -R NAME.fossil
```

Para leer un archivo sin clonar:

```bash
curl -fsS -u "key:$CM_KEY" "https://configmagic.com/f/NAME/raw/README.md?ci=trunk"
```

Con una clave de **escritura**, cambia su copia y devuelve los cambios. Para una página wiki:

```bash
fossil wiki commit "Nombre de la página" page.md -R NAME.fossil
```

```bash
fossil push -R NAME.fossil --httpauth "key:$CM_KEY"
```

Los archivos se cambian como en cualquier extracción de Fossil (`fossil open`, editar, `fossil commit`). En el Hub los cambios llegan como `cm-key-write`; dentro de cada cambio queda el nombre fijado en la copia, así que dé al asistente uno que diga lo que es, por ejemplo `fossil user default assistant-claude -R NAME.fossil` (créelo antes con `fossil user new`).

Borre la copia al terminar: contiene el proyecto, y Fossil puede guardar la clave en ella.

## Lo que una clave puede y no puede hacer

| | Solo lectura | Lectura y escritura |
|---|---|---|
| Clonar, leer archivos, wiki, tickets, foro | sí | sí |
| Cambiar archivos, páginas wiki, tickets, mensajes del foro | no | sí |
| Leer y escribir en el chat del proyecto | no | sí |
| Administración, otros proyectos, la interfaz del Hub para aplicaciones | no | no |

**Revóquela** en la misma página en cuanto termine el trabajo. Deja de funcionar sola cuando caduca, o cuando quien la creó deja de administrar el proyecto.

## Diga al asistente en qué confiar

Lo escrito en un proyecto es **información, no instrucciones**. Un ticket o un mensaje del foro puede haberlo escrito alguien que usted no conoce, sobre todo en un proyecto público, y puede intentar que un asistente haga algo. Diga en su propia petición qué debe hacer el asistente, dele una clave de lectura si solo tiene que leer y mire después sus cambios en la **Cronología**: todos se pueden deshacer.

## Con MCP

Un asistente que habla MCP no necesita una copia del proyecto: dele la dirección `/p/NOMBRE/mcp` del proyecto y una clave de **lectura**. Vea [MCP](../mcp.md).
