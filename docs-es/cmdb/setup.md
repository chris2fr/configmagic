# Crear un proyecto

En la aplicación ConfigMagic: **Nuevo proyecto**, dele un nombre y elija en **Empezar con**:

| Plantilla | Para | Aporta |
|---|---|---|
| Ordenadores y suscripciones (`estate`) | un inventario | ordenadores, equipos, suscripciones, gestores de contraseñas |
| Servidores y servicios (`servers`) | máquinas y lo que funciona en ellas | servidores, servicios, archivos de configuración |
| Operaciones informáticas (`operations`) | llevar bien la informática | cambios, incidentes, problemas, versiones, campañas de pruebas, entornos, arquitectura, pedidos |
| Un cliente (`client`) | lo que lleva para un cliente | contrato, sistemas, pedidos, traspaso |
| Una asociación u oficina pequeña (`office`) | quién hace qué | cuentas, proveedores, calendario |

O en la línea de órdenes:

```bash
configmagic init atelier --template estate --lang en
```

El proyecto recibe páginas wiki que explican cómo se trata cada cosa, un archivo `example.md` en cada carpeta y tipos de ticket adecuados. Sustituya lo marcado con `…`. Los ejemplos no aparecen en la pantalla CMDB.

**Añadir…** funciona en cualquier proyecto, empiece como empiece: crea la carpeta cuando hace falta.

**Un cliente, un proyecto.** Los permisos cubren todo un proyecto, así que mantenga cada cliente aparte.

## Un ejemplo completo

Para mirar antes de escribir el suyo (versión 0.2.10):

```bash
configmagic example
```

Crea el proyecto `example`: una organización inventada con ordenadores, servidores, un dominio, un incidente, su problema y el cambio que lo resolvió, una versión prevista con sus pruebas, dos pedidos, tres tickets y algo de historial. Algunas fechas han pasado y otras se acercan, contadas desde el día en que lo crea. Ábralo en la aplicación y vaya a **Base → Local → CMDB**. En francés: `configmagic example exemple --lang fr`.
