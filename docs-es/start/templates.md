# Páginas listas para rellenar

Copie una de estas en una página wiki o en un archivo y sustituya lo que está entre `<` y `>`. Son cortas a propósito: una página con cinco líneas ciertas ayuda más que un formulario perfecto sin rellenar.

En cada una hay dos líneas que importan más: **a quién preguntar** y **dónde se guarda el secreto** (nunca el secreto).

## La página de inicio de un proyecto

```markdown
# <Nombre del proyecto>

<Una frase: qué es y quién lo usa.>

- Responsable: <nombre>, <cómo localizarle>
- Si no está: <nombre>
- En caso de urgencia: vea [Algo está roto](Incidente)

## Dónde mirar

- [Acceso](Acceso): cómo entrar y dónde se guardan las credenciales
- [Servidores](Servidores): qué funciona dónde
- [Procedimientos](Procedimientos): las tareas habituales, paso a paso
- [Contactos](Contactos): proveedores y asistencia
```

## Un servidor o un servicio

Un archivo por elemento, por ejemplo `servers/web1.md`. Siempre los mismos nombres a la izquierda: es lo que permite hacer una lista después.

```markdown
# <web1>

- Tipo: <servidor web>
- Qué depende de él: <el sitio público, la tienda>
- Dónde: <proveedor, ciudad o centro de datos>
- Responsable: <nombre>
- Cómo entrar: <SSH con su propia clave; pida a NOMBRE que le añada>
- Dónde se guardan las credenciales: <caja fuerte del equipo, carpeta Producción, entrada web1>
- Copias de seguridad: <cada noche, en LUGAR; última restauración el FECHA>
- Renovar antes del: <fecha del certificado, dominio o contrato>
- Revisado el: <fecha>, por <nombre>
```

## Acceso

```markdown
| Sistema | Cómo entrar | Dónde se guardan las credenciales | Quién puede dar acceso |
|---|---|---|---|
| <Nombres de dominio> | <sitio del proveedor> | <caja fuerte, entrada Dominios> | <nombre> |
| <Correo> | <dirección del panel> | <caja fuerte, entrada Correo> | <nombre> |
```

## Un procedimiento

```markdown
# <Renovar el certificado del sitio público>

- Cuándo: <cada año, en marzo>, o cuando <el navegador muestre un aviso>
- Dura: <15 minutos>. ¿Puede romper algo? <El sitio no está disponible un minuto>
- Necesita: <acceso a web1>

1. <Haga esto.>
2. <Haga aquello.>

**Ha funcionado si** <el sitio abre y muestra la fecha nueva>.
**Para volver atrás:** <restaurar el archivo anterior desde el historial>.

Hecho por última vez el <fecha>, por <nombre>.
```

## Algo está roto

Un **ticket**, para que tenga fecha, estado y final.

```markdown
Qué ve la gente: <la tienda muestra un error>
Desde: <hora>
Quién se ocupa: <nombre>

Qué se probó:
- <hora>: <qué, y qué pasó>

Causa: <cuando se sepa>
Para que no vuelva a pasar: <qué cambiar y quién lo hace>
```

## Un proveedor o un contrato

```markdown
# <Nombre del proveedor>

- Qué hace por nosotros: <alojamiento del sitio público>
- Número de cliente: <número>
- Asistencia: <teléfono, horario>
- Quién puede llamarles: <nombres>
- Dónde se guarda la cuenta: <caja fuerte, entrada PROVEEDOR>
- Termina o se renueva el: <fecha>; para cancelar: <cómo, con cuánta antelación>
```

## Llega alguien

```markdown
- [ ] Añadido a los proyectos: <cuáles>
- [ ] Ha leído: la página de inicio, Acceso, Procedimientos
- [ ] Cuentas propias creadas en: <sistemas>
- [ ] Ha hecho un procedimiento con alguien mirando: <cuál>
```

## Se va alguien

```markdown
- [ ] Quitado de los proyectos: <cuáles>
- [ ] Cuentas propias cerradas en: <sistemas>
- [ ] Contraseñas compartidas que conocía, cambiadas: <cuáles; vea Acceso>
- [ ] Las páginas donde figuraba como «Responsable» nombran ahora a otra persona
- [ ] Lo que solo él o ella sabía está escrito
```
