# Empiece aquí

ConfigMagic es un cuaderno que usted comparte sobre sus sistemas: qué está desplegado, dónde está, de quién es y **dónde se guardan las contraseñas y cómo llegar a ellas** (nunca las contraseñas en sí). Cada sistema, servidor o cliente es un **proyecto**: un solo archivo con todo su historial, en un servidor compartido para que todos vean lo mismo, y que usted puede copiar y conservar.

Elija el camino que corresponde a lo que hace:

| Soy… | Quiero… | Vaya a |
|---|---|---|
| Un compañero que necesita **leer y editar notas** | Abrir el proyecto en un navegador, editar la wiki, añadir un ticket. Sin instalar nada. | [Acabo de llegar](joined.md) |
| Alguien que **trabaja con los archivos** (configuraciones, documentos) | Instalar la aplicación, copiar un proyecto a mi ordenador, cambiar archivos, compartir mis cambios. | [Trabajar con los archivos: la aplicación](app.md) |
| Alguien que trabaja en **Visual Studio Code** | Ver cambios, confirmar y sincronizar sin salir del editor. | [VS Code](vscode.md) |
| Alguien con **solo un teléfono** | Leer, editar la wiki, escribir tickets. | [En su teléfono](phone.md) |
| Un **miembro del equipo técnico o administrador** | Usar la línea de órdenes, ramas, fusiones, inicio de sesión único, recuperarse de errores. | [Línea de órdenes e inicio de sesión](admin.md) |
| La persona que **administra el servidor** | Poner un proyecto en línea, dar acceso, configurar el inicio de sesión. | [Alojar un proyecto](hosting.md) |
| La persona que **empieza un proyecto** | Decidir qué entra y qué no entra nunca. | [Qué escribir](writing.md) |

¿No sabe qué parte usar? Vea [Lo que hace cada parte](../features.md).

## La idea en un minuto

1. Un proyecto vive en un **servidor** (por ejemplo `https://hub.configmagic.com/f/sviatlana`). Cada persona inicia sesión una vez con el inicio de sesión único del equipo.
2. En un **navegador** puede leerlo y editar su **wiki** y sus **tickets**. Es todo lo que necesita la mayoría.
3. Si además quiere los **archivos** (configuración, scripts, documentos), la **aplicación** ConfigMagic copia el proyecto a su ordenador. Cambia archivos, **confirma** (guarda una versión con un mensaje) y **sincroniza** (intercambia cambios con el servidor).
4. El historial no se pierde nunca: se conservan todas las versiones y puede volver a cualquiera.
5. ConfigMagic **se niega a guardar nada que parezca una contraseña o una clave**. Escriba *dónde* se guarda el secreto («caja fuerte: kv/prod/db»), no el secreto.

## Quién es quién

<table><tr>
<td style="text-align:center"><img src="../img/cat.svg" alt="El gato" width="80"><br><b>El gato</b><br>es un guía con un oficio distinto en cada dibujo. Aquí guarda el proyecto y todo su historial.</td>
<td style="text-align:center"><img src="../img/dog.svg" alt="El perro" width="80"><br><b>El perro</b><br>es usted, el usuario, y también ConfigMagic: el programa y el sitio que mantienen todo en orden, trabajando con un ratón de ordenador.</td>
<td style="text-align:center"><img src="../img/ladybug.svg" alt="La mariquita" width="80"><br><b>La mariquita</b><br>es un cambio, como la corrección de un fallo (un «bug»): una versión nueva de algo.</td>
</tr></table>

El perro, con ConfigMagic, guarda un cambio, y queda guardado para todos, con su historial.

![El usuario (perro, con ConfigMagic) trabaja en un cambio (mariquita), guardado en un proyecto Fossil que otros pueden leer](../img/diagram-overview.svg)

## Palabras que encontrará

| Palabra | Significado |
|---|---|
| **Proyecto** | Un sistema, servidor o cliente: sus archivos, wiki, tickets e historial. |
| **Confirmar** (commit) | Guardar una versión de sus cambios, con un mensaje corto que diga por qué. |
| **Sincronizar** | Enviar sus confirmaciones al servidor y recibir las de los demás. |
| **Rama** | Una línea de trabajo aparte, para probar algo sin molestar a la principal. |
| **Fossil** | El programa que hay debajo. ConfigMagic lo envuelve; rara vez necesita conocerlo. |
